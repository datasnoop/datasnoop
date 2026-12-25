# Design

## Context

`tools/figma-plugin` generates variables, styles and 28 component sets from the tokens, and syncs them without replacing existing items. It manages three pages, the Starter limit. It does not import the logo. See proposal.md for motivation.

## Goals / Non-Goals

**Goals:** a Home screen that looks like DataSnoop and stays in sync with the library. **Non-Goals:** a generic screen generator.

## Decisions

- **The plugin draws the screen.** The Figma connection used by the agent cannot place local components, set fonts other than Inter, or add pages.
- **Visual direction: "the last hour at a glance".** Each app is a full-width row: state, name and servers on the left, large monospace numbers with their change in the middle, and a **pulse strip** on the right. The strip has one bar per minute: height is the measured value and state changes its color; a missing minute is a gap. It carries the identity through data, as an abstract beat-like rhythm, with no decorative art, gradients or glows. Incidents sit above the rows. Three equal cards, as in the first draft, were rejected: they compare apps poorly and look generic.
- **Brand:** the eye-D and wordmark from `design/logo/final/`, inlined by `build.js` and created as vectors, monochrome and bound to `color.text.primary` in each theme (maintainer's choice on 2026-12-25 after a color study). Purple marks only the current location.
- **Existing tokens only.** Numbers use `text.metric`; bars use meter and status colors. A missing token is raised with the maintainer before being added.
- **Pages:** the components page, the heaviest, is renamed `01 · Design System`; foundations and patterns move into it as whole sections, so ids survive. The patterns page is renamed `02 · Screens`. The emptied foundations page is removed only if nothing is left on it. A page per group was rejected because it leaves no free page; a second file, because Starter files cannot share components.
- **Navigation:** Home, Incidents, Apps, Dashboards; Platform and Settings at the bottom. The `Side Navigation` component is updated to match.
- **Design guidance:** the Impeccable skill's operate mode and craft floor guide the work. `DESIGN.md` stays the authority.

## Risks / Trade-offs

- [Moving nodes between pages could touch the maintainer's edits] → Move whole nodes, test with edited layers, and the plugin saves a version first.
- [The mock cannot show appearance] → The maintainer runs it in Figma and reviews; expect one round of adjustments.
- [Figures look like real product capability] → Sample data label; several apps and alerts are not supported by the backend yet.
