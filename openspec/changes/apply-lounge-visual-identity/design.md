# Design

## Context

`apps/lounge` is one `App.tsx` with five exported components, no CSS and no `public/` folder. `App.test.ts` asserts on rendered text. Data is inline. Vitest runs in a Node environment with static rendering. See proposal.md for motivation and `DESIGN.md` for the visual rules.

## Goals / Non-Goals

**Goals:** adopt the system with plain CSS custom properties; keep the exported component names and props, so the API work can later replace the data without restyling.

**Non-Goals:** a shared component package; visual regression tooling.

## Decisions

- **Consume tokens in place.** `main.tsx` imports `../../../design/tokens/tokens.css`. A copy inside the app was rejected because it would drift from the source.
- **Plain CSS and small components.** One stylesheet with `ds-` classes, and presentational components in `src/components/` (badges, connection indicator, banner). Only what the current screens use. A UI library was rejected: `DESIGN.md` calls for plain CSS.
- **Fonts from `@fontsource` packages.** Versioned, OFL-1.1 and bundled by Vite. Committing font binaries or linking a font CDN were rejected. Only the used weights (Inter 400, 500, 600; JetBrains Mono 400, 500) are imported.
- **Logo imported from `design/logo/final/`** with `<picture>` switching on `prefers-color-scheme`, using the small wordmark cut (100 to 199 px).
- **Icons copied to `public/`.** The manifest and `head-snippet.html` expect them at `/`. Pointing Vite's `publicDir` at `design/logo/final/` would publish every logo file and document. A test compares the copies byte for byte.
- **No navigation shell yet.** The 224 px side navigation needs routes and a Settings page that do not exist. The header holds the wordmark and the service and time-window selects, and sections stack in a column of at most 1440 px. Anchor links posing as navigation were rejected.
- **Native `<select>`**, as `DESIGN.md` prefers.
- **Existing data only.** The table columns are Route, Requests, Errors (count and rate) and Duration. The log row has no timestamp or expand control. The CPU metric card keeps "near this request" and shows no measurement time. Diagnostics has no "last received" column. These are gaps against `DESIGN.md` that close when real data exists.
- **"Refresh history" stays inert**, as today.
- **Existing tests stay unchanged.** New assertions go in new test files.

## Risks / Trade-offs

- [The `ci/run-only-affected-checks` branch maps `design/tokens/` and `design/logo/` to areas that do not run Lounge checks] → Today's CI on `main` runs everything. If that branch merges first, those two paths should also select `lounge`. This change does not edit CI; raise it with that work.
- [Static-render tests cannot prove appearance] → A visual pass in both themes and at narrow width, with screenshots.
- [Copied icons drift] → Byte-comparison test.
- [`openspec/config.yaml` asks each apply iteration to persist progress in `docs/roadmap/current.md`] → For this change, record evidence in `tasks.md` only; another session is working from that file.
