# Project Layout

DataSnoop uses a multi-module Go workspace so the core API and reference Go SDK
can evolve with explicit dependency boundaries. The repository root deliberately
does not contain a `go.mod`; an earlier root-module bootstrap was intentionally
removed and must not be restored.

```text
apps/
├── api/                         Go modular monolith
│   └── internal/
│       ├── telemetry/           Stable normalized telemetry concepts
│       └── ingestion/           Ingestion capability and consumer-owned port
│           └── postgres/        PostgreSQL/TimescaleDB adapter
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
| `make database-verify` | Migrations, query plans, and every `*_integration_test.go` suite | Go; Docker with Compose; free port 54329 |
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
<!-- CI selection trial -->
