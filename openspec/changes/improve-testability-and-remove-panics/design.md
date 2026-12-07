## Context

mjolnir's code quality audit revealed 0% coverage on `cmd/mjolnir`, a latent panic in Prometheus metric registration, and an untestable collector loop. The root causes are structural: hardcoded paths prevent injecting test directories, `MustRegister` panics instead of returning errors, and the collector's ticker loop couples scheduling with work.

Current state:
- `internal/health/collector.go`: `Run()` does work inside a `time.Ticker` select — no way to test one iteration
- `internal/health/metrics.go`: `MustRegister` at lines 167 and 332 — panics if a collector is registered twice or if `varToMetricName` produces a collision
- `cmd/mjolnir/main.go`: `runDir` and `localDir` hardcoded at lines 44-45; `run()` is 110 lines mixing init, orchestration, and shutdown

## Goals / Non-Goals

**Goals:**
- Make the collector's per-tick work unit-testable without timing dependencies
- Eliminate panic risk from duplicate Prometheus registrations
- Make `run()` testable with temp directories and mock dependencies
- Raise `cmd/mjolnir` from 0% to ~40-50% coverage

**Non-Goals:**
- Faking the full init sequence (NUT daemons, filesystem, chown) — that's integration/e2e territory
- Changing the collector's 15-second poll interval or behavior
- Refactoring the NUT protocol client or config loading
- Achieving 100% coverage on the entrypoint

## Decisions

### 1. Extract `collectOnce()` from collector loop

The ticker loop in `Run()` will call a new `collectOnce(ctx)` method that iterates UPS names, queries vars, writes metrics, and updates diagnostics. `Run()` becomes just the ticker + select + `collectOnce()` call.

**Why over testing Run() with short intervals:** Short-interval tests are inherently flaky. `collectOnce()` is deterministic and covers all the interesting logic.

### 2. `Register` + error return instead of `MustRegister`

`NewMetricWriter` returns `(*MetricWriter, error)`. The constructor iterates collectors and calls `reg.Register()` individually — first failure returns the error.

`getOrCreateGauge` calls `reg.Register(g)` — on error, logs a warning with slog and returns without setting the gauge value. `Write()` stays void because a single gauge registration failure shouldn't abort the entire scrape.

**Why not panic recovery:** `recover()` around `MustRegister` is fragile and hides the real issue. Explicit error handling is idiomatic Go.

### 3. Config fields for paths (not run() parameters)

Add `RunDir` and `LocalDir` to the config struct with defaults `/run/nut` and `/etc/nut/local`. This keeps the `run()` signature clean and lets tests override via config.

**Why not env vars:** These paths are Docker-internal and never user-configurable. Config struct fields with hardcoded defaults are the simplest approach — tests set them directly.

### 4. Extract `runLoop()` for orchestration testing (Option B)

Extract the post-init signal loop into:
```go
func runLoop(ctx context.Context, srv *health.Server, mgr *nut.Manager, client *nut.Client, collector *health.Collector) error
```

This covers: start collector, set ready, wait for context cancellation, shutdown in order. The init sequence (config load, generate, ownership, daemon start, dial) stays in `run()`.

Tests inject a pre-cancelled context or cancel after a tick to verify shutdown order and error propagation.

**Why not an `app` struct:** Only one call site. A function is simpler and avoids introducing a type for the sake of one test file.

## Risks / Trade-offs

- **`NewMetricWriter` signature change** → All callers must handle the error. Only one call site (`main.go`), so low blast radius. Existing tests use `NewMetricWriter(prometheus.NewRegistry())` and need updating.
- **`getOrCreateGauge` logging on collision** → If `varToMetricName` does collide, the duplicate variable silently loses its metric. Acceptable because collisions are theoretical and the log makes them visible.
- **`runLoop()` testing is shallow** → Tests verify orchestration order but not real NUT behavior. That's the right tradeoff: unit tests for glue, e2e for behavior.
