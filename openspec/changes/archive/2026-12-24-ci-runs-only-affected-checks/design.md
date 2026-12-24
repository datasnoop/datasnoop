# Design

## Context

`.github/workflows/ci.yml` has a `commitlint` job and one `verify` job that runs on every pull request and push to `main`. See `proposal.md` for motivation.

- `make quality` runs `go test` (`unit-test`), a subset of it (`contract-test`), the same tests with `-race`, and again through `fuzz-seed-test` if a fuzz corpus directory appears.
- `system-smoke` calls `verify-persistence.sh`, which the workflow then runs again as its own step.
- `verify-race.sh` exits 0 without a C compiler. Integration tests skip without `DATASNOOP_TEST_DATABASE_URL`, and the investigation ones are never given it.
- `check_tokens.py` also reads `DESIGN.md`. The Figma plugin build reads `design/tokens/`. The Lounge reads neither today.
- The repository allows only squash merges, with the pull request title as the commit title.
- `main` has no branch protection or ruleset.

## Goals / Non-Goals

**Goals:** the requirements in `specs/continuous-integration/`, with the same commands locally and in CI.

**Non-Goals:** see the proposal. Also no self-hosted runners and no new build system.

## Decisions

### Classify inside one workflow, not with `paths:` triggers

A `changes` job computes the affected areas and other jobs use `if:`. A workflow skipped by `paths:` reports nothing, which would leave a future required check pending forever.

### A small repository script, not a third-party filter action

`.github/scripts/affected.sh` takes a list of changed paths and prints one boolean per area, with a test script beside it that runs in the `changes` job. `dorny/paths-filter` would be shorter, but its filters cannot be tested locally, unmatched paths need extra work to fail open, and it adds a third-party dependency.

For pull requests, the paths come from a diff between the merge base and the head, with rename detection off so both old and new paths are classified. A push to `main` selects every area without diffing.

| Changed path | Areas |
|---|---|
| `apps/api/**`, `sdk/go/**`, `go.work*` | go, database |
| `infra/**` | database |
| `apps/lounge/**` | lounge |
| `tools/figma-plugin/**` | figma |
| `design/tokens/**` | design, figma |
| `DESIGN.md` | design |
| `openspec/**` | specs |
| `docs/**`, root `*.md` except `DESIGN.md`, `design/logo/**`, `.claude/**`, `.agent/**`, `.agents/**`, `.gemini/**`, `.opencode/**`, `.github/ISSUE_TEMPLATE/**`, `.github/pull_request_template.md`, `commitlint.config.mjs` | none |
| anything else, including `Makefile`, `scripts/**`, `.github/workflows/**`, `.github/scripts/**`, `.gitignore` | all |

More specific rows win. Markdown inside an area directory follows that directory's row.

### Jobs

`changes`, `commitlint`, `go` (format, vet, architecture, tests with race), `database` (migrations, query plans, integration suites), `lounge` (format, test, build), `design` (token check, drift check, Figma test and typecheck), `specs` (OpenSpec validation), and `result`.

The `design` job serves both the design and figma areas; each step is conditional on its area. `result` runs with `if: always()`, needs all other jobs, and fails if `changes` did not succeed or any job failed or was cancelled. Each job installs only its own toolchain and has a timeout.

Splitting adds setup time per job but lets areas run in parallel. One job with conditional steps was rejected because every run would still set up every toolchain it might need, and failures would be harder to locate.

### One execution per suite

- CI runs `go test -race` once. It drops the separate unit, contract, and fuzz-seed invocations, which are subsets. Fuzz seeds added with `f.Add` run as part of `go test`.
- `verify-fuzz-seeds.sh` and its misleading "empty project" message are removed; `fuzz-seed-test` stays as a `go test -run '^Fuzz'` target.
- `quality` no longer depends on `system-smoke` separately from the database target; `system-smoke` stays callable.
- Database suites are discovered from `*_integration_test.go` files, run package by package against a fresh database, and fail on any `SKIP`. This brings in the investigation tests and prevents a new suite from being forgotten.

### Makefile targets per area

`quality-go`, `quality-lounge`, `quality-design`, `database-verify`, and `openspec-validate`. `make quality` aggregates them. Without a C compiler, the Go target runs tests without `-race` locally and fails when `CI=true`.

### Pull request title in its own workflow

`pr-title.yml` runs on `opened`, `edited`, `reopened`, and `synchronize`, so a title edit does not rerun the whole pipeline. It lints `<title> (#<number>)`, the header GitHub will record, with the existing `commitlint.config.mjs`. The title is passed through an environment variable, never interpolated into a shell command. Branch commit linting stays.

### Concurrency

Cancel superseded runs only for pull requests. Runs on `main` use a group per commit.

## Risks / Trade-offs

- [A wrong path mapping skips a needed check] → unknown paths run everything, classification is tested, and `main` always runs everything.
- [Investigation integration tests may fail on first execution; they were not run while planning because no Go toolchain was found locally] → report the failure and decide with the maintainer; do not weaken or skip the test.
- [Without branch protection, the aggregate result does not block a merge] → accepted non-goal, recorded as an opportunity.
- [`Makefile` and `scripts/` are protected acceptance checks, so a routed `spec-apply` run would be marked failed for editing them] → the maintainer chooses before apply: narrow the `Acceptance checks` line for this change, or implement without routing.

## Migration Plan

Ship in one pull request. It changes workflow and script paths, so it runs every check by construction. Roll back by reverting the merge commit; no data or external setting changes.
