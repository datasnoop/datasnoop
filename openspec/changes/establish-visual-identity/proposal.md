# Proposal

## Why

DataSnoop has no visual identity beyond one positioning paragraph. The Lounge already has views for the endpoint overview, incident detail, live view and connection diagnostics, but they are unstyled and show hard-coded data. Defining the identity and restyling the investigation journey before connecting those views gives the product a recognizable personality and gives later work a concrete target.

## What Changes

- Define the brand: logo, color palette, typography and tone of voice, inspired by 1990s West Coast hip-hop culture.
- Set where the theme appears: expressive in brand moments, calm and plain on investigation screens.
- Document a design system with named tokens and only the components the first screens need.
- Deliver browsable mockups that restyle the existing Lounge investigation views: the service overview, the failing endpoint and its correlated logs.

User-observable outcome: a person can open the mockups in a browser, walk from the service overview to the logs of a failing request, and recognize DataSnoop's identity.

Non-goals:

- Changing the Lounge code or connecting it to data; a later change applies the design.
- Building a landing page or marketing site (the identity only states how the theme applies there).
- Screens for alerts, live view, settings or onboarding.
- A light theme.
- AI features; their exploration is recorded in `docs/roadmap/opportunities.md`.

## Capabilities

### New Capabilities

- `visual-identity`: How DataSnoop looks and speaks: theme placement, readability, status presentation, originality and reusable design definitions.

### Modified Capabilities

None. The `request-investigation` and `host-monitoring` specs define what these screens show; this change defines how they look and does not change their required behavior.

## Impact

- Adds design documentation and static assets under `docs/design/`.
- Adds no application code, API, data model or runtime dependency.
- Follows the archived `investigate-single-service-errors` change. The work to connect its parts end to end, listed in `docs/roadmap/current.md`, waits for a follow-up change.
