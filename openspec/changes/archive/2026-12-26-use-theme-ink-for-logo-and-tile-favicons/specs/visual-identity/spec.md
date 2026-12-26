# Spec Delta

## ADDED Requirements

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
