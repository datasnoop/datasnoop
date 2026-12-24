# Proposal

## Why

Dependabot reports 28 open security alerts (3 critical) against the API, the Go SDK and the Lounge. People who run DataSnoop, import the SDK or develop the Lounge currently pull versions with known vulnerabilities.

## What Changes

- Go SDK: raise gRPC to v1.83.2 and the OpenTelemetry trace modules to v1.47.0, with the transitive versions they require, and prune module requirements the SDK no longer uses (including the log exporter and log SDK).
- API: raise gRPC to v1.83.2.
- Lounge: refresh the lockfile to Vite 7.3.8, Vitest 4.1.12 and source-map-js 1.2.2 or later, staying within the current `package.json` ranges.

Outcome: GitHub shows no open Dependabot alerts after the merge, and existing behavior is unchanged.

Non-goals:

- Vulnerabilities that Dependabot does not report: the Go 1.26.4 standard library findings from `govulncheck`, newer `golang.org/x/net` advisories, and the moderate `semver` finding from `npm audit`. These remain open and need a separate decision.
- Major version upgrades, code refactoring, new CI scanners or Dependabot version-update configuration.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. No externally observable requirement changes, so this change sets `skip_specs: true`.

## Impact

- `apps/api/go.mod`, `apps/api/go.sum`, `sdk/go/go.mod`, `sdk/go/go.sum`, `go.work.sum`, `apps/lounge/package-lock.json`.
- SDK consumers get higher minimum versions of gRPC, OpenTelemetry and Protobuf. The `go` directive and the public SDK API do not change.
- `docs/roadmap/current.md` receives the checkpoint entry.
