# Tasks

Complexity: hard - design judgment across identity, tokens, documentation and Figma.

## 1. Logo (subagent A)

- [x] 1.1 Create three distinct black-first SVG concepts in `design/logo/`; verify each passes the skill's SVG audit
- [x] 1.2 Render 16 px, one-color, inverted and squint tests; verify a sheet exists for every concept
- [x] 1.3 Write `design/logo/README.md` comparing the concepts, without choosing or exporting a final kit
- [x] 1.4 Refine the chosen solid eye-D (wordmark and small mark) and export the logo kit to `design/logo/final/`; verify SVG audit and 16 px renders

## 2. Identity, tokens and DESIGN.md (subagent B)

- [x] 2.1 Define palette and type scale; verify contrast and color vision audits pass for both themes
- [x] 2.2 Generate the three token layers and `tokens.css` in `design/tokens/`; verify `check_tokens.py` exits zero
- [x] 2.3 Write `DESIGN.md` with foundations, component catalog, token usage and Do / Don't; verify cited values match the tokens

## 3. Figma library (subagent C, local Figma plugin, run by the maintainer)

- [x] 3.1 Build `01 · Foundations` from the tokens; verify names and values match
- [x] 3.2 Build `02 · Components` with real components and variants; verify via a component listing
- [x] 3.3 Build `03 · Patterns & Overview` with filter bar, log row, endpoint row and metric card; verify with an exported image
- [x] 3.4 Audit layer names, Auto Layout and overlaps; verify no violations remain

## 4. Audit

- [ ] 4.1 Review deliverables against the specs; verify `openspec validate design-system-v1 --strict` and `make openspec-validate` pass
- [x] 4.2 Record results and pending approvals in `docs/roadmap/current.md`

## Workflow follow-up

- Archive the change after the maintainer's verdict.

## 5. Visual review

- [x] 5.1 Apply the review decisions to tokens and `DESIGN.md`: focus ring by status, tinted buttons on status surfaces, accent labels for selected items; check with `check_tokens.py`
- [x] 5.2 Add the `Theme` property to every component in the plugin; check with its tests and a simulated update of the current library
- [x] 5.3 Move the plugin to `tools/figma-plugin/` with relative token paths; check its tests from there
- [x] 5.4 Run the plugin in Figma and verify both themes; a second run reports nothing to change
- [x] 5.5 Add progress, on-screen errors and batched updates to the plugin; check with its tests against a simulated Figma
- [x] 5.6 Split plugin records that exceed Figma's 100 kB limit; check with its tests and a simulated upgrade of the previous library
