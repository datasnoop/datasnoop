# Spec Delta

## ADDED Requirements

### Requirement: Host-identified context
Host context returned for an operation SHALL identify the host of each measurement. When the operation's host is known, only that host's measurements SHALL be returned.

#### Scenario: Service runs on two hosts
- **WHEN** two hosts report measurements around an operation that identifies one of them
- **THEN** only that host's measurements are returned

#### Scenario: Operation has no host identity
- **WHEN** an operation does not identify a host
- **THEN** measurements are returned grouped by the host that reported them

#### Scenario: Host name omitted later
- **WHEN** a known host sends a record with its identifier but no name
- **THEN** its previously known name is kept
