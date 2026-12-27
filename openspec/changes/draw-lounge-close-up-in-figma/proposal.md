# Proposal

## Why

The Figma library shows Home, which says that something is wrong, but not the page that answers where and since when. The maintainer approved a mockup of that page, "Close-up", and it must exist in the library before anyone builds it in the Lounge.

## What Changes

- The library plugin draws the Lounge **Close-up** screen at 1440 px in Dark and Light, from library components, with sample data for the failing application `checkout`.
- Close-up is the ready-made page for one application, opened from Home or Apps. It shows the open incident, requests, error rate and response time above server CPU, memory and disk on one shared time axis, then endpoints and recent failed requests.
- The Time range component gains the custom range: a panel with start and end, an applied state and an error state.
- The library gains the parts the screen needs: breadcrumb, timeline, table rows for endpoints and failed requests, an incident row for a single application, and a side navigation with Apps current.
- `DESIGN.md` describes the new parts and the Close-up pattern. It records one exception: the application name uses the display face when it is the page title. "Dashboards" names only the custom dashboards that users build.

**Non-goals:** changing `apps/lounge`, the API, CI or tokens; the other screens; applications without HTTP traffic, such as `billing`; log search, live view and health rule editing (the page links to them); custom charts; deploy markers; prototype interactions. The product does not yet support several applications, incidents, health rules or values over time, so the screen keeps its "Sample data" label.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `figma-library`: the file also shows the Close-up screen and the custom time range states.
- `design-system`: adds the presentation of a single application and the custom time range.
- `visual-identity`: an application name used as the page title takes the display face.

## Impact

- `tools/figma-plugin/` (source, tests, README) and `DESIGN.md`.
- Files already built by the plugin are updated in place, keeping component ids and the maintainer's edits.
- `apply-lounge-visual-identity` stays on hold and is not modified.
