# Tasks

Complexity: normal - presentation-only work in one application, guided by an existing design system.

Constraints for every task: do not edit `docs/roadmap/current.md`, `.github/`, `apps/api`, `sdk/go`, `design/`, `DESIGN.md` or `apps/lounge/src/App.test.ts`; do not call the API. Record evidence in this file.

## 1. Foundations

- [ ] 1.1 Add `@fontsource/inter` and `@fontsource/jetbrains-mono`, import the used weights and `design/tokens/tokens.css`, and add base styles (canvas, text, type, focus ring, gutters). Verify `npm run build` in `apps/lounge` emits the font files and the built output references no external host for fonts.
- [ ] 1.2 Add a test that every `var(--ds-*)` used by the Lounge stylesheets exists and that they hold no raw color. Verify it passes, and fails on a temporary `#fff`.

## 2. Brand

- [ ] 2.1 Copy the icons and `site.webmanifest` to `apps/lounge/public/` and apply `head-snippet.html` to `index.html`. Verify with a test that each copy equals its file in `design/logo/final/`.
- [ ] 2.2 Add the header with the theme-matched wordmark, service and time-window selects and the "Sample data" label. Verify with a rendering test.

## 3. Screens

- [ ] 3.1 Endpoint overview: data table with sorting by error impact unchanged, error rate, right-aligned numeric columns, skeleton, empty state and degraded banner above the rows. Verify with tests for the four states, including zero requests.
- [ ] 3.2 Failed request: status badge, filter selects, log row with severity badge, CPU metric card and the "This is context, not a cause." note. Verify with a test that each badge has a text label and shape.
- [ ] 3.3 Live View: connection indicator for connected and recovering, interrupted banner with a tinted "Refresh history" button, recovering banner. Verify with tests for the three states.
- [ ] 3.4 Diagnostics: signals table with connection indicators and hints, with application host and DataSnoop platform host in separate labelled groups. Verify with tests for observed and not-observed signals.

## 4. Integration

- [ ] 4.1 Run the app and check Dark, Light, widths of 1440 px and 375 px, and keyboard focus. Save screenshots outside the repository and show them to the maintainer; if no browser is available, report this task as unverified.
- [ ] 4.2 Run `make quality` and `make build` and verify both pass with `App.test.ts` unchanged.
