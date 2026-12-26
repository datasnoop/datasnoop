# Proposal

## Why

The visual identity, tokens and `DESIGN.md` were accepted in `design-system-v1`, but the Lounge still renders unstyled HTML. Applying them now gives the next investigation work a styled base, so it does not invent its own look.

## What Changes

- The Lounge loads the design tokens and renders in the Dark theme by default, and in Light when the operating system asks for it.
- Inter and JetBrains Mono are served by the Lounge itself, with no request to another host.
- The header shows the DataSnoop wordmark, and the browser tab and install surfaces use the DataSnoop icons.
- Endpoint overview, failed request, Live View and diagnostics use the components in `DESIGN.md`: data table, selects, badges, log row, metric card, banners, connection indicator, empty state and skeleton.
- A visible "Sample data" label states that the figures are not real telemetry.
- The degraded overview shows a warning banner **above** the endpoint table. Today it shows the message instead of the table.
- The hard-coded values stay as they are. Only derived presentation is added (error rate from errors and requests).

**Non-goals:** connecting to the API or changing anything under `apps/api` or `sdk/go`; new data or fields (timestamps, requests per second, last error); routing, side navigation or a Settings page; theme toggle; retention slider, filter chips, search and time-range segmented control; making inert controls work; changing tokens, logo files or `DESIGN.md`; editing `docs/roadmap/current.md` or CI workflows.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `design-system`: adds that the Lounge presents its screens with the system's tokens and components, without inventing data.
- `visual-identity`: adds that the Lounge shows the DataSnoop logo and icons and serves its typefaces itself.

## Impact

- `apps/lounge`: components, stylesheets, `index.html`, `public/` icons, new tests.
- New dependencies: `@fontsource/inter` and `@fontsource/jetbrains-mono` (OFL-1.1); `@types/node` as a development dependency if the new tests need it.
- The Lounge build starts reading `design/tokens/tokens.css` and `design/logo/final/` from outside its folder.
- No API, schema or SDK change.
