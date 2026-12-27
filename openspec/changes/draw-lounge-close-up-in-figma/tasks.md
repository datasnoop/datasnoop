# Tasks

Complexity: normal - one plugin and DESIGN.md, with the technical decisions already made in design.md.

Edit only `tools/figma-plugin/`, `DESIGN.md` and this change. Do not edit `apps/`, `design/`, `.github/` or `openspec/changes/apply-lounge-visual-identity`. If a token is missing, stop and ask.

**Never run the plugin tests without a memory and time cap; uncapped runs crashed this machine twice. Do not run `npm test`.** The whole suite does not finish in 60 s, so run it in shards. From `tools/figma-plugin`, after `node build.js`, for `i` in 1 to 6, one at a time:

`SMOKE_SHARD=$i/6 systemd-run --user --scope -q -p MemoryMax=1G -p MemorySwapMax=0 timeout -s KILL 60 node --max-old-space-size=512 test/smoke.js`

If a shard reaches the limit, use more shards, not a higher limit. Prefix `npm run typecheck` with the same `systemd-run` and `timeout`. "Capped tests" below means all shards pass. Compare mock nodes with `assert(a === b)`, never `assert.strictEqual`.

## 1. Time range and navigation

- [ ] 1.1 Add the `Current` axis to the side navigation, and the breadcrumb. Describe both in `DESIGN.md`, including that "Dashboards" means custom dashboards. Verify a test finds the right current item in each variant and that Home still uses `home`.
- [ ] 1.2 Add the custom range panel and the `open`, `applied` and `error` states of the time range, and describe them in `DESIGN.md`. Verify tests for the copy and fields of each state, for "Last hour" still selected in `open`, for the range label in `applied`, and for the error shape and text.

## 2. Timeline

- [ ] 2.1 Let the segment helpers take a bar width and add the timeline strips with the sample data. Verify tests for 60 bars per strip, heights on their scale, strips sitting on the bottom, 12 bars above the limit, requests adding up to 224, and an unchanged `Health/Pulse Strip`.
- [ ] 2.2 Build the timeline card with the shared axis, the incident line and the server context text, and describe strip and card in `DESIGN.md`. Verify tests that every strip starts at the same x, that the line lies between bars 48 and 49 and spans all six strips, and that the content fits the card width.

## 3. Incident and tables

- [ ] 3.1 Add the `app` context to the incident row. Verify tests that its age matches the chart, that its content fits, and that the `list` rows are unchanged.
- [ ] 3.2 Add the `open` cell, the secondary timestamp color, the column lists and the two row components, and update the Data table section of `DESIGN.md`. Verify tests that columns add up to the inner card width and that the Endpoint Overview pattern keeps its columns.

## 4. Close-up screen

- [ ] 4.1 Compose Close-up in Dark and Light as in `design.md`. In the tests, separate the Home screens from the Close-up screens so the Home checks still cover only Home. Verify tests for size, instances, bound colors of the right theme, copy, the sample label, table totals (224 requests, 18 errors), numbers equal to Home, and the display style only on page titles.
- [ ] 4.2 Add the Close-up pattern to `DESIGN.md` with the product rules from `design.md`, the page title exception in Typography, and the new uses of `text.code-large` and `chevron-right`. Update the plugin README (screens, components, what to check in Figma, shards). Verify `python3 design/tokens/check_tokens.py` reports errors=0.
- [ ] 4.3 Test updating a file built by commit `74bf744` (Home only). Verify Close-up is added, existing component ids and Home are kept, an edited layer is kept, there are no conflicts, and the next run reports up to date. The older upgrade tests must still pass.

## 5. Integration check

- [ ] 5.1 Run the capped tests, the capped typecheck, `check_tokens.py`, `make architecture-check openspec-validate` and `openspec validate draw-lounge-close-up-in-figma --strict`. Verify all pass, and record the results here. Say so if `make quality` could not run as a whole.

## Needs a person

- Run the plugin in Figma Desktop on the existing library file, apply every batch, and run it once more: it must say "Already up to date".
- Review Close-up in Dark and Light and the time range states against the approved mockup, and Home for unwanted changes. Check especially the height of the side navigation, the incident line across all strips, strips sitting on the bottom, the 18 px server values, and nothing cut off in tables or panel.
- Open and merge the pull request.
