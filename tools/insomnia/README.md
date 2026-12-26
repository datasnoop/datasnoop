# Insomnia request collection

`datasnoop.yaml` holds ready-made requests for every external interface of the
server: telemetry ingestion over OTLP/gRPC, the investigation queries, retention
and the health checks. It works with a server started as described in
[Run the server](../../README.md#run-the-server), without changing any value.

## Import

1. In Insomnia, import `tools/insomnia/datasnoop.yaml`.
2. Open **Send telemetry > Send operations**, open its proto file selection, and
   choose **Add Directory**. Select `tools/insomnia/proto`, not a folder inside
   it, because the files import each other by path.
3. In each gRPC request, select its file and then the `Export` method. Insomnia
   does not store the file with the collection, and it clears the method when you
   select a file.

| Requests | File |
| --- | --- |
| Send operations, and the two rejected ones | `trace_service.proto` |
| Send logs | `logs_service.proto` |
| Send host measurements | `metrics_service.proto` |

## Follow an incident

1. Send the three requests in **Send telemetry** within five minutes of each
   other. Each response reports zero rejected records.
2. Send the requests in **Investigate** from top to bottom. They list the failing
   endpoint and its errors, then open one failed operation with its logs and host
   measurements.
3. **Operate** shows what the server accepted, its retention and its health.
4. The server refuses every request in **Rejected credentials** with HTTP 401 or
   gRPC `UNAUTHENTICATED`.

Sending the operations again does not add them again, because the server
recognizes their identifiers. This also applies after retention removed them. To
start a new incident, replace `trace_id` and `trace_id_base64` in the environment
with the two lines that this prints:

```bash
id="$(openssl rand -hex 16)"; echo "$id"; printf %s "$id" | xxd -r -p | base64
```

## Use another server

Change `http_url`, `grpc_url`, `ingestion_token` and `query_token` in the
environment. With TLS, use `https://` and `grpcs://` addresses. Do not commit real
tokens, and do not send the example telemetry to a production installation.

## Update the collection

Change `datasnoop.yaml` in the same pull request as the interface. Edit the file
by hand: an export from Insomnia adds local details to it. These checks compare
it with the server:

```bash
make collection-check   # names each interface without a request, and each outdated request
make e2e-test           # sends every request to a real server
```

- Every route, query field, argument, result field and gRPC method needs a request
  outside **Rejected credentials**.
- Keep `type:` on the first line, with comments below it. Otherwise Insomnia does
  not recognize the file.
- Give each request a `meta.id` of its own and a `meta.sortKey` greater than the
  one before it.
- In a gRPC body, use the field names of the `.proto` files, such as
  `severity_text`. Insomnia drops names that it does not know without an error.
  Identifiers are Base64.
- Use only environment values, such as `{{ _.service }}`, and the timestamp tag
  `{% now 'millis', '' %}`. The checks do not support other templates.

When `go.opentelemetry.io/proto/otlp` is upgraded, copy the same files again from
the [opentelemetry-proto](https://github.com/open-telemetry/opentelemetry-proto)
tag with that version, along with its `LICENSE`, and write the version to
`proto/VERSION`.
