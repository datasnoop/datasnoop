## ADDED Requirements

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

## MODIFIED Requirements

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
