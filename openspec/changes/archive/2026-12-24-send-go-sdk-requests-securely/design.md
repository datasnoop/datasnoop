# Design

## Context

`sdk/go/http.go` starts spans without a kind, so they are internal; ingestion accepts only server spans. `sdk/go/bootstrap.go` validates both schemes, discards the scheme and always disables transport security. The OTLP contract already expects TLS in production.

## Goals / Non-Goals

**Goals:**
- Fix both defects with tests that fail without the fix.

**Non-Goals:**
- Any change to the OTLP contract, the normalized domain model or persistence.

## Decisions

- **Derive transport security from the URL scheme.** `https` uses the exporter's TLS credentials with system roots; `http` disables them. Alternative: a configuration flag, rejected because the scheme already states the intent.
- **Test transport at the socket.** A local listener records the first bytes: a TLS handshake record for `https`, the HTTP/2 preface for `http`. Alternative: inspect exporter options, rejected because it does not prove behavior.
- **`go vet` is a CI step, not a Makefile target.** The `Makefile` is a protected acceptance check in this repository's routing setup.

## Risks / Trade-offs

- [A private certificate authority is not trusted] → Trust it in the system store; configuration is a follow-up if users need it.
- [Ambient `OTEL_EXPORTER_OTLP_*` variables change transport] → Options set in code take precedence; set them explicitly for both schemes.
