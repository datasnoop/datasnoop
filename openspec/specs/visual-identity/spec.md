# visual-identity Specification

## Purpose

Makes DataSnoop recognizable and legible across the Lounge, documentation and repository without weakening the clarity of operational information.

## Requirements

### Requirement: Mark works without color
The DataSnoop mark SHALL remain recognizable in a single color, inverted, and at 16 px.

#### Scenario: Favicon size
- **WHEN** a mark is rendered at 16 px in one color
- **THEN** its distinguishing shape is still visible and it does not collapse into a solid blob

### Requirement: Logo choice precedes export kit
Three structurally distinct concepts SHALL be offered, and the final export kit MUST NOT be produced before the maintainer selects one.

#### Scenario: Concepts delivered
- **WHEN** the logo work is reviewed
- **THEN** three concepts, their test results and a comparison are available and none is marked as final

### Requirement: Original identity
The identity MUST NOT use the likeness, name, lyrics or catchphrases of a real artist, or drug imagery. The West Coast influence SHALL appear only as an abstract, secondary layer.

#### Scenario: Themed element is reviewed
- **WHEN** a logo, color name or copy sample carries the theme
- **THEN** it references no real person or drug, and critical states use plain professional wording

### Requirement: Accessible color
Text SHALL meet WCAG 2.2 AA contrast of 4.5:1, and meaningful non-text boundaries and indicators 3:1, in both themes. The fill of a tinted button MAY fall below 3:1 when a visible text label identifies the control.

#### Scenario: Contrast audit
- **WHEN** every declared foreground and background pair is measured
- **THEN** none falls below its required ratio

### Requirement: Severity never depends on color alone
Every severity and status signal SHALL combine color with a text label or a distinct shape.

#### Scenario: Color vision deficiency
- **WHEN** a log list is viewed with simulated deuteranopia, protanopia or tritanopia
- **THEN** each severity is still identifiable from its label or shape

### Requirement: Accent is distinct from severity
The brand accent SHALL NOT be confusable with any severity or status color.

#### Scenario: Primary action beside a status
- **WHEN** a primary action appears next to success, warning or error signals
- **THEN** the action is not read as a status

### Requirement: Typefaces with defined roles
The interface SHALL use Inter for interface text and one openly licensed monospace for logs, identifiers, routes and numeric data. An openly licensed display face MAY be used for page titles only.

#### Scenario: Numeric column
- **WHEN** durations or counts are listed in a table
- **THEN** digits have equal width and align vertically

#### Scenario: Page title
- **WHEN** a screen shows its title
- **THEN** only the title uses the display face

### Requirement: Logo ink is neutral
The logo MUST NOT use an accent, severity or status color. In the product UI it SHALL take the primary text color of
the active theme through a design token. Standalone logo files SHALL be pure black or pure white.

#### Scenario: Logo in a themed interface
- **WHEN** the logo is drawn in the product UI in the Light or Dark theme
- **THEN** its color equals the primary text color of that theme

#### Scenario: Standalone logo file
- **WHEN** a standalone wordmark or mark file is opened
- **THEN** it contains only pure black or only pure white ink

### Requirement: Favicon legible on light and dark tab bars
A raster favicon SHALL keep the mark distinguishable on both light and dark browser tab bars, without depending on
the client's color scheme.

#### Scenario: Dark tab bar without vector favicon support
- **WHEN** a client shows a PNG or ICO favicon on a dark tab bar
- **THEN** the mark is white on a black tile and its eye remains visible at 16 px
