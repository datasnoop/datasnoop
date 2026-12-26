# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: Two typefaces with defined roles`
- TO: `### Requirement: Typefaces with defined roles`

## MODIFIED Requirements

### Requirement: Typefaces with defined roles
The interface SHALL use Inter for interface text and one openly licensed monospace for logs, identifiers, routes and numeric data. An openly licensed display face MAY be used for page titles only.

#### Scenario: Numeric column
- **WHEN** durations or counts are listed in a table
- **THEN** digits have equal width and align vertically

#### Scenario: Page title
- **WHEN** a screen shows its title
- **THEN** only the title uses the display face
