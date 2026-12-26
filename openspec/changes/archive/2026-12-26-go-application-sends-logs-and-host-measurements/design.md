## Context

See `proposal.md`. Today `sdk/go` exports spans with the OpenTelemetry trace SDK and an OTLP/gRPC exporter. `Slog` hands records to a caller-supplied function, `HostCollector` returns values that nothing sends, and `Buffer` is not connected to either. The resource carries only `service.name`.

The receiver already accepts logs and gauges. It requires `host.id` or `host.name` and `datasnoop.source.role=monitored-service` for measurements, rejects a whole record for an empty, oversized or non-scalar attribute, and allows 64 attributes, 4 KiB values and 16 KiB log bodies.

## Goals / Non-Goals

**Goals:** one bootstrap for three signals; bounded memory and shutdown; no change to the server contract.

**Non-Goals:** disk persistence of unsent telemetry; custom application metrics; sampling.

## Decisions

### 1. Use the OpenTelemetry log and metric SDKs with OTLP/gRPC exporters
They match the trace path and ADR 0002, and provide batching, retry with backoff and server retry delays. The log packages are pre-1.0, so no OpenTelemetry type appears in the public API.

Alternative: call the OTLP protobuf services through the existing `Buffer`. It adds no dependency, but the SDK would own batching, backoff and retry classification.

### 2. Public surface stays product-shaped
`Client.LogHandler(next slog.Handler) slog.Handler` replaces `Slog`. Host collection starts inside `Bootstrap`. `Client.Stats()` returns dropped counts for operations, logs and measurements. `Config` gains no field.

Alternative: `Bootstrap` replaces `slog.Default`. Rejected: it changes application behavior that the developer did not ask for.

### 3. One resource for all providers
`service.name`, `host.id`, `host.name` and `datasnoop.source.role=monitored-service`, built once. Both host values are the hostname. `Bootstrap` refuses a service name that ingestion would reject. The providers also read `OTEL_RESOURCE_ATTRIBUTES`, which can name the environment but not replace these four values.

Alternative: read `/etc/machine-id`. Rejected for now: it is absent in common minimal containers and cloned images can share it.

### 4. Count drops with bounded admission
The batch processors discard silently when full. A thin processor admits at most a fixed number of pending records, counts the refused ones, and forwards the rest to a batch processor whose queue is at least that large. An exporter wrapper releases them and counts those whose export failed. This replaces `Buffer`. Failed measurement exports are counted by the same exporter wrapper. The exporters report a partial success as an error, so a gRPC interceptor reads the rejected count from each response, and the wrapper counts a whole batch only when no response was accepted.

Admission also has a budget of 16 MiB for queued logs, because 2048 records at the ingestion limits would hold about 550 MB. Text is copied when it is adapted, so a queued record never keeps the application's larger original alive. Routes and methods are cut to the ingestion limits for the same reason.

A record counts once: rejected records are added when their export finishes, and records still pending when shutdown gives up count as dropped even if the backend later accepts them.

The log wrapper also splits a batch so that each message stays below the 4 MiB limit of ingestion, which would otherwise refuse the whole batch.

### 5. Adapt logs at the handler boundary
Flatten groups into dotted keys; omit empty values; replace an empty message with `(empty message)`; replace NUL characters; format other values as described below; truncate message and values at byte limits on a valid UTF-8 boundary; keep the first attributes up to the limit minus one. When content is removed, add `datasnoop.truncated=true`. The downstream handler receives the original record. Severity text is one of the four standard `slog` level names, because the query API filters by exact text; a custom level such as `ERROR+4` is sent as `ERROR` with the original in `datasnoop.level`.

Values of other types use the first form they define: text marshaler, JSON marshaler, error, string method, then JSON. JSON honors field tags, which `fmt` does not. A failure or panic is exported as a note, as the `slog` handlers do, never as the raw value.

Alternative: ask the downstream handler for its output. Rejected: its format is unknown and it may be absent. Redaction configured only on that handler, such as `ReplaceAttr`, therefore does not reach the export; document it and recommend `slog.LogValuer`.

### 6. Read host resources from the kernel
CPU from `/proc/stat` deltas over at least one second, primed at bootstrap, because the kernel counts in steps of about 10 ms and a shorter interval gives noise; memory from `MemTotal` and `MemAvailable` in `/proc/meminfo`; filesystem from `statfs("/")`. Collect every 15 seconds and once during shutdown, which gives several points inside the five-minute context window. Linux readers sit behind a build constraint; other systems report nothing.

### 7. The demonstration is the end-to-end probe
`cmd/single-service-demo` serves an instrumented handler, sends it a successful and two failing requests, waits long enough for one CPU delta and shuts down. It reads endpoint and token from the environment. The end-to-end tests build and run it against the server, then query the result.

### 8. Shut down the processors and keep admission alive
`Shutdown` stops the batch processors, not the trace and log providers. A stopped provider ignores records before admission sees them, so they would be lost uncounted. Closed admission refuses and counts them.

Exports run under a client lifetime context that keeps the deadline of each export but not its cancellation. The periodic reader cancels an export in progress when it shuts down, which would report delivered measurements as dropped. The lifetime ends when the flush finishes or its deadline passes, which stops the remaining work.

`Shutdown` reports only the outcome of its own flush. Earlier losses are in `Client.Stats()`; an error for a record lost days before would hide whether the flush worked.

## Risks / Trade-offs

- [Export errors reported through `log` reach the SDK handler when the application sets it as the `slog` default, feeding itself] → route SDK diagnostics to standard error directly and cover it with a test against an unavailable backend.
- [Inside a container, `/proc` describes the machine while the hostname is the container ID, and a redeploy creates a new host] → document it; a stable host setting can follow.
- [A type may hide a nested value only through its string method, which JSON does not call] → document `slog.LogValuer` as the reliable way to redact.
- [Logging without the request context loses correlation] → document `InfoContext` and `ErrorContext`.
- [An unavailable backend makes shutdown use its whole deadline for three signals] → shut the signals down concurrently under the one caller deadline.
