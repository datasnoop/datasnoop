# Proposal

## Why

The Light theme has no token for pure black, so the product UI cannot draw the wordmark without a raw color. The
PNG and ICO favicons are black on transparent and nearly disappear on dark browser tabs (contrast 1.3 to 1.7 in a
simulation with approximate tab greys). A color study found that a hue would collide with the meaning of the
accent, so the logo stays monochrome.

## What Changes

- Add a logo ink token that follows `color.text.primary`, for drawing the logo in the product UI.
- Keep the standalone logo files pure black and white, with no hue.
- Replace the 16, 32 and 48 px PNG favicons and `favicon.ico` with a white mark on a black tile.
- Document both rules in the logo usage guide and record the color decision.

Non-goals: any change to the logo shape; accent or severity color in the logo; changes to `favicon.svg`, which
already adapts to a dark color scheme; a stacked lockup; tested print minimum sizes; a Lounge implementation.

Deferred: the `DESIGN.md` logo wording waits for the lounge identity work, which is editing that file. It is
recorded in `docs/roadmap/opportunities.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `visual-identity`: adds requirements for logo ink and for favicon legibility on light and dark tab bars.

## Impact

`design/tokens/` (generator and generated files), `design/logo/final/`, `design/logo/README.md` and
`docs/roadmap/opportunities.md`. The Figma library builder reads the component tokens, so its checks must pass.
