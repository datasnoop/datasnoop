# Tasks

Complexity: hard - concurrent bounded pipelines for three signals and a breaking public API across the SDK and server tests.

## 1. Logs end to end

- [x] 1.1 Build the shared resource and add `Client.LogHandler` with the OTLP log exporter, removing `Slog`, `LogRecord` and `LogExporter`; verify with a test receiver that request and background records arrive with identity, severity and correlation.
- [x] 1.2 Turn `cmd/single-service-demo` into an application that sends the incident, removing `Demonstration` and updating `make demo-verify`; verify with an end-to-end test that runs it and reads the correlated log from the occurrence.
- [x] 1.3 Adapt groups, empty, non-scalar, NUL and oversized content; verify with unit tests for each rule, including multi-byte boundaries, and end to end that no adapted record is rejected.

## 2. Host measurements

- [x] 2.1 Read whole-host CPU, memory and filesystem values on Linux and nothing elsewhere; verify with fixture-based unit tests and `GOOS=windows go build ./sdk/go/...` and `GOOS=darwin go build ./sdk/go/...`.
- [x] 2.2 Export them periodically from `Bootstrap` and at shutdown, removing `HostCollector` and `HostMeasurement`; verify end to end that the demonstration's occurrence names its host and returns that host's three resources.

## 3. Failure behavior

- [x] 3.1 Add bounded admission, `Client.Stats()` and concurrent bounded shutdown, removing `Buffer` and updating `scripts/verify-failure-injection.sh`; verify with unavailable, slow and saturated receivers that requests and logging do not block, counts match and shutdown meets its deadline.
- [x] 3.2 Keep SDK diagnostics out of the log pipeline; verify with the handler set as `slog` default and an unavailable receiver that no diagnostic is exported.

## 4. Documentation and acceptance

- [x] 4.1 Update `README.md`, `docs/development/onboarding.md` and the known gaps in `docs/roadmap/current.md`; verify by running the documented commands as written.
- [x] 4.2 Run `make quality` and `openspec validate go-application-sends-logs-and-host-measurements --strict`, and record the evidence in `docs/roadmap/current.md`.

## 5. Review corrections

- [x] 5.1 Copy adapted text, bound queued logs by size and bound routes and methods; verify with heap tests for large values, messages, paths and wide records against an unavailable backend.
- [x] 5.2 Format values without exposing what their type hides; verify with text, JSON, string, tag, nested, failing and panicking values, and by comparing with the local JSON output.
- [x] 5.3 Let measurements in flight finish, count telemetry during and after shutdown, count each record once and stop all work at the deadline; verify with a slow backend, concurrent requests, a blocked backend and a goroutine check.
- [x] 5.4 Cover the unsupported host, and a second host of the same service end to end; make the demonstration fail when any record was dropped; correct `docs/development/onboarding.md`.
- [x] 5.5 Run `make quality` and record the evidence in `docs/roadmap/current.md`.

## 6. Review details

- [x] 6.1 Refuse unusable service names; verify with too long, NUL and invalid UTF-8 names and with one at the limit.
- [x] 6.2 Send custom levels under a standard severity; verify each range and that standard levels gain no attribute.
- [x] 6.3 Omit CPU for intervals under one second without losing the baseline; verify with a controlled clock.
- [x] 6.4 Document how the environment is chosen; verify that `OTEL_RESOURCE_ATTRIBUTES` sets it for all three signals and cannot replace the service or host.
- [x] 6.5 Run `make quality` and record the evidence in `docs/roadmap/current.md`.
