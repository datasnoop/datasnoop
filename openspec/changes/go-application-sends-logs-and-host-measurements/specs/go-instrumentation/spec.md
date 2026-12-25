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
