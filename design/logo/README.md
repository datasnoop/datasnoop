# DataSnoop logo concepts

**Chosen: A, solid Side-Eye D, used as the "D" of the wordmark.** The maintainer made this
choice. The export kit is in [`final/`](final/) with [usage rules](final/USAGE.md). The
"Concept round" section below records the concepts as they were reviewed.

## Final logo

![Final logo tests](test-final.png)

Changes from concept A:

- The eye-D replaces the typed "D" at cap height, with no separate symbol beside the name.
- Spacing from "D" to "a" was compared at 8, 11 and 14 units; 11 was picked by eye.
- Round letters overshoot the flat ones by about 1 unit, and the "S" by 1 unit at each end.
  The "o" pair has 2 units more space.
- A small cut of the eye (flat lid, rounded pupil offset to the right, soft-box eye shape, on a
  16 px grid) is used below 32 px. The maintainer chose it over a square-pupil cut and a
  rounder-eyed one. The favicons for 16 px tabs, including the 32 px high-density PNG and
  `favicon.svg`, use it; `favicon-48.png` uses the regular eye.

Measured: `svg_audit.py` scores 98 to 100 on the SVG files in `final/`, with informational notes
only (tight extra-wide wordmark, coordinate precision, off-centre regular mark, `<style>` block
in `favicon.svg`). No `<text>`, no gradients. The 16 px, 24 px and icon renders were checked by
eye on the sheet above.

Judgment: the small cut reads as a sideways glance at 24 px. At 16 px the pupil rounding is
barely visible and it is slightly softer than the square cut that it replaced. This was not user tested,
and no trademark search or real browser-tab check was done.

## Color

The logo stays monochrome. A color study found that a hue would collide with the meaning of the
accent color, so no brand hue was adopted. Standalone files are pure black or white, and the
product UI draws the logo in the primary text color through the `logo.fg` token. Raster favicons
use a black tile so that the white mark does not depend on the browser's tab color. See the
[usage rules](final/USAGE.md).

## Concept round

![Concept overview](concept-overview.png)

## Concepts

| | A · Side-Eye D | B · Pulled Row | C · Periscope |
| --- | --- | --- | --- |
| Mark type | Letterform with negative space | Abstract, modular | Pictorial, single silhouette |
| Idea | A "D" whose counter is an eye glancing sideways. | One log row pulled out of the stack: the request you were looking for. | A periscope that looks around the corner into what you cannot see. |
| Construction | D with a half-disc counter and a half-disc pupil | Three 64-unit bars; the middle one shifts and ends round | 72-unit tube with 45° mirror cuts and a half-disc lens |
| Symbol | [SVG](concept-a-side-eye-symbol.svg) | [SVG](concept-b-pulled-row-symbol.svg) | [SVG](concept-c-periscope-symbol.svg) |
| Lockup | [SVG](concept-a-side-eye-lockup.svg) | [SVG](concept-b-pulled-row-lockup.svg) | [SVG](concept-c-periscope-lockup.svg) |
| Test sheet | [PNG](test-a-side-eye.png) | [PNG](test-b-pulled-row.png) | [PNG](test-c-periscope.png) |

All three use a 256 × 256 canvas, one flat color and no `<text>`. They share one wordmark,
drawn as geometry (24-unit stem, circular bowls), so the comparison is about the symbol.

Theme: the West Coast influence is limited to the heavy, rounded geometry. No artist,
lyric, catchphrase, cannabis or mascot reference is used.

## Measured results

SVG audit (`svg_audit.py`, heuristic score):

| | A | B | C |
| --- | --- | --- | --- |
| Symbol score | 99 | 100 | 100 |
| Lockup score | 99 | 99 | 99 |
| `<text>` elements | 0 | 0 | 0 |
| Gradients | 0 | 0 | 0 |

- A symbol: informational `off-centre-x` (left margin 32, right 16). Kept on purpose: the
  flat stem is visually heavier than the bowl, and the offset keeps edges on the 16 px grid.
- All lockups: informational `extra-wide` (4.7:1). A stacked lockup belongs to the export kit.

16 px render, black on white (threshold at 50% gray):

| | A | B | C |
| --- | --- | --- | --- |
| Ink coverage | 55.5% | 45.9% | 38.5% |
| Separate ink shapes (expected) | 1 (1) | 3 (3) | 2 (2) |
| Counter or gaps still open | Yes | Yes | Yes |
| Separate ink shapes when inverted | 1 | 3 | 2 |

One-color, inverted and squint (10 px blur at 256 px) renders are on each test sheet. These
were inspected by eye; they have no numeric pass threshold.

## Judgment

This section is opinion, not measurement. No user testing was done.

| Criterion | A | B | C |
| --- | --- | --- | --- |
| Says "look closely" | Strong | Weak without explanation | Medium |
| Distinctiveness | Good | Low: close to indent or alignment icons | Medium |
| Shape at 16 px | D is clear; the eye reads as a crescent and can look like a smile | Sharpest of the three | Legible, but reads as a hook or an "S" more than a periscope |
| Squint | Eye survives | Three bars survive | Lens merges visually with the head |
| Main risk | Playful "face" may feel less sober; repeats the "D" next to the wordmark | Generic | Metaphor may need explaining; empty lower-right corner |

## Recommendation

**Recommended (not decided): A · Side-Eye D.** It is the only concept that communicates
"snooping" without a caption, ties to the name through the initial, and adds personality
while the interface stays plain. Before adopting it, refine the pupil for 16 px, where the
sideways glance is much weaker than at 32 px and above.

Choose B if sobriety and small-size crispness matter more than recognition.

## Not done

- No shelf test is stored: it was checked against eight testing and monitoring marks from
  the skill library, which are third-party trademarks. None looked close to these concepts.
- No trademark search or reverse image search. One is needed before adopting a mark.
- Color, stacked lockups and small-size drawings wait for the concept choice.
- Rendering used CairoSVG; the marks were not checked in a real browser tab.
