# Tasks

Complexity: normal - one plugin and DESIGN.md, with technical decisions already made in design.md.

Do not edit `apps/`, `sdk/`, `.github/`, `design/` or `docs/roadmap/current.md`. Record evidence here. Run plugin checks with `npm test && npm run typecheck` in `tools/figma-plugin`.

## 1. Pages and brand

- [x] 1.1 Change the page set to `01 · Design System` and `02 · Screens`, in non-overlapping sections, removing only an emptied page. Verify tests for a new file, for updating a three-page file (ids and user edits kept) and for a page holding the maintainer's content (kept).
- [x] 1.2 Inline the logo SVGs at build time and create them as vectors. Verify a test finds the logo in Dark and Light.

## 2. Components

- [x] 2.1 Describe health summary, app health row, pulse strip and change indicator in `DESIGN.md`. Verify `python3 design/tokens/check_tokens.py` passes.
- [x] 2.2 Build them as component sets with Theme, and update the side navigation items. Verify tests cover states, missing-data gaps and text and shape for each state.

## 3. Home screen

- [x] 3.1 Compose Home at 1440 px in Dark and Light from instances, with sample data. Verify tests find instances, bound colors and the sample label, and that a second run reports no changes.
- [x] 3.4 Draw the wordmark in `color.text.primary` and record the rule in `DESIGN.md`. Verify the smoke tests find every Home paint bound.
- [x] 3.2 Update the plugin README. Verify it lists the new pages and the screen.
- [ ] 3.3 The maintainer runs the plugin in Figma and reviews Home. Verify by their feedback or approval.

## Evidence

- Smoke tests on the mock: 43 tests pass, run in three shards (`SMOKE_SHARD=1/3` to `3/3`), each under `MemoryMax=1G` and a 60 s limit. `npm run typecheck` passes.
- `python3 design/tokens/check_tokens.py` passes (errors=0). `make architecture-check openspec-validate` passes. `make quality` was not run as a whole: Lounge dependencies are not installed here and it cannot finish under the cap. No Go or Lounge file changed.
- The full smoke run takes over a minute. An earlier apparent memory runaway was one test assertion comparing two different mock nodes with `strictEqual`; the plugin itself does not loop.
- 3.1 and 3.4: every paint on Home is bound to a variable, the wordmark to `color.text.primary`. All 47 smoke tests pass in the three capped shards, and `check_tokens.py` reports errors=0.
- Not verified in real Figma (3.3): vector drawing of the wordmark, section placement and overall appearance.
