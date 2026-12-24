# Spec Delta

## ADDED Requirements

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
