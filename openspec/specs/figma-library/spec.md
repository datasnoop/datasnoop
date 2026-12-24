# figma-library Specification

## Purpose

Keeps the shared Figma file a navigable, reusable mirror of the design tokens and component rules.

## Requirements

### Requirement: Three semantic pages
The file SHALL contain exactly the pages `01 · Foundations`, `02 · Components` and `03 · Patterns & Overview`.

#### Scenario: Starter plan
- **WHEN** the file is opened on a Figma Starter account
- **THEN** all content fits within the three pages

### Requirement: Reusable components
Component states and variants SHALL be Figma components with variant properties, not duplicated loose frames.

#### Scenario: Designer places a button
- **WHEN** a designer inserts a button instance
- **THEN** its variant, size and state are selectable properties

### Requirement: Both themes on every component
Every library component SHALL be a component set with a `Theme` property offering `Dark` and `Light`, generated from one definition. Each theme's colors MUST come from that theme's tokens.

#### Scenario: Designer switches a component to Light
- **WHEN** a designer sets `Theme` to `Light` on an instance
- **THEN** the instance and its nested instances use Light colors and keep their variant, size and state

### Requirement: Recoverable updates
A library update SHALL show its progress, keep an error on screen until it is dismissed, and be safe to run again after stopping, without replacing existing components.

#### Scenario: Update stops partway
- **WHEN** an update stops before finishing and the plugin is run again
- **THEN** it reports where the last run stopped and completes the update, keeping existing component ids

### Requirement: Token parity
Foundations SHALL show primitive and semantic colors for both themes, type, spacing, radius and elevation with values equal to the token files.

#### Scenario: Value comparison
- **WHEN** a swatch is compared with its token
- **THEN** name and value match

### Requirement: Canvas hygiene
Frames and components SHALL use Auto Layout and `Category/Component/State` names, with no default layer names, stray elements or overlaps.

#### Scenario: Layer audit
- **WHEN** the file's layers are scanned
- **THEN** no layer is named like `Frame 42` or `Rectangle 10` and no two sections overlap
