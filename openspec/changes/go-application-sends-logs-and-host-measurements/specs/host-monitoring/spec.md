## ADDED Requirements

### Requirement: Whole-host measurements
Measurements sent by the Go SDK as host CPU, memory or filesystem SHALL describe the resources of the host, not of the instrumented process.

#### Scenario: Memory used by other processes
- **WHEN** processes other than the application use most of the host memory
- **THEN** the reported memory utilization and usage reflect that use
