# platform-operations Specification

## Purpose
Make the self-hosted DataSnoop installation diagnosable and storage-bounded so users can trust whether telemetry is flowing and prevent uncontrolled retention.

## Requirements

### Requirement: Platform health reporting
The system SHALL expose liveness and readiness separately and SHALL report whether required persistence and ingestion dependencies are available.

#### Scenario: Process is alive but persistence is unavailable
- **WHEN** the DataSnoop process is running and its required persistence dependency cannot accept work
- **THEN** liveness remains successful while readiness reports the dependency failure

#### Scenario: Platform is ready
- **WHEN** the process can accept authenticated telemetry and satisfy required storage operations
- **THEN** readiness reports success

### Requirement: Onboarding diagnostics
The Lounge SHALL show whether a service has connected and which expected signal categories have been received, without requiring inspection of OpenTelemetry configuration.

#### Scenario: Service sends operations but no logs
- **WHEN** a service has recently sent operations but no logs
- **THEN** onboarding diagnostics show operations as connected and logs as not observed, with an actionable integration hint

#### Scenario: No telemetry is received
- **WHEN** a configured service has not produced accepted telemetry within the documented interval
- **THEN** diagnostics distinguish missing data from platform ingestion or credential errors when that evidence is available

### Requirement: Configurable bounded retention
The system SHALL apply a documented retention duration to raw telemetry and SHALL remove expired data without requiring manual database maintenance.

#### Scenario: Telemetry expires
- **WHEN** stored raw telemetry becomes older than the configured retention duration
- **THEN** the system removes it during an automated retention cycle and records the cycle outcome

#### Scenario: Retention configuration changes
- **WHEN** an authorized user changes retention to a supported value
- **THEN** subsequent cleanup uses the new value and the Lounge displays the active policy

### Requirement: Ingestion outcome visibility
The platform SHALL expose accepted, rejected, throttled and locally dropped telemetry outcomes using bounded operational metrics.

#### Scenario: Records are rejected or throttled
- **WHEN** ingestion rejects invalid records or throttles work due to capacity
- **THEN** platform diagnostics reflect the corresponding outcome counts and reason category

#### Scenario: Operational counters restart
- **WHEN** the single-node process restarts and volatile counters reset
- **THEN** the platform identifies the restart boundary and does not present reset counters as a historical decrease in failures

### Requirement: Runnable server
The system SHALL provide one server program that prepares its database schema and then serves ingestion, queries, health and retention. It SHALL refuse to start with an actionable error when required configuration is missing or invalid.

#### Scenario: First start on an empty database
- **WHEN** an operator starts the server with valid configuration against an empty supported database
- **THEN** the schema is created, readiness reports success and telemetry can be ingested

#### Scenario: Restart
- **WHEN** the server is stopped and started again against the same database
- **THEN** previously accepted telemetry is still queryable

#### Scenario: Missing credential
- **WHEN** the ingestion token or the query token is missing, or both have the same value
- **THEN** the server does not start and names the configuration to correct without printing secrets

### Requirement: Authenticated read access
The system SHALL require the query access token for telemetry queries and platform policy reads. The ingestion token MUST NOT grant read access, and the query token MUST NOT grant ingestion.

#### Scenario: Missing or wrong token
- **WHEN** a client queries without the query token, including with the ingestion token
- **THEN** the request is rejected and no telemetry is returned

#### Scenario: Health checks
- **WHEN** a client requests liveness or readiness without a token
- **THEN** the health status is returned without telemetry or configuration details

### Requirement: Local-only exposure by default
The server SHALL listen only on the loopback interface unless configured otherwise. It SHALL refuse a non-loopback address without transport encryption unless the operator explicitly allows plaintext.

#### Scenario: Default configuration
- **WHEN** no listen address is configured
- **THEN** ingestion and queries are reachable only from the same machine

#### Scenario: Exposed without encryption
- **WHEN** a non-loopback address is configured with neither a certificate nor the explicit plaintext allowance
- **THEN** the server does not start and explains both options

### Requirement: Operator-configured retention
The system SHALL take the retention duration from server configuration, apply it at startup and periodically afterwards, and report the active value to authenticated clients.

#### Scenario: Expired data at startup
- **WHEN** the server starts with storage periods that lie entirely beyond the retention duration
- **THEN** that telemetry is removed, recent telemetry remains and the cycle outcome is recorded

#### Scenario: Unsupported duration
- **WHEN** the configured duration is outside 1 to 365 days
- **THEN** the server does not start and states the supported range
