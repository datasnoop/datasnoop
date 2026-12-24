# Spec Delta

## ADDED Requirements

### Requirement: Investigation query API
The system SHALL let an API client follow an incident from endpoint summaries to error occurrences, correlated logs and host context for a selected service, environment and time window, without writing a query against storage.

#### Scenario: Client follows a failing endpoint
- **WHEN** a client requests endpoint summaries, lists the errors of a failing route and opens one occurrence
- **THEN** it receives the route's request and error counts and duration, the occurrence's request details and attributes, its correlated logs in chronological order and host context around its start time

#### Scenario: Client filters results
- **WHEN** a client filters occurrences by HTTP status or logs by severity
- **THEN** only matching records within the selected service, environment and time window are returned

#### Scenario: No correlated logs exist
- **WHEN** a client opens an occurrence that has no logs with matching trace and span identifiers
- **THEN** the response contains the occurrence with an empty log list and excludes uncorrelated logs

### Requirement: Bounded query results
The query API SHALL bound the number of items in every list response and SHALL reject invalid query input with an error while continuing to serve other requests.

#### Scenario: More results than one page
- **WHEN** a list has more items than the page limit
- **THEN** the response contains at most that limit and a cursor that returns the following items

#### Scenario: Invalid input
- **WHEN** a client sends a negative or malformed cursor, or a time window whose end is not after its start
- **THEN** the response reports an error and the server keeps running

#### Scenario: Long operations
- **WHEN** operations in the window last longer than several seconds
- **THEN** their durations are returned as numbers
