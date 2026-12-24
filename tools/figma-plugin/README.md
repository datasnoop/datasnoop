# DataSnoop Figma library builder

A local Figma development plugin that builds the DataSnoop design library (variables, styles,
components and patterns) from the design token files. Run it once in Figma Desktop.
It has no runtime dependencies and no network access.

## Run

1. Open **Figma Desktop** and a design file that is empty (a single empty page such as `Page 2` is fine).
2. **Plugins > Development > Import plugin from manifest…** and pick `manifest.json` in this folder.
   From WSL, browse to it through `\\wsl.localhost\<distro>\...\datasnoop\tools\figma-plugin`.
   If Figma cannot load it from the network path, copy `manifest.json` and `code.js` to a Windows folder
   and import from there.
   Build `code.js` first (`node build.js`); it is not committed.
3. **Plugins > Development > DataSnoop Library Builder.** A preview window lists what would change.
   Nothing is written until you press **Apply**; **Cancel** (or closing the window) writes nothing.

## Rebuild after token changes

```bash
node build.js [tokenDir] [--theme dark|light]
```

`tokenDir` defaults to `../../design/tokens`. `--theme` chooses the semantic
collection the `Component` variables alias (default `dark`); the other theme's variants bind that
theme's semantic variables directly. `code.js` is generated; edit `src/plugin.js`
(what the library contains) or `src/sync.js` (how it is written to the file).

Then run the plugin again in the same Figma file to update the library.

An update runs in batches by default: each run writes about 150 variants, then closes and asks you to run
it again, until it reports *library updated*. Pages and deprecations are written in the last batch. The
window shows progress and keeps any error on screen; if a run never finishes (for example the tab
crashes), the next run says which component it was on.

## What it creates

| Item | Content |
|---|---|
| Pages | `01 · Foundations`, `02 · Components`, `03 · Patterns & Overview` |
| Collections | `Primitives`, `Semantic · Light`, `Semantic · Dark`, `Component` (one mode each) |
| Styles | 10 text styles, Light and Dark effect styles for both elevations |
| Components | Buttons; Inputs & Filters; Badges / Severity; Data Display / Table Primitives; Feedback / States |

Token names use `/` in Figma because variable names cannot contain `.` (`color.bg.canvas` becomes
`color/bg/canvas`). Each variable carries its CSS name as Web code syntax. Typography and shadow tokens
become styles, not variables.

## Updating

Existing variables, styles, components and variants are changed in place, so their ids, component keys and
your instances stay. The plugin reads the file first and compares, for every tracked property, what it last
wrote, what the file has now and what the source says:

| File | Source | Result |
|---|---|---|
| unchanged | changed | **Update** |
| edited by you | unchanged | **Keep** your edit |
| edited by you | changed | **Conflict**: your version is kept, unless you tick *Overwrite conflicts with source values* |
| deleted by you | any | **Deleted**: reported and not recreated |

- **Restore** deleted items by ticking *Recreate items I deleted*, or before that with Undo / version history.
  A layer you moved out of its parent also counts as deleted, so restoring it makes a second copy.
- *Overwrite* applies only to conflicts. To discard an edit that is not a conflict, undo it in Figma.
- Tokens, variants and components that left the source are **kept** and get a `[Deprecated: …]` description
  (reported on the run that marks them). Obsolete documentation or anatomy layers are removed only if you
  never edited them and they contain nothing of yours.
- A run with nothing new writes nothing. Before writing an update, the plugin saves a version history entry.
- The file is read again after you press Apply, so edits made while the preview was open are respected.
- Items are recognised by hidden plugin data, not by name. Copies you make are yours and are ignored.

### Tracked properties

Only these are compared and written:

- **Variables:** name, value or alias, Web code syntax. **Collections and pages:** name.
- **Styles:** name; font, size, line height and letter spacing; shadow effects.
- **Components:** text and boolean property defaults, layer-to-property links.
- **Layers:** name, visibility, fills, strokes, dash pattern, stroke weight, corner radius, padding, gaps,
  Auto Layout direction, alignment, wrapping and sizing mode, fixed width and height, their variable
  bindings, text content, text style, underline, horizontal alignment, effect style, rotation, absolute
  positioning, stretch, vector paths.
- **Instances the plugin placed:** main component, property values, size overrides, text overrides.

### Edits that are not detected

Opacity, blend mode, effects added to a layer without a plugin effect style, constraints, layer order,
position, hug-content sizes, focus ring geometry, export settings, variable scopes, extra modes,
descriptions, prototyping, and other overrides inside instances. The plugin does not write these on existing
items, but Figma itself can reset some of them when a tracked property of the same layer is written (for
example on a component swap or a resize). Layers, variants, variables and styles you add are never touched.

## Safety

- The first build only runs in a file whose pages are all empty, three pages at most. It reuses empty pages
  by renaming them.
- It stops without changes if a variable collection or style it needs to create already exists and is not its
  own, if a token changed type, or if Inter or JetBrains Mono is unavailable.
- A first build that fails is rolled back.
- A failed **update** cannot be rolled back by the plugin: it deletes nothing on failure, but writes made
  before the error stay. Use Undo (Ctrl+Z) or the version history entry, or fix the cause and run again.
  Closing the plugin while it is applying has the same effect, for a first build too.

## Verify

Automated (Node 18 or later):

```bash
node build.js && node test/smoke.js [tokenDir]   # mock `figma` object, end to end
npm install && npm run typecheck                 # optional, needs the dev dependencies
```

The smoke test uses a mock with no layout engine and no propagation from main components to instances.
In real Figma, check:

1. Three pages, and no overlapping or clipped content. Focus rings sit 2 px outside controls (inside rows).
2. Variables panel: four collections; semantic and component values show aliases.
3. A `Buttons/Button` instance offers Variant, Size, State, Label and Show icon.
4. **Run it a second time without changes: the preview must say "Already up to date".** Anything listed there
   means Figma reports a value differently than the mock; do not apply with overwrite before checking.
5. Edit one variable and one component layer, run again: both appear under *Keep*.
6. Swatch names and values on `01 · Foundations` match `tokens.css`; vector icons look right.
7. The spec's layer audit: no names such as `Frame 42`.

## Known limits

- Starter allows one mode per collection, so every component is a set with a `Theme` property (Dark,
  Light). A component token change reaches Light variants only by running the plugin again.
- No prototype interactions; states are variant properties.
- Icons are simple placeholder shapes, not an icon set. The logo is not imported.
- New layers and variants are added next to their siblings; existing items are never reordered.
