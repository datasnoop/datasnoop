# design-system Specification

## Purpose

Gives designers and developers one consistent, traceable set of tokens, layout rules and component behaviors for building the Lounge.

## Requirements

### Requirement: Three token layers
Tokens SHALL be layered as primitive, semantic and component. Semantic tokens MUST reference primitives, and component tokens MUST reference semantic tokens or shared scale primitives, never raw colors.

#### Scenario: Token resolution
- **WHEN** every token reference is resolved in each theme
- **THEN** all references resolve without cycles and no component color holds a literal value

### Requirement: Light and Dark themes
The system SHALL provide Light and Dark themes that expose identical semantic token names.

#### Scenario: Theme switch
- **WHEN** the theme changes
- **THEN** every component restyles through semantic tokens without component-specific overrides

### Requirement: Layout foundations
Spacing SHALL follow a 4 px base with an 8 px primary rhythm. Inputs and buttons SHALL use a 6 px radius and cards 10 px. Elevation SHALL rely on borders first and subtle shadows only for floating layers.

#### Scenario: New component
- **WHEN** a component is specified
- **THEN** its spacing, radius and elevation come from the declared scales

### Requirement: Dense data presentation
Tables and log lists SHALL offer a compact row density while keeping interactive targets at least 24 by 24 CSS pixels.

#### Scenario: Compact log list
- **WHEN** a log list uses compact density
- **THEN** rows stay readable and each control meets the minimum target size

### Requirement: Component inventory
`DESIGN.md` SHALL define anatomy, variants, sizes, properties and usage rules for buttons, inputs, selects, filters, badges, tables, log rows, metric cards, navigation, banners, empty and loading states, and the retention slider.

#### Scenario: Investigation journey coverage
- **WHEN** the endpoint, occurrence, logs and host context journey is walked through
- **THEN** every element shown maps to an inventoried component

### Requirement: State coverage
Each component SHALL declare which of default, hover, focus, active, disabled, error, empty and loading apply, and define each applicable one.

#### Scenario: Keyboard focus
- **WHEN** an interactive component receives keyboard focus
- **THEN** a visible focus indicator with at least 3:1 contrast appears

### Requirement: Focus ring follows status
A focused element that carries a status or severity SHALL show a ring in that status color. A danger action SHALL use the danger ring, and every other element the accent ring.

#### Scenario: Focused error row
- **WHEN** an error log row receives keyboard focus
- **THEN** its ring uses the error color, not the accent

### Requirement: Soft controls and loud signals
Buttons on status surfaces SHALL use a tinted style of that status: a subtle fill, no border and a visible text label. The soft style applies to controls and selection only; status signals and data MUST keep full strength.

#### Scenario: Action inside a warning banner
- **WHEN** a warning banner offers an action
- **THEN** the button is tinted warning and the banner's severity signal is unchanged

### Requirement: Selected labels use the accent
Selected labels in navigation, tabs, time range and select options SHALL use the on-selected accent color.

#### Scenario: Current tab
- **WHEN** a tab is selected
- **THEN** its label uses the on-selected accent color

### Requirement: Honest data states
Unavailable, stale, delayed, incomplete and interrupted data SHALL look different from healthy and from empty data.

#### Scenario: Missing host metrics
- **WHEN** no recent host measurement exists
- **THEN** the card states that data is unavailable and shows no healthy or zero value

### Requirement: Single source for visual rules
A root `DESIGN.md` SHALL document foundations, components, token usage in CSS and an explicit Do and Don't list, and MUST agree with the token files.

#### Scenario: Value lookup
- **WHEN** a value cited in `DESIGN.md` is compared with the token files
- **THEN** they match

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
