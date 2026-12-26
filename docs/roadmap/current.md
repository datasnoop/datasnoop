# Current State

This file is the persistent checkpoint for the Ralph loop. Update it at the end of every relevant iteration.

## Current outcome

Plan a vertical slice that lets an instrumented application send telemetry and lets a user identify an endpoint with repeated errors, open an occurrence, and inspect correlated logs with basic machine context.

## Planning completion criteria

- [x] Initial documentation harness created
- [x] Harness validated for links, consistency, and repository state
- [x] Vertical OpenSpec change scaffolded
- [x] Proposal created with explicit scope and non-goals
- [x] Delta specs created for durable capabilities
- [x] Design records flows, decisions, risks, and alternatives
- [x] Tasks organize verifiable increments for future application
- [x] OpenSpec change validated
- [x] Existing persisted repository content translated to English
- [x] Repository README created with honest pre-implementation status and navigation

## Current constraints

- The first experience is single-service.
- OTLP is the preferred external ingestion contract.
- OpenTelemetry remains hidden in default onboarding.
- The Go SDK is a reference and dogfooding implementation, not a market boundary.
- No spec name uses D0, D1, D2, MVP, or temporal phases.
- Follow-ups remain explicit in `opportunities.md`.
- All persisted repository content and source code are written in English, including identifiers, APIs, schemas, comments, errors, logs, and tests; agent-user interaction may use any language.

## Next item

Propose a change that makes the Lounge show real data, with live delivery and onboarding diagnostics.

### Order of following work

1. The Lounge shows real data, live delivery and onboarding diagnostics.
2. Hardening against bad input and load: the known gaps not covered above.

Applying the visual identity to the Lounge, still with hard-coded data, runs in parallel as its own change.

### Known gaps

- Live delivery exists but the server does not expose it.
- The query API does not list logs that belong to no operation.
- The Lounge shows hard-coded data.
- Platform diagnostics report counts but not the reasons for rejection.
- Workload tasks 8.5 to 8.7 are checked off without system runs.
- Retention never deletes operation identities.
- Array or empty attributes reject whole records, and a late timeout can cause duplicates.
- Resource attributes other than service, environment, host and source role are not stored. Storing them needs a schema change, because the unique index on `resources` limits their size.
- Query pages use offsets, so telemetry that arrives inside the window while a client pages can repeat or hide items.
- Queries and ingestion share one database connection pool.
- The SDK HTTP wrapper hides streaming and hijacking.
- The SDK identifies a host by its hostname, which changes when a container is redeployed.
- In a container, the SDK measures CPU and memory of the whole machine, not against the limits of the container.
- No decision covers how browser users authenticate to the Lounge and live delivery (follow-up in ADR 0008).
- The repository has no license.
- The documented export deadline, message size limit, concurrency limit and retry delay are not enforced by the receiver.
- Ingestion ignores span error status and log severity number.

## Iteration log

### 2026-08-22 — Documentation harness bootstrap

- Consolidated the product vision, principles, capability map, and glossary.
- Created an opportunity register with resumption triggers.
- Recorded decisions about OTLP, the Go SDK, single-service scope, and simplified UX.
- Established the reading order and iteration protocol in `AGENTS.md`.
- Validated OpenSpec root resolution and the presence of canonical documents.
- Removed the previous `go.mod`-only bootstrap from active history.
- No application code was changed.

### 2026-08-22 — Vertical slice planning

- Scaffolded `investigate-single-service-errors` through the OpenSpec CLI.
- Created five delta specs: ingestion, Go instrumentation, investigation, host monitoring, and platform operation.
- Recorded that OTLP uses standard unary `Export` services instead of proprietary client streaming.
- Created incremental tasks with explicit verification and end-to-end acceptance.
- Evidence: `openspec status` reports 4/4 planning artifacts complete.
- Evidence: `openspec validate investigate-single-service-errors --strict` passed.
- Next unit: change task 1.1, only after explicit authorization for apply.

### 2026-08-22 — Repository language convention

- Established English as the mandatory language for persisted repository content.
- Kept agent-user conversation language independent from repository output language.
- Translated the documentation harness, ADRs, proposal, and design without changing their semantics.
- Clarified that source code, identifiers, APIs, database schemas, comments, errors, logs, and tests must also use English.

### 2026-08-22 — Repository entry point

- Added `README.md` with the product problem, initial investigation journey, architecture principles, scope boundaries, repository map, and development workflow.
- Marked the project explicitly as planning-stage software with no runnable product yet.

### 2026-08-22 — Architecture pattern consolidation

- Selected a capability-oriented modular monolith with vertical use-case slices and consumer-owned Ports and Adapters.
- Defined OTLP ingestion as at-least-once, with signal-specific identity and idempotent retransmission of identifiable HTTP operations.
- Kept historical queries authoritative and live SSE publication best-effort after commit; deferred a durable outbox until a downstream consumer requires guaranteed delivery.
- Reconciled the ingestion spec, design and implementation tasks with the accepted structural and delivery decisions.
- Evidence: `openspec status --change investigate-single-service-errors` reports 4/4 artifacts complete, and `openspec validate investigate-single-service-errors --strict` passed.
- Next unit remains task 1.1 under the refined architecture constraints.

### 2026-08-22 — Test strategy consolidation

- Selected risk-based test levels that map normative scenarios to automated evidence without mirroring package layers.
- Required real PostgreSQL/TimescaleDB integration, independent OTLP fixtures, deterministic concurrency, race detection and reproducible fuzz seeds at the relevant boundaries.
- Defined a system workload acceptance test that combines deterministic telemetry producers, a complete deployment and browser sentinel users repeating the investigation journey under load.
- Split workload validation into versioned profiles with a known semantic oracle and recorded ingest, query, live-delivery and resource evidence.
- Evidence: `openspec status --change investigate-single-service-errors` reports 4/4 artifacts complete, and `openspec validate investigate-single-service-errors --strict` passed.
- Next unit remains task 1.1; exact budgets and regression tolerances will be calibrated from the first executable vertical slice.

### 2026-08-22 — Project foundation layout

- Preserved the intentional absence of a root `go.mod`.
- Added a Go workspace with separate `apps/api` and `sdk/go` modules using the canonical `github.com/datasnoop/datasnoop` import-path prefix.
- Reserved `apps/lounge` for the frontend without selecting tooling ahead of the quality-command task.
- Documented the layout and baseline Go commands in `docs/development/layout.md`.
- Evidence: `go build ./apps/api/... ./sdk/go/...` and `go test ./apps/api/... ./sdk/go/...` succeeded with the expected empty-package warnings.
- Next unit: change task 1.2, document the supported OTLP contract and map every ingestion scenario to it.

### 2026-08-22 — OTLP ingestion contract

- Defined the supported unary OTLP/gRPC logs, HTTP server spans, and host metric subset in `docs/contracts/otlp-grpc.md`.
- Documented authentication metadata, transport and record limits, normalization mappings, partial-success behavior, and retryable versus non-retryable failures.
- Mapped all nine telemetry-ingestion specification scenarios to contract behavior.
- Evidence: the contract traceability table contains all nine scenarios and the documented signal and partial-success sections are present.
- Next unit: change task 1.3, create exporter-independent OTLP fixtures.

### 2026-08-22 — Exporter-independent OTLP fixtures

- Added OTLP JSON fixtures for valid traces and metrics, mixed-validity logs, oversized attribute sets, and correlated trace/log records.
- Added decoder tests that use official OpenTelemetry Protobuf definitions without importing the DataSnoop SDK.
- Evidence: `go test ./...` in `apps/api` passed.
- Next unit: change task 1.4, add repeatable quality commands.

### 2026-08-22 — Scaffold quality commands

- Added the Lounge React/TypeScript scaffold with Vitest and Prettier checks.
- Added root `Makefile` targets for Go tests, frontend tests, formatting checks, strict OpenSpec validation, and builds.
- Evidence: `make quality` and `make build` passed.
- Next unit: change task 2.1, define and test the normalized telemetry domain.

### 2026-08-22 — Normalized telemetry domain

- Added API-internal resource, service, host, operation, log, metric, correlation, and source-role types.
- Added validation limits aligned with the OTLP contract, including identifiers, timestamps, attributes, host identity, and finite measurements.
- Evidence: `go test ./...` in `apps/api` passed, covering valid correlation, invalid timestamps and identifiers, invalid attributes, source roles, and host requirements.
- Next unit: change task 2.2, create database migrations with rollback verification.

### 2026-08-22 — Temporal persistence migrations

- Added idempotent TimescaleDB migrations for service, host, resource, operation, log, and metric storage.
- Added a disposable containerized migration verifier that applies the migration twice and rolls it back before any retention behavior exists.
- Evidence: `make migration-verify` passed against `timescale/timescaledb:2.29.1-pg17`.
- Next unit: change task 2.3, add indexes and verify representative query plans.

### 2026-08-22 — Investigation indexes

- Added indexes for service/time, route/status/time, trace/span correlation, and resource/time metric filters.
- Added a seeded TimescaleDB query-plan verifier for endpoint, correlated-log, and host-metric queries.
- Evidence: `make index-verify` passed, with each representative plan using its intended chunk index.
- Next unit: change task 2.4, implement transactional batched persistence.

### 2026-08-22 — Transactional batch persistence

- Added transactional persistence for normalized operations, logs, and metrics with explicit committed, rejected, and failed outcomes.
- Added an isolated database integration verifier that checks mixed valid/invalid batches and a persistence failure rollback.
- Evidence: `make persistence-verify` passed against the disposable TimescaleDB container.
- Next unit: change task 3.1, expose authenticated OTLP/gRPC and health endpoints.

### 2026-08-22 — Persistence foundation reconciliation

- Merged the existing repository, Lounge, contract, fixture, normalized-domain, migration, index, and transactional-persistence foundation onto the current architecture and testability baseline.
- Reorganized backend code into stable telemetry concepts, the ingestion capability with a consumer-owned batch-store port, and a PostgreSQL/TimescaleDB adapter; added an automated capability dependency check.
- Documented at-least-once delivery and signal-specific duplicate behavior, added an exporter-independent retransmission fixture, and preserved independent acceptance for logs and measurements without reliable identity.
- Added a regular operation identity table keyed by service/environment identity, trace ID, and span ID so TimescaleDB hypertable partitioning does not weaken semantic idempotency.
- Extended persistence outcomes with `repeated` and verified that retransmitting an HTTP operation retains one operation while reporting the second delivery explicitly.
- Added explicit unit, contract, integration, race, fuzz-seed, frontend, system-smoke, formatting, architecture, and OpenSpec commands. Race execution reports its missing local C-compiler prerequisite; CI runs it on the supported Ubuntu runner. Fuzz and system commands report their expected pre-implementation state.
- Evidence: `make quality`, `make build`, `make integration-test`, and `openspec validate investigate-single-service-errors --strict` passed, with the documented local race prerequisite result.
- Next unit: task 3.1, authenticated OTLP/gRPC export services and independent health endpoints.

### 2026-08-22 — Authenticated OTLP receiver boundary

- Added standard OTLP/gRPC logs, traces, and metrics export services guarded by exactly one `x-datasnoop-token` metadata value.
- Added separate `GET /health/live` and `GET /health/ready` endpoints; liveness reports process vitality while readiness reports dependency state.
- Kept the raw authenticated request sink isolated so task 3.2 can add record normalization without widening the transport contract.
- Evidence: `go test ./...` in `apps/api` passed, including real gRPC boundary coverage that valid metadata reaches all three services and missing or invalid metadata never reaches the sink.
- Next unit: task 3.2, normalize and validate the supported OTLP records.

### 2026-08-22 — OTLP record normalization

- Added record-granular normalization of supported OTLP server spans, log records, and monitored-service host gauges into the normalized telemetry domain.
- Preserved service, environment, host, source timestamps, severity, and trace/span correlation; unsupported or invalid records receive contract reason categories.
- Corrected the independent OTLP fixtures to use Protobuf JSON's base64 representation for byte identifiers, making their trace and span IDs valid at the protocol boundary.
- Evidence: `go test ./...` and `go test -run=^$ -fuzz=FuzzNormalizeLogs -fuzztime=2s ./internal/ingestion/otlp` passed in `apps/api`.
- Next unit: task 3.3, bound admission, queueing, batch writing, and persistence timeouts.

### 2026-08-22 — Bounded ingestion processing

- Added independent admission and queue limits, worker execution, and a per-write persistence deadline around the consumer-owned batch store.
- Made the bounded ingest queue observable without sharing its resource budget with future query, retention, or live-delivery work.
- Evidence: `go test ./internal/ingestion -race` passed in `apps/api`, covering deterministic admission/queue saturation and persistence timeout behavior.
- Next unit: task 3.4, map normalized outcomes to OTLP partial-success and retryable responses.

### 2026-08-22 — OTLP outcomes and retry mapping

- Connected normalized records to the bounded processor and mapped record rejections to OTLP partial-success fields for logs, traces, and metrics.
- Authenticated wholly invalid requests now return `InvalidArgument`; recoverable admission, queue, timeout, and persistence failures return `Unavailable` without partial-success masking.
- Evidence: `go test ./internal/ingestion/receiver -race` and `go test ./...` passed in `apps/api`, including mixed-validity and wholly-invalid OTLP/gRPC fixture coverage.
- Next unit: task 3.5, expose bounded ingestion operational metrics and restart identity.

### 2026-08-22 — Ingestion operational diagnostics

- Added restart-scoped atomic counters for accepted, rejected, throttled, and dropped telemetry outcomes.
- Attached the counters to the processing sink so partial rejections and capacity throttling are observable alongside a stable restart identity.
- Evidence: `go test ./...` passed in `apps/api` (29 tests); `openspec validate investigate-single-service-errors --strict` passed.
- Next unit: task 4.1, implement the Go reference SDK bootstrap.

### 2026-08-22 — Go SDK bootstrap

- Added the reference SDK's one-call bootstrap with service name, endpoint, and credential configuration.
- Bootstrap configures the official OpenTelemetry OTLP/gRPC trace exporter and resource provider while attaching the DataSnoop authentication metadata; malformed configuration returns user-actionable errors.
- Evidence: `go test ./...` passed in `sdk/go`.
- Next unit: task 4.2, add `net/http` server instrumentation.

### 2026-08-22 — Go HTTP instrumentation

- Added `net/http` middleware that creates server spans with normalized route, method, response status, duration, and the active OpenTelemetry context.
- The route resolver allows application routers to provide a low-cardinality route template instead of recording raw paths.
- Evidence: `go test ./...` passed in `sdk/go`, covering successful and failing HTTP handlers using a high-cardinality request path with a normalized route.
- Next unit: task 4.3, add correlated `slog` integration.

### 2026-08-22 — Go structured log correlation

- Added an idiomatic `slog.Handler` adapter that preserves downstream logging and emits the original message, severity, attributes, and active trace/span identifiers to a configured exporter.
- Background logs export without fabricated correlation identifiers.
- Evidence: `go test ./...` passed in `sdk/go`.
- Next unit: task 4.4, collect supported application-host measurements.

### 2026-08-22 — Application-host collection

- Added stable-host `monitored-service` measurement collection for CPU, runtime memory, and filesystem utilization.
- CPU is emitted only after two valid `/proc/stat` samples; unavailable CPU or filesystem measurements are omitted.
- Evidence: `go test ./...` passed in `sdk/go`.
- Next unit: task 4.5, add SDK buffering, retry, discard metrics, and deadline-aware shutdown.

### 2026-08-22 — Bounded SDK delivery

- Added a bounded asynchronous SDK delivery buffer with retry and discard counters.
- Submission is non-blocking under backend outage or queue saturation; shutdown drains only until the caller's deadline.
- Evidence: `go test ./... -race` passed in `sdk/go`.
- Next unit: task 5.1, add endpoint aggregation queries.

### 2026-08-22 — Endpoint aggregation query

- Added a capability-local PostgreSQL endpoint summary reader with service, environment, and time-window isolation.
- It groups by normalized route and returns request volume, server-error impact, and average operation duration.
- Evidence: `make integration-test` passed with the TimescaleDB integration assertion confirming retransmission does not inflate summaries.
- Next unit: task 5.2, retrieve filtered error occurrences.

### 2026-08-22 — Isolated error-occurrence query

- Added error-occurrence retrieval constrained by service, environment, normalized route, HTTP status, and time window.
- Evidence: `make integration-test` passed with a real-database test proving results do not cross service or environment boundaries.
- Next unit: task 5.3, retrieve exact-correlated logs.

### 2026-08-22 — Correlated evidence and host context

- Added exact trace/span correlated-log retrieval with severity filtering; time-adjacent logs remain excluded.
- Added time-aligned monitored-host context with explicit `available`, `stale`, and `missing` states, without causal claims or fabricated healthy measurements.
- Evidence: `make integration-test` passed with real TimescaleDB coverage for both behaviors.
- Next unit: task 5.5, expose historical queries through GraphQL.

### 2026-08-22 — GraphQL investigation boundary

- Added product-oriented GraphQL endpoint summaries and platform diagnostics, with bounded cursor pagination and a 1 MiB request budget.
- Evidence: GraphQL contract coverage plus `make integration-test`, `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 6.1, add bounded post-commit live delivery.

### 2026-08-22 — Bounded live delivery

- Added post-persistence best-effort publication through bounded SSE client buffers.
- Slow clients receive explicit `gap` events; publication never waits for a client and no durable outbox was introduced.
- Evidence: SSE boundary and race coverage plus `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 6.2, build the Lounge service overview.

### 2026-08-24 — Lounge service overview

- Built the service and time-window overview with endpoint request volume, errors, and duration ordered by error impact.
- Added rendered UI coverage for loading, empty, populated, and degraded states.
- Evidence: `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 6.3, build occurrence and operation detail views.

### 2026-08-24 — Lounge incident detail

- Added an endpoint occurrence detail with status and severity filters, correlated logs, and explicit non-causal host context.
- Evidence: rendered journey UI coverage plus `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 6.4, build bounded Live View recovery states.

### 2026-08-24 — Lounge Live View

- Added connected, interrupted, and persisted-history recovery states for Live View.
- Evidence: rendered UI recovery coverage plus `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 6.5, build onboarding and platform diagnostics.

### 2026-08-24 — Lounge onboarding diagnostics

- Added product-oriented connected-signal and platform-health diagnostics.
- Missing logs and host measurements now have actionable integration guidance without requiring OpenTelemetry terminology.
- Evidence: rendered diagnostics coverage plus `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 7.1, add authorized retention configuration.

### 2026-08-24 — Authorized retention configuration

- Added a platform retention policy with a safe 30-day default and supported bounds of one to 365 days.
- Rejected unauthorized and unsupported updates, and exposed the active policy through a read-only platform HTTP boundary.
- Evidence: retention unit and HTTP-boundary coverage plus `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 7.2, add scheduled TimescaleDB chunk expiration with recorded outcomes.

### 2026-08-24 — Recorded TimescaleDB retention cycles

- Added a bounded scheduled retention runner that expires full TimescaleDB chunks for operations, logs, and metrics using the active policy.
- Persisted each cycle's start, finish, duration, status, and failure evidence in a versioned migration.
- Evidence: `make migration-verify` and `make persistence-verify` passed, including real-database proof that expired telemetry is removed while recent telemetry remains queryable.
- Next unit: task 7.3, isolate retention database work from ingestion.

### 2026-08-24 — Isolated retention work budget

- Added a dedicated bounded retention database-work budget; overlapping cycles are explicitly rejected instead of globally blocking work.
- Evidence: the concurrent purge test held a retention cycle while ingestion completed within the declared 100 ms degradation budget; `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 7.4, collect and label DataSnoop platform host metrics.

### 2026-08-24 — DataSnoop platform host measurements

- Added DataSnoop-owned process CPU, memory, and filesystem collection with the `datasnoop-platform` source role and stable host identity.
- Updated Lounge diagnostics to label application-host and DataSnoop-platform host data separately, including when they share one machine.
- Evidence: platform collector and rendered Lounge tests plus `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 8.1, create the deterministic single-service demonstration.

### 2026-08-24 — Deterministic single-service demonstration

- Added a one-command Go demonstration that emits the canonical successful request, repeated endpoint errors, correlated log, and CPU, memory, and filesystem incident dataset.
- Evidence: `go run ./sdk/go/cmd/single-service-demo`, `make demo-verify`, `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 8.2, reproduce the dataset through a standard OTLP exporter without the SDK.

### 2026-08-24 — Direct OTLP exporter compatibility

- Verified the official generated OTLP/gRPC client directly against the authenticated receiver, without importing the DataSnoop SDK.
- Evidence: the independent correlated trace retained service, route, status, and trace/span correlation through normalization; `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 8.3, consolidate failure-injection coverage.

### 2026-08-24 — Failure-injection verification

- Added one repeatable verification command for authentication rejection, retransmission, persistence outage, queue saturation, SSE gap and slow-client behavior, SDK shutdown deadlines, and interrupted retention work.
- Evidence: `make failure-injection-verify` passed; the immediately preceding full quality suite, build, and strict OpenSpec validation passed.
- Next unit: task 8.4, define deterministic workload profiles and their semantic oracle.

### 2026-08-24 — Versioned workload profiles

- Added versioned smoke, steady, burst, saturation, concurrent-retention, recovery, and soak profiles with a deterministic operation, error, retransmission, log, and host-measurement oracle.
- Evidence: `make workload-verify`, `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 8.5, build the complete deployment workload harness.

### 2026-08-24 — Real-database system smoke harness

- Added a TimescaleDB-backed system-smoke journey that persists telemetry and verifies endpoint errors, an occurrence, its correlated log, and available host context.
- Evidence: `make system-smoke`, `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 8.6, run and record overload, retention, and recovery profiles.

### 2026-08-24 — Bounded workload reports

- Added validated workload reports for explicit accepted, rejected, throttled, dropped, resource, queue, visibility, latency, SSE-gap, and semantic-correctness evidence.
- Evidence: `make workload-report-verify`, `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 8.7, run the bounded soak profile and record lifecycle evidence.

### 2026-08-24 — Soak lifecycle bounds

- Added deterministic soak lifecycle verification for memory, goroutine, and connection trends against workload-explained bounds.
- Evidence: workload tests plus `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 8.8, document one-shot and direct-OTLP onboarding paths.

### 2026-08-24 — Onboarding paths

- Documented the one-shot Go SDK path and the advanced direct OTLP/gRPC exporter path without a Collector.
- Evidence: the deterministic demo, direct OTLP contract test, `make quality`, `make build`, and strict OpenSpec validation passed.
- Next unit: task 8.9, execute complete acceptance and final validation.

### 2026-08-24 — Final acceptance

- Executed the unloaded and loaded real-database investigation journeys.
- Evidence: `make integration-test`, `make race-test` (expected local compiler prerequisite), `make fuzz-seed-test`, `make frontend-test`, `make system-smoke`, `make quality`, `make build`, and strict OpenSpec validation passed.
- Next eligible opportunity: adoption-oriented TypeScript/Node.js SDK, after the validated Go and direct-OTLP onboarding experience.

### 2026-12-24 — Secure Go SDK delivery

- Instrumented requests are now exported as server operations; ingestion previously rejected them as `unsupported-signal`.
- An `https` endpoint now uses verified TLS without a plaintext fallback, and only an `http` endpoint sends in plaintext, regardless of `OTEL_EXPORTER_OTLP_*` transport settings.
- Added `go vet` to CI, corrected the README status, and recorded the remaining known gaps above.
- Evidence: socket-level SDK transport tests, a temporary check that ingestion normalizes an operation exported by the SDK, `make quality`, `make build`, `make integration-test`, and `openspec validate --all --strict` passed.
- Next unit: propose the follow-up change described in the next item.

### 2026-12-24 — Visual identity and design system

- Planned `design-system-v1`, then produced the logo (concept A, solid Side-Eye D, chosen by the maintainer) with its export kit in `design/logo/final/`, three-layer design tokens in `design/tokens/`, and `DESIGN.md`. The Lounge is unchanged.
- Built a local Figma plugin, kept outside this repository at that point and later moved to `tools/figma-plugin/`. The maintainer ran it in Figma Desktop and a second run reported "Already up to date"; the library has not been visually reviewed, so change tasks 3.1 to 3.4 and 4.1 remain open.
- Evidence: `design/tokens/check_tokens.py` reported 370 contrast pairs and no errors; the plugin's 18 mock-based tests passed; `openspec validate design-system-v1 --strict` and `make openspec-validate` passed.
- Pending maintainer decisions: the small-size eye drawing, the accent and success colors, and a trademark search before adopting the mark.
- Next unit: the maintainer revises the visual components and colors in Figma in a new session, then verifies the library against the change specs. The end-to-end investigation proposal in the next item is unaffected.

### 2026-12-24 — Design system review and Figma verification

- Reviewed the Figma library with the maintainer: focus rings follow status, actions on status surfaces use tinted buttons, and selected labels use the accent. Every component now has Dark and Light through a `Theme` property.
- Moved the Figma plugin into `tools/figma-plugin/`. Large updates run in batches, report progress and errors, and split records over Figma's 100 kB limit. This supersedes the plugin location and open tasks in the previous entry.
- Ran the themed library in Figma: 28 component sets and 824 variants, and a later run reported "Already up to date". Removed 13 loose components and 2 deprecated ones.
- Evidence: `check_tokens.py` reported 516 contrast pairs and no errors; the plugin's 35 simulated tests passed; `openspec validate design-system-v1 --strict` and `make openspec-validate` passed; change tasks 1.1 to 5.6 are complete.
- Limits: Auto Layout was checked in the simulation, not read from Figma. `DESIGN.md` defines hover, pressed and disabled mostly through shared color roles, not per component. The error state inside `Table/Table` does not fill the table width.
- Pending: the maintainer's verdict and archive; push and pull request; tone of voice; trademark search.

### 2026-12-24 — Design system accepted and archived

- The maintainer accepted `design-system-v1`. Its specs are now in `openspec/specs/` (`design-system`, `figma-library`, `visual-identity`) and the change is archived. This closes the pending verdict in the previous entry.
- Open revisions: per-component state rules in `DESIGN.md`, and the error state width inside `Table/Table`.
- Pending: tone of voice; trademark search.


### 2026-12-24 — Dependency security alerts

- Applied `resolve-dependency-security-alerts`: gRPC v1.83.2 in the API and the Go SDK, OpenTelemetry trace modules v1.47.0 in the SDK, and Vite 7.3.8, Vitest 4.1.12 and source-map-js 1.3.0 in the Lounge lockfile. `go mod tidy` removed the SDK's unused log and metric exporter requirements and the log SDK.
- The API module did not resolve on its own before this change because `go.sum` had no `puddle` entry; it now passes vet and tests with `GOWORK=off`.
- Evidence: the 28 open Dependabot alerts match the proposal's set, and the package in each alerted manifest is now patched or absent. Vet and unit tests with `GOWORK=off` in both modules, `make quality`, `make build`, `make integration-test`, the race tests, `npm ci`, and the Lounge tests, build and format check passed.
- Open: `go list -m all` in the API still lists `go.opentelemetry.io/otel/sdk` and `otel/trace` at v1.44.0, below the v1.47.0 patch. gRPC v1.83.2 requires them, no API package or test compiles them, and no alert names them in the API manifest. The maintainer accepted this and narrowed task 2.3 to the module each alert names. Recheck these versions if the API starts using OpenTelemetry.
- Advisories left open by scope: Go 1.26.4 standard library findings from `govulncheck` (fixed in releases up to 1.26.12), `golang.org/x/net` findings fixed in releases up to v0.64.0, and the moderate `semver` finding from `npm audit` (GHSA-rfgr-cjwv-66j6).
- Closure: merged as PR #9, GitHub reported no open Dependabot alerts afterwards, and the change was accepted and archived.
- Next unit: the follow-up proposal under Next item; the advisories left open need a separate decision.

### 2026-12-24 — CI that runs only affected checks

- Split CI into one job per area plus an aggregate `CI result`. Pull requests run only the affected areas, unknown paths run everything, and `main` always runs everything. A separate workflow validates the pull request title.
- `make quality` now consists of per-area targets and runs each suite once. It includes the database suites, which are discovered by file name and fail when skipped. The investigation integration tests ran against a real database and passed.
- Added token drift, Figma plugin, and Lounge build checks to `make quality`.
- Evidence: `make quality`, the selection and result script tests, `actionlint`, local title validation with invalid and shell-metacharacter titles, and strict OpenSpec validation passed. Withholding the database URL, removing the C compiler under `CI=true`, and hand-editing `tokens.css` each made the matching check fail.
- The unused `scripts/verify-fuzz-seeds.sh` was removed by the maintainer, completing task 1.1.
- Full run on pull request #10 passed, including `CI result` (https://github.com/datasnoop/datasnoop/actions/runs/51665752720): Select checks 9 s, Lint commit messages 14 s, Go 96 s, Database 73 s, Design tokens and Figma plugin 61 s, Lounge 10 s, Specifications 9 s, CI result 6 s; 119 s wall clock. A second full run (51666437056) took 76 s wall clock (Go 60 s, Database 56 s), about the same as the previous single job at 75 s.
- Draft trials against this branch, closed unmerged: documentation-only (#12, run 51666069819) ran no area job and passed; Lounge-only (#13, run 51666084708) ran only Lounge and passed; an unformatted Lounge file (#14, run 51666095627) failed Lounge and `CI result`.
- Closure: merged as PR #10 (`08ce40a`), the push to `main` ran every job and passed in 101 s (run 51667756131), and the change was accepted and archived.
- Next unit: the follow-up proposal under Next item.

### 2026-12-24 — Server configuration and schema preparation

- Recorded the shared query token decision in ADR 0008.
- Added validated environment configuration for the server, and embedded migrations applied in one transaction under an advisory lock.
- Task 1.3 stays open: the migration code is verified, but no server program calls it at startup yet.
- Blocked: tasks 1.4 and 4.1 change `Makefile`, and task 2.1 removes the `averageDurationNs` field that `handler_test.go` queries. Both files are protected acceptance checks, so the maintainer must allow those edits.
- Evidence: configuration unit tests passed; migration tests passed with the race detector against TimescaleDB 2.29.1 for empty, already migrated, untracked, concurrent and failing starts.
- Next unit: task 1.4, after the maintainer decides on the protected files.

### 2026-12-24 — Investigation through the query API

- The maintainer updated the protected `Makefile` and `handler_test.go`, which resolved the blocker in the previous entry.
- Added the server program `apps/api/cmd/datasnoop`: it prepares its schema, receives telemetry, answers queries, reports health, runs retention at startup and hourly, and shuts down gracefully.
- HTTP reads require the query token. Queries cover endpoints, occurrences, one occurrence with attributes, correlated logs and per-host context, and ingestion outcome counts. Pages hold at most 100 items, and invalid input returns an error.
- Ingestion stores record attributes, rejects NUL characters, and keeps known host names.
- Added `scripts/verify-e2e.sh`, which builds the server and tests it under its own Compose project and a free port. The development database now listens only on the local machine.
- Evidence: `make quality build integration-test` and `openspec validate investigate-errors-through-api --strict` passed locally; the end-to-end tests also passed with a race-instrumented server, and failed as expected when log attributes or retention authentication were deliberately removed; the `README.md` commands ran as written, and a request instrumented with the Go SDK appeared in the documented query.
- Rebased onto the per-area CI: `make database-verify` now includes `make e2e-test`, so the CI database check runs it, and the script no longer repeats the database suites.
- CI passed on pull request #16, including the database check that runs the end-to-end tests.
- Next unit: the maintainer's review and merge of pull request #16, then the verdict and archive.

### 2026-12-24 — Query API investigation accepted and archived

- Merged as pull request #16. The maintainer accepted `investigate-errors-through-api`, its requirements are in `openspec/specs/`, and the change is archived.
- A static security review of the merged changes found no high or medium severity vulnerabilities. It excluded denial of service and general hardening.
- Next unit: the follow-up proposal under Next item.

### 2026-12-25 — Go SDK logs and host measurements proposed

- Proposed `go-application-sends-logs-and-host-measurements`: the Go SDK delivers logs and host measurements by itself, visible on the occurrence they belong to.
- The proposal breaks the unreleased SDK API and leaves listing logs without an operation out of scope.
- Evidence: `openspec validate go-application-sends-logs-and-host-measurements --strict` passed. No application code changed.
- Next unit: the maintainer's review of the proposal, then task 1.1.

### 2026-12-25 — Go applications send logs and host measurements

- Implemented `go-application-sends-logs-and-host-measurements`: after `Bootstrap`, the SDK delivers operations, `slog` records and whole-host measurements with one identity, counts drops per signal and shuts down within the caller's deadline.
- The demonstration is now an application that sends the incident; the end-to-end tests run it against the server.
- Evidence: `make quality`, `make build`, `make failure-injection-verify`, Windows and macOS builds of the SDK and `openspec validate --all --strict` passed; the `README.md` demonstration and endpoint query ran as written.
- Next unit: the maintainer's review of pull request #18, then the verdict and archive.

### 2026-12-25 — Review corrections for Go SDK delivery

- An independent review found that queued logs kept the application's full original text in memory, that values redacted by their own type were exported raw, and that shutdown could cancel, lose or miscount telemetry.
- Revised the spec, design and tasks of `go-application-sends-logs-and-host-measurements`, then corrected the SDK: queued logs are copied and limited to 16 MiB, values keep the redaction their type defines, and shutdown finishes deliveries in progress, stops at its deadline and counts everything else.
- Evidence: the new regression tests failed on the previous code and pass now, also repeated under the race detector; `make quality` passed, with a second host in the end-to-end test.
- Next unit: the maintainer's review of pull request #18, then the verdict and archive.

### 2026-12-25 — Review details for Go SDK delivery

- `Bootstrap` refuses service names that ingestion would reject, custom log levels are sent under a standard severity with the original kept as an attribute, and CPU is measured over at least one second.
- Documented how the deployment environment is chosen.
- Evidence: `make quality` passed, with tests for each detail.
- Next unit: the maintainer's review of pull request #18, then the verdict and archive.

### 2026-12-26 — Go SDK logs and host measurements accepted

- The maintainer accepted `go-application-sends-logs-and-host-measurements` after it merged in pull request #18. Its requirements were synced to `go-instrumentation` and `host-monitoring`, and the change was archived.
- Evidence: `openspec validate --all --strict` passed.
- Next unit: the follow-up proposal under Next item.

### 2026-12-26 — Insomnia request collection

- Added `tools/insomnia/`: a collection for every HTTP route, GraphQL field and argument, and gRPC method, the OTLP v1.11.0 definitions, and a guide linked from onboarding.
- The server builds its HTTP routes from one table, in which every route needs the query token unless marked public. A static check compares the collection with the live interfaces and names each omission, and an end-to-end test sends the whole collection to the built server.
- Evidence: `make quality`, including `make e2e-test` and strict OpenSpec validation, passed. Breaking a trace identifier, a page size and a rejected token in the collection each failed the end-to-end test. A script with the gRPC libraries and options that Insomnia 13.5 uses sent every request with the expected result; it does not replace an import into Insomnia.
- With the maintainer's approval, `Makefile` gained `collection-check`, which `make quality-go` runs without the test cache. Changes under `tools/insomnia/` now select the Go and Database CI jobs. Evidence: `bash .github/scripts/affected_test.sh` passed.
- Insomnia 13.5 recognizes the collection only when the file starts with `type: `, so the leading comment moved below that line. The static check fails when anything precedes it. Evidence: adding a leading comment to the collection failed `make collection-check`; after the fix, `make quality` passed again.
- Manual verification (2026-12-26): the maintainer imported the collection and the `.proto` directory into Insomnia 13.5, ran the requests, and reported that all passed. A first attempt had the metrics method selected for the operations request; Insomnia drops unknown body fields, so it reported success without sending operations.
- The maintainer accepted `explore-server-interfaces-with-insomnia`. Its requirements were synced to `api-request-collection`, and the change was archived.
- Next unit: the pull request for this change.
