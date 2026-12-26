# ADR 0008: Shared Token for Telemetry Reads

## Status

Accepted

## Context

Telemetry can contain sensitive values such as request details, log messages and record attributes. The ingestion credential is distributed to every instrumented application, so it cannot also decide who reads the collected data. The first server program exposes queries over HTTP before DataSnoop has user accounts, and its audience is one developer or a small team operating a single node.

## Decision

Require one operator-configured query token on every HTTP read of telemetry or platform policy, sent as `Authorization: Bearer <token>` and compared in constant time.

The query token and the ingestion token are separate credentials. The server refuses to start when either is missing or when both have the same value. The ingestion token never grants reads, and the query token never grants ingestion.

Liveness and readiness checks need no token, and return neither telemetry nor configuration details.

Both listeners bind to the loopback interface by default. A non-loopback address requires TLS or an explicit plaintext allowance, which exists for a TLS-terminating proxy or a private container network. Tokens and attribute values are never written to logs or error messages.

## Consequences

**Positive:** a leaked application credential does not expose collected telemetry; a default installation is unreachable from other machines; API clients need only one header and no login flow.

**Negative:** everyone with the query token can read all services and environments; individual access cannot be audited or revoked; rotating the token requires a restart and updating every client.

## Alternatives considered

- Reuse the ingestion token for reads: one less value to configure, but every instrumented application could read all telemetry.
- Rely on the loopback default without a read credential: any local process could read telemetry, and exposing the port later would silently remove the only protection.
- User accounts and sessions: provide attribution and individual revocation, but require identity storage and a login experience that the first API journey does not need.
- Delegate authentication to a reverse proxy: adds infrastructure to the default installation and leaves direct access unprotected.

## Follow-ups

- Replace or complement the shared token with user access when the Lounge reads real data, or when an installation needs per-user attribution, revocation or restricted services.
- Define how browser clients authenticate live delivery before exposing it; the browser `EventSource` interface cannot set an `Authorization` header.
