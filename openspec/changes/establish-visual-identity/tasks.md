# Tasks

Complexity: hard - open design judgment that needs the owner's choice between directions

## 1. Direction

- [ ] 1.1 Create two or three visual directions in `docs/design/directions/`, each with a logo sketch, palette, type and the same restyled version of the existing correlated logs view, and verify each opens offline in a browser
- [ ] 1.2 Record the owner's chosen direction and the reasons in `docs/design/identity.md`, and verify the owner confirmed it (stop here until they do)

## 2. Identity and design system

- [ ] 2.1 Complete `docs/design/identity.md` with logo usage, tone of voice, themed versus literal wording examples and asset licenses, add the final logo as SVG, and verify no real artist's name, likeness or work is used
- [ ] 2.2 Define color, typography and spacing tokens in `docs/design/tokens.css` with bundled fonts, and verify every documented color pair meets the contrast requirement
- [ ] 2.3 Document the components needed by the three screens in `docs/design/system.md`, including healthy, degraded, failing, loading, empty and missing-data states, and verify each state is distinguishable in grayscale

## 3. Mockups

- [ ] 3.1 Build linked mockups in `docs/design/mockups/` from the tokens that restyle the service overview, failing endpoint and correlated logs in `apps/lounge/src/App.tsx`, keeping their content, filters and states, and verify a browser walk-through reaches the logs from the overview with no network access
- [ ] 3.2 Check the mockups against every scenario in the `visual-identity` spec, record the results and the owner's review in `docs/roadmap/current.md`, and verify `openspec validate establish-visual-identity --strict` passes
