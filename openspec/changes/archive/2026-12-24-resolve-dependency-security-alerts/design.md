# Design

## Context

The repository has two Go modules joined by `go.work` and one npm project with alerts. A trial on a temporary copy (Go 1.26.4 in a container, `govulncheck` v1.11.0) showed that the target versions build and pass vet, unit and race tests, and that Lounge tests, build and format check pass after the npm update. `make quality` and the database integration targets were not run in the trial.

## Goals / Non-Goals

**Goals:** clear the 28 alerts open on 2026-12-24 with the smallest set of upgrades that resolves.

**Non-Goals:** as listed in the proposal.

## Decisions

- **One change and one pull request for all three manifests.** The upgrades are independent but small and share the same verification. Per-ecosystem pull requests were rejected as extra overhead.
- **Some targets are above the alert's first patched version.** The OpenTelemetry trace exporter v1.47.0 requires gRPC v1.83.2 and grpc-gateway v2.30.0, so pinning the exact patched versions does not resolve. Let module resolution choose transitive versions. Apply gRPC v1.83.2 to the API too, so both modules agree.
- **Remove unused SDK requirements instead of upgrading them.** `go mod tidy` drops the log exporter, log SDK, metric exporter and metric SDK, which no SDK package imports. Keeping them would preserve alert surface for no benefit.
- **Verify each Go module with `GOWORK=off` as well.** The workspace selects the highest version across both modules and can hide a requirement missing from the SDK, which is what consumers resolve.
- **Lockfile-only npm update.** The ranges in `package.json` already allow the patched releases, so `npm update` is enough. Raising the range floors was rejected: the lockfile is what `npm ci` installs.
- **Compatibility boundaries.** OTLP wire behavior, the DataSnoop domain model and persistence are not edited. The newer OTLP protocol module in the SDK is covered by the existing transport and contract tests.

## Risks / Trade-offs

- [Newer gRPC or OpenTelemetry changes runtime transport or TLS behavior] -> run the SDK transport tests, race tests, system smoke and CI integration targets.
- [Go is not installed on the development machine] -> copy the toolchain from the `golang:1.26.4` image into a temporary directory and put it on `PATH`, so `make quality` runs unmodified with the host's npm and OpenSpec.
- [New advisories appear before the merge] -> re-read the open alerts at apply time and report any that are new instead of silently widening scope.
- [Alerts close only after the change reaches `main`] -> before merge, evidence is the resolved versions; confirm closure afterwards.

Rollback: revert the commit; no data or schema is involved.

## Follow-up triggers

Open a separate change for the Go toolchain patch release and remaining `golang.org/x/net` advisories if the maintainer wants `govulncheck` to be clean.
