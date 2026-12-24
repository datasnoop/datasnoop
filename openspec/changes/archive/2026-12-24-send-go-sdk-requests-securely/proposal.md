# Proposal

## Why

Requests instrumented with the Go SDK are rejected by DataSnoop ingestion because their operations carry no server kind, and an `https` endpoint still sends the credential and telemetry in plaintext. Both defects must be fixed before the foundation is merged, and the repository must stop presenting the investigation flow as complete.

## What Changes

- Instrumented HTTP requests are emitted as server operations that ingestion accepts.
- An `https` endpoint uses TLS with the system trust store; only an `http` endpoint sends in plaintext.
- CI runs `go vet` on the Go modules.
- The README describes the current state and no longer points to the archived change.
- The roadmap records the gaps that remain for a follow-up change.

Non-goals:

- A server program, Lounge data wiring, SDK log or metric export, and the missing GraphQL queries.
- Custom certificate authorities, client certificates or a TLS option in the SDK configuration.
- Choosing a license.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `go-instrumentation`: adds requirements for server operations and for transport security that follows the endpoint scheme.

## Impact

- `sdk/go/http.go`, `sdk/go/bootstrap.go` and new SDK tests.
- **BREAKING** for a setup that used an `https` endpoint against a plaintext receiver: it must use `http`.
- `.github/workflows/ci.yml`, `README.md`, `docs/development/onboarding.md`, `docs/roadmap/current.md`.
