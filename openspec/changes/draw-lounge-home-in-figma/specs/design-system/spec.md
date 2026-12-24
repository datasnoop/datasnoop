# Spec Delta

## ADDED Requirements

### Requirement: Health overview
A health overview SHALL show how many applications are failing, degraded and healthy, and for each application its state, main numbers, change against the previous period and recent trend.

#### Scenario: Reading without color
- **WHEN** the overview is viewed without color
- **THEN** each state is told apart by its label and shape, and trend periods by their height

#### Scenario: Missing period
- **WHEN** an application sent no data for part of the period
- **THEN** that part is shown as a gap, not as zero or healthy
