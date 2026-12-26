# Design

## Context

The receiver, processor, PostgreSQL adapters, endpoint GraphQL handler, health handler and retention runner exist in `apps/api` without a `main` package, configuration, pool or runtime migrations. Occurrence, log and host readers exist but are not exposed. The `attributes` columns exist and are never written. ADR 0005 requires one deployable modular monolith.

## Goals / Non-Goals

**Goals:** a single process that serves the investigation journey, and tests that prove it through network ports only.

**Non-Goals:** see the proposal. No schema changes beyond tracking applied migrations.

## Decisions

- **Server in `apps/api/cmd/datasnoop`**, composing existing packages. Alternative: a separate ingestor process; rejected by ADR 0005.
- **Configuration from environment variables** (database URL, two tokens, gRPC and HTTP addresses, TLS files, plaintext allowance, retention days). Defaults: `127.0.0.1:4317`, `127.0.0.1:8080`, 30 days, admission 64, queue 64, 4 workers, 5 s persistence timeout. A configuration file adds a format without a current need.
- **Embedded SQL migrations applied at startup** under a database advisory lock, with a table of applied versions, up only. A failure stops startup. Alternative: a migration library or manual `psql`; a dependency or a manual step for three files is not justified.
- **Static bearer token for HTTP reads** (`Authorization: Bearer`), compared in constant time and distinct from the ingestion token, recorded in a new ADR. User accounts and sessions wait for the Lounge and multi-user needs.
- **Loopback by default; TLS or explicit plaintext otherwise.** The allowance covers a TLS-terminating proxy or container network. The same TLS files serve both listeners.
- **Extend the existing GraphQL schema** with `occurrences`, `occurrence` (with correlated logs and host context) and working `platformDiagnostics`. Lists use SQL-level limits of at most 100 with a stable order. Durations are `Float` milliseconds because GraphQL `Int` is 32-bit. Alternative: REST; rejected because the boundary already exists.
- **Errors remain HTTP status 500 to 599.** Span error status is left to the hardening change.
- **Retention runs at startup and hourly**, which also makes it testable. The policy stays read-only over HTTP; changing it means restarting.
- **gzip is registered** on the gRPC server, as the ingestion contract already promises.
- **End-to-end tests** in `apps/api/e2e` behind an `e2e` build tag. A script starts a disposable database under its own Compose project and port, builds the server, and the tests start it as a subprocess and use an official OTLP client and plain HTTP. `make database-verify` runs it, so `make quality` and the CI database check do without a workflow edit. Alternative: in-process tests; they would not prove the program's wiring.

## Risks / Trade-offs

- [One shared read token, no per-user audit] → documented in the ADR with a resumption trigger.
- [Retention drops whole chunks, so data outlives the duration by up to a chunk] → documented; tests use data far older than the cutoff.
- [Export deadline and concurrency limit in the contract stay unenforced] → tracked for hardening; loopback default limits exposure.
- [Attributes may hold sensitive values] → reads are authenticated and values are never logged.
- [Other worktrees run database checks on the same fixed port] → the end-to-end script uses its own project and port; existing scripts are unchanged.

## Migration Plan

No deployed installations. Existing development databases are adopted because the current migrations are idempotent. Rollback is reverting the change.
