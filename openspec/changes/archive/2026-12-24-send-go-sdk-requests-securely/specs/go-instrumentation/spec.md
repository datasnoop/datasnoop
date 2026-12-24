# Spec Delta

## ADDED Requirements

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
