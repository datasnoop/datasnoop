# Spec Delta

## Purpose

Keeps the shared Figma file a navigable, reusable mirror of the design tokens and component rules.

## ADDED Requirements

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
