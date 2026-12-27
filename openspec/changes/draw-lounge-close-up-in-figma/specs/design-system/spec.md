# Spec Delta

## ADDED Requirements

### Requirement: Application close-up
The page for one application SHALL show its current state, its open incident, its main measures over the selected period, the use of its servers, its endpoints with the most errors first, and its recent failed requests.

#### Scenario: Finding what is wrong
- **WHEN** a user opens the page of a failing application
- **THEN** the page states what is over its limit, on which server, since when, and which endpoint has the most errors

#### Scenario: Totals agree
- **WHEN** the requests and errors of the listed endpoints are added up
- **THEN** they equal the totals shown for the application over the same period

### Requirement: Application and server measures share one time axis
Application measures and server use SHALL be drawn on one shared time axis, and a labelled line SHALL mark the start of the open incident across all of them.

#### Scenario: Comparing errors with server load
- **WHEN** a user looks at the moment the incident started
- **THEN** the same horizontal position shows that moment in every application and server measure

#### Scenario: Server use is context
- **WHEN** server use is shown beside application measures
- **THEN** text says that it is context, not a cause

### Requirement: Custom time range
The time range control SHALL accept a start and an end, each with date and time. It MUST change nothing until the user applies the range, and it SHALL show the time zone, the retention period and how much time each bar will cover.

#### Scenario: Choosing without applying
- **WHEN** a user edits the start or end, or cancels
- **THEN** the page keeps the period it was showing

#### Scenario: End not after start
- **WHEN** a user applies a range whose end is not after its start
- **THEN** an error with text explains it and the range is not applied

### Requirement: Applied custom range
After a custom range is applied, the control SHALL show the chosen range, charts SHALL keep 60 bars that each cover one sixtieth of it, and numbers SHALL cover the range and be compared with the period of the same length just before it.

#### Scenario: Three-hour range
- **WHEN** a user applies 09:00 to 12:00 on 25 December
- **THEN** the control shows "25 Dec, 09:00–12:00", each bar covers 3 minutes, and changes are measured against 06:00 to 09:00

#### Scenario: Current state during a past range
- **WHEN** a past range is applied
- **THEN** the state and the open incident still describe the application right now
