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

## 4. Review feedback

Follow "Review decisions" in `design.md`. `design/tokens/build_tokens.py` and the files it generates may be edited for the display font and page-title style only. Never run the plugin tests uncapped, they have crashed this machine: from `tools/figma-plugin`, run `node build.js`, then for i in 1 to 6: `SMOKE_SHARD=$i/6 systemd-run --user --scope -q -p MemoryMax=1G -p MemorySwapMax=0 timeout -s KILL 60 node --max-old-space-size=512 test/smoke.js`. Prefix `npm run typecheck` with the same `systemd-run` and `timeout`. Do not run `npm test`.

- [x] 4.1 Add the display font token and page-title style and use it, with the title detail, on Home. Verify `check_tokens.py` passes and a test finds the style only on the title.
- [x] 4.2 Vendor the Lucide icons with their license and use them. Verify a test finds them in navigation and rows.
- [x] 4.3 Redraw the pulse strip and app row (scale, limit line, duration text, gaps, wider strip, mono names, current values, neutral borders). Verify tests for 60 minutes, gaps, the limit and the duration text.
- [x] 4.4 Update `DESIGN.md` (typography, title detail, icons, accent use, pulse strip, app row, font alternatives) and the plugin README. Verify `check_tokens.py` passes and the capped tests pass.

- [x] 4.5 Add the 18 px mono name style and 28 px mono number style to the tokens and use them on Home. `design/tokens/build_tokens.py` and its generated files may be edited for these and for 4.6. Verify `check_tokens.py` passes and a test finds the styles on names and numbers.
- [x] 4.6 Point `nav.bg` to `color.bg.surface`, bind the side navigation to it, and update `DESIGN.md` and the plugin README for 4.5 and 4.6. Verify `check_tokens.py` passes and the capped tests pass.

- [x] 4.7 Fix updates leaving replaced layers on Home: after updating a file built by the plugin at commit `b485e46`, the old `Health Summary`, `Incident danger`, `Incident warning` and `App checkout-api`, `App payments-worker`, `App catalog-api` instances remain in `Screens/Home/Dark` and `/Light` (seen in real Figma on 2026-12-26). Remove replaced plugin-placed layers the maintainer never edited, keep edited ones and report them. A file that already holds these leftovers, after later updates, must also be cleaned. Verify tests that update mock files built by `git show b485e46:` and by `b485e46` then `c49d7e3` sources and compare Home's layer tree with a fresh build, plus one with an edited old layer (kept). Run tests capped as described above.

- [x] 4.8 Make incident rows fit inside the bordered Incident List (in real Figma the 1152 px rows start after the 1 px border and overflow by 1 px on the right). Verify a test finds row and divider widths within the list's inner width, and that updating a file built by commit `9f98a42` applies the new width without conflicts. Run tests capped, in six shards.

## Workflow follow-up

- The maintainer runs the plugin in Figma and reviews Home; the verdict is recorded at archive.

## Evidence

- Smoke tests on the mock: 43 tests pass, run in three shards (`SMOKE_SHARD=1/3` to `3/3`), each under `MemoryMax=1G` and a 60 s limit. `npm run typecheck` passes.
- `python3 design/tokens/check_tokens.py` passes (errors=0). `make architecture-check openspec-validate` passes. `make quality` was not run as a whole: Lounge dependencies are not installed here and it cannot finish under the cap. No Go or Lounge file changed.
- The full smoke run takes over a minute. An earlier apparent memory runaway was one test assertion comparing two different mock nodes with `strictEqual`; the plugin itself does not loop.
- 3.1 and 3.4: every paint on Home is bound to a variable, the wordmark to `color.text.primary`. All 47 smoke tests pass in the three capped shards, and `check_tokens.py` reports errors=0.
- Not verified in real Figma (3.3): vector drawing of the wordmark, section placement and overall appearance.
- 4.1 to 4.4: all 53 smoke tests pass in the three capped shards (each run includes the two shared setup tests), `npm run typecheck` passes under the cap, `check_tokens.py` reports errors=0 and `make architecture-check openspec-validate` passes. The page-title style appears on the two Home titles; the only other use is its specimen in the foundations type scale. `make quality` was not run as a whole, and no Go or Lounge file changed.
- Upgrade from the previously committed plugin, run on the mock: no conflicts, and a second run reports up to date. This needed a fix for a preview crash on layers redrawn as another type.
- The generated Home tree was rendered in a headless browser and compared with the approved mockup. This is an approximation, not Figma.
- Differences from the mockup: application names use `text.code` (13 px) and numbers `text.metric` (24 px) because no larger mono styles exist; the current navigation item keeps its indicator bar (`DESIGN.md` requires a non-color cue); the pulse strip is wider, as `design.md` asks.
- Open: the side navigation binds `color.bg.surface`, but the `nav.bg` component token still says `color.bg.canvas`. Changing it needs the maintainer's approval.
- Not verified in real Figma (3.3): the appearance of 4.1 to 4.3, icon centering and the pinned track and limit line.
- 4.5 and 4.6: `text.code-large` (18 / 24) names applications in incident and health rows, and `text.metric-large` (28 / 36) shows the health row numbers; health summary counts stay `text.metric`. `nav.bg` points to `color.bg.surface`, and the side navigation and its unselected items bind it. This resolves the type size difference and the open `nav.bg` question above.
- All 53 smoke tests pass in the three capped shards, `npm run typecheck` passes under the cap, `check_tokens.py` reports errors=0 and `make quality` passes as a whole.
- Upgrade from the committed plugin, run on the mock: add 7, update 51, no conflicts, and the next run reports up to date.
- Not verified in real Figma (3.3): how the larger mono styles fit the rows.
- 4.7 cause: a placed instance inherits its component's plugin record, so values that followed a changed component looked like hand edits. This kept the old layers on Home and the old `Numbers` metrics in the failing and healthy row variants. An instance value now counts as edited only if it differs both from the record and from its component; sizing modes are ignored because resizing sets them.
- 4.7 checks: the mock now models the inherited plugin data, component changes reaching instances and resizing fixing the sizing modes. Upgrade tests start from `b485e46`, from `b485e46` then `c49d7e3`, and from those then `55831b4`, and compare Home and every component variant with a fresh build. They also cover the 12 instances deleted by hand (no errors, not recreated) and edited old layers (kept and reported). All 54 smoke tests pass in six capped shards (`SMOKE_SHARD=1/6` to `6/6`, each run includes the two shared setup tests; three shards no longer fit the 60 s limit), `npm run typecheck` passes under the cap, `check_tokens.py` reports errors=0 and `make quality` passes.
- 4.7 limit: as before, a hand change to a paint or shape on a layer inside an instance is not detected, so it does not keep an obsolete instance.
- Not verified in real Figma (3.3): that the next run removes the old row metrics and that the pulse strip fits the screen.
- 4.8: incident rows and dividers are 1150 px wide, inside the list's 1 px border, and the message column is 592 px so the row content fits. All 55 smoke tests pass in six capped shards, `npm run typecheck` passes under the cap and `make quality` passes. Updating a file built by `9f98a42` on the mock gives no conflicts, and the next run reports up to date. Not verified in real Figma (3.3): the row fit.
