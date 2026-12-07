package health

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

type collectorMockQuerier struct {
	vars map[string]map[string]string
	errs map[string]error
}

func (m *collectorMockQuerier) ListVars(upsName string) (map[string]string, error) {
	if err, ok := m.errs[upsName]; ok {
		return nil, err
	}
	return m.vars[upsName], nil
}

func TestCollectOnceHappyPath(t *testing.T) {
	t.Parallel()
	reg := prometheus.NewRegistry()
	writer, err := NewMetricWriter(reg, nopLogger())
	if err != nil {
		t.Fatal(err)
	}
	diag := NewDiagnosticsStore()
	querier := &collectorMockQuerier{
		vars: map[string]map[string]string{
			"myups": {
				"battery.charge": "100",
				"ups.status":     "OL",
			},
		},
	}

	c := NewCollector(querier, writer, diag, []string{"myups"}, 15*time.Second, nopLogger())
	c.collectOnce()

	val := testutil.ToFloat64(writer.scrapeError.WithLabelValues("myups"))
	if val != 0 {
		t.Errorf("scrape_error: got %v, want 0", val)
	}

	snap := diag.Snapshot()
	if len(snap) != 1 {
		t.Fatalf("diagnostics: got %d entries, want 1", len(snap))
	}
	if snap[0].UPS != "myups" {
		t.Errorf("diagnostics UPS: got %q, want %q", snap[0].UPS, "myups")
	}
}

func TestCollectOnceQuerierError(t *testing.T) {
	t.Parallel()
	reg := prometheus.NewRegistry()
	writer, err := NewMetricWriter(reg, nopLogger())
	if err != nil {
		t.Fatal(err)
	}
	diag := NewDiagnosticsStore()
	querier := &collectorMockQuerier{
		vars: map[string]map[string]string{
			"ups2": {"battery.charge": "50", "ups.status": "OL"},
		},
		errs: map[string]error{
			"ups1": errors.New("connection refused"),
		},
	}

	c := NewCollector(querier, writer, diag, []string{"ups1", "ups2"}, 15*time.Second, nopLogger())
	c.collectOnce()

	errVal := testutil.ToFloat64(writer.scrapeError.WithLabelValues("ups1"))
	if errVal != 1 {
		t.Errorf("ups1 scrape_error: got %v, want 1", errVal)
	}

	okVal := testutil.ToFloat64(writer.scrapeError.WithLabelValues("ups2"))
	if okVal != 0 {
		t.Errorf("ups2 scrape_error: got %v, want 0", okVal)
	}

	snap := diag.Snapshot()
	if len(snap) != 1 {
		t.Fatalf("diagnostics: got %d entries, want 1 (only ups2)", len(snap))
	}
}

func TestCollectorRunContextCancellation(t *testing.T) {
	t.Parallel()
	reg := prometheus.NewRegistry()
	writer, err := NewMetricWriter(reg, nopLogger())
	if err != nil {
		t.Fatal(err)
	}
	diag := NewDiagnosticsStore()
	querier := &collectorMockQuerier{}

	c := NewCollector(querier, writer, diag, nil, 15*time.Second, nopLogger())

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		c.Run(ctx)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not exit after context cancellation")
	}
}
