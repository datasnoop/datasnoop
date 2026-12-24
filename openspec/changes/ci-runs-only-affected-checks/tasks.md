# Tasks

Complexity: hard - CI design across workflows, scripts and Makefile, where a wrong filter silently skips verification

## 1. Verification targets

- [x] 1.1 Make the Go checks run each test once (race when a compiler exists, failure without one when `CI=true`), remove `verify-fuzz-seeds.sh`, and add `quality-go`; verify that `make quality-go` runs `go test` once and that `CI=true` with no compiler exits non-zero
- [x] 1.2 Discover and run every `*_integration_test.go` package against a fresh database, failing on any skipped test, and add `database-verify`; verify that `make database-verify` passes, runs the investigation tests, and fails when the database URL is withheld
- [x] 1.3 Add `quality-lounge` and `quality-design` (token check, token drift check, Figma plugin test and typecheck); verify both pass and that hand-editing a generated token file makes `quality-design` fail
- [x] 1.4 Recompose `make quality` from the per-area targets without repeating suites; verify with `make quality` that each suite appears once
- [x] 1.5 Update `README.md` and `docs/development/layout.md` for the new targets and local prerequisites; verify every documented command exists and runs

## 2. Selective pipeline

- [x] 2.1 Add `.github/scripts/affected.sh` implementing the design's path table, with a test script covering each row, renames, unknown paths, and an empty change list; verify the test script passes
- [x] 2.2 Rewrite `ci.yml` with the `changes`, per-area, and `result` jobs, full selection on `main`, per-job toolchains and timeouts, Go caching keyed on both `go.sum` files, and pull-request-only cancellation; verify with `actionlint`
- [x] 2.3 Add `pr-title.yml`; verify that a valid title passes, and that an invalid title and a title containing shell metacharacters fail without executing anything
- [x] 2.4 Document area selection, the aggregate result, and title validation in `docs/development/git-workflow.md`; verify it matches the workflows

## 3. Integration checks and records

- [x] 3.1 Record branch protection and supply chain hardening in `docs/roadmap/opportunities.md` with motivation, reason for deferral, dependencies, and resumption trigger; verify both entries have all four
- [x] 3.2 On the pull request for this change (after the maintainer authorizes the push), confirm every job runs and `result` succeeds; record the run link and per-job durations in `docs/roadmap/current.md`
- [x] 3.3 Verify selection on real runs: a documentation-only and a Lounge-only change based on this branch run only the expected jobs, and a deliberately failing check makes `result` fail; record the evidence in `docs/roadmap/current.md`
- [x] 3.4 Run `openspec validate ci-runs-only-affected-checks --strict` and `make openspec-validate`; verify both pass

## Workflow follow-up

- After merge, confirm the push to `main` ran every job.
- Archive the change after the maintainer's verdict.
