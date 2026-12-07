## ADDED Requirements

### Requirement: Deterministic collector testing
The collector SHALL expose a `collectOnce(ctx)` method that performs one poll cycle for all configured UPS units. `Run()` SHALL delegate to `collectOnce()` on each ticker tick.

#### Scenario: Single UPS poll cycle
- **WHEN** `collectOnce()` is called with one UPS name and the Querier returns variables
- **THEN** the MetricWriter receives the variables for that UPS and DiagnosticsStore is updated

#### Scenario: Querier error during poll
- **WHEN** `collectOnce()` is called and the Querier returns an error for a UPS
- **THEN** `scrape_error` is set to 1 for that UPS, MetricWriter and DiagnosticsStore are not called for that UPS, and the remaining UPS units are still polled

#### Scenario: Context cancellation during Run
- **WHEN** the context is cancelled while `Run()` is waiting on the ticker
- **THEN** `Run()` returns without leaking goroutines

---

### Requirement: Injectable filesystem paths
The entrypoint SHALL read `RunDir` and `LocalDir` from the config struct instead of hardcoding `/run/nut` and `/etc/nut/local`. Defaults SHALL match the current hardcoded values.

#### Scenario: Default paths
- **WHEN** `RunDir` and `LocalDir` are empty in config
- **THEN** the entrypoint uses `/run/nut` and `/etc/nut/local`

#### Scenario: Custom paths for testing
- **WHEN** `RunDir` is set to a temp directory
- **THEN** config generation, ownership fixing, and NUT manager all use the temp directory

---

### Requirement: Testable orchestration loop
The entrypoint SHALL separate the post-init orchestration (start collector, set ready, await shutdown) into a `runLoop()` function that accepts pre-constructed dependencies.

#### Scenario: Graceful shutdown order
- **WHEN** the context is cancelled after the orchestration loop starts
- **THEN** the HTTP server stops, the NUT manager stops, and the NUT client closes, in that order

#### Scenario: Collector start failure
- **WHEN** `runLoop()` is called but the collector context is already cancelled
- **THEN** `runLoop()` returns without setting the server ready
