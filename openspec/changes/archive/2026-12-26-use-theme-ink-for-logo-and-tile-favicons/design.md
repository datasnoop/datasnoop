# Design

## Context

See `proposal.md`. Token values come from `design/tokens/build_tokens.py`; generated files are not edited by hand.
The kit has no committed export script. The Lounge does not draw the logo yet.

## Goals / Non-Goals

**Goals:** one token for logo ink; raster favicons reproducible from committed SVG sources.

**Non-Goals:** adding the logo to any screen; changing the mark geometry.

## Decisions

- **Component token `logo.fg` aliasing `{color.text.primary}`.** It names the intent and lets the logo diverge later.
  Using `color.text.primary` directly was rejected because nothing would state the rule; a new semantic color was
  rejected because it would duplicate a value. Inline SVG consumers fill with `currentColor` set from `--ds-logo-fg`.
- **Black tile for raster favicons.** Mid grey `#7b8189` was rejected: it keeps the mark larger but reaches only
  3.1 to 4.1 on the simulated tabs. A purple tile was rejected because it introduces hue.
- **Sources.** 16 and 32 px render from a new `datasnoop-app-icon-small.svg`: a 256 canvas, black square with corner
  radius 57.6, and the white small-cut mark centred at about 76% of the canvas. 48 px renders from the existing
  `datasnoop-app-icon.svg`, which has the regular eye. `favicon.ico` bundles the three.
- **Rendering.** A temporary `resvg` environment outside the repository; no new project dependency.

## Risks / Trade-offs

- The tile makes the mark smaller at 16 px, so the eye is softer. Mitigation: inspect the renders at 16 px and
  enlarge the mark within the tile if the eye is not visible.
- On a light tab the favicon now shows a black square instead of the bare mark. Accepted.
- Until the lounge work lands, `DESIGN.md` still says the logo is black or white.
