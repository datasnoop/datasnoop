# continuous-integration Specification

## Purpose

Define which repository checks run for a change and what a contributor can conclude from the CI result.

## Requirements

### Requirement: Affected checks on pull requests
CI SHALL run, for a pull request, every check that the changed files can affect and SHALL NOT run checks that they cannot affect. Commit message and title validation run on every pull request.

#### Scenario: Documentation-only change
- **WHEN** a pull request changes only documentation that no check reads
- **THEN** no build, test, or database check runs and the CI result succeeds

#### Scenario: Change confined to one area
- **WHEN** a pull request changes only Lounge sources
- **THEN** the Lounge checks run and the Go, database, and design checks do not

#### Scenario: Input shared with another area
- **WHEN** a pull request changes a file that a check outside its directory reads
- **THEN** that check runs

### Requirement: Safe fallback for unclassified changes
CI SHALL run every check when it cannot determine which checks a change affects.

#### Scenario: Unknown path or CI definition
- **WHEN** a pull request changes an unclassified path, a CI workflow, or a shared build or verification script
- **THEN** every check runs

#### Scenario: Change detection fails
- **WHEN** the changed files cannot be determined
- **THEN** every check runs or the CI result fails

### Requirement: Full verification of the default branch
CI SHALL run every check for each commit pushed to `main`, regardless of which files changed.

#### Scenario: Consecutive merges
- **WHEN** a second commit reaches `main` while the first is still being verified
- **THEN** both commits receive a completed result

### Requirement: Single aggregate result
CI SHALL report one aggregate result that succeeds only when every selected check succeeded.

#### Scenario: A selected check fails
- **WHEN** any selected check fails or is cancelled
- **THEN** the aggregate result fails

#### Scenario: Checks are not selected
- **WHEN** some checks are not selected and all selected checks succeed
- **THEN** the aggregate result succeeds

### Requirement: No silent skips
A selected check SHALL fail when it cannot execute in CI.

#### Scenario: Missing prerequisite
- **WHEN** the race detector or a database required by a test is unavailable in CI
- **THEN** the check fails and names the missing prerequisite

### Requirement: No repeated execution
CI SHALL execute each test suite at most once per run.

#### Scenario: Go change
- **WHEN** a run includes the Go and database checks
- **THEN** unit and contract tests run once with race detection and each database suite runs once

### Requirement: Repository check coverage
The set of all CI checks SHALL include the Go, Lounge, database, specification, design token, and Figma plugin checks kept in the repository.

#### Scenario: Generated token files drift
- **WHEN** committed token files differ from what their generator produces
- **THEN** the design check fails

#### Scenario: Investigation query regression
- **WHEN** an investigation query no longer isolates services or environments
- **THEN** the database check fails

### Requirement: Merge commit message validation
CI SHALL validate the pull request title as the Conventional Commit message that a squash merge records.

#### Scenario: Invalid title
- **WHEN** a pull request title is not a valid Conventional Commit, including after it is edited
- **THEN** title validation fails
