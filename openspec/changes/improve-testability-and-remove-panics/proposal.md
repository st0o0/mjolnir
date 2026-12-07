## Why

A code quality audit revealed that `cmd/mjolnir` has 0% test coverage, the Prometheus metric registration uses `MustRegister` which panics on duplicate collectors, and the collector loop body is untestable in isolation. Hardcoded filesystem paths in `main.go` prevent unit testing the orchestration logic. These issues compound: fixing them together yields a testable entrypoint with no latent panics.

## What Changes

- Extract `collectOnce()` from the collector's ticker loop so the per-tick work can be tested deterministically without timing dependencies
- Replace `MustRegister` with `Register` + error handling in `NewMetricWriter` and `getOrCreateGauge` to eliminate panic risk on metric name collisions
- Move hardcoded `/run/nut` and `/etc/nut/local` paths into config or `run()` parameters so the entrypoint can be tested with temp directories
- Extract the signal-loop and shutdown sequence into a testable `runLoop()` function and add tests for shutdown order and error propagation

## Capabilities

### New Capabilities

- `testable-entrypoint`: Covers the extracted orchestration loop, injectable paths, and deterministic collector testing

### Modified Capabilities

- `prometheus-metrics`: `NewMetricWriter` returns `(*MetricWriter, error)` instead of `*MetricWriter`; dynamic gauge registration logs and skips on collision instead of panicking

## Impact

- `internal/health/collector.go` — new `collectOnce()` method, existing `Run()` calls it
- `internal/health/metrics.go` — `MustRegister` → `Register`, `NewMetricWriter` signature change
- `internal/health/metrics_test.go` — updated for new constructor signature
- `cmd/mjolnir/main.go` — handle `NewMetricWriter` error, extract paths, extract `runLoop()`
- `cmd/mjolnir/main_test.go` — new test file for orchestration tests
- `internal/health/collector_test.go` — new test file for `collectOnce()` tests
- `internal/config/config.go` — possibly new `RunDir`/`LocalDir` fields with defaults
