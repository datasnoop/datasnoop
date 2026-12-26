# Tasks

Complexity: normal - tokens, generated files, binary assets and docs, with visual checks

## 1. Logo ink token

- [x] 1.1 Add `logo.fg` as an alias of `color.text.primary` in `design/tokens/build_tokens.py`, regenerate, and verify with `make token-check token-drift-check`
- [x] 1.2 Verify the Figma library builder accepts the new token with `make figma-check`, without editing `tools/figma-plugin`

## 2. Raster favicons

- [x] 2.1 Add `design/logo/final/datasnoop-app-icon-small.svg` as described in `design.md`
- [x] 2.2 Regenerate `favicon-16.png` and `favicon-32.png` from it, `favicon-48.png` from `datasnoop-app-icon.svg`, and `favicon.ico` with the three sizes
- [x] 2.3 Verify pixel sizes and ICO entries, and inspect the 16 px renders on light and dark backgrounds

## 3. Documentation

- [x] 3.1 Update `design/logo/final/USAGE.md`: product UI ink, the new source file and the tiled raster favicons
- [x] 3.2 Record the color decision in `design/logo/README.md`
- [x] 3.3 Record the deferred `DESIGN.md` logo wording in `docs/roadmap/opportunities.md`, to resume when the lounge identity work is merged

## 4. Validation

- [x] 4.1 Run `make quality-design` and `openspec validate use-theme-ink-for-logo-and-tile-favicons`
