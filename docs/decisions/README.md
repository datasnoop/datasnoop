# Decision Register

ADRs preserve structural decisions and their rationale. Specs remain the normative source for system behavior.

| ADR | Decision | State |
|---|---|---|
| [0001](0001-otlp-as-ingestion-contract.md) | OTLP as the external contract | Accepted |
| [0002](0002-go-sdk-as-reference-sdk.md) | Go SDK as the reference implementation | Accepted |
| [0003](0003-single-service-first.md) | Single-service investigation first | Accepted |
| [0004](0004-hide-opentelemetry-behind-product-ux.md) | OpenTelemetry hidden behind the default UX | Accepted |
| [0005](0005-capability-oriented-modular-monolith.md) | Capability-oriented modular monolith | Accepted |
| [0006](0006-at-least-once-telemetry-delivery.md) | At-least-once telemetry delivery | Accepted |
| [0007](0007-risk-based-test-strategy.md) | Risk-based test strategy | Accepted |
| [0008](0008-shared-token-for-telemetry-reads.md) | Shared token for telemetry reads | Accepted |

When replacing a decision, create a new ADR and mark the previous one as superseded; do not rewrite history.
