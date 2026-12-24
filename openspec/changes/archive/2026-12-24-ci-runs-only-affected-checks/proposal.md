# Proposal

## Why

Every pull request runs the whole CI pipeline, even when it only touches documentation, and several Go tests run more than once per run. At the same time, some existing checks never run in CI, so a passing result says less than it appears to.

The user-observable outcome: a contributor gets a CI result that runs exactly the checks their pull request can affect, runs each of them once, and never passes by silently skipping one.

## What Changes

- Pull requests run only the checks affected by their changed files. A path that is not classified runs everything.
- Every push to `main` still runs every check, and a newer push no longer cancels the run for an earlier `main` commit.
- The single verification job is split into one job per area, plus one aggregate result that reports success or failure for the whole run.
- Each Go test and database suite runs once per run.
- Checks that exist but do not run in CI are added: investigation integration tests, Figma plugin tests and typecheck, design token verification, and a check that generated token files match their generator.
- A check that cannot run in CI (missing compiler, skipped database test) fails instead of passing.
- The pull request title is validated as a Conventional Commit, because squash merges use it as the commit message on `main`.
- Local `make` commands keep working and use the same per-area targets as CI.

## Non-goals

- Branch protection or rulesets on `main`.
- Dependency update automation, pinning actions to commit SHAs, and vulnerability scanning.
- Scheduled fuzz, browser, resilience, saturation, retention, or soak pipelines (ADR 0007).
- Release, publishing, or deployment workflows.
- Fixing the product gaps listed in `docs/roadmap/current.md`, other than running the investigation integration tests in CI.

The first two are recorded in `docs/roadmap/opportunities.md` as part of this change.

## Capabilities

### New Capabilities

- `continuous-integration`: which checks run for a change to the repository, and what a CI result guarantees.

### Modified Capabilities

None.

## Impact

- `.github/workflows/`, a new change-classification script under `.github/`.
- `Makefile` and `scripts/verify-*.sh`. Both are listed as acceptance checks in `openspec/config.yaml`; see the design's risks.
- `docs/development/`, `README.md`, `docs/roadmap/`.
- No application code, API, or database schema changes.
- Time saved per run is modest: the last successful main job took about 75 seconds.
