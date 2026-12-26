# Tasks

Complexity: hard - security dependency upgrades that touch transport and TLS libraries; the project rule requires hard for security behavior.

## 1. Baseline

- [x] 1.1 Read `AGENTS.md` and `docs/roadmap/current.md`, then list open Dependabot alerts and report any not covered by the proposal.
- [x] 1.2 Make a Go 1.26.4 toolchain available from a temporary directory; verify with `go version`.

## 2. Go modules

- [x] 2.1 In `sdk/go`, run `go get` for `google.golang.org/grpc@v1.83.2` and `go.opentelemetry.io/otel`, `otel/trace`, `otel/sdk` and `otel/exporters/otlp/otlptrace/otlptracegrpc` at v1.47.0, then `go mod tidy`; verify `GOWORK=off go vet ./... && GOWORK=off go test ./...` passes.
- [x] 2.2 In `apps/api`, run `go get google.golang.org/grpc@v1.83.2` and `go mod tidy`; verify `GOWORK=off go vet ./... && GOWORK=off go test ./...` passes.
- [x] 2.3 Verify with `GOWORK=off go list -m all` that each Go alert's package is patched or absent in the module its alert names.

## 3. Lounge

- [x] 3.1 In `apps/lounge`, run `npm update vite vitest source-map-js`; verify `package.json` is unchanged and `npm ls vite vitest @vitest/mocker source-map-js` shows patched versions.
- [x] 3.2 Run `npm ci`, `npm test`, `npm run build` and `npm run format:check`; all pass.

## 4. Verification and checkpoint

- [x] 4.1 Run `make quality` and `make build` from the repository root.
- [x] 4.2 Run `make integration-test`.
- [x] 4.3 Add a `docs/roadmap/current.md` log entry with the evidence, the advisories left open and the next step.
- [x] 4.4 Run `openspec validate resolve-dependency-security-alerts --strict`.
- [x] 4.5 After merge to `main`, confirm that GitHub reports no open alert from the proposal's set.
