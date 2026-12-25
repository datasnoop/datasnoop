# Tasks

Complexity: hard - concurrent bounded pipelines for three signals and a breaking public API across the SDK and server tests.

## 1. Logs end to end

- [ ] 1.1 Build the shared resource and add `Client.LogHandler` with the OTLP log exporter, removing `Slog`, `LogRecord` and `LogExporter`; verify with a test receiver that request and background records arrive with identity, severity and correlation.
- [ ] 1.2 Turn `cmd/single-service-demo` into an application that sends the incident, removing `Demonstration` and updating `make demo-verify`; verify with an end-to-end test that runs it and reads the correlated log from the occurrence.
- [ ] 1.3 Adapt groups, empty, non-scalar, NUL and oversized content; verify with unit tests for each rule, including multi-byte boundaries, and end to end that no adapted record is rejected.

## 2. Host measurements

- [ ] 2.1 Read whole-host CPU, memory and filesystem values on Linux and nothing elsewhere; verify with fixture-based unit tests and `GOOS=windows go build ./sdk/go/...` and `GOOS=darwin go build ./sdk/go/...`.
- [ ] 2.2 Export them periodically from `Bootstrap` and at shutdown, removing `HostCollector` and `HostMeasurement`; verify end to end that the demonstration's occurrence names its host and returns that host's three resources.

## 3. Failure behavior

- [ ] 3.1 Add bounded admission, `Client.Stats()` and concurrent bounded shutdown, removing `Buffer` and updating `scripts/verify-failure-injection.sh`; verify with unavailable, slow and saturated receivers that requests and logging do not block, counts match and shutdown meets its deadline.
- [ ] 3.2 Keep SDK diagnostics out of the log pipeline; verify with the handler set as `slog` default and an unavailable receiver that no diagnostic is exported.

## 4. Documentation and acceptance

- [ ] 4.1 Update `README.md`, `docs/development/onboarding.md` and the known gaps in `docs/roadmap/current.md`; verify by running the documented commands as written.
- [ ] 4.2 Run `make quality` and `openspec validate go-application-sends-logs-and-host-measurements --strict`, and record the evidence in `docs/roadmap/current.md`.
