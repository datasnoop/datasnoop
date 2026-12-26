# Spec Delta

## ADDED Requirements

### Requirement: Readable trend charts
A trend chart SHALL state its measure and scale, and where a limit applies it SHALL mark the limit and say in text how long the value has been above it.

#### Scenario: Value above its limit
- **WHEN** an application's value is above its limit
- **THEN** the chart shows the limit line, and text with the state shape gives the duration, matching the open incident

### Requirement: Health overview
A health overview SHALL show how many applications are failing, degraded and healthy, and for each application its state, main numbers, change against the previous period and recent trend.

#### Scenario: Reading without color
- **WHEN** the overview is viewed without color
- **THEN** each state is told apart by its label and shape, and trend periods by their height

#### Scenario: Missing period
- **WHEN** an application sent no data for part of the period
- **THEN** that part is shown as a gap, not as zero or healthy
