# Spec Delta

## MODIFIED Requirements

### Requirement: Typefaces with defined roles
The interface SHALL use Inter for interface text and one openly licensed monospace for logs, identifiers, routes and numeric data. An openly licensed display face MAY be used for page titles only, including an application name that is the page title.

#### Scenario: Numeric column
- **WHEN** durations or counts are listed in a table
- **THEN** digits have equal width and align vertically

#### Scenario: Page title
- **WHEN** a screen shows its title
- **THEN** only the title uses the display face

#### Scenario: Application name
- **WHEN** an application name appears as a page title and elsewhere in the interface
- **THEN** the title uses the display face and every other occurrence uses the monospace face
