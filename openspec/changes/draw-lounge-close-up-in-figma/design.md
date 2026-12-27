# Design

## Context

`tools/figma-plugin/src/plugin.js` describes the library and the Home screen; `src/sync.js` writes that description to the file and merges updates. The maintainer approved an image mockup of Close-up on 2026-12-26. This document carries its sizes, copy and data, so the mockup is not needed to implement it.

Facts that shape the approach:

- `Navigation/Side Navigation` always has Home selected and is 900 px high. Close-up is about 1150 px high.
- `Health/Pulse Strip` is fixed at 8 px bars, 3 px gaps and 70 px height, with one variant per state and about 62 layers each.
- `Table/Row` and `headerRow` use one fixed column list (`COLUMNS`).
- `Filters/Time Range` has the variants presets and custom, but no open panel and no applied range.
- A new axis on a component set keeps existing ids: old variants take the values of the first variant listed.
- The smoke suite does not finish in 60 s. On 2026-12-26 the capped run was killed at 60 s; six shards took 17 to 31 s each.

## Goals / Non-Goals

**Goals:** Close-up matches the approved mockup, reuses library parts, and updates files that have only Home without conflicts. **Non-Goals:** a generic screen or chart generator; interaction in Figma.

## Decisions

### Page

- **Name and place.** The page is "Close-up", reached through Apps, so Apps is the current navigation item. "Dashboards" names only custom dashboards. Rejected names: "App page" (disliked), "Lowdown" (a little-known word), "Backstage" (another product).
- **One page, no tabs.** Overview, Endpoints and Servers tabs were rejected because errors and server load must be compared at the same moment. Servers at the bottom were rejected for the same reason.
- **Pulse strips, not line charts,** to match Home.
- **App name as page title.** `checkout` uses `text.page-title` with the title detail. This is an explicit exception in `DESIGN.md`, which otherwise sets application names in the monospace face.
- **Frames.** `Screens/Close-up/Dark` and `Screens/Close-up/Light`, added after the Home frames in the same root. The root label `Home` in `ROOTS` becomes `Screens`; it is only preview text.

### Components

| Component | Change |
|---|---|
| `Navigation/Side Navigation` | New axis `Current`: `home` (first, keeps ids), `apps`. On Close-up the instance uses `layoutAlign = 'STRETCH'` so it is as tall as the screen |
| `Navigation/Breadcrumb` | New. Text properties `Parent` and `Current`, with a 12 px `chevron-right` between them |
| `Filters/Custom Range Panel` | New. `State`: `default`, `error` |
| `Filters/Time Range` | New states `open` and `applied`, for `Variant=custom` only. `Variant=custom, State=error` shows the panel in its error state instead of the caption |
| `Health/Incident Row` | New axis `Context`: `list` (first, keeps ids), `app` (failing only): no application name, and the age reads "Started 14:20, 12 min ago" |
| `Health/Timeline Strip` | New. `Measure`: `requests`, `error-rate`, `response`, `cpu`, `memory`, `disk` |
| `Health/Timeline` | New, one variant per theme: the whole card with the shared axis |
| `Table/Cell` | New type `open` (16 px `chevron-right`). The `timestamp` type takes `color.text.secondary`, as `DESIGN.md` already says for timestamps |
| `Table/Endpoint Row`, `Table/Failed Request Row` | New, built from `Table/Cell` instances; `headerRow` and `setRow` take a column list |

- **The custom panel is a component state, not a second pair of screens.** The library spec requires states to be variants, not duplicated frames, and a second pair would repeat a whole screen for one panel. In `open` and `error` the panel sits in the component's flow, 8 px below the segments and right-aligned. An overlay in a placed instance was rejected: the panel would leave the component's bounds, overlap its neighbors in the set and fall behind the sections below it. To show it over a screen, a designer places a `Filters/Custom Range Panel` instance on top.
- **New strip set instead of more pulse strip variants.** Its sizes differ, and a size axis would create combinations nobody uses. The drawing helpers take the bar width as a parameter and are shared, so Home does not change.
- **Few layers per strip.** Each strip has up to four vectors: `Track`, `Bars`, `Bars Above Limit` and `Limit`. One layer per bar would add over 700 layers and slow the capped tests. Each vector's path starts at 0,0 and the vector is pinned at its own offset. The track of a 64 px strip is 62 px high and that of a 32 px strip 30 px (whole segments), so both are pinned at y = 2 to sit on the bottom.
- **Status badge in the failed request row.** The row uses a cell frame that holds a `Badges/HTTP Status` instance with `Class=server-error`, because the plugin tracks properties only on instances it places directly.
- **Existing tokens only.** The mockup sets the server values at 16 px, which has no mono style. They use `text.code-large` (18 / 24). If review rejects this, ask the maintainer before adding a token.
- **Library parts win over small mockup differences:** the logo is 128 px wide (mockup 150), navigation icons are 18 px (16), time range segments are 120 px wide with a 48 px indicator and no dividers, and table headers use `text.label`.

### Layout

Screen 1440 px: side navigation 224, content 1152 with 32 px padding (`spacing.region`) on all sides and 24 px (`spacing.section`) between blocks. Section headings use `text.heading`, 8 px above their content.

1. **Page header**, 16 px between its two lines.
   - Left: breadcrumb "Apps > Close-up" (`text.label-soft`, secondary), 8 px, title `checkout`, title detail. Right, bottom-aligned, 8 px apart: buttons "Search logs" and "Live view" (ghost), "Edit health rules" (secondary), size md.
   - Second line: Failing chip; "1 server" with the server icon; then, on the right, "Current values, compared with one hour ago ·" and "Sample data" (`text.caption`, secondary) and `Filters/Time Range` (`custom`, `default`).
2. **"Open incident"**: a card with the incident row. Copy: "Failing", "Error rate 29% (limit 5%)", "app-01", "Started 14:20, 12 min ago", chevron.
3. **"Last hour"**: the timeline card.
4. **Two columns** of 568 px, 16 px apart. "Endpoints" with "Most errors first" on the right; "Recent failed requests" with the underlined link "View all 18" (`text.caption`, primary). Each table is a card with 36 px rows and 1 px dividers.

**Timeline card** (1152 px, neutral border, 16 px at the sides, 12 px at top and bottom):

- Label column 192 px, gap 16 px, strips 896 px: 60 bars of 11 px with 4 px gaps, 6 px segments with 2 px gaps.
- Top line, 16 px high: "Incident started 14:20" (`text.caption`, danger), 8 px right of the incident line. The first strip starts 8 px below.
- Application measures, 20 px apart. Label column: name (`text.caption`), value (`text.metric-large`, danger only for the error rate), change indicator. Strip 64 px high; 4 px below it, its caption.
- 20 px, a full-width divider, 12 px, then `app-01` (server icon, `text.code`) and "Server use, 0–100%. This is context, not a cause."; 12 px.
- Server measures, 12 px apart: name on the left, value right-aligned 24 px before the end of the label column; strip 32 px high, no caption.
- 12 px, then the time axis (`text.code-small`, secondary): 13:32, 13:47, 14:02 and 14:17 at 0, 225, 450 and 675 px of the strip area, and "now" at its right end.
- Incident line: 1 px, `color.status.danger.fg`, centered in the gap between bars 48 and 49 (718 px into the strip area), from the top line to the last strip, crossing every strip.

**Custom range panel** (304 px, 16 px padding, 12 px gaps, `color.bg.overlay`, `color.border.strong`, `corner.card`, floating elevation): title "Custom time range" (`text.heading`); "Start" and "End" (`text.label`), each with a date and a time field (`text.code`, 32 px high, 8 px apart, date about 1.6 times as wide); help in `text.caption`; "Cancel" (ghost) and "Apply range" (primary), right-aligned.

| State | Content |
|---|---|
| `default` | 2026-12-25 09:00 to 2026-12-25 12:00. "Times are in UTC−03:00. Data is kept for 30 days." "3 hours selected. Each bar will cover 3 min." |
| `error` | 2026-12-25 12:00 to 2026-12-25 09:00. Danger border on the end fields, and the error icon with "End must be after start." in place of the second help line |

In `open`, "Last hour" stays selected and "Custom" is in its active state, because nothing changes before Apply. In `applied`, the third segment is selected, reads "25 Dec, 09:00–12:00" and is wider (at least 160 px).

### Sample data

The time is 14:32. All numbers come from the failing application on Home. Index `i` runs from 0 to 59, oldest first; the incident starts at `i` = 48.

| Measure | Value and change | Scale, caption | Values |
|---|---|---|---|
| Requests | 224, up 12% | 8, "Requests per minute, 0–8" | list below |
| Error rate | 29%, up 26 pts | 40, "Error rate, 0–40% · limit 5%", and on the right the state shape with "Above limit for 12 min" | same as Home (`minuteValues('failing')`), limit 5 |
| Response | 88 ms, up 40 ms | 120, "Average response time, 0–120 ms" | `i` < 48: 45 + (7i mod 8); then 83 + (5i mod 9); last 88 |
| CPU | 34% | 100 | 31 + (11i mod 7); last 34 |
| Memory | 61% | 100 | 60 + 0.5 × floor(i / 25); last 61 |
| Disk | 48% | 100 | 48 |

Requests per minute (sum 224: 175 before the incident, 49 after): 4 3 4 5 3 4 2 4 5 3 4 4 3 5 4 3 4 3 2 4 5 4 3 4 4 3 5 3 4 4 3 2 4 5 4 3 4 3 4 5 3 4 3 4 2 4 3 3 | 4 5 3 4 5 4 3 4 5 4 3 5.

| Route (184 px) | Requests (88) | Errors (110) | Response (92) | Last error (92) |
|---|---|---|---|---|
| POST /checkout | 61 | 15 · 24.6% | 78 ms | 14:31:48 |
| GET /cart/{id} | 94 | 2 · 2.1% | 51 ms | 14:06:12 |
| GET /shipping/quote | 46 | 1 · 2.2% | 58 ms | 13:51:37 |
| GET /health | 23 | 0 · 0% | 4 ms | None |

| Time (92 px) | Route (170) | Status (84) | Response (100) | Logs (80) | Open (40) |
|---|---|---|---|---|---|
| 14:31:48 | POST /checkout | 500 | 131 ms | 4 | chevron |
| 14:31:20 | POST /checkout | 500 | 127 ms | 4 | chevron |
| 14:30:55 | POST /checkout | 500 | 140 ms | 3 | chevron |
| 14:30:09 | POST /checkout | 500 | 134 ms | 4 | chevron |

Column widths add up to 566 px, the card without its border. Requests, Errors, Response, Last error and Logs are right-aligned.

### Product rules to record in `DESIGN.md`

- The custom range rules in the `design-system` delta. An end equal to the start is also an error, as the query API already rejects it.
- The incident line appears only when the incident started inside the period shown.
- Charts and tables follow the application's own measures; an application without HTTP traffic would show others. Only `checkout` is drawn.

### Boundaries

This change touches no OTLP contract, domain model or persistence. The screen describes a future product state with sample data.

## Risks / Trade-offs

- [The mock has no layout engine, so it cannot show clipping, stretch or appearance] → Tests check sizes and pins by arithmetic; the maintainer reviews in Figma. Expect one round of adjustments.
- [New layers slow the tests past the cap] → Few layers per strip; use more shards, never a higher limit.
- [Existing sets gain axes] → The first listed values describe the existing variants, and an upgrade test compares ids.
- [The timestamp color also changes the Endpoint Overview pattern] → Intended; it follows `DESIGN.md`. The contrast pair is already checked.
- [Figures look like real capability] → "Sample data" stays on the screen.

## Follow-ups

- When the product implements custom ranges, decide how to treat ranges shorter than one hour (bars under one minute), starts older than the retention period, ends in the future, and labels for ranges over several days.
- When applications without HTTP traffic are designed, choose their measures and tables.
