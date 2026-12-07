package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/st0o0/mjolnir/internal/config"
	"github.com/st0o0/mjolnir/internal/health"
	"github.com/st0o0/mjolnir/internal/nut"
)

var version = "dev"

type loopServer interface {
	SetReady()
	Stop(ctx context.Context) error
}

type loopManager interface {
	Stop()
}

type loopClient interface {
	Close() error
}

type loopCollector interface {
	Run(ctx context.Context)
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version":
			fmt.Printf("mjolnir %s\n", version)
			return
		case "healthcheck":
			os.Exit(runHealthcheck())
		}
	}

	os.Exit(run())
}

func run() int {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	logger.Info("starting mjolnir", "version", version)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config error", "error", err)
		return 1
	}

	if err := config.Generate(cfg, cfg.RunDir, cfg.LocalDir); err != nil {
		logger.Error("config generation error", "error", err)
		return 1
	}

	if err := config.FixOwnership(cfg.RunDir); err != nil {
		logger.Error("ownership error", "error", err)
		return 1
	}

	upsNames := make([]string, len(cfg.UPSUnits))
	for i, u := range cfg.UPSUnits {
		upsNames[i] = u.Name
	}

	mgr := nut.NewManager(cfg.RunDir, logger)
	if err := mgr.Start(); err != nil {
		logger.Error("daemon start error", "error", err)
		return 1
	}

	nutClient := nut.Dial("localhost:3493")

	reg := prometheus.NewRegistry()

	diagnostics := health.NewDiagnosticsStore()
	srv := health.NewServer(":9550", nutClient, upsNames, diagnostics, reg, logger)
	if err := srv.Start(); err != nil {
		logger.Error("health server error", "error", err)
		mgr.Stop()
		return 1
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	writer, err := health.NewMetricWriter(reg, logger)
	if err != nil {
		logger.Error("metric writer error", "error", err)
		nutClient.Close()
		mgr.Stop()
		_ = srv.Stop(context.Background())
		return 1
	}
	collector := health.NewCollector(nutClient, writer, diagnostics, upsNames, 15*time.Second, logger)
	runLoop(ctx, srv, mgr, nutClient, collector)
	return 0
}

func runLoop(ctx context.Context, srv loopServer, mgr loopManager, client loopClient, collector loopCollector) {
	go collector.Run(ctx)

	srv.SetReady()
	slog.Info("ready")

	<-ctx.Done()

	_ = srv.Stop(context.Background())
	mgr.Stop()
	_ = client.Close()
}

func runHealthcheck() int {
	resp, err := http.Get("http://localhost:9550/healthz")
	if err != nil {
		return 1
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return 0
	}
	return 1
}
