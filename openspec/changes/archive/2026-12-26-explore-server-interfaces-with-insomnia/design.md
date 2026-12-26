# Design

## Context

See `proposal.md`. The server exposes `/graphql` and `/retention` behind the query token, `/health/live` and `/health/ready` without one, and three OTLP/gRPC `Export` methods behind `x-datasnoop-token`. It does not enable gRPC reflection. Routes are registered inline in `newHTTPHandler`, and `http.ServeMux` cannot list them.

An Insomnia v5 collection file stores a gRPC request with a method name and a `protoFileId`, but not the `.proto` text (checked in Insomnia's `insomnia-v5.ts`).

## Goals / Non-Goals

**Goals:** one importable file; drift detected by checks, not by review; no change in server behavior.

**Non-Goals:** generating the collection from code; running it inside Insomnia in CI.

## Decisions

### 1. Hand-written collection, verified by tests
`tools/insomnia/datasnoop.yaml` uses the v5 format (`collection.insomnia.rest/5.0`), with a base environment holding addresses, tokens, the query window, and the identifiers shared between ingestion and query requests.

Alternative: generate it from the schema and routes. Rejected: a generated file cannot invent meaningful example values, and the generator would need the same checks.

### 2. Vendor the OTLP definitions
`tools/insomnia/proto/` holds the upstream `opentelemetry-proto` files (Apache-2.0, license kept) for the version of `go.opentelemetry.io/proto/otlp` in use. A test records that version and fails when the module is upgraded without them. The user adds the directory in Insomnia once.

Alternative: enable gRPC reflection so Insomnia loads methods from the server. Rejected for now: it adds a new external interface to the server and needs its own authentication decision. Revisit if adding files by hand proves too awkward.

### 3. Two layers of verification
A static check in `apps/api/cmd/datasnoop`, needing no database, compares the collection with the live definitions:
- HTTP: a single route table used to build the mux, including the health routes;
- GraphQL: each document is validated against the handler's schema obtained by introspection, and every query field, argument, and reachable result field must be used;
- gRPC: `grpc.Server.GetServiceInfo()` lists the methods, and each body is decoded strictly into its request message.

An end-to-end test replays the collection in file order against the built server and checks the responses. This catches changes in validation or meaning that a schema comparison cannot.

Alternative: run `inso` in CI. Rejected: it adds a Node tool and does not document gRPC support.

### 4. Placeholders the replay understands
Requests use only environment variables and the `now` timestamp tag, which keeps telemetry inside retention. The replay resolves these two and fails on any other template, so the collection cannot depend on something the test does not exercise.

### 5. Always run the static check
The check reads files outside the Go module, which the test cache does not track, so a `make collection-check` target runs it with `-count=1` as part of `quality-go`. `tools/insomnia/*` is classified in `affected.sh` to select the Go and database checks.

## Risks / Trade-offs

- [Insomnia's import behavior is not covered by any check] → verify the import once by hand and record it as evidence.
- [Template tags may not render in gRPC bodies] → confirm during the first vertical slice; if not, document editing the timestamp.
- [The replay reimplements a small part of Insomnia] → limit it to the two placeholder kinds.
- [Resending the same identifiers after retention removed the data counts as a retransmission, a known gap] → identifiers are environment values the user can change.
- [The user-supplied `.proto` directory needs imports resolved by Insomnia] → keep the upstream directory layout and verify by hand.
