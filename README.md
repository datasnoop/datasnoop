# DataSnoop

DataSnoop is an open-source, self-hosted observability platform designed for independent developers and small teams running cost-conscious infrastructure.

It aims to shorten the path from noticing a production incident to finding its likely cause without requiring users to assemble a fragmented monitoring stack, write a query language, or understand OpenTelemetry internals.

> [!IMPORTANT]
> DataSnoop is in early implementation. The building blocks of the first investigation journey exist and are tested separately, but the journey does not yet work end to end. See [Project status](#project-status).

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

Run the canonical single-service incident dataset with one command:

```bash
go run ./sdk/go/cmd/single-service-demo
```

It emits JSON Lines for a successful request, two correlated `/orders/:orderID`
errors, the correlated structured log, and CPU, memory, and filesystem host measurements.
The command only prints the dataset; it does not send it to DataSnoop.

See [Go and direct-OTLP onboarding](docs/development/onboarding.md) for the one-shot SDK path and the advanced exporter path.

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
make database-verify      # migrations, query plans, and integration suites; needs Docker
make openspec-validate    # specifications and changes
```

See [Project layout](docs/development/layout.md#baseline-commands) for the local prerequisites.

All repository content and source code must be written in English. Agent-user interaction may use the user's preferred language.

See the [Git workflow](docs/development/git-workflow.md) for branch naming,
Conventional Commits, pull-request expectations, and the mainline policy.

## Project status

The investigation flow does not yet work end to end. These parts are implemented and tested separately:

- the authenticated OTLP/gRPC receiver, normalization, and bounded ingestion;
- TimescaleDB persistence, investigation queries, and scheduled retention;
- a GraphQL boundary for endpoint summaries, and live delivery over server-sent events;
- Go SDK bootstrap and HTTP instrumentation, which export operations over OTLP; and
- the Lounge screens, which show hard-coded data.

The main missing pieces are:

- no server program connects these parts, so there is no DataSnoop process to run;
- the Lounge does not read data from the API;
- the Go SDK does not export logs or host measurements; and
- GraphQL has no occurrence, correlated log, or host context queries.

[Current state](docs/roadmap/current.md) lists all known gaps and the next item.
