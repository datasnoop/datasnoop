## Why

A Go application that bootstraps the SDK sends only HTTP operations. Its logs and host measurements never leave the process, so an investigation of that application shows no correlated logs and no host context, although the server already accepts and returns both.

## What Changes

- Logs written through the SDK's `slog` integration are delivered to DataSnoop, correlated with the active request when the application logs with the request context.
- Host CPU, memory and filesystem measurements are collected and delivered after bootstrap, without further setup.
- Every signal of one application identifies the same service and host, so an occurrence shows its own host's measurements.
- Memory measurements describe the host instead of the Go process.
- The application can read how many records the SDK dropped.
- Log content that the receiver would reject (empty values, groups, oversized text) is adapted before export instead of losing the whole record.
- The single-service demonstration becomes a runnable application that sends its incident to a server, instead of printing JSON Lines.
- **BREAKING**: `Slog`, `LogRecord`, `LogExporter`, `HostCollector`, `HostMeasurement`, `Buffer` and `Demonstration` are replaced by the client's own log integration and automatic collection. The SDK has no released version.

## Non-goals

- Querying logs that belong to no operation. The query API returns logs only with their occurrence; background logs are delivered and stored but not listed.
- Real data in the Lounge, live delivery and onboarding diagnostics.
- Host measurements on operating systems other than Linux. The SDK builds there and sends operations and logs.
- A deployment environment setting in the SDK configuration. Telemetry uses `default` unless the standard `OTEL_RESOURCE_ATTRIBUTES` variable names another.
- Server-side ingestion limits and other hardening recorded in `docs/roadmap/current.md`.
- HTTP streaming and connection hijacking in the SDK wrapper.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `go-instrumentation`: logs and host measurements are delivered automatically, share one identity, and drops are counted per signal.
- `host-monitoring`: measurements from the Go SDK describe the whole host.

## Impact

- `sdk/go`: public API, new exporter dependencies, demonstration program.
- `apps/api/e2e`, `scripts/verify-e2e.sh`, `scripts/verify-failure-injection.sh`, `Makefile`: end-to-end coverage with a real SDK application.
- `README.md`, `docs/development/onboarding.md`, `docs/roadmap/current.md`.
- No change to the ingestion contract, the database schema or the query API.
