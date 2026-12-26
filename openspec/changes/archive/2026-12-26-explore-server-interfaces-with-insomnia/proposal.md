# Proposal

## Why

The server has no interface a person can explore. Trying it means writing `curl` commands by hand, and nothing shows which requests exist. A request collection gives contributors and operators a ready-made way to validate an installation, but only if it cannot fall behind the code.

## What Changes

- Add an Insomnia request collection under `tools/insomnia/` covering every external interface of the server: the GraphQL queries, the retention and health endpoints, and the OTLP/gRPC export methods.
- Add the OTLP `.proto` definitions the gRPC requests need, and a short guide to importing and running the collection.
- Add automated checks that fail when an external interface, GraphQL field or argument, or gRPC method is missing from the collection, or when a request no longer works against the server.
- Declare the server's HTTP routes in one place so the checks can list them. Behavior does not change.

Non-goals: a user interface, gRPC server reflection, support for other API clients, requests against production installations, and the gaps listed in `docs/roadmap/current.md`.

## Capabilities

### New Capabilities

- `api-request-collection`: an importable set of requests that covers the server's external interfaces and is verified against it.

### Modified Capabilities

None.

## Impact

- New: `tools/insomnia/`, tests under `apps/api/cmd/datasnoop/` and `apps/api/e2e/`.
- Changed: `apps/api/cmd/datasnoop/main.go` and `apps/api/internal/platform/health/` (route declaration), `Makefile`, `.github/scripts/affected.sh`, onboarding documentation.
- A YAML parser becomes a test dependency of `apps/api`.
- Contributors who change an external interface must update the collection in the same pull request.
