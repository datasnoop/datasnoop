# go-instrumentation Specification

## Purpose
Provide an idiomatic Go onboarding path that instruments a service with safe defaults while keeping OpenTelemetry configuration out of the standard user journey.

## Requirements

### Requirement: Opinionated bootstrap
The Go SDK SHALL let an application configure service identity, endpoint and credential through a single documented bootstrap flow without requiring the user to construct OpenTelemetry providers or exporters.

#### Scenario: Application starts with minimum configuration
- **WHEN** a developer supplies a service name, DataSnoop endpoint and valid credential
- **THEN** the SDK configures the supported telemetry pipeline and reports that it is ready to export

#### Scenario: Required configuration is invalid
- **WHEN** bootstrap receives a missing service name or malformed endpoint
- **THEN** it returns an actionable configuration error before instrumented traffic is processed

#### Scenario: Service name that ingestion would reject
- **WHEN** bootstrap receives a service name that is too long or contains text ingestion cannot store
- **THEN** it returns an actionable configuration error instead of sending telemetry that is always rejected

### Requirement: HTTP server instrumentation
The Go SDK SHALL instrument supported `net/http` server requests with normalized route, method, status, duration and correlation identifiers while preserving application behavior.

#### Scenario: Successful request is handled
- **WHEN** an instrumented handler completes an HTTP request
- **THEN** the SDK emits an operation containing the normalized route, method, status, duration and correlation context

#### Scenario: Handler returns an error status
- **WHEN** an instrumented handler completes with a server error status
- **THEN** the emitted operation is marked as an error and can contribute to endpoint error analysis

#### Scenario: High-cardinality URL is handled
- **WHEN** a request path contains a resource identifier and a normalized route is available
- **THEN** the SDK records the normalized route for aggregation rather than using the raw path as the endpoint identity

### Requirement: Structured log correlation
The Go SDK SHALL provide an idiomatic structured logging integration that preserves the original log content and attaches active operation correlation when present.

#### Scenario: Log is emitted during a request
- **WHEN** an integrated logger emits a record inside an instrumented request context
- **THEN** the exported log retains its timestamp, severity, message and attributes and includes the active trace and span identifiers

#### Scenario: Log has no active request
- **WHEN** an integrated logger emits a background record without active correlation context
- **THEN** the log is still exported with service and resource identity and no fabricated trace or span identifier

### Requirement: Failure isolation and bounded buffering
The Go SDK MUST NOT propagate backend availability failures into request handling, MUST bound queued telemetry, and SHALL expose counts of telemetry dropped by local limits.

#### Scenario: DataSnoop is unavailable
- **WHEN** export attempts fail or time out
- **THEN** the application continues serving requests while the SDK follows its bounded retry and discard policy

#### Scenario: Local queue is full
- **WHEN** new telemetry arrives after the configured local queue reaches capacity
- **THEN** the SDK applies its documented discard policy and increments an observable dropped-record counter without blocking indefinitely

### Requirement: Graceful shutdown
The Go SDK SHALL provide a bounded shutdown operation that attempts to flush accepted local telemetry and reports whether the flush completed.

#### Scenario: Application shuts down normally
- **WHEN** the application invokes SDK shutdown with sufficient time and the backend is available
- **THEN** accepted queued telemetry is exported before shutdown returns

#### Scenario: Shutdown deadline expires
- **WHEN** the flush cannot complete before the caller's deadline
- **THEN** shutdown returns a timeout result and does not wait beyond that deadline

### Requirement: Instrumented requests are server operations
The Go SDK SHALL emit each instrumented HTTP request as a server operation that the DataSnoop ingestion contract accepts.

#### Scenario: Instrumented request reaches ingestion
- **WHEN** an instrumented handler completes a request
- **THEN** the emitted operation is of the server kind and is not rejected as an unsupported signal

### Requirement: Transport security follows the endpoint scheme
The Go SDK MUST use TLS with certificate verification for an `https` endpoint, and SHALL send in plaintext only for an `http` endpoint.

#### Scenario: Secure endpoint
- **WHEN** bootstrap receives an `https` endpoint and telemetry is exported
- **THEN** the connection starts with a TLS handshake and neither the credential nor telemetry is sent in plaintext

#### Scenario: Secure endpoint without TLS support
- **WHEN** the server behind an `https` endpoint does not complete a TLS handshake
- **THEN** the export fails and the SDK does not fall back to plaintext

#### Scenario: Plaintext endpoint
- **WHEN** bootstrap receives an `http` endpoint
- **THEN** telemetry is exported without TLS

### Requirement: Automatic log delivery
The Go SDK SHALL deliver the records of its structured logging integration to DataSnoop without the application supplying an exporter.

#### Scenario: Log during a failing request
- **WHEN** an instrumented handler logs with the request context and responds with a server error
- **THEN** querying that occurrence returns the log with its message, severity and attributes

#### Scenario: Grouped attributes
- **WHEN** a record carries grouped attributes
- **THEN** each value is delivered under a key that includes its group names

#### Scenario: Content beyond ingestion limits
- **WHEN** a record has an empty value, or a message, value or attribute count above the documented ingestion limits
- **THEN** the SDK delivers the record adapted to those limits, marks that it was adapted when content was removed, and leaves the application's local log output unchanged

#### Scenario: Custom severity level
- **WHEN** the application logs at a level between or beyond the standard ones
- **THEN** filtering by the nearest standard severity at or below it, or by the lowest one, returns the log, and the log also states its original level

### Requirement: Automatic host measurement delivery
The Go SDK SHALL collect and deliver host measurements periodically after bootstrap without further setup, and SHALL stop when it is shut down.

#### Scenario: Application runs after bootstrap
- **WHEN** an application on a supported host bootstraps the SDK and keeps running
- **THEN** CPU, memory and filesystem measurements of its host become available for its service

#### Scenario: Unsupported host
- **WHEN** the application runs on a host where measurements cannot be read
- **THEN** operations and logs are still delivered and no measurement is fabricated

### Requirement: One identity across signals
The Go SDK SHALL identify operations, logs and host measurements of an application with the same service and host.

#### Scenario: Occurrence shows its host
- **WHEN** an application sends an operation and host measurements
- **THEN** the occurrence names its host and its host context contains only that host's measurements

### Requirement: Drop visibility per signal
The Go SDK SHALL report, for each signal, how many records it discarded because of local limits or failed delivery.

#### Scenario: Backend stays unavailable
- **WHEN** the backend is unavailable and the application shuts the SDK down
- **THEN** the reported counts include the operations, logs and measurements that were not delivered

#### Scenario: Telemetry after shutdown
- **WHEN** the application handles a request or logs while the SDK is shutting down or after it did
- **THEN** each record is either delivered or included in the reported counts

#### Scenario: Shutdown during a delivery
- **WHEN** shutdown starts while measurements are being delivered to an available backend
- **THEN** that delivery completes within the caller's deadline and nothing is reported as discarded

#### Scenario: Shutdown deadline passes
- **WHEN** the caller's shutdown deadline expires with telemetry still undelivered
- **THEN** the SDK stops its delivery work and the reported counts no longer change unless new telemetry arrives

### Requirement: Redaction kept on export
The Go SDK MUST NOT export a value that its own type hides when it is formatted as text or JSON.

#### Scenario: Value redacts itself
- **WHEN** a logged value defines a redacted text or JSON form, or excludes a field from JSON
- **THEN** the exported record contains only the redacted form and none of the excluded field

#### Scenario: Value cannot be formatted
- **WHEN** formatting a logged value fails
- **THEN** the exported attribute states the failure instead of the raw value, and the application continues

### Requirement: Bounded telemetry memory
The Go SDK MUST bound the memory of queued telemetry by size as well as by record count, independently of the size of the original content.

#### Scenario: Large content while the backend is unavailable
- **WHEN** the application keeps logging large values or serving very long paths while the backend is unavailable
- **THEN** queued telemetry stays within its documented size limit and records beyond it are counted as discarded
