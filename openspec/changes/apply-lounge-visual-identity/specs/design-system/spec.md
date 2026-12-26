# Spec Delta

## ADDED Requirements

### Requirement: Lounge uses the design system
The Lounge SHALL present its screens with the design tokens and the inventoried components, in Dark by default and in Light when the operating system prefers it.

#### Scenario: Light preference
- **WHEN** the Lounge is opened on a system that prefers a light color scheme
- **THEN** it renders with the Light values of the same tokens

#### Scenario: No raw colors
- **WHEN** the Lounge stylesheets are inspected
- **THEN** every color comes from a design token that exists

#### Scenario: Severity and status
- **WHEN** a log severity, HTTP status or connection state is shown
- **THEN** it carries a text label and its distinct shape

#### Scenario: Narrow screen
- **WHEN** the Lounge is viewed below 640 px wide
- **THEN** the page uses 16 px gutters and wide tables scroll horizontally with the first column kept in view

### Requirement: Sample data is declared
While the Lounge shows built-in data, it SHALL label it as sample data and MUST NOT add values that the data does not contain.

#### Scenario: Opening the Lounge
- **WHEN** the Lounge shows its built-in data
- **THEN** a visible "Sample data" label is present and no timestamp, rate per second or trend is invented

### Requirement: Degraded overview keeps its data
When endpoint data is degraded, the Lounge SHALL show a warning above the endpoint table and keep the available rows visible.

#### Scenario: Delayed telemetry
- **WHEN** the overview is degraded
- **THEN** the delayed-telemetry warning appears before the endpoint rows
