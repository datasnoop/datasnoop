# Proposal

## Why

`investigate-single-service-errors` delivered ingestion, queries, health and retention as separate packages, but no program runs them. Nobody can send telemetry to DataSnoop and investigate a failing request. This change makes that journey work through the API, verified end to end.

## What Changes

- A DataSnoop server program in `apps/api` that prepares its database, receives OTLP/gRPC telemetry, serves queries and health checks, and runs retention.
- Queries for endpoints, error occurrences with their attributes, correlated logs, host context and ingestion outcome counts.
- A query access token, separate from the ingestion token, and listening on the local machine only by default.
- Record attributes are stored. Text containing a NUL character is rejected instead of being retried without end.
- **BREAKING** (no released consumers): the endpoint duration field becomes `averageDurationMs`, so durations above about 2.1 seconds no longer return null.
- Fixes needed for correct answers: a negative cursor no longer panics, an empty host name no longer overwrites a known one, and host measurements are reported per host.
- End-to-end tests that run the built server against a real TimescaleDB, part of `make quality` and therefore of CI.

Non-goals: Lounge changes, live delivery, onboarding diagnostics, Go SDK logs and host measurements, API tooling such as a request collection or gRPC reflection, and the remaining hardening gaps in `docs/roadmap/current.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `request-investigation`: the investigation journey is available through an authenticated query API.
- `platform-operations`: a runnable server, its access defaults and operator-configured retention.
- `telemetry-ingestion`: record attributes are retained and unstorable text is rejected.
- `host-monitoring`: host context identifies which host each measurement came from.

## Impact

- `apps/api`: new server program and configuration, embedded migrations, query API, persistence, normalization, end-to-end tests.
- `scripts/`, `Makefile`, `infra/postgres/compose.yaml`: end-to-end verification.
- `docs/`: a decision record on who can read telemetry, run instructions, ingestion contract.
- `apps/lounge` and `sdk/go` are not changed.
