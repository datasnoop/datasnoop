# Spec Delta

## REMOVED Requirements

### Requirement: Three semantic pages
**Reason**: Screens need their own page, and one of the three Starter pages should stay free.
**Migration**: Running the plugin moves the library into `01 · Design System`.

## ADDED Requirements

### Requirement: Library and screen pages
The library SHALL be on `01 · Design System`, in separate sections for foundations, components and patterns, and screens on `02 · Screens`. The plugin MUST NOT need a third page.

#### Scenario: Starter plan
- **WHEN** the file is opened on a Figma Starter account
- **THEN** the plugin uses two pages and one page remains free

#### Scenario: Page with the maintainer's content
- **WHEN** a page the plugin no longer needs holds content it did not create
- **THEN** that page and its content are kept

### Requirement: Home screen from library parts
The `02 · Screens` page SHALL show the Home screen in Dark and Light, built from library component instances, library text styles, token variables and the DataSnoop logo, and labelled as sample data.

#### Scenario: Screen audit
- **WHEN** the Home screen layers are inspected
- **THEN** repeated elements are instances of library components and colors are bound to variables

#### Scenario: Rerun
- **WHEN** the plugin runs again with nothing changed
- **THEN** it reports that the file is up to date
