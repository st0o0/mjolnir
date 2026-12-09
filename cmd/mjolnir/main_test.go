package main

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type callRecorder struct {
	mu    sync.Mutex
	calls []string
}

func (r *callRecorder) record(name string) {
	r.mu.Lock()
	r.calls = append(r.calls, name)
	r.mu.Unlock()
}

func (r *callRecorder) getCalls() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := make([]string, len(r.calls))
	copy(cp, r.calls)
	return cp
}

type fakeServer struct {
	rec   *callRecorder
	ready atomic.Bool
}

func (s *fakeServer) SetReady()                       { s.ready.Store(true); s.rec.record("SetReady") }
func (s *fakeServer) Stop(_ context.Context) error     { s.rec.record("Stop:srv"); return nil }

type fakeManager struct{ rec *callRecorder }

func (m *fakeManager) Stop() { m.rec.record("Stop:mgr") }

type fakeClient struct{ rec *callRecorder }

func (c *fakeClient) Close() error { c.rec.record("Close:client"); return nil }

type fakeCollector struct{ rec *callRecorder }

func (c *fakeCollector) Run(ctx context.Context) {
	c.rec.record("Run:collector")
	<-ctx.Done()
}

func TestRunLoopGracefulShutdownOrder(t *testing.T) {
	t.Parallel()
	rec := &callRecorder{}
	srv := &fakeServer{rec: rec}
	mgr := &fakeManager{rec: rec}
	client := &fakeClient{rec: rec}
	collector := &fakeCollector{rec: rec}

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		runLoop(ctx, srv, mgr, client, collector)
		close(done)
	}()

	// Wait for runLoop to call SetReady
	deadline := time.After(2 * time.Second)
	for !srv.ready.Load() {
		select {
		case <-deadline:
			t.Fatal("timed out waiting for SetReady")
		default:
			time.Sleep(time.Millisecond)
		}
	}

	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("runLoop did not exit after context cancellation")
	}

	calls := rec.getCalls()

	// Verify shutdown order: srv → mgr → client
	srvIdx, mgrIdx, clientIdx := -1, -1, -1
	for i, c := range calls {
		switch c {
		case "Stop:srv":
			srvIdx = i
		case "Stop:mgr":
			mgrIdx = i
		case "Close:client":
			clientIdx = i
		}
	}

	if srvIdx < 0 || mgrIdx < 0 || clientIdx < 0 {
		t.Fatalf("expected all shutdown calls, got: %v", calls)
	}
	if srvIdx > mgrIdx {
		t.Errorf("srv.Stop should come before mgr.Stop, got order: %v", calls)
	}
	if mgrIdx > clientIdx {
		t.Errorf("mgr.Stop should come before client.Close, got order: %v", calls)
	}
}

func TestRunLoopPreCancelledContext(t *testing.T) {
	t.Parallel()
	rec := &callRecorder{}
	srv := &fakeServer{rec: rec}
	mgr := &fakeManager{rec: rec}
	client := &fakeClient{rec: rec}
	collector := &fakeCollector{rec: rec}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		runLoop(ctx, srv, mgr, client, collector)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("runLoop did not exit with pre-cancelled context")
	}

	// With a pre-cancelled context, SetReady is still called (it happens before <-ctx.Done())
	// but the loop exits immediately after
	calls := rec.getCalls()
	hasStop := false
	for _, c := range calls {
		if c == "Stop:srv" || c == "Stop:mgr" || c == "Close:client" {
			hasStop = true
			break
		}
	}
	if !hasStop {
		t.Errorf("expected shutdown calls even with pre-cancelled context, got: %v", calls)
	}
}
