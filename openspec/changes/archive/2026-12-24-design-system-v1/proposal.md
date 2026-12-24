# Proposal

## Why

DataSnoop has no visual identity or design rules: the Lounge renders unstyled HTML. The end-to-end investigation work that comes next needs consistent tables, filters, severity signals and states, and building them without a shared source would hard-code divergent decisions.

## What Changes

- Add three monochrome-first logo concepts and, after the maintainer chooses, the export kit for the chosen one.
- Add a visual identity: neutral and accent palette, severity and status colors, type scale.
- Add three-layer design tokens (primitive, semantic, component) in DTCG format, with Light and Dark themes, plus CSS custom properties.
- Add a root `DESIGN.md` as the single human-readable source for visual decisions and component rules.
- Add a Figma library organized in at most three pages (Figma Starter), with Dark and Light on every component.
- Add the local Figma plugin that generates the library, in `tools/figma-plugin/`.

**Non-goals:** styling or changing `apps/lounge`; marketing site, illustrations or mascot; charting; alert screens.

## Capabilities

### New Capabilities

- `visual-identity`: recognizability and legibility of the DataSnoop mark, palette and typography.
- `design-system`: token layering, theming, layout foundations and component state coverage.
- `figma-library`: organization and hygiene of the shared Figma file.

### Modified Capabilities

None.

## Impact

New files under `design/`, `tools/figma-plugin/` and `DESIGN.md`. No runtime code, API or application dependency changes; the plugin declares optional development dependencies. Figma work needs a Figma Desktop channel and capabilities that the installed `talk-to-figma` server does not have (see `design.md`).
