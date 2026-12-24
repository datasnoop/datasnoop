# Design tokens

Visual rules are in [`DESIGN.md`](../../DESIGN.md).

| File | Content |
|---|---|
| `build_tokens.py` | Source of all values. Edit this, not the generated files. |
| `primitives.tokens.json` | Color scales, space, radius, border width, size, font, duration, easing |
| `semantic.dark.tokens.json`, `semantic.light.tokens.json` | Same names; colors per theme, plus type, spacing, corner, stroke, control, density, layout, motion, elevation |
| `component.tokens.json` | Per-component tokens; aliases only |
| `tokens.css` | CSS custom properties (`--ds-` prefix); Dark default, `[data-theme]` and `prefers-color-scheme` |
| `palette.json` | Generated input for the brand-identity color export, with its audit result |
| `tokens.dark.tokens.json`, `tokens.light.tokens.json` | Color export from `export_tokens.py --dtcg-per-mode` |
| `color-vision.json` | Simulated protanopia, deuteranopia and tritanopia for severity, success and accent |
| `check_tokens.py` | Verification (stdlib only) |

Format: DTCG 2025.10 (`$type`, `$value`, `{alias}`; colors and dimensions are objects).

## Regenerate and verify

```bash
python3 design/tokens/build_tokens.py       # add --check to compare without writing, as CI does
python3 design/tokens/check_tokens.py       # add -v to list the tightest contrast pairs
```

To refresh the color export, run the `brand-identity` skill scripts from `design/tokens/`:

```bash
python3 <skill>/scripts/palette_audit.py palette.json --write
python3 <skill>/scripts/export_tokens.py palette.json --out . --formats dtcg --dtcg-per-mode
```

`export_tokens.py` also writes a combined `tokens.dtcg.json`; it is redundant and not kept.
`color-vision.json` was measured once with the skill's `colorlib.py`; repeat that measurement if severity,
success or accent colors change. `check_tokens.py` does not recompute it.

## How the color export differs from the semantic files

The export holds color only and uses a fixed set of 16 roles. `check_tokens.py` verifies that these are equal:

| Export role | Semantic token |
|---|---|
| `role.background`, `role.surface`, `role.surface-alt` | `color.bg.canvas`, `color.bg.surface`, `color.bg.subtle` |
| `role.border`, `role.text`, `role.text-muted`, `role.link` | `color.border.default`, `color.text.primary`, `color.text.secondary`, `color.text.link` |
| `role.primary`, `role.on-primary` | `color.action.primary.bg`, `color.action.primary.fg` |
| `role.accent`, `role.on-accent`, `role.focus` | `color.accent.default`, `color.accent.on`, `color.focus.ring` |
| `role.success`, `role.warning`, `role.danger`, `role.info` | the `fg` of the matching `color.status` group |

Other differences: severity, stale, interrupted, hover, selected, meter and shadow colors are only in the
semantic files; the export adds `color.brand.brand-1`, and a `color.primary.*` scale identical to `color.purple.*`
because the palette contract requires a brand scale named `primary`.

## Audit result and color vision

The palette audit passes with 0 gates, 1 heuristic warning (the neutral primary and the accent are close in
lightness in one theme; accepted because the accent is never a button fill) and informational notes (decorative
borders below 3:1, and `#530099` at the sRGB gamut edge, which matters for print only).

`color-vision.json` compares the accent with every severity and status color. The smallest CIEDE2000 distance
across normal vision and the three simulations is 19.0 in Dark and 10.3 in Light. Some severity colors are still
close to each other, so `DESIGN.md` requires labels and shapes.

The tightest accent contrast is the Dark focus ring on `color.bg.active`: 3.21:1 (minimum 3:1).

## Figma (Starter plan)

Starter allows one mode per variable collection, so use separate collections with identical variable names:

1. `Primitives`: import `primitives.tokens.json` (colors and numbers).
2. `Semantic Light` and `Semantic Dark`: one collection per semantic file, aliasing `Primitives`.
3. `Component` (optional): it aliases semantic names, so on Starter it can bind to one theme only. Keep it
   pointing at Dark, or bind component layers directly to the semantic collections.

Typography and shadow composites become Figma text and effect styles, not variables. Cross-collection alias
import has not been tested with these files; the two `tokens.*.tokens.json` files are self-contained and are the
simplest color-only import.
