# Proposal

## Why

The Figma library holds components but no screens. A hand-drawn Home draft could not use the components, logo or monospace font, and the maintainer found it weak and without personality.

## What Changes

- The library plugin draws the Lounge **Home** screen at 1440 px in Dark and Light, using library components, text styles, variables and the DataSnoop logo.
- Home shows overall health, open incidents, and one row per app with its main numbers, their change against the previous hour and the last hour as a trend.
- Personality comes from two things: **brand** (eye-D logo, purple for current location, a restrained West Coast rhythm) and **data** (large monospace numbers and trend graphics).
- `DESIGN.md` gains the new data components: health summary, app health row, pulse strip and change indicator.
- **BREAKING** (Figma file layout): foundations, components and patterns share `01 · Design System`, screens go to `02 · Screens`, and the third page of the Starter plan stays free.

**Non-goals:** other screens; changing `apps/lounge`, the API or CI; new color tokens; choosing theme or chart style in the product; interactive prototypes; custom dashboards, alert rules or multi-app support in the product.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `figma-library`: the page set changes, and the file shows the Home screen built from library parts.
- `design-system`: adds health overview presentation.
- `visual-identity`: allows a display face for page titles.

## Impact

- `tools/figma-plugin/` (source, build, tests, README), `DESIGN.md`.
- The maintainer runs the plugin in Figma Desktop to see the result.
- `apply-lounge-visual-identity` stays on hold and will need revising after Home is approved.
