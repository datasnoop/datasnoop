# DataSnoop logo usage

The logo is monochrome. It never takes an accent, severity or status color, and brand colors are
not defined here.

- Standalone logo files are pure black or pure white.
- In the product UI, the logo takes the primary text color of the active theme. Inline the SVG,
  remove its fixed `fill` attributes, fill it with `currentColor` and set `color: var(--ds-logo-fg)`.

## Files

| Use | File |
| --- | --- |
| Wordmark on light / dark, 200 px wide and up | `datasnoop-wordmark-black.svg` / `-white.svg` |
| Wordmark from 100 px to 199 px wide | `datasnoop-wordmark-small-black.svg` / `-white.svg` |
| Mark on light / dark, 32 px and up | `datasnoop-mark-black.svg` / `-white.svg` |
| Mark below 32 px | `datasnoop-mark-small-black.svg` / `-white.svg` |
| App icon | `datasnoop-app-icon.svg`, `apple-touch-icon.png`, `icon-192.png`, `icon-512.png`, `maskable-512.png` |
| Source of the 16 and 32 px raster favicons (small cut on a tile) | `datasnoop-app-icon-small.svg` |
| Favicon, tab sizes (small cut) | `favicon.svg`, `favicon-16.png`, `favicon-32.png` |
| Favicon, 48 px (regular eye) | `favicon-48.png` |
| Favicon bundle (16, 32, 48) | `favicon.ico` |
| Web setup | `site.webmanifest`, `head-snippet.html` |

The eye-D is the "D" of the wordmark and, alone, is the small mark. The small cut has a
flat lid, a rounded pupil offset to the right and a flatter eye shape, so the sideways glance
survives at small sizes.

Sizes are CSS or layout pixels. `favicon-32.png` is the high-density rendering of a 16 px tab
icon, so it uses the small cut, like `favicon.svg`.

The raster favicons are a white mark on a black tile. `favicon-16.png` and `favicon-32.png` are
rendered from `datasnoop-app-icon-small.svg`, `favicon-48.png` from `datasnoop-app-icon.svg`, and
`favicon.ico` bundles the three.

## Clear space

- Wordmark: keep free space of half the height of the "D" on all sides.
- Mark: keep free space of one quarter of the mark's height on all sides.

The SVG files are cropped tight or nearly tight, so add this space in the layout.

## Minimum size

- Wordmark: 100 px wide on screen (small cut).
- Mark: 16 px (small cut).

Print minimums have not been tested.

## Do not

- Place the eye-D next to the wordmark: the wordmark already contains it.
- Replace the eye-D with a plain "D", or set the name in a font.
- Mirror or rotate the mark, move the pupil, or close the eye.
- Use the regular eye below 32 px, or the small cut at large sizes.
- Stretch, outline, add gradients or shadows, or recolor.
- Put the black logo on a dark or busy background, or the white one on a light background.

## Web notes

`favicon.svg` turns white in a dark color scheme. The ICO and PNG favicons carry their own black
tile, so the mark stays legible on light and dark tab bars in clients that ignore the SVG.
The paths in `head-snippet.html` and `site.webmanifest` assume the files are served from `/`.
