# Design

## Context

`apps/lounge/src/App.tsx` renders the endpoint overview, incident detail, live view and connection diagnostics on one page with hard-coded data, and no styles or assets exist. `docs/product/vision.md` already states that the themed identity is a layer over a trustworthy experience. See proposal.md for motivation.

## Goals / Non-Goals

**Goals:**
- A small design system that the Lounge can later consume without translation.
- Mockups that cover one journey: overview, failing endpoint, correlated logs.

**Non-Goals:**
- Changes to the Lounge code.
- A component library, build tooling or framework selection.
- Changes to OTLP contracts, the normalized domain model or persistence; none are affected.

## Decisions

- **Restyle the existing views.** The mockups start from the content, filters and states already in the Lounge. Splitting the single page into linked screens is part of the design. Alternative: design from a blank page, rejected because it would discard behavior that already has tests.
- **Static HTML and CSS mockups in `docs/design/mockups/`.** They live in the repository, open in any browser and reuse the real tokens. Alternative: an external design tool, rejected because the state would live outside versionable files.
- **Tokens as CSS custom properties in `docs/design/tokens.css`.** The Lounge can import them directly. Alternative: a JSON token pipeline, unnecessary with one consumer.
- **Dark theme only.** Fewer combinations to design and verify. A light theme resumes on user demand.
- **The owner chooses the direction.** Present two or three distinct directions, each with logo, palette and type shown on the same log screen, before building the system. Alternative: deliver one finished direction, rejected because taste is the point of this change.
- **Fabricated sample data, shared across mockups**, using the product terms in `docs/product/glossary.md`, including empty and missing-log states.

## Risks / Trade-offs

- [The theme hurts readability] → Judge every direction on the log screen and measure contrast.
- [Design work grows without a product] → Limit scope to three screens and the components they use.
- [Mockups promise data the backend cannot provide] → Show only data required by the `request-investigation` and `host-monitoring` specs. Some of it is not yet exposed by the API.
- [A font or asset fails to load] → Bundle it locally and declare a fallback font stack.
