package health

import (
	"context"
	"log/slog"
	"time"

	"github.com/st0o0/mjolnir/internal/nut"
)

type Collector struct {
	querier     nut.Querier
	writer      *MetricWriter
	diagnostics *DiagnosticsStore
	upsNames    []string
	interval    time.Duration
	logger      *slog.Logger
}

func NewCollector(querier nut.Querier, writer *MetricWriter, diagnostics *DiagnosticsStore, upsNames []string, interval time.Duration, logger *slog.Logger) *Collector {
	return &Collector{
		querier:     querier,
		writer:      writer,
		diagnostics: diagnostics,
		upsNames:    upsNames,
		interval:    interval,
		logger:      logger,
	}
}

func (c *Collector) Run(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.collectOnce()
		}
	}
}

func (c *Collector) collectOnce() {
	for _, name := range c.upsNames {
		vars, err := c.querier.ListVars(name)
		if err != nil {
			c.logger.Error("failed to query UPS", "ups", name, "error", err)
			c.writer.SetError(name)
			continue
		}
		c.writer.Write(name, vars)
		c.diagnostics.Update(name, vars)
	}
}
