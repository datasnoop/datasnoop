# Tasks

Complexity: hard - adds read authentication, network exposure defaults and runtime migrations across many packages.

## 1. Server walking skeleton

- [x] 1.1 Record the read-access decision in `docs/decisions/0008-*.md` and add it to the decision index; verify the index links resolve.
- [x] 1.2 Add environment configuration with validation for tokens, addresses, TLS, plaintext allowance and retention days; verify with unit tests for every refusal scenario and that errors contain no secrets.
- [x] 1.3 Embed and apply migrations at startup with version tracking and a lock; verify against a real database for empty, already-migrated and concurrent starts.
- [x] 1.4 Add `apps/api/cmd/datasnoop` wiring receiver (with gzip), processor, store, health and graceful shutdown; create `scripts/verify-e2e.sh` for the existing `make e2e-test` target and verify that it sends a trace over gRPC and finds readiness successful, using its own Compose project and port.

## 2. Investigation queries

- [x] 2.1 Require the query token on HTTP reads and expose the endpoint query with `averageDurationMs`, time window validation and non-negative cursors; verify with handler tests and end-to-end wrong-token, ingestion-token and long-duration cases.
- [x] 2.2 Store record attributes, reject NUL text and keep known host names; verify with normalization and database tests, including a mixed request.
- [x] 2.3 Expose paginated occurrences and one occurrence with attributes and correlated logs, with status and severity filters; verify with database tests and the end-to-end journey.
- [x] 2.4 Add per-host context to the occurrence; verify available, stale, missing, two-host and no-host cases.
- [x] 2.5 Expose ingestion outcome counts and restart identity in `platformDiagnostics`; verify end to end after a partially rejected request.

## 3. Retention and lifecycle

- [x] 3.1 Run retention at startup and hourly and serve the active policy to authenticated clients; verify end to end that old data is removed after a restart, recent data remains and the cycle is recorded.

## 4. Integration

- [x] 4.1 Add `make e2e-test` to `make database-verify`, which `make quality` and CI run and which already discovers the database integration suites; verify `make quality` passes locally and in CI.
- [x] 4.2 Document running the server and querying it in `README.md`, and update `docs/contracts/otlp-grpc.md` and `docs/development/layout.md`; verify the documented commands run as written.
- [x] 4.3 Update `docs/roadmap/current.md` with evidence and the remaining gaps; verify `openspec validate investigate-errors-through-api --strict` and `make quality build integration-test` pass.
