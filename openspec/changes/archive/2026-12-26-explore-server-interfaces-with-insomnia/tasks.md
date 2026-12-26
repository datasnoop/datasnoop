# Tasks

Complexity: hard - touches how authenticated routes are registered and adds verification across HTTP, GraphQL and gRPC.

## 1. First vertical slice

- [x] 1.1 Create `tools/insomnia/datasnoop.yaml` with its environment, one trace export request and one `endpoints` query, and vendor the OTLP `.proto` files with their license. Verify by asking the user to import both into Insomnia and confirm that both requests succeed and the timestamp tag renders in the gRPC body.

## 2. Drift checks

- [x] 2.1 Declare the HTTP routes in one table used to build the mux, keeping token protection unchanged. Verify with tests that every route except health still returns 401 without the token.
- [x] 2.2 Add the static check in `apps/api/cmd/datasnoop` for routes, GraphQL fields and arguments, gRPC methods and bodies, and the `.proto` version. Verify that each kind of omission makes it fail with a message naming what is missing.
- [x] 2.3 Add the end-to-end replay of the collection against the built server, including the investigation journey and the rejected-token requests. Verify with `make e2e-test`.

## 3. Full coverage

- [x] 3.1 Add the remaining requests until both checks pass: log and metric exports, all GraphQL queries with pagination and filters, diagnostics, retention, health, and missing or wrong tokens.
- [x] 3.2 Add `make collection-check` to `quality-go` and classify `tools/insomnia/*` in `affected.sh` with a case in `affected_test.sh`. Verify with `bash .github/scripts/affected_test.sh`.
  The `Makefile` part is already done, with the user's approval. Do not edit `Makefile`; finish the `affected.sh` rule, its test case, and the table in `docs/development/git-workflow.md`.

## 4. Documentation and evidence

- [x] 4.1 Write `tools/insomnia/README.md` and link it from the onboarding guide, including how to update the collection when an interface changes.
- [x] 4.2 Run `make quality` and `openspec validate --all --strict`, ask the user to import the final collection and run the journey, and record the results in `docs/roadmap/current.md`.

## 5. Import fixes

- [x] 5.1 Make `datasnoop.yaml` importable: Insomnia 13.5 recognizes a v5 file only when it starts with `type: `, so move the leading comment below that line and make the static check fail otherwise. Verify with the check and a manual import.
