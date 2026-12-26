# DataSnoop Design System

This is the single human-readable source for visual decisions and component rules. Values live in
[`design/tokens/`](design/tokens/README.md); if this file and the tokens disagree, the tokens win and this file
must be fixed. `python3 design/tokens/check_tokens.py` checks the cited colors and custom properties.

## Principles

1. **Evidence first.** Data, time and severity are the loudest things on screen. Chrome is quiet.
2. **Borders before shadows.** Structure comes from 1 px lines and surface steps.
3. **Plain words.** Statuses, errors and security messages use professional language. No slang or themed wording.
4. **Color never works alone.** Every signal also has a text label or a distinct shape.
5. **Honest data.** Missing, stale, delayed and interrupted never look healthy or empty.

The accent is a deep purple ramp, "Candy Purple" (`#b161e5` in Dark, `#530099` in Light). It marks selection, current location and
focus on neutral elements, and it draws the [title detail](#title-detail). It never marks a status or a primary button, and it is
not used as any other decoration. Any West Coast influence stays abstract and
secondary. References for tone: Linear, Vercel, Stripe.

## Logo

The chosen mark is the solid eye-D, recorded in [`design/logo/README.md`](design/logo/README.md). Use only the
files in `design/logo/final/` and follow [`USAGE.md`](design/logo/final/USAGE.md): the logo is monochrome, never accent
or severity colored, and the small cut is used below 32 px. In the product UI it takes `logo.fg`, which follows
`color.text.primary` of the active theme; standalone logo files stay pure black or white.

## Foundations

### Color

Dark is the default theme. Light follows `prefers-color-scheme` or `data-theme="light"`. Both themes use the same
token names. The CSS property for `color.bg.canvas` is `--ds-color-bg-canvas`; dots become hyphens.

| Token | Dark | Light | Use |
|---|---|---|---|
| `color.bg.canvas` | `#0e1114` | `#f8fafc` | Page |
| `color.bg.surface` | `#161a1e` | `#ffffff` | Cards, tables, inputs |
| `color.bg.subtle` | `#262a30` | `#f1f3f5` | Chips, expanded rows, skeleton |
| `color.bg.hover` | `#262a30` | `#f1f3f5` | Hover |
| `color.bg.active` | `#33383f` | `#e3e5e9` | Pressed |
| `color.bg.selected` | `#24102f` | `#f4ebff` | Selected row or item |
| `color.text.primary` | `#f1f3f5` | `#161a1e` | Body text, links |
| `color.text.secondary` | `#a0a5ac` | `#5e646b` | Labels, timestamps |
| `color.text.disabled` | `#5e646b` | `#a0a5ac` | Disabled only |
| `color.border.default` | `#262a30` | `#e3e5e9` | Decorative dividers |
| `color.border.strong` | `#7b8189` | `#7b8189` | Control outlines |
| `color.action.primary.bg` | `#f1f3f5` | `#161a1e` | Primary button (neutral, never a status) |
| `color.action.primary.fg` | `#0e1114` | `#ffffff` | Primary button text |
| `color.action.danger.bg` | `#feb0a7` | `#880000` | Destructive button |
| `color.action.danger.fg` | `#0e1114` | `#ffffff` | Destructive button text |
| `color.accent.default` | `#b161e5` | `#530099` | Indicators, selection, slider, title detail |
| `color.accent.on` | `#0e1114` | `#ffffff` | Text on accent |
| `color.focus.ring` | `#b161e5` | `#530099` | Focus on neutral elements |
| `color.accent.on-selected` | `#d1aaed` | `#530099` | Label of a selected navigation item, tab, segment or option |
| `color.meter.track` | `#262a30` | `#e3e5e9` | Meter and slider track |
| `color.meter.fill` | `#a0a5ac` | `#5e646b` | Meter value |

Tints (soft controls on a status surface; `bg-hover` and `bg-active` step the fill):

| Token | Dark | Light | Use |
|---|---|---|---|
| `color.tint.success.bg` | `#11392a` | `#d9eae0` | Fill on a success surface |
| `color.tint.success.fg` | `#b9f9ed` | `#20482c` | Label on a success surface |
| `color.tint.warning.bg` | `#442e11` | `#f2e6d0` | Fill on a warning surface |
| `color.tint.warning.fg` | `#f4dead` | `#734d19` | Label on a warning surface |
| `color.tint.danger.bg` | `#481b18` | `#f3dcda` | Fill on a danger surface |
| `color.tint.danger.fg` | `#f8bcb7` | `#710506` | Label on a danger surface |
| `color.tint.info.bg` | `#162f4a` | `#d9e9f7` | Fill on a info surface |
| `color.tint.info.fg` | `#c8e0fa` | `#055392` | Label on a info surface |
| `color.tint.interrupted.bg` | `#442e11` | `#f2e6d0` | Fill on a interrupted surface |
| `color.tint.interrupted.fg` | `#f4dead` | `#734d19` | Label on a interrupted surface |

Severity (foreground; each has matching `bg` and `border` tokens):

| Token | Dark | Light | Shape | Label |
|---|---|---|---|---|
| `color.severity.debug.fg` | `#a0a5ac` | `#5e646b` | Hollow circle | DEBUG |
| `color.severity.info.fg` | `#9eccff` | `#0161af` | Filled circle | INFO |
| `color.severity.warn.fg` | `#f8ca65` | `#8a5a18` | Triangle | WARN |
| `color.severity.error.fg` | `#fe8579` | `#880000` | Square | ERROR |
| `color.severity.fatal.fg` | `#0e1114` | `#ffffff` | Octagon, solid badge | FATAL |
| `color.severity.fatal.bg` | `#fbaad8` | `#781d59` | Solid fill | FATAL |

Status (foreground; each has matching `bg` and `border` tokens):

| Token | Dark | Light | Shape | Meaning |
|---|---|---|---|---|
| `color.status.success.fg` | `#81ffe5` | `#235430` | Check | Healthy, connected, 2xx |
| `color.status.warning.fg` | `#f8ca65` | `#8a5a18` | Triangle | Degraded, delayed, incomplete, 4xx |
| `color.status.danger.fg` | `#fe8579` | `#880000` | Square with cross | Failed, 5xx |
| `color.status.info.fg` | `#9eccff` | `#0161af` | Circle with "i" | Recovering, 3xx |
| `color.status.stale.fg` | `#a0a5ac` | `#5e646b` | Clock, dashed border | Stale, unavailable, not observed |
| `color.status.interrupted.fg` | `#f8ca65` | `#8a5a18` | Broken link, dashed border | Live delivery lost |

**Contrast.** Text pairs meet 4.5:1 and control boundaries, indicators and focus meet 3:1 in both themes
(516 declared pairs in `check_tokens.py`). The tightest text pair is `color.text.secondary` on
`color.bg.active`: 4.76:1 Dark, 4.74:1 Light. `color.border.default` and disabled colors are exempt and must
never be the only cue.

One exception: the fill of a tinted button stays below 3:1 against its surface. It is allowed only for buttons
with a visible text label, which identifies the control. Icon-only controls must not use it.

**Color vision.** Simulations are in `design/tokens/color-vision.json` (CIEDE2000 after simulation; below 10 is
risky, below 6 merges). The accent stays at 10 or more from every severity and status color with normal vision and
under all three simulations: at least 19.0 in Dark and 10.3 in Light (closest: FATAL, protanopia). Some severity
and status colors are hard to tell apart from each other:

| Pair | Simulation | Difference |
|---|---|---|
| INFO / FATAL | protanopia, Dark | 6.7 |
| FATAL / success | deuteranopia, Dark | 8.2 |
| WARN / FATAL | tritanopia, Dark | 3.5 |
| ERROR / FATAL | tritanopia, Light | 7.0 |

`status.info` (recovering, 3xx) has the same color as INFO, and `status.stale` the same as DEBUG.

**Rules that follow.** Severity and status always show a text label and a shape. Selection and current location
always have a non-color cue (indicator bar, underline or check mark, plus `aria-selected` or `aria-current`).
Focus is always an outline. Color alone never separates a status from selection. Log rows have no accent
bar: their left edge belongs to the severity stripe.

### Typography

Inter for interface text; JetBrains Mono for logs, identifiers, routes and numeric data; Archivo Black for page
titles only. All three are OFL-1.1. Load
them self-hosted so the product works offline; fallbacks are in the family tokens.

| Style | Family | Size / line | Weight | Use |
|---|---|---|---|---|
| `text.page-title` | Archivo Black | 36 / 40 | 400 | Page title, nothing else |
| `text.display` | Inter | 24 / 32 | 600 | Prominent heading inside a page |
| `text.title` | Inter | 20 / 28 | 600 | Detail title |
| `text.heading` | Inter | 16 / 24 | 600 | Section, card title |
| `text.body` | Inter | 14 / 20 | 400 | Default |
| `text.body-strong` | Inter | 14 / 20 | 500 | Emphasis |
| `text.label` | Inter | 13 / 16 | 500 | Controls, headers |
| `text.label-soft` | Inter | 13 / 16 | 400 | Tinted buttons, selected navigation, tabs and segments |
| `text.caption` | Inter | 12 / 16 | 400 | Help, meta |
| `text.code` | JetBrains Mono | 13 / 20 | 400 | Routes, numeric cells |
| `text.code-small` | JetBrains Mono | 12 / 16 | 400 | Log rows, badges |
| `text.code-large` | JetBrains Mono | 18 / 24 | 400 | Application names in health rows |
| `text.metric` | JetBrains Mono | 24 / 32 | 500 | Metric values |
| `text.metric-large` | JetBrains Mono | 28 / 36 | 500 | Headline numbers in app health rows |

Numeric columns are right-aligned, use `text.code` and `font-variant-numeric: tabular-nums`. Inter's capital I
and lowercase l look alike at small sizes, so identifiers always use the mono face. Sentence case everywhere
except severity names and HTTP methods. Application names are identifiers and use the mono face, in
`text.code-large` in incident rows and app health rows.

The display face is used through `text.page-title` only, never for headings, numbers or controls. Alternatives
reviewed with the maintainer, all OFL-1.1, if Archivo Black is replaced: Alfa Slab One, Bowlby One, Anton and
UnifrakturCook. Changing the face means changing `font.family.display`.

### Title detail

Three lines in `color.accent.default`, 56 px wide and 2 px high, 2 px apart, 8 px under the page title. It is the
only decorative use of the accent. It appears once per screen, under the page title.

### Icons

[Lucide](https://lucide.dev) icons (ISC), stroked on a 24 px grid with a 2 px stroke and round ends, drawn at
12 to 18 px in the color of the text beside them. The Figma plugin vendors the ones it uses, with their license,
in [`tools/figma-plugin/icons/`](tools/figma-plugin/icons/LICENSE). Icons are used for navigation (`house`,
`siren`, `boxes`, `layout-dashboard`, `activity`, `settings`), servers (`server`), time (`clock`), rows that open
(`chevron-right`) and change indicators (`arrow-up`, `arrow-down`, `minus`). Status and severity keep their own
shapes and never use a library icon. An icon beside text is decorative; an icon alone needs an accessible name.

### Grid and layout

- Spacing base 4 px, primary rhythm 8 px: 4, 8, 12, 16, 20, 24, 32, 40, 48, 64.
- Roles: `spacing.tight` 4, `spacing.control` 8, `spacing.related` 12, `spacing.group` 16,
  `spacing.section` 24, `spacing.region` 32.
- Control heights: 28 (sm), 32 (md), 40 (lg). Minimum target 24 by 24 CSS pixels.
- Row density: compact 28, default 36. Compact cell padding 8, default 12.
- Shell: 224 px side navigation, fluid content up to 1440 px, 24 px gutter, 480 px detail panel.
- Below 1024 px the navigation collapses to a top tab bar and the detail panel becomes a full page. Below
  640 px gutters are 16 px and tables scroll horizontally with a sticky first column.

### Radius, borders, elevation

| Token | Value | Use |
|---|---|---|
| `corner.tag` | 4 px | Badges, skeleton |
| `corner.control` | 6 px | Buttons, inputs, chips |
| `corner.card` | 10 px | Cards, tables, banners, menus |
| `corner.round` | 999 px | Dots and the slider thumb only |

Borders are 1 px; focus is 2 px; selection and severity indicators are 3 px. `elevation.raised` (0 1px 2px) is
reserved for the slider thumb. `elevation.floating` (0 8px 24px) is for menus, popovers and dialogs. Cards and
tables have a border and no shadow.

### Motion

Hover and press 100 ms, popover and panel entry 160 ms, skeleton pulse 1200 ms, easing
`cubic-bezier(0.2, 0, 0, 1)`. New live rows appear without sliding. Under `prefers-reduced-motion` all durations
are zero.

### Focus

Every interactive element shows a 2 px outline with a 2 px offset on `:focus-visible`.

The ring takes the color of the status the element carries, and is `color.focus.ring` when it carries none:

| Element | Ring token |
|---|---|
| Danger button | `focus.ring-action-danger` |
| Button in a banner or error state | `focus.ring-warning`, `-danger`, `-info` or `-interrupted` |
| Input with an error | `focus.ring-danger` |
| Log row | `focus.ring-info`, `-warning`, `-danger` or `-fatal`, by severity |
| Neutral, stale and debug elements | `focus.ring` |

 Rows
inside scroll containers use an inset ring (negative offset). Never remove the outline without this replacement.

```css
.ds-focusable:focus-visible {
  outline: var(--ds-focus-width) solid var(--ds-focus-ring);
  outline-offset: var(--ds-focus-offset);
}
```

## Token usage in CSS

Stack: React, TypeScript, Vite, plain CSS. No CSS framework.

```ts
import "../../../design/tokens/tokens.css"; // adjust the path at adoption time
```

```css
.ds-button {
  height: var(--ds-button-height-md);
  padding: 0 var(--ds-button-padding-inline);
  border-radius: var(--ds-button-radius);
  font: var(--ds-button-type);
}
.ds-button--primary {
  background: var(--ds-button-primary-bg);
  color: var(--ds-button-primary-fg);
  border: var(--ds-stroke-default) solid transparent;
}
```

```ts
document.documentElement.dataset.theme = "light"; // "dark"; delete the attribute to follow the OS
```

Use component properties (such as `--ds-button-height-md`) first, then semantic ones (such as `--ds-color-bg-canvas`).
Do not use primitive colors in component CSS. With no OS preference and no attribute, the theme is Dark.

## Components

State columns: **De** default, **Ho** hover, **Fo** focus, **Ac** active, **Di** disabled, **Er** error,
**Em** empty, **Lo** loading. "-" means the state does not apply.

| Component | De | Ho | Fo | Ac | Di | Er | Em | Lo |
|---|---|---|---|---|---|---|---|---|
| Button | yes | yes | yes | yes | yes | - | - | yes |
| Icon button | yes | yes | yes | yes | yes | - | - | yes |
| Text input | yes | yes | yes | - | yes | yes | yes | - |
| Search | yes | yes | yes | - | yes | yes | yes | yes |
| Select | yes | yes | yes | yes | yes | yes | yes | yes |
| Time range | yes | yes | yes | yes | yes | yes | - | - |
| Filter chip | yes | yes | yes | yes | yes | yes | - | - |
| Retention slider | yes | yes | yes | yes | yes | yes | - | yes |
| Severity badge | yes | - | - | - | - | - | - | - |
| HTTP status badge | yes | - | - | - | - | - | yes | - |
| Connection indicator | yes | - | - | - | - | yes | yes | yes |
| Data table | yes | yes | yes | yes | - | yes | yes | yes |
| Log row | yes | yes | yes | yes | - | - | - | yes |
| Metric card | yes | - | - | - | - | yes | yes | yes |
| Tabs / navigation | yes | yes | yes | yes | yes | - | - | - |
| Banner | yes | - | yes (action) | - | - | yes | - | yes (action) |
| Empty state | yes | - | yes (action) | - | - | - | yes | - |
| Skeleton | yes | - | - | - | - | - | - | yes |
| Error state | yes | - | yes (action) | - | - | yes | - | yes (retry) |
| Health summary | yes | - | - | - | - | - | - | - |
| App health row | yes | - | - | - | - | - | - | - |
| Incident row | yes | - | - | - | - | - | - | - |
| Pulse strip | yes | - | - | - | - | - | - | - |
| Change indicator | yes | - | - | - | - | - | yes | - |

Props are TypeScript shapes to implement; they are not existing code.

### Button

- **Anatomy:** container, optional leading 16 px icon, label.
- **Variants:** primary (neutral fill, one per view), secondary (surface with strong border), ghost, danger,
  tinted (soft fill in the surface's status color, no border, `text.label-soft`).
- **Sizes:** sm 28, md 32, lg 40.
- **Props:** `variant`, `size`, `disabled`, `loading`, `iconStart`, `type`, `onClick`.
- **States:** hover and active step the background; disabled uses the disabled tokens and the `disabled`
  attribute; loading keeps the width, shows a spinner, sets `aria-busy` and ignores clicks.
- **Rules:** verb-first labels ("Refresh history"). Never color a button with a severity color except `danger`
  for destructive actions, with confirmation. An action inside a success, warning, danger, info or interrupted
  surface uses `tinted` (`button.tinted.<status>`); on a stale or neutral surface it uses `secondary`.

### Icon button

- **Anatomy:** square container, 16 px icon.
- **Variants:** ghost, secondary. **Sizes:** sm 28, md 32.
- **Props:** `label` (required, becomes `aria-label` and tooltip), `icon`, `size`, `pressed`, `disabled`,
  `loading`.
- **Rules:** only for universal actions (copy, close, expand, pause). Otherwise use a text button.

### Text input

- **Anatomy:** label, field, optional help, error message.
- **Sizes:** md 32. **Props:** `label`, `value`, `placeholder`, `help`, `error`, `disabled`, `mono`.
- **States:** hover and focus show the strong border and ring; error uses the danger border plus an icon and
  message linked by `aria-describedby`; empty shows the placeholder.
- **Rules:** the label stays visible; placeholder is never the label. Use `mono` for tokens and identifiers.

### Search

- **Anatomy:** search icon, input, clear icon button. **Width:** 320 px, fluid on small screens.
- **Props:** `value`, `onChange`, `onClear`, `loading`, `error`, `label`.
- **States:** empty hides the clear button; loading replaces the icon with a spinner; error as text input.
- **Rules:** plain text matching only. Do not imply a query language.

### Select

- **Anatomy:** label, trigger with value and chevron, floating list with options and check mark.
- **Variants:** single, multiple. **Sizes:** sm 28, md 32.
- **Props:** `label`, `options`, `value`, `multiple`, `disabled`, `loading`, `error`.
- **States:** the selected option has the selected background, a `color.accent.on-selected` label and a check
  mark; empty list says "No services received yet"; loading keeps the trigger and shows a spinner; error
  shows a message below.
- **Rules:** prefer the native `<select>` until multiple selection or rich options are needed. Custom lists must
  follow the ARIA listbox keyboard pattern.

### Time range

- **Anatomy:** segmented control of presets; optional "Custom" popover with start and end.
- **Variants:** presets only (Last hour, Last 24 hours), presets with custom.
- **Props:** `value`, `presets`, `onChange`, `disabled`, `error`.
- **States:** selected segment has the selected background, a `color.accent.on-selected` label and a 2 px accent
  underline; error covers an end
  before the start.
- **Rules:** only offer windows the API supports. Show the time zone next to absolute times. Disable presets
  beyond the retention duration and explain why.

### Filter chip

- **Anatomy:** key ("Status"), value ("500"), remove button (24 px target).
- **Variants:** applied, add-filter (dashed). **Size:** 28.
- **Props:** `label`, `value`, `onEdit`, `onRemove`, `disabled`, `error`.
- **States:** error marks a value that matches nothing valid, with a danger border and message.
- **Rules:** every active filter is visible as a chip; offer "Clear all" when two or more apply.

### Retention slider

- **Anatomy:** label, track, fill, 16 px thumb in a 24 px target, numeric input, unit, save button.
- **Range:** 1 to 365 days, default 30, step 1.
- **Props:** `value`, `min`, `max`, `savedValue`, `onSave`, `saving`, `error`, `disabled`.
- **States:** disabled without permission; loading while saving; error for out-of-range or unauthorized.
- **Rules:** always pair with a number input for precision. Show the active policy separately from the unsaved
  value. Lowering retention deletes data: confirm and state what will be removed.

### Severity badge

- **Anatomy:** 12 px shape, uppercase label in `text.code-small`, tinted background, border.
- **Variants:** DEBUG, INFO, WARN, ERROR, FATAL (solid). **Size:** 20 px high.
- **Props:** `level`.
- **Rules:** shape and label are both required. FATAL is the only solid badge. Unknown levels render as their
  source text in the DEBUG style; never guess a level.

### HTTP status badge

- **Anatomy:** shape, numeric code, tinted background, border.
- **Variants:** 2xx success, 3xx info, 4xx warning, 5xx danger, unknown stale.
- **Props:** `code?: number`.
- **States:** empty shows "No status" in the stale style.
- **Rules:** always show the number. Accessible name includes the class, for example "500, server error".

### Connection indicator

- **Anatomy:** 8 px shape, text, optional relative time of the last item.
- **Variants:** Connected (filled circle), Recovering (ring), Interrupted (broken link), Not observed (dashed
  ring).
- **Props:** `state: "connected" | "recovering" | "interrupted" | "not-observed"`, `lastSeen`.
- **Rules:** never a dot without text. Announce changes with `role="status"`. No pulsing green "live" effect.

### Data table (header, row, cell)

- **Anatomy:** bordered 10 px container, sticky header row, rows, cells, optional footer with pagination.
- **Variants:** density default 36 or compact 28; selectable rows.
- **Cells:** text, route (mono, truncated in the middle with full value available), numeric (mono, right),
  badge, timestamp, action.
- **Props:** `columns`, `rows`, `rowKey`, `sort`, `onSort`, `density`, `selectedKey`, `state`.
- **States:** header hover and focus on sortable columns, with `aria-sort` and an arrow; row hover, focus and
  selected (accent bar); loading shows skeleton rows; empty and error replace the body and keep the header.
- **Rules:** use real `<table>` elements. The row's primary cell holds a link or button; do not make the row the
  only target. Controls stay at least 24 px in compact density.

### Log row

- **Anatomy:** 3 px severity stripe, timestamp with milliseconds, severity badge, message, optional correlation
  link, expand button; expanded area lists attributes as key and value.
- **Variants:** compact 28, default 36; correlated or nearby-uncorrelated (labelled "Not correlated").
- **Props:** `timestamp`, `level`, `message`, `attributes`, `expanded`, `correlation`, `density`.
- **States:** hover, focus and active on the row toggle; loading is a skeleton row.
- **Rules:** message in primary text, not severity color. One line collapsed, wrapped when expanded. Order
  chronologically. Render log content as text, never as markup.

### Metric card

- **Anatomy:** label with source role ("Application host" or "DataSnoop platform"), value with unit, meter,
  timestamp of the measurement.
- **Variants:** percentage with meter, count, duration.
- **Props:** `label`, `source`, `value?`, `unit`, `measuredAt?`, `freshness: "available" | "stale" | "missing"`.
- **States:** stale shows the value with its age, clock icon and dashed border; empty (missing) shows
  "Unavailable" and no number or meter; error says why; loading is a skeleton.
- **Rules:** never display 0 or a healthy color for missing data. The meter is neutral; do not imply a
  threshold or a cause.

### Tabs and navigation

- **Anatomy:** side navigation with the logo, the items Home, Incidents, Apps and Dashboards, and Platform and
  Settings at the bottom; tabs within a detail page. Each navigation item has a Lucide icon and a label; Incidents
  also shows the number of open incidents.
- **Surface:** the side navigation sits on `nav.bg` (`color.bg.surface`) with a `color.border.default` edge. Items are inset
  12 px, 200 px wide, with `corner.control`. Unselected items have no tint.
- **Variants:** side navigation 224 px, horizontal tabs 40 px high.
- **Props:** `items`, `current`, `onSelect`, `disabled`.
- **States:** current uses a `color.accent.on-selected` label, the selected background (navigation only) and a
  2 px accent indicator.
- **Rules:** navigation uses links with `aria-current="page"`; in-page tabs use the ARIA tabs pattern.

### Banner

- **Anatomy:** icon, title, one sentence, optional action button.
- **Variants:** interrupted (dashed), warning (degraded or delayed), danger, info (recovering), stale.
- **Props:** `kind`, `title`, `message`, `action`, `busy`.
- **Copy:** "Live updates were interrupted and may be incomplete." with "Refresh history". "Some telemetry is
  delayed. Refresh history to reconcile."
- **Rules:** place above the data it affects and keep it until the condition ends. Not a toast.

### Empty state

- **Anatomy:** title, explanation, optional action. No illustration.
- **Props:** `title`, `message`, `action`.
- **Rules:** say what was checked: "No request activity in this time window." For logs: "No correlated logs were
  received for this operation." Never imply that nothing happened.

### Skeleton

- **Anatomy:** flat blocks matching the final layout, 12 px lines.
- **Variants:** line, row, card. **Props:** `variant`, `count`.
- **Rules:** opacity pulse only, no shimmer gradient. Set `aria-busy` on the region and provide hidden text such
  as "Loading endpoint activity". Use only for the first load; refreshes keep old data visible and marked.

### Error state

- **Anatomy:** danger icon, title, plain cause, retry button, optional technical detail in mono.
- **Props:** `title`, `message`, `detail`, `onRetry`, `retrying`.
- **Rules:** say what failed and what to do. Never show secrets or tokens. Distinct from empty.

### Health summary

- **Anatomy:** one line with a count each for failing, degraded and healthy applications: value in `text.metric`,
  state shape and words ("1 app failing", "1 degraded", "1 healthy"), all in the state color. No card around it.
- **Props:** `failing`, `degraded`, `healthy`.
- **Rules:** counts keep the same order, worst first. Never count an application that sent nothing as healthy.

### Incident row

- **Anatomy:** state chip (shape and word), application name in `text.code-large`, the measured value with its limit in `text.code`,
  server, age with a clock icon, and a chevron. Rows share one card with 1 px dividers.
- **Variants:** Failing, Degraded.
- **Props:** `state`, `name`, `message`, `server`, `age`.
- **Rules:** the age matches the time above the limit in the application's pulse strip. Failing first.

### App health row

- **Anatomy:** one full-width card per application: name (`text.code-large`), state chip and server count; three numbers in
  `text.metric-large`, each with its label and a change indicator; a pulse strip with its axis line. The strip takes at
  least half of the row.
- **Variants:** Failing (square with cross, `color.status.danger.fg`), Degraded (triangle,
  `color.status.warning.fg`), Healthy (check, `color.status.success.fg`).
- **Props:** `name`, `servers`, `state`, `metrics`, `changes`, `trend`.
- **Rules:** the numbers are the ones that matter for that application (for example requests, error rate and
  response time, or queue size, failed jobs and disk used). Headline numbers are current values compared with one
  hour ago. Only the number that is above its limit takes the state color. The card border is always 1 px
  `color.border.default`, never a status color. Rows stack so numbers align for comparison; do not replace them
  with a grid of equal cards. Failing first, then degraded, then healthy.

### Pulse strip

- **Anatomy:** 60 segmented bars, one per minute of the last hour: 8 px wide, 3 px apart, up to 70 px high,
  aligned to the bottom, cut into 6 px segments with 2 px gaps over a `color.meter.track` of the same segments.
  Under it, one caption line: the measure and its scale (and the limit), the duration above the limit, and "now".
- **Color:** bars use `color.meter.fill`. Bars above the limit take the application's state color.
- **Limit:** a dashed 1 px line in `color.text.primary`. A healthy application has no limit line.
- **Duration:** state shape and text, such as "Above limit for 12 min", matching the open incident. Missing
  minutes inside that period are counted in the same text ("· 2 min without data").
- **Props:** `minutes: (number | null)[]`, `scaleMax`, `limit?`, `measure`, `state`.
- **Rules:** height is proportional to the measured value on the written scale. A missing minute is a dashed
  outline at full height, never a zero-height or healthy bar, and is also stated in text. Bars above the limit
  must remain readable without color, against the line. No gradients, glows or animation.

### Change indicator

- **Anatomy:** 12 px icon and text in `text.code-small`, both `color.text.secondary`.
- **Variants:** up (`arrow-up`), down (`arrow-down`), flat (`minus`, "no change"), unavailable
  (`clock`, "No earlier data").
- **Props:** `direction`, `value?`.
- **Rules:** state the size of the change (the icon gives its direction) and, once per screen, the period
  compared. Stay neutral: whether a rise is good depends on the number, not on its direction.

## Patterns

### Home

Page title with its title detail; on the same line, the period compared and, for mock data, a sample-data label.
Then the health summary, the open incidents as incident rows, and one app health row per application. It answers
"is anything wrong right now?" before any detail.

### Filter bar

Order: service select, time range, search, then filter chips for route, status and severity, then "Clear all".
One row, wrapping with 8 px gaps. Active filters apply to endpoints, occurrences and logs alike, and persist in
the URL.

### Endpoint overview

Filter bar, then a data table: Route (mono), Requests per second, Errors (count and rate), Duration, Last error.
Default sort by error impact. A row opens the endpoint's occurrence list (timestamp, status badge, duration).
Degraded data shows a warning banner above the table. Loading, empty and error use the components above.

### Failed request detail

Title: method, route, status badge, duration and timestamp. Sections in order: request attributes,
**Correlated logs** (log rows), **Host context** (metric cards for CPU, memory, disk). Host context carries the
note "This is context, not a cause." Nearby uncorrelated logs, if ever shown, sit in a separate labelled list.

### Live view

Header with connection indicator and pause button; a bounded list of log rows and error operations, newest at
the bottom. Auto-scroll stops when the user scrolls up and offers "Jump to latest". Interrupted shows the
interrupted banner with a visible gap marker in the list; recovering shows "Reconciling with persisted
history…". State the list limit.

### Diagnostics

One table of signals (Operations, Logs, Host measurements): connection indicator, last received, hint. Missing
signals give an action, for example "Add the DataSnoop slog handler." Application host and DataSnoop platform
host are separate, labelled groups. Ingestion outcomes show accepted, rejected, throttled and dropped counts
with the restart time, so a counter reset is not read as an improvement.

## Do / Don't (Anti-AI Slop)

| Do | Don't |
|---|---|
| Flat neutral surfaces with 1 px borders | Purple or blue gradients, gradient text, glows |
| Shadows only on floating layers | Heavy or layered card shadows |
| 6 px controls, 10 px cards | Pill radius on buttons, inputs, cards or badges |
| Neutral primary buttons | Accent or status colors as general decoration |
| Label and shape with every severity | A colored dot or stripe as the only signal |
| Dense, aligned tables with tabular figures | Oversized cards for single numbers, centered numeric columns |
| Plain sentences ("Connection lost") | Slang, jokes, mascots, themed status words, emoji as icons |
| Purple only for selection, current location, neutral focus and the title detail | Real artist names, likenesses or lyrics; drug imagery; palm-and-lowrider clip art |
| "Unavailable" for missing data | Zeros, green states or blank charts for missing data |
| Skeletons shaped like the content | Full-page spinners and shimmer effects |
| Real data or clearly labelled sample data | Invented metrics, fake trends, "AI insight" boxes |
| Glass-free, opaque panels | Frosted blur, decorative grids or noise backgrounds |
