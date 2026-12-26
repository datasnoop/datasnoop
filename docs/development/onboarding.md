# Onboarding DataSnoop

## One-shot Go path

[Start the server and its database](../../README.md#run-the-server), then configure the Go SDK with service identity, endpoint, and credential. No manual provider or Collector configuration is required.

```go
client, err := datasnoop.Bootstrap(ctx, datasnoop.Config{
    ServiceName: "checkout",
    Endpoint: "http://localhost:4317",
    Token: "replace-me",
})
if err != nil {
    return err
}
defer func() {
    shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    _ = client.Shutdown(shutdownContext)
}()

logger := slog.New(client.LogHandler(slog.NewTextHandler(os.Stderr, nil)))
handler := datasnoop.HTTP(mux, route) // route returns the normalized route of a request
```

The endpoint scheme decides how the credential and telemetry travel:

- `https` uses TLS and verifies the server certificate against the system trust store. If the handshake or verification fails, the export fails; the SDK never falls back to plaintext. To use a private certificate authority, add it to the system trust store.
- `http` sends the credential and telemetry in plaintext. Use it only for local development or on a trusted network.

`OTEL_EXPORTER_OTLP_*` environment variables do not change this behavior.

### What is sent

- **Operations:** each request served by the `datasnoop.HTTP` handler.
- **Logs:** records written through `client.LogHandler`, which also passes them unchanged to the handler you give it. Log with the request context, as in `logger.ErrorContext(request.Context(), ...)`, or the record is not correlated with its operation. The query API returns logs only with their operation, so other records are stored but not listed.
- **Host measurements:** CPU, memory, and filesystem of the whole host, every 15 seconds and at shutdown, on Linux. CPU needs at least one second since its last measurement. Nothing else is needed after `Bootstrap`. Other systems send operations and logs.

The hostname identifies the host. In a container the measurements describe the machine while the hostname is the container identifier, so a redeployment appears as a new host.

Telemetry uses the environment `default`. To name another, set the standard variable `OTEL_RESOURCE_ATTRIBUTES=deployment.environment.name=staging` before the application starts. It cannot replace the service or host.

Filter logs by the severities `DEBUG`, `INFO`, `WARN`, and `ERROR`. A custom level is sent as the standard level below it, with the original in the attribute `datasnoop.level`: `ERROR+4` is found under `ERROR`.

### Limits and failures

The application is never blocked. Up to 2048 operations and 2048 logs, with at most 16 MiB of log content, wait for delivery. `client.Stats()` counts the records dropped by these limits, by failed exports, by rejection, and after shutdown.

`Shutdown` sends what is queued and returns an error when that did not finish in time or lost a record. It does not report records lost earlier, so check `client.Stats()` as well. When its deadline passes it stops delivery, and records whose delivery was not confirmed count as dropped. Delivery errors are printed to standard error: `Bootstrap` sets the OpenTelemetry error handler so that they do not become exported logs.

A log record beyond the ingestion limits is shortened instead of rejected: groups become dotted keys, empty values are omitted, and long messages, values, and attribute lists are cut and marked with `datasnoop.truncated`. Your local log output is not changed.

### Sensitive values in logs

Logs leave your application, so redact values where they are defined. The SDK exports the form a type defines for itself: `slog.LogValuer`, then its text, JSON, or string method. Other values are exported as JSON, which honors field tags such as `json:"-"`. Prefer `slog.LogValuer`: a value nested in a structure is exported as JSON, which does not call its `String` method.

Redaction configured on your own handler, such as `ReplaceAttr` in `slog.HandlerOptions`, changes only your local output, not what is sent to DataSnoop.

With the server running, `DATASNOOP_INGESTION_TOKEN=local-ingestion-token go run ./sdk/go/cmd/single-service-demo` sends a sample incident.

## Advanced direct-OTLP path

Any standard OTLP/gRPC exporter can send the supported logs, server operations, and host gauges directly to the endpoint. Set one `x-datasnoop-token` metadata value and use the documented resource attributes (`service.name`, optional deployment environment, and host identity). The receiver validates records individually and reports partial success for mixed batches.

The direct path does not require the DataSnoop Go SDK or an OpenTelemetry Collector. Use the correlated trace fixture and the direct-client contract test as a reference for the accepted subset.

## Explore the server with Insomnia

The [Insomnia request collection](../../tools/insomnia/README.md) sends an example incident to a local server and queries it. It covers every external interface, and its guide explains how to update it when an interface changes.
