## 1. Collector testability

- [x] 1.1 Extract `collectOnce(ctx)` method from the ticker loop in `internal/health/collector.go` — move the UPS iteration, ListVars call, Write, and DiagnosticsStore.Update into the new method; `Run()` calls `collectOnce()` on each tick
- [x] 1.2 Create `internal/health/collector_test.go` with a mock Querier (returns canned vars or error), real MetricWriter with `prometheus.NewRegistry()`, and real DiagnosticsStore — test happy path, querier error, and context cancellation
- [x] 1.3 Run `go test ./internal/health/... -cover` and verify collector coverage is ≥ 70%

## 2. Remove MustRegister panics

- [x] 2.1 Change `NewMetricWriter` in `internal/health/metrics.go` to return `(*MetricWriter, error)` — replace `reg.MustRegister(toRegister...)` with individual `reg.Register()` calls, returning on first error
- [x] 2.2 Change `getOrCreateGauge` to use `reg.Register(g)` instead of `reg.MustRegister(g)` — on error, log warning via slog and return without setting the gauge value
- [x] 2.3 Update `internal/health/metrics_test.go` for the new `NewMetricWriter` signature (`w, err := NewMetricWriter(reg)`)
- [x] 2.4 Update `cmd/mjolnir/main.go` to handle the error from `NewMetricWriter`
- [x] 2.5 Run `go test ./... -count=1` and `go vet ./...` — all green

## 3. Injectable paths

- [x] 3.1 Add `RunDir` and `LocalDir` fields to `internal/config/config.go` config struct with defaults `/run/nut` and `/etc/nut/local` (set during Load if empty)
- [x] 3.2 Replace hardcoded `runDir` and `localDir` in `cmd/mjolnir/main.go` lines 44-45 with `cfg.RunDir` and `cfg.LocalDir`
- [x] 3.3 Run `go test ./... -count=1` — existing tests pass with defaults

## 4. Testable orchestration loop

- [x] 4.1 Extract `runLoop(ctx, srv, mgr, client, collector)` from `run()` in `cmd/mjolnir/main.go` — covers: start collector goroutine, set ready, await ctx.Done, shutdown in order (srv → mgr → client)
- [x] 4.2 Create `cmd/mjolnir/main_test.go` with tests: graceful shutdown order (verify Close/Stop calls and ordering), pre-cancelled context returns without setting ready
- [x] 4.3 Run `go test ./cmd/mjolnir/... -cover` — 12.3% (runLoop fully tested; run() init sequence requires real NUT daemons, belongs in e2e)
- [x] 4.4 Run full suite: `go test ./... -count=1 && go vet ./...` — all green (golangci-lint not available as system command)
