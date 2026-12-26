# Project Layout

DataSnoop uses a multi-module Go workspace so the core API and reference Go SDK
can evolve with explicit dependency boundaries. The repository root deliberately
does not contain a `go.mod`; an earlier root-module bootstrap was intentionally
removed and must not be restored.

```text
apps/
├── api/                         Go modular monolith
│   ├── cmd/datasnoop/           Server program that connects every capability
│   ├── e2e/                     Tests of the built server through its ports
│   ├── internal/
│   │   ├── telemetry/           Stable normalized telemetry concepts
│   │   ├── ingestion/           Ingestion capability and consumer-owned port
│   │   │   ├── receiver/        Authenticated OTLP/gRPC boundary
│   │   │   ├── otlp/            OTLP normalization
│   │   │   └── postgres/        PostgreSQL/TimescaleDB adapter
│   │   ├── investigation/       Incident query capability
│   │   │   ├── graphql/         Query API
│   │   │   └── postgres/        PostgreSQL/TimescaleDB adapter
│   │   ├── live/                Live delivery, not yet connected
│   │   ├── platform/            Configuration, access, health, migration,
│   │   │                        retention and diagnostics
│   │   ├── requestcollection/   Reader of tools/insomnia for the tests
│   │   └── workload/            Workload profiles and reports
│   └── migrations/              SQL schema, embedded in the server
└── lounge/                      Frontend application
sdk/
└── go/        Reference Go SDK
```

The Go workspace at the repository root includes `apps/api` and `sdk/go`.
Both modules use the repository's canonical import-path prefix:
`github.com/datasnoop/datasnoop`.

Backend packages follow durable capabilities and vertical use cases rather than
global controller, service, repository, or model layers. A capability owns its
application ports; adapters import those contracts, while application behavior
does not import adapters. Shared packages are limited to stable concepts needed
across capabilities. `make architecture-check` enforces the current dependency
rules and rejects global horizontal package names.

The Lounge is a React and TypeScript application with its own package and test
tooling. The Go SDK remains a separate reference and dogfooding module.

## Baseline commands

Run commands from the repository root. `make quality` runs every target below
once; CI runs the same targets, one job per area.

| Command | Checks | Needs |
|---|---|---|
| `make quality-go` | Go format, architecture, vet, and tests with the race detector | Go; a C compiler for the race detector |
| `make database-verify` | Migrations, query plans, every `*_integration_test.go` suite, and the end-to-end tests | Go; Docker with Compose; free port 54329 |
| `make quality-lounge` | Lounge format, tests, and build | Node.js; `npm ci` in `apps/lounge` |
| `make quality-design` | Design tokens, generated token files, Figma plugin tests and types | Python 3; Node.js; `npm ci` in `tools/figma-plugin` |
| `make openspec-validate` | Specifications and changes | OpenSpec CLI |

`apps/api/go.mod` declares the Go version, and `.github/workflows/ci.yml` pins
the Node.js and OpenSpec versions that CI uses.

Without a C compiler, `make quality-go` warns and runs the tests without the race
detector. With `CI=true` it fails instead.

`make database-verify` starts the supported PostgreSQL/TimescaleDB container and
removes it afterwards. It finds suites by their `*_integration_test.go` file
name, gives each package a fresh database, and fails if any of their tests is
skipped. `make integration-test` is the same target.

`make e2e-test` runs the end-to-end tests alone, and `make database-verify`
includes them. They are behind the `e2e` build tag, so `go test ./apps/api/...`
skips them. The script starts a disposable database under its own Compose
project and on a free port, builds the server and tests it through its network
ports.
