# Spec Delta

## ADDED Requirements

### Requirement: Retained record attributes
The system SHALL store the supported attributes of every accepted operation, log and measurement and SHALL make operation and log attributes available to investigation.

#### Scenario: Attributes survive ingestion
- **WHEN** an accepted operation and its correlated log carry supported attributes
- **THEN** querying that occurrence returns the attributes of both

### Requirement: Unstorable text rejection
The system MUST reject a record whose text or attributes contain a NUL character through the partial-success contract, and SHALL NOT report it as a retryable failure.

#### Scenario: NUL in one record
- **WHEN** an export request contains one valid record and one with a NUL character
- **THEN** the valid record is persisted and the other is counted as rejected
