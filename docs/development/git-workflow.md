# Git Workflow

DataSnoop uses a simple mainline workflow. `main` is the integration branch and
all changes reach it through short-lived branches and pull requests.

## Branches

Use one of these prefixes followed by a concise, kebab-case outcome:

- `feat/` for user-visible capabilities;
- `fix/` for defect corrections;
- `chore/` for maintenance;
- `docs/` for documentation-only changes;
- `refactor/` for behavior-preserving structural changes;
- `test/` for test-only changes;
- `ci/` for automation changes; and
- `codex/` for branches created by Codex.

Do not create `develop`, `release/*`, or `hotfix/*` branches. Urgent fixes use
a short-lived `fix/` branch and follow the same pull-request checks.

## Commits

Use Conventional Commits:

```text
<type>(<optional scope>): <imperative summary>
```

Examples:

```text
feat(api): add authenticated OTLP receiver
fix(persistence): preserve transaction rollback outcome
docs(workflow): document branch conventions
ci: verify database migrations in pull requests
```

Use a type that describes the intent, keep the summary concise, and write all
commit messages in English.

## Pull requests

Open a pull request from a short-lived branch to `main`. Before requesting
review, run the relevant checks locally. A pull request may merge only after its
required CI checks pass and its review policy is satisfied.

### Title

Pull requests are squash-merged, and the title becomes the commit message on
`main`. The `Pull request title` workflow therefore validates
`<title> (#<number>)` as a Conventional Commit whenever the pull request is
opened, reopened, updated, or edited. The 100-character limit includes the
number. Titles such as `Merge ...` or `Revert ...` are rejected; use a type, for
example `revert: ...`.

### Checks

The `CI` workflow compares the pull request with its merge base and runs only the
jobs of the affected areas. Commit messages are always checked.

| Changed path | Jobs |
|---|---|
| `apps/api/`, `sdk/go/`, `tools/insomnia/`, `go.work*` | Go, Database |
| `infra/` | Database |
| `apps/lounge/` | Lounge |
| `design/tokens/` | Design tokens and Figma plugin |
| `DESIGN.md` | Design tokens and Figma plugin, token steps only |
| `tools/figma-plugin/` | Design tokens and Figma plugin, plugin steps only |
| `openspec/` | Specifications |
| `docs/`, other root Markdown files, `design/logo/`, agent tool folders, issue and pull request templates, `commitlint.config.mjs` | none |
| anything else, including `Makefile`, `scripts/`, and workflows | all |

The rules live in `.github/scripts/affected.sh`. When you add a top-level area,
or make a check read files outside its own folder, update the rules and
`.github/scripts/affected_test.sh` together. Until then, unknown paths run every
job.

The `CI result` job reports the whole run. It succeeds only when every selected
job succeeded and every other job was skipped. A newer push to a pull request
cancels the previous run. Every commit on `main` runs all jobs to completion.

[Project layout](layout.md#baseline-commands) lists the commands to run the same
checks locally.
