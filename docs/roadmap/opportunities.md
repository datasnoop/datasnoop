# Opportunities and Follow-ups

Items in this document are valid but outside the current outcome. Their presence does not imply an implementation commitment.

## Adoption-oriented TypeScript/Node.js SDK

**State:** `deferred`

**Motivation:** reach APIs and small SaaS products in a broad ecosystem with idiomatic web framework and logging integrations.

**Why not now:** the Go SDK reduces learning cost and validates the contract during the first vertical slice.

**Dependencies:** validated OTLP contract; stable correlation semantics; SDK conformance harness; tested Go SDK experience.

**Resumption trigger:** validate the complete investigation flow and select the first market-oriented ecosystem through discovery.

## Python and PHP SDKs

**State:** `exploring`

**Motivation:** support Python APIs, data and AI workloads, and Laravel or economically hosted applications.

**Why not now:** there is not enough evidence to rank TypeScript, Python, and PHP by impact on the initial audience.

**Dependencies:** stable OTLP receiver; compatibility matrix; interviews or adoption signals.

**Resumption trigger:** demand evidence or an onboarding gap that generic OpenTelemetry exporters cannot address acceptably.

## Distributed tracing

**State:** `deferred`

**Motivation:** correlate operations across services and locate dependencies responsible for failures or latency.

**Why not now:** the initial single-service scenario can prove value through HTTP operations and correlated logs.

**Dependencies:** preserved trace identifiers; stable operation model; validated single-service investigation.

**Resumption trigger:** users running multiple services cannot locate causes through the single-service view.

## OTLP/HTTP ingestion

**State:** `deferred`

**Motivation:** compatibility with environments where gRPC or HTTP/2 is inconvenient, including some proxies, serverless platforms, and short-lived runtimes.

**Why not now:** one official transport path limits the initial operational surface.

**Dependencies:** transport-independent normalization pipeline; shared authentication policy.

**Resumption trigger:** adoption of a language or environment whose recommended exporter uses OTLP/HTTP, or recurring evidence of gRPC failures.

## Alerts and integrations

**State:** `planned`

**Motivation:** react to increased errors or resource pressure without continuously watching the Lounge.

**Why not now:** alerts depend on trustworthy signals and aggregations. A generic webhook should precede specific integrations.

**Dependencies:** validated derived metrics; persisted rules; deduplication and cooldown control.

**Resumption trigger:** the investigation flow receives trustworthy data and exposes a stable error condition for end-to-end validation.

## Durable downstream delivery

**State:** `deferred`

**Motivation:** guarantee delivery and replay for alerts, webhooks, integrations, or consumers running outside the DataSnoop process.

**Why not now:** the initial Live View is recoverable from authoritative history and does not require a transactional outbox or durable event bus.

**Dependencies:** stable post-commit event identities; alert or integration contracts; retry, retention, and dead-letter policies.

**Resumption trigger:** a downstream consumer requires delivery to survive a process failure between database commit and publication.

## Advanced Boolean queries

**State:** `deferred`

**Motivation:** allow grouped AND/OR filters over events and custom attributes.

**Why not now:** basic time, service, route, severity, status, and identifier filters cover the initial scenario.

**Dependencies:** attribute model; cardinality policy; filter language or AST; indexes driven by real measurements.

**Resumption trigger:** basic queries block investigations observed in tests or user feedback.

## Alternative analytical storage

**State:** `deferred`

**Motivation:** support volumes beyond the efficient PostgreSQL/TimescaleDB profile.

**Why not now:** a premature generic abstraction does not remove differences in querying, consistency, aggregation, and retention.

**Dependencies:** production benchmarks; stable query model; load profile that justifies additional operations.

**Resumption trigger:** measured cost or performance limits rather than theoretical projections.

## Figma library that leaves room for product design

**State:** `deferred`

**Motivation:** the library takes all three pages a Figma Starter design file allows, so product screens must share `03 · Patterns & Overview` with generated content. Options include a configurable page layout that merges the library into one or two pages with sections, leaving a free page for design.

**Why not now:** the current layout follows the `figma-library` requirements and has not yet run in real Figma.

**Dependencies:** a verified plugin run; a change to the three-page requirement; a way to move existing components without breaking instances.

**Resumption trigger:** the first plugin run is verified, or product design in the file is blocked by the page limit.

## General design token importer

**State:** `deferred`

**Motivation:** let the Figma plugin in `tools/figma-plugin/` turn any project's token files into variables and styles, so it is useful beyond DataSnoop. Generating components for other projects is not planned.

**Why not now:** the plugin had to be proven on the DataSnoop library first, and generalizing it was kept out of `design-system-v1`.

**Dependencies:** a verified plugin run (met on 2026-12-24); separating token import from the DataSnoop component and pattern definitions; a documented token file format; a decision on whether it stays in this repository.

**Resumption trigger:** another project needs its tokens in Figma, or the maintainer decides to publish the importer on its own.

## Branch protection on `main`

**State:** `deferred`

**Motivation:** `main` accepts merges and direct pushes whatever CI reports. A ruleset that requires `CI result` and `Lint pull request title` would enforce the documented workflow.

**Why not now:** it is a repository setting that only the maintainer can apply, and requiring checks before their names are proven on real runs could block every merge.

**Dependencies:** the per-area CI workflow merged to `main`; stable names for both required checks; a decision on whether the maintainer can bypass the rules.

**Resumption trigger:** the per-area workflow has completed on `main` and on several pull requests, or a failing change reaches `main`.

## CI supply chain hardening

**State:** `deferred`

**Motivation:** workflows use third-party actions by mutable tag, and although Dependabot alerts report known advisories, no workflow updates or scans dependencies. A compromised tag could go unnoticed, and a vulnerable dependency can be merged.

**Why not now:** the workflows have read-only permissions and use no secrets, and actions pinned to commit SHAs go stale without update automation, so both need to arrive together.

**Dependencies:** a dependency update tool covering GitHub Actions, Go, npm, and container images; actions pinned to commit SHAs; a vulnerability scanning policy for Go and npm.

**Resumption trigger:** a workflow gains a secret or write permission, a release or publishing workflow is proposed, or an advisory affects a dependency in use.

## API keys managed in the platform

**State:** `deferred`

**Motivation:** let an administrator create, name and revoke API keys in the platform, so each application or person has a separate credential that can be rotated without restarting the server or updating every client. Today one operator-configured query token and one ingestion token are shared ([ADR 0008](../decisions/0008-shared-token-for-telemetry-reads.md)).

**Why not now:** the shared tokens cover one developer or a small team on a single node, and managed keys need identity storage and a way to authenticate the administrator.

**Dependencies:** an administrator identity and login; persisted keys stored only as hashes; a scope model that keeps read and ingestion access separate; a migration path from the configured tokens.

**Resumption trigger:** an installation needs per-client revocation, attribution or restricted access, or the Lounge starts reading real data for more than one person.

## Keeping telemetry through backend outages

**State:** `deferred`

**Motivation:** the Go SDK discards telemetry when its queue is full, when delivery keeps failing, or when the application stops before the queue is empty, so an outage can lose the evidence of an incident.

**Why not now:** bounded memory and never blocking the application matter more for the first investigation journey, and drops are counted.

**Dependencies:** a disk buffer with size and age limits; protection of sensitive data at rest; duplicate handling for logs and measurements, which have no identity today.

**Resumption trigger:** users report missing telemetry around incidents, or drop counts are routinely above zero.

## Logo color wording in `DESIGN.md`

**State:** `deferred`

**Motivation:** `DESIGN.md` says the logo is black or white, but in the product UI it now takes the primary text color of the active theme through the `logo.fg` token. The design contract should state the same rule as [the logo usage guide](../../design/logo/final/USAGE.md).

**Why not now:** the Lounge identity work is editing `DESIGN.md`, and the Lounge does not draw the logo yet.

**Dependencies:** the Lounge identity work merged to `main`.

**Resumption trigger:** the Lounge identity work is merged.
