# Tasks

Complexity: hard - changes how the credential and telemetry are protected in transit

Go is not installed on this machine. Run Go commands in a container, for example
`docker run --rm -v "$PWD":/w -v datasnoop-gocache:/go -w /w golang:1.26-bookworm go test ./sdk/go/...`.

## 1. SDK behavior

- [ ] 1.1 Emit server operations from `datasnoop.HTTP` and verify a test asserts the server kind and fails without the fix
- [ ] 1.2 Verify once, with a temporary uncommitted test, that the operation the SDK exports is accepted by the ingestion trace normalization, and report the result
- [ ] 1.3 Use TLS for `https` and plaintext for `http` in `Bootstrap`, and verify socket-level tests cover all three transport scenarios in the delta spec
- [ ] 1.4 State the scheme behavior in `docs/development/onboarding.md` and verify it matches the tests

## 2. Repository

- [ ] 2.1 Add a `go vet ./apps/api/... ./sdk/go/...` step to the verify job in `.github/workflows/ci.yml` and verify the command passes
- [ ] 2.2 Update `README.md` project status, document list and validation commands so they match the repository, stating that the investigation flow does not yet work end to end, and verify every relative link resolves and `openspec validate --all --strict` passes
- [ ] 2.3 Record the known gaps below in `docs/roadmap/current.md` as the next item for a follow-up change, keeping earlier log entries unchanged, and verify every gap appears

## Known gaps to record

- No server program wires ingestion, queries, live delivery, health and retention.
- The Go SDK exports no logs or host measurements, and the demo only prints JSON.
- The Lounge shows hard-coded data.
- GraphQL lacks occurrence, log and host context queries, and diagnostics report unavailable.
- Workload tasks 8.5 to 8.7 are checked off without system runs, and investigation integration tests do not run in CI.
- Retention never deletes operation identities.
- Array or empty attributes reject whole records, and a NUL byte or a late timeout can cause endless retries or duplicates.
- Average durations above about 2.1 seconds return null, and host measurements from different hosts are mixed.
- The SDK memory measurement is process memory, the package does not build on Windows, the HTTP wrapper hides streaming and hijacking, and log groups are dropped.
- A negative cursor panics.
- No decision record covers who can read telemetry through the Lounge, GraphQL or live delivery.
- The repository has no license.
- The documented export deadline, message size limit, concurrency limit and retry delay are not enforced by the receiver.
- Ingestion ignores span error status and log severity number, stores no record attributes, and can overwrite a host name with an empty value.
