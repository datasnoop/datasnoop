# DataSnoop

DataSnoop is an open-source, self-hosted observability platform designed for independent developers and small teams running cost-conscious infrastructure.

It aims to shorten the path from noticing a production incident to finding its likely cause without requiring users to assemble a fragmented monitoring stack, write a query language, or understand OpenTelemetry internals.

> [!IMPORTANT]
> DataSnoop is in early implementation. The first investigation journey works end to end through the query API, but not yet in the Lounge. See [Project status](#project-status).

## The first investigation journey

The initial product slice focuses on one service and one concrete diagnostic flow:

```text
An endpoint is failing
        │
        ▼
Find the affected endpoint
        │
        ▼
Open a failing operation
        │
        ▼
Inspect correlated logs
        │
        ▼
Compare with CPU, memory, and disk context
```

The default experience should let a user complete this journey without manually configuring OpenTelemetry providers, deploying a Collector, creating dashboards, or learning a telemetry query language.

## Product direction

DataSnoop is planned around five durable capabilities:

- **Telemetry ingestion:** authenticated OTLP/gRPC reception with explicit limits, partial acceptance, and backpressure.
- **Reference Go instrumentation:** opinionated `net/http` and `slog` instrumentation built on OpenTelemetry.
- **Request investigation:** endpoint error overview, failing operation details, and correlated logs.
- **Host monitoring:** time-aligned CPU, memory, and disk context for the monitored service.
- **Platform operations:** health diagnostics, ingestion visibility, and bounded telemetry retention.

The Go SDK is a reference and dogfooding implementation, not a boundary around the target audience. OTLP compatibility is intended to keep the backend accessible to other language ecosystems, while future official SDKs provide simpler, idiomatic onboarding.

## Deterministic incident demonstration

With the [server running](#run-the-server), send the canonical single-service incident from a small instrumented application:

```bash
DATASNOOP_INGESTION_TOKEN="local-ingestion-token" go run ./sdk/go/cmd/single-service-demo
```

It serves one successful and two failing `/orders/:orderID` requests, logs each failure, and sends the operations, logs, and host measurements to DataSnoop. Set `DATASNOOP_ENDPOINT` if the server is not at `http://127.0.0.1:4317`. Then [query the incident](#query-an-incident) with the environment `default`.

See [Go and direct-OTLP onboarding](docs/development/onboarding.md) for the one-shot SDK path and the advanced exporter path.

## Run the server

You need Go and Docker. From the repository root, start a development database:

```bash
DATASNOOP_DATABASE_PORT=54330 docker compose -p datasnoop-dev -f infra/postgres/compose.yaml up --wait
```

Then start the server. It creates its schema and keeps running until you stop it:

```bash
export DATASNOOP_DATABASE_URL="postgres://datasnoop:datasnoop@127.0.0.1:54330/datasnoop_test?sslmode=disable"
export DATASNOOP_INGESTION_TOKEN="local-ingestion-token"
export DATASNOOP_QUERY_TOKEN="local-query-token"
go run ./apps/api/cmd/datasnoop
```

Use long random tokens for anything other than local development. Applications send telemetry to `http://127.0.0.1:4317` with the ingestion token, as described in [onboarding](docs/development/onboarding.md).

`docker compose -p datasnoop-dev -f infra/postgres/compose.yaml down --volumes` removes the development database and its data.

### Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `DATASNOOP_DATABASE_URL` | required | PostgreSQL with the TimescaleDB extension available. |
| `DATASNOOP_INGESTION_TOKEN` | required | Credential that applications use to send telemetry. |
| `DATASNOOP_QUERY_TOKEN` | required | Credential for reading telemetry. It must differ from the ingestion token. |
| `DATASNOOP_GRPC_ADDRESS` | `127.0.0.1:4317` | Ingestion address. |
| `DATASNOOP_HTTP_ADDRESS` | `127.0.0.1:8080` | Query and health address. |
| `DATASNOOP_TLS_CERT_FILE`, `DATASNOOP_TLS_KEY_FILE` | none | PEM certificate and key for both addresses. |
| `DATASNOOP_ALLOW_PLAINTEXT` | `false` | Allows addresses reachable from other machines without TLS, for use behind a TLS proxy or in a private network. |
| `DATASNOOP_RETENTION_DAYS` | `30` | Days to keep telemetry, from 1 to 365. |

Retention runs at startup and every hour. It removes whole storage periods of seven days, so telemetry can outlive the configured duration by up to one period.

### Query an incident

Check that the server is ready. The health checks need no token:

```bash
curl --fail --silent --show-error http://127.0.0.1:8080/health/ready && echo ready
```

Every query is a GraphQL request with the query token. This one lists today's endpoints, those with most errors first:

```bash
curl --silent --show-error http://127.0.0.1:8080/graphql \
  --header "Authorization: Bearer local-query-token" \
  --data @- <<JSON
{
  "query": "query(\$from: String!, \$to: String!) { endpoints(service: \"checkout\", environment: \"default\", from: \$from, to: \$to) { items { route requests errors averageDurationMs } nextCursor } }",
  "variables": { "from": "$(date -u +%Y-%m-%d)T00:00:00Z", "to": "$(date -u +%Y-%m-%d)T23:59:59Z" }
}
JSON
```

Follow the incident with these queries, which take the same service, environment and time window:

1. `occurrences(route: ...)` lists the errors of one route. Add `status` to select one HTTP status.
2. `occurrence(traceId: ..., spanId: ...)` opens one of them with its `attributes`, `host`, correlated `logs` and `hostContext`. Logs outside the time window are not included. Add `severity` to `logs` to filter them.

`platformDiagnostics` reports how many records were accepted and rejected since the server started. `GET /retention` returns the active retention. Lists return at most 100 items; pass `nextCursor` as `after` to read the next page.

## Architecture principles

- Deliver a complete user outcome before broad component coverage.
- Keep OpenTelemetry behind product-oriented language in the default UX.
- Use open standards at the external boundary.
- Keep instrumentation failures isolated from the monitored application.
- Bound memory, concurrency, queues, connections, and retention explicitly.
- Preserve future extensibility without implementing speculative abstractions.
- Treat historical persisted data as authoritative when live delivery is interrupted.

The planned ingestion path separates the external protocol from DataSnoop's internal domain:

```text
OTLP exporters
      │
      ▼
Authenticated OTLP/gRPC receiver
      │
      ▼
Validation and normalization
      │
      ▼
Bounded ingestion pipeline
      │
      ▼
PostgreSQL + TimescaleDB
      │
      ├── Historical investigation
      └── Post-persistence live updates
```

## Current scope boundaries

The active plan intentionally does not include:

- distributed tracing across services;
- market-oriented TypeScript, Python, or PHP SDKs;
- advanced Boolean query syntax;
- multiple alert integrations;
- OTLP/HTTP ingestion;
- alternative analytical storage;
- multi-node coordination or high availability.

These are tracked as opportunities with explicit dependencies and resumption triggers in [the opportunity register](docs/roadmap/opportunities.md).

## Repository map

```text
.
├── AGENTS.md                  Agent workflow and repository rules
├── apps/
│   ├── api/                  Capability-oriented Go modular monolith
│   └── lounge/               React and TypeScript frontend
├── docs/
│   ├── product/              Vision, principles, capabilities, and glossary
│   ├── contracts/            External ingestion contract
│   ├── decisions/            Architectural decision records
│   ├── development/          Layout, workflow, onboarding, and workload guides
│   └── roadmap/              Current state and deferred opportunities
├── openspec/
│   ├── config.yaml           OpenSpec context and artifact rules
│   ├── specs/                Durable behavior specifications
│   └── changes/              Active change proposals and implementation plans
└── sdk/go/                   Reference and dogfooding Go SDK
```

Start with these documents:

1. [Product vision](docs/product/vision.md)
2. [Product and engineering principles](docs/product/principles.md)
3. [Capability map](docs/product/capability-map.md)
4. [Current state](docs/roadmap/current.md)
5. [Behavior specifications](openspec/specs/)
6. [OTLP/gRPC ingestion contract](docs/contracts/otlp-grpc.md)
7. [Architectural decisions](docs/decisions/)
8. [Project layout](docs/development/layout.md)

## Development workflow

DataSnoop uses OpenSpec for spec-driven development and a Ralph-inspired loop for persistent, incremental agent work.

Each implementation iteration must:

1. read the canonical product and roadmap context;
2. select the first unblocked task;
3. complete a small, verifiable increment;
4. run the relevant validation;
5. record evidence and the next step in persistent repository state.

List active changes, then validate every specification and change:

```bash
openspec list
openspec validate --all --strict
```

Run every check, or only those of the area you changed:

```bash
make quality              # everything below
make quality-go           # format, architecture, vet, and tests
make quality-lounge       # format, tests, and build
make quality-design       # design tokens and the Figma plugin
make database-verify      # migrations, query plans, integration and end-to-end tests; needs Docker
make openspec-validate    # specifications and changes
```

See [Project layout](docs/development/layout.md#baseline-commands) for the local prerequisites.

All repository content and source code must be written in English. Agent-user interaction may use the user's preferred language.

See the [Git workflow](docs/development/git-workflow.md) for branch naming,
Conventional Commits, pull-request expectations, and the mainline policy.

## Project status

The server receives telemetry over OTLP/gRPC, stores it, applies retention, and answers the whole investigation journey through its query API. End-to-end tests verify this against a real database.

A Go application that bootstraps the SDK sends its operations, structured logs, and host measurements by itself.

These parts are implemented and tested separately, but not connected to the server:

- live delivery over server-sent events; and
- the Lounge screens, which show hard-coded data.

The main missing pieces are:

- the Lounge does not read data from the API.

[Current state](docs/roadmap/current.md) lists all known gaps and the next item.
