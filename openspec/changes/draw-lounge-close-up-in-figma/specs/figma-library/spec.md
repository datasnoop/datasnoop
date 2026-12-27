# Spec Delta

## ADDED Requirements

### Requirement: Close-up screen from library parts
The `02 · Screens` page SHALL show the Close-up screen in Dark and Light at 1440 px, built from library component instances, library text styles, token variables and the DataSnoop logo, and labelled as sample data.

#### Scenario: Screen audit
- **WHEN** the Close-up screen layers are inspected
- **THEN** repeated elements are instances of library components and colors are bound to variables

#### Scenario: Same application on both screens
- **WHEN** the sample application on Close-up is compared with its row on Home
- **THEN** its state, main numbers, changes and incident age are the same

#### Scenario: Updating a file that has only Home
- **WHEN** the plugin runs in a file built before Close-up existed
- **THEN** Close-up is added, Home and existing component ids are kept, and the next run reports that the file is up to date

### Requirement: Custom time range states in the library
The time range component SHALL offer the custom range as variants: panel open, range applied, and end before start.

#### Scenario: Designer shows an applied range
- **WHEN** a designer selects the applied variant
- **THEN** the custom option is selected and its label is the chosen range
