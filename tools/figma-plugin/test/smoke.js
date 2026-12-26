'use strict';
// Runs code.js end to end against the mock. Usage: node build.js && [SMOKE_SHARD=i/n] node test/smoke.js
const assert = require('assert');
const { execFileSync } = require('child_process');
const fs = require('fs');
const os = require('os');
const path = require('path');
const vm = require('vm');
const { createMock } = require('./figma-mock');
const { parseIcon } = require('../svg');

const code = fs.readFileSync(path.join(__dirname, '..', 'code.js'), 'utf8');
const PAGES = ['01 · Design System', '02 · Screens'];

// `reply` answers the preview dialog; `source` is the plugin code to run.
async function run(mock, reply, source) {
  const errors = [];
  const context = vm.createContext({ figma: mock.figma, console: { log() {}, error: (...a) => errors.push(a) } });
  let resolve;
  const closed = new Promise((r) => { resolve = r; });
  mock.figma.closePlugin = (message) => { mock.state.closed = message; resolve(message); };
  mock.state.reply = reply || { type: 'apply' };
  mock.state.previews = [];
  mock.state.progress = [];
  mock.state.errorText = null;
  vm.runInContext(source || code, context);
  const message = await closed;
  const preview = mock.state.previews[0];
  const list = (key) => (preview ? preview.sections.find((s) => s.key === key).lines : []);
  return { message, errors, context, preview, list };
}

// The next version of the plugin: edit tokens and/or builder source.
function nextVersion(editTokens, replacements) {
  let source = code;
  if (editTokens) {
    source = source.replace(/^var TOKENS = (.*);$/m, (line, json) => {
      const tokens = JSON.parse(json);
      editTokens(tokens);
      return 'var TOKENS = ' + JSON.stringify(tokens) + ';';
    });
  }
  (replacements || []).forEach(([from, to]) => {
    assert(source.includes(from), 'source no longer contains ' + from);
    source = source.replace(from, () => to);
  });
  return source;
}

const token = (tokens, layer, name) => tokens[layer].find((t) => t.path === name);

async function library() {
  const mock = createMock();
  assert.match((await run(mock)).message, /library created/);
  return mock;
}

const variable = (mock, collection, name) => mock.variables.find((v) => v.collection.name === collection && v.name === name);
const value = (v) => Object.values(v.valuesByMode)[0];
const setValue = (v, x) => v.setValueForMode(v.collection.modes[0].modeId, x);
const find = (mock, page, name) => mock.figma.root._children[page].findOne((n) => n.name === name);
const ids = (mock) => mock.figma.root._children.reduce((out, p) => out.concat(p.findAll().map((n) => n.id)), []);
const pages = (mock) => mock.figma.root._children;
const markOf = (n) => (n.pluginData['datasnoop-ds'] || '').split('\n')[0];
// Root frames by their order: foundations, components, patterns, home.
const rootFrame = (mock, index) => pages(mock).reduce((all, p) => all.concat(p._children), [])
  .find((n) => markOf(n) === 'root:' + index);
const apart = (a, b) => a.x >= b.x + b.width || a.x + a.width <= b.x || a.y >= b.y + b.height || a.y + a.height <= b.y;
function assertNoOverlap(mock) {
  pages(mock).forEach((p) => p._children.forEach((a, i) => p._children.slice(i + 1).forEach((b) => {
    assert(apart(a, b), 'overlap on ' + p.name + ': ' + a.name + ' and ' + b.name);
  })));
}
const snapshot = (mock) => JSON.stringify({
  pages: pages(mock).map((p) => [p.name, p.findAll().length]),
  variables: mock.variables.length, collections: mock.collections.length,
  text: mock.textStyles.length, effects: mock.effectStyles.length
});

const tests = [];
const test = (name, fn) => tests.push([name, fn]);
let built;
let context;

test('source uses no syntax the Figma sandbox may reject', () => {
  const src = fs.readFileSync(path.join(__dirname, '..', 'src', 'plugin.js'), 'utf8');
  assert(!/\?\.[A-Za-z_[(]|\?\?|\.\.\.[A-Za-z_[{]/.test(src), 'optional chaining, ?? or spread found');
});

test('builds two pages from a file with one empty "Page 2"', async () => {
  built = createMock();
  const result = await run(built);
  context = result.context;
  assert.match(result.message, /library created/, JSON.stringify(result.errors.map((e) => String(e[0].stack || e[0]))));
  assert.deepStrictEqual(pages(built).map((p) => p.name), PAGES);
  assert.deepStrictEqual(pages(built).map((p) => p._children.length), [3, 1], 'foundations, components, patterns; home');
  // Compare nodes with ===: a failing strictEqual would diff the whole mock graph and exhaust memory.
  [0, 0, 0, 1].forEach((page, i) => assert(rootFrame(built, i).parent === pages(built)[page], 'root ' + i + ' on the wrong page'));
  assertNoOverlap(built);
});

test('collections, names and modes', () => {
  assert.deepStrictEqual(built.collections.map((c) => [c.name, c.modes[0].name]), [
    ['Primitives', 'Value'], ['Semantic · Light', 'Light'], ['Semantic · Dark', 'Dark'], ['Component', 'Value']]);
  const names = (c) => built.variables.filter((v) => v.collection.name === c).map((v) => v.name);
  assert.deepStrictEqual(names('Semantic · Light'), names('Semantic · Dark'));
});

test('every variable has a value and aliases resolve to the token values', () => {
  const byId = new Map(built.variables.map((v) => [v.id, v]));
  const end = (v, seen) => {
    const value = Object.values(v.valuesByMode)[0];
    assert(value !== undefined, v.name + ' has no value');
    if (value && value.type === 'VARIABLE_ALIAS') {
      assert(!seen.has(v.id), 'alias cycle at ' + v.name);
      seen.add(v.id);
      return end(byId.get(value.id), seen);
    }
    return value;
  };
  const get = (c, n) => built.variables.find((v) => v.collection.name === c && v.name === n);
  built.variables.forEach((v) => end(v, new Set()));
  const tokens = context.TOKENS;
  const collections = { primitives: 'Primitives', light: 'Semantic · Light', dark: 'Semantic · Dark', component: 'Component' };
  let aliases = 0;
  for (const layer of Object.keys(collections)) {
    for (const token of tokens[layer]) {
      if (token.type === 'typography' || token.type === 'shadow') continue;
      const variable = get(collections[layer], token.path.split('.').join('/'));
      assert(variable, 'missing variable ' + layer + ' ' + token.path);
      if (typeof token.value === 'string' && token.value.startsWith('{')) {
        aliases++;
        const target = byId.get(Object.values(variable.valuesByMode)[0].id);
        assert.strictEqual(target.name, token.value.slice(1, -1).split('.').join('/'), variable.name);
        if (layer === 'component') assert.notStrictEqual(target.collection.name, 'Component');
      } else assert.strictEqual(layer, 'primitives', 'literal value outside primitives: ' + token.path);
    }
  }
  assert(aliases > 300);
  assert.strictEqual(end(get('Component', 'button/primary/bg'), new Set()).r,
    end(get(tokens.componentTheme === 'dark' ? 'Semantic · Dark' : 'Semantic · Light', 'color/action/primary/bg'), new Set()).r);
  assert.strictEqual(end(get('Semantic · Light', 'color/bg/canvas'), new Set()).r, 0.9725);
});

function allNodes(mock) {
  return pages(mock).reduce((list, p) => list.concat(p.findAll()), []);
}

test('no default layer names, stray nodes or non-auto-layout frames', () => {
  allNodes(built).forEach((n) => {
    assert(!/^(Frame|Rectangle|Ellipse|Polygon|Text|Component|Group|Vector|Line)( \d+)?$/.test(n.name), 'default name ' + n.name);
    if (['FRAME', 'COMPONENT', 'COMPONENT_SET', 'INSTANCE'].includes(n.type)) {
      assert.notStrictEqual(n.layoutMode, 'NONE', 'no Auto Layout on ' + n.name);
    }
  });
  built.created.forEach((n) => assert(n.parent || n.removed, 'detached node ' + n.name));
});

test('component sets and variant counts', () => {
  const found = {};
  rootFrame(built, 1).findAll((n) => n.type === 'COMPONENT_SET' || (n.type === 'COMPONENT' && n.parent.type !== 'COMPONENT_SET'))
    .forEach((n) => { found[n.name] = n.type === 'COMPONENT_SET' ? n._children.length : 1; });
  assert.deepStrictEqual(found, {
    'Buttons/Button': 144, 'Buttons/Tinted Button': 180, 'Buttons/Icon Button': 48,
    'Inputs/Text Input': 12, 'Inputs/Search': 14, 'Inputs/Select': 64, 'Inputs/Select Option': 10,
    'Inputs/Select Menu': 2, 'Filters/Time Range Segment': 12, 'Filters/Time Range': 12,
    'Filters/Filter Chip': 22, 'Inputs/Retention Slider': 14,
    'Badges/Severity': 10, 'Badges/HTTP Status': 10, 'Badges/Connection': 8,
    'Feedback/Skeleton': 6, 'Feedback/Banner': 20, 'Feedback/Empty State': 4, 'Feedback/Error State': 4,
    'Table/Header Cell': 16, 'Table/Cell': 24, 'Table/Row': 20, 'Table/Table': 8,
    'Logs/Log Row': 104, 'Metrics/Metric Card': 30, 'Navigation/Tab': 12, 'Navigation/Nav Item': 84,
    'Navigation/Side Navigation': 2, 'Health/Change Indicator': 8, 'Health/Pulse Strip': 6,
    'Health/Summary': 2, 'Health/Incident Row': 4, 'Health/App Row': 6
  });
  const total = Object.values(found).reduce((a, b) => a + b, 0);
  console.log('     ' + Object.keys(found).length + ' components/sets, ' + total + ' component nodes');
});

test('component property references point at declared properties', () => {
  rootFrame(built, 1).findAll((n) => n.componentPropertyReferences).forEach((n) => {
    let p = n.parent;
    while (p && p.type !== 'COMPONENT' && p.type !== 'INSTANCE') p = p.parent;
    if (!p || p.type === 'INSTANCE') return;
    const owner = p.parent.type === 'COMPONENT_SET' ? p.parent : p;
    Object.values(n.componentPropertyReferences).forEach((key) => assert(owner._defs[key], n.name + ' ' + key));
  });
});

test('patterns use instances and carry their overrides', () => {
  const root = rootFrame(built, 2);
  assert.strictEqual(root.findAll((n) => n.type === 'COMPONENT').length, 0);
  const instances = root.findAll((n) => n.type === 'INSTANCE');
  assert(instances.length > 30);
  const texts = root.findAll((n) => n.type === 'TEXT').map((n) => n.characters);
  ['Payment authorization failed: upstream timeout', 'Unavailable', 'POST /checkout', '148 · 4.8%', 'checkout-api',
    'Refresh history', 'Interrupted', 'Memory usage', 'Clear all'].forEach((t) => assert(texts.includes(t), 'missing text ' + t));
});

test('components follow the DESIGN.md shape and naming rules', () => {
  const sets = rootFrame(built, 1).findAll((n) => n.type === 'COMPONENT_SET');
  const severity = sets.find((n) => n.name === 'Badges/Severity');
  const shapes = severity._children.filter((v) => v.name.endsWith('Theme=dark')).map((v) => {
    const s = v.findOne((n) => n.name === 'Shape');
    return s.type + ':' + (s.pointCount || '') + ':' + (s.fills.length ? 'filled' : 'hollow');
  });
  assert.strictEqual(new Set(shapes).size, 5, 'severity shapes must differ: ' + shapes);
  sets.forEach((set) => {
    assert(/^[A-Z][A-Za-z]+\/[A-Za-z ]+$/.test(set.name), 'set name ' + set.name);
  });
});

test('CSS code syntax matches tokens.css', () => {
  const dir = process.argv[2] || path.join(__dirname, '..', '..', '..', 'design', 'tokens');
  const css = fs.readFileSync(path.join(dir, 'tokens.css'), 'utf8');
  built.variables.forEach((v) => {
    const name = v.codeSyntax.WEB.slice(4, -1);
    assert(css.includes(name + ':'), 'not in tokens.css: ' + name);
  });
});

test('solid paints are bound to variables', () => {
  allNodes(built).forEach((n) => {
    // instances copy their main component, so checking all nodes covers both
    n.fills.concat(n.strokes).forEach((p) => {
      assert(p.boundVariables && p.boundVariables.color, 'unbound paint on ' + n.name);
    });
  });
});

test('each variant binds the colors of its own theme', () => {
  const byId = new Map(built.variables.map((v) => [v.id, v]));
  let checked = 0;
  rootFrame(built, 1).findAll((n) => n.type === 'COMPONENT' && /Theme=/.test(n.name)).forEach((variant) => {
    const light = variant.name.endsWith('Theme=light');
    [variant].concat(variant.findAll()).forEach((n) => n.fills.concat(n.strokes).forEach((p) => {
      if (n.name === 'DataSnoop Wordmark') return;
      const v = byId.get(p.boundVariables.color.id);
      const wrong = light ? ['Component', 'Semantic · Dark'] : ['Semantic · Light'];
      assert(!wrong.includes(v.collection.name), variant.parent.name + ' ' + variant.name + ' › ' + n.name + ' uses ' + v.collection.name);
      checked++;
    }));
  });
  assert(checked > 1000, String(checked));
});

test('light variants have a backdrop that nested instances drop', () => {
  const comps = rootFrame(built, 1);
  const cell = comps.findOne((n) => n.type === 'COMPONENT' && n.name === 'Type=text, Density=default, Theme=light');
  assert.strictEqual(cell.fills.length, 1, 'light cell needs its own background');
  const row = comps.findOne((n) => n.type === 'COMPONENT' && n.name === 'Density=default, State=selected, Theme=light');
  const nested = row.findAll((n) => n.type === 'INSTANCE');
  assert(nested.length === 5 && nested.every((n) => n.fills.length === 0), 'a nested cell would hide the selected row color');
});

test('the first run previews before writing', async () => {
  const mock = createMock();
  const before = mock.state.writes;
  const result = await run(mock, { type: 'cancel' });
  assert.match(result.message, /Cancelled/);
  assert(result.list('add').length > 100);
  assert.strictEqual(mock.state.writes, before);
  assert.deepStrictEqual(pages(mock).map((p) => p.name), ['Page 2']);
  assert.strictEqual(mock.variables.length + mock.textStyles.length, 0);
});

test('second run with unchanged source writes nothing', async () => {
  const mock = await library();
  const writes = mock.state.writes;
  const result = await run(mock);
  assert.match(result.message, /already up to date/, result.message);
  result.preview.sections.forEach((s) => assert.strictEqual(s.count, 0, s.key + ' ' + s.lines.slice(0, 3)));
  assert.strictEqual(mock.state.writes, writes);
  assert.strictEqual(mock.state.history.length, 0);
});

test('changed source updates in place; ids, instances and user content survive', async () => {
  const mock = await library();
  const button = find(mock, 0, 'Buttons/Button');
  const section = button.parent;
  const userNote = mock.figma.createText();
  section.appendChild(userNote);
  userNote.name = 'My note';
  const userInstance = button._children[0].createInstance();
  const inside = mock.figma.createRectangle();
  button._children[0].appendChild(inside);
  inside.name = 'My layer';
  const before = ids(mock);
  const variableIds = mock.variables.map((v) => v.id);
  const source = nextVersion((tokens) => {
    token(tokens, 'light', 'color.text.primary').value = '{color.neutral.800}';
    token(tokens, 'primitives', 'space.2').value.value = 10;
    tokens.primitives.push({ path: 'color.purple.975', type: 'color', value: token(tokens, 'primitives', 'color.purple.950').value });
  }, [
    ["textProp(button, 'Label', 'Label', 'Button')", "textProp(set, 'Label', 'Label', 'Button')"],
  ].slice(1).concat([['Some telemetry is delayed.', 'Telemetry is late.']]));
  const result = await run(mock, null, source);
  assert.match(result.message, /updated/, result.message);
  assert.strictEqual(value(variable(mock, 'Semantic · Light', 'color/text/primary')).id,
    variable(mock, 'Primitives', 'color/neutral/800').id);
  assert.strictEqual(value(variable(mock, 'Primitives', 'space/2')), 10);
  assert(variable(mock, 'Primitives', 'color/purple/975'), 'new token added');
  assert(result.list('add').some((l) => l.includes('color.purple.975')));
  const after = new Set(ids(mock));
  assert.deepStrictEqual(before.filter((id) => !after.has(id)), [], 'no node was recreated or removed');
  variableIds.forEach((id) => assert(mock.variables.some((v) => v.id === id)));
  assert(rootFrame(mock, 1).findOne((n) => n.type === 'TEXT' && n.characters.startsWith('Telemetry is late.')));
  assert(!userNote.removed && userNote.parent === section);
  assert(!inside.removed && inside.parent === button._children[0]);
  assert(!userInstance.removed && userInstance.mainComponentRef === button._children[0]);
  assert.strictEqual(mock.state.history.length, 1);
  const writes = mock.state.writes;
  assert.match((await run(mock, null, source)).message, /already up to date/);
  assert.strictEqual(mock.state.writes, writes);
});

test('new variants and a new axis keep existing component ids', async () => {
  const mock = await library();
  const icon = find(mock, 0, 'Buttons/Icon Button');
  const input = find(mock, 0, 'Inputs/Text Input');
  const oldIcon = icon._children.map((c) => c.id);
  const oldInput = input._children.map((c) => c.id);
  const source = nextVersion(null, [
    ["State: INTERACTIVE.concat('loading')\n  }, function (c, p) {\n    centered(c);",
      "State: INTERACTIVE.concat('loading', 'pressed')\n  }, function (c, p) {\n    centered(c);"],
    ["{ State: ['default', 'hover', 'focus', 'disabled', 'error', 'empty'] }",
      "{ State: ['default', 'hover', 'focus', 'disabled', 'error', 'empty'], Pace: ['still', 'pulse'] }"]
  ]);
  const result = await run(mock, null, source);
  assert.strictEqual(find(mock, 0, 'Buttons/Icon Button').id, icon.id);
  assert.strictEqual(icon._children.length, 56);
  assert.deepStrictEqual(icon._children.slice(0, 48).map((c) => c.id), oldIcon);
  assert.strictEqual(input._children.length, 24);
  assert.deepStrictEqual(input._children.slice(0, 12).map((c) => c.id), oldInput);
  assert.deepStrictEqual(input._children.map((c) => c.name).slice(0, 2),
    ['State=default, Pace=still, Theme=dark', 'State=hover, Pace=still, Theme=dark']);
  assert(result.list('add').some((l) => l.includes('State=pressed')), result.message);
  assert.match((await run(mock, null, source)).message, /already up to date/);
});

test('a new axis is not previewed as deprecating the existing variants', async () => {
  const mock = await library();
  const source = nextVersion(null, [["{ State: ['default', 'hover', 'focus', 'disabled', 'error', 'empty'] }",
    "{ State: ['default', 'hover', 'focus', 'disabled', 'error', 'empty'], Pace: ['still', 'pulse'] }"]]);
  const result = await run(mock, null, source);
  assert.strictEqual(result.list('deprecated').length, 0, result.list('deprecated').join(' | '));
});

test('wrapping a label that was automatic is an update, not a conflict', async () => {
  const mock = await library();
  const source = nextVersion(null, [["text(c, 'Title', 'Column', 'label', V('table.header-fg'));",
    "wrapText(text(c, 'Title', 'Column', 'label', V('table.header-fg')), 90);"]]);
  const result = await run(mock, null, source);
  assert.strictEqual(result.list('conflict').length, 0, result.list('conflict').slice(0, 3).join(' | '));
  const u = result.list('update'); assert(u.some((l) => l.includes('width')), u.length + ' ' + u.slice(0, 6).join(' | '));
});

test('removed tokens, variants and components are kept and marked deprecated', async () => {
  const mock = await library();
  const redirect = find(mock, 0, 'Class=redirect, Theme=dark');
  const menu = find(mock, 0, 'Inputs/Select Menu');
  const source = nextVersion((tokens) => {
    tokens.primitives = tokens.primitives.filter((t) => t.path !== 'color.purple.100');
  }, [
    ["redirect: ['302', 'info'], ", ''],
    ["variantSet(s, 'Inputs/Select Menu'", "if (false) variantSet(s, 'Inputs/Select Menu'"]
  ]);
  const result = await run(mock, null, source);
  assert(variable(mock, 'Primitives', 'color/purple/100').description.startsWith('[Deprecated'));
  assert(!redirect.removed && redirect.description.startsWith('[Deprecated'));
  assert(!menu.removed && menu.description.startsWith('[Deprecated'), result.message);
  assert.strictEqual(result.list('deprecated').length, 4, result.list('deprecated').join(' | '));
  const writes = mock.state.writes;
  assert.match((await run(mock, null, source)).message, /already up to date/);
  assert.strictEqual(mock.state.writes, writes);
});

function editByHand(mock) {
  const v = variable(mock, 'Primitives', 'color/neutral/900');
  setValue(v, { r: 1, g: 0, b: 0, a: 1 });
  const layer = rootFrame(mock, 1).findOne((n) => n.name === 'Variant=primary, Size=md, State=default, Theme=dark');
  layer.fills = [{ type: 'SOLID', color: { r: 0, g: 1, b: 0 }, opacity: 1 }];
  const banner = rootFrame(mock, 1).findOne((n) => n.name === 'Tone=warning, State=default, Theme=dark').findOne((n) => n.name === 'Message');
  banner.characters = 'My wording';
  return { v, layer, banner };
}

test('manual edits are kept when the source did not change', async () => {
  const mock = await library();
  const edited = editByHand(mock);
  const writes = mock.state.writes;
  const result = await run(mock);
  assert.deepStrictEqual(value(edited.v), { r: 1, g: 0, b: 0, a: 1 });
  assert.strictEqual(edited.layer.fills[0].color.g, 1);
  assert.strictEqual(edited.banner.characters, 'My wording');
  const keep = result.list('keep').join('\n');
  assert(/color\.neutral\.900: value/.test(keep) && /fills/.test(keep) && /characters/.test(keep), keep);
  assert.strictEqual(result.list('conflict').length, 0);
  assert.match(result.message, /nothing changed/);
  assert.strictEqual(mock.state.writes, writes);
});

test('an edit that matches the new source is adopted, not a conflict later', async () => {
  const mock = await library();
  const v = variable(mock, 'Primitives', 'space/2');
  const space = (n) => nextVersion((tokens) => { token(tokens, 'primitives', 'space.2').value.value = n; });
  setValue(v, 10);
  assert.strictEqual((await run(mock, null, space(10))).list('conflict').length, 0);
  const result = await run(mock, null, space(12));
  assert.strictEqual(result.list('conflict').length, 0, result.list('conflict').join());
  assert.strictEqual(value(v), 12);
});

const conflicting = () => nextVersion((tokens) => {
  token(tokens, 'primitives', 'color.neutral.900').value.components = [0, 0, 1];
}, [['Some telemetry is delayed.', 'Telemetry is late.']]);

test('changed in both is a conflict and keeps the file version by default', async () => {
  const mock = await library();
  const edited = editByHand(mock);
  const result = await run(mock, null, conflicting());
  const conflicts = result.list('conflict').join('\n');
  assert(/color\.neutral\.900: value/.test(conflicts) && /Message/.test(conflicts), conflicts);
  assert.strictEqual(value(edited.v).r, 1);
  assert.strictEqual(edited.banner.characters, 'My wording');
  assert.match(result.message, /Conflicts kept your version/);
  // Still reported on the next run.
  assert((await run(mock, null, conflicting())).list('conflict').length > 0);
});

test('the overwrite option replaces conflicts but not unrelated edits', async () => {
  const mock = await library();
  const edited = editByHand(mock);
  await run(mock, { type: 'apply', overwrite: true }, conflicting());
  assert.strictEqual(value(edited.v).b, 1);
  assert.strictEqual(value(edited.v).r, 0);
  assert(edited.banner.characters.startsWith('Telemetry is late.'), edited.banner.characters);
  assert.strictEqual(edited.layer.fills[0].color.g, 1, 'an edit without a source change stays');
});

test('deleted items are reported, not recreated, until restore is chosen', async () => {
  const mock = await library();
  variable(mock, 'Primitives', 'color/purple/300').remove();
  find(mock, 0, 'Class=redirect, Theme=dark').remove();
  find(mock, 0, 'Buttons/Icon Button').remove();
  find(mock, 0, 'Patterns/Metric Cards/Section').findOne((n) => n.name === 'Context Note').remove();
  const writes = mock.state.writes;
  const result = await run(mock);
  const deleted = result.list('deleted').join('\n');
  ['color.purple.300', 'Class=redirect, Theme=dark', 'Buttons/Icon Button', 'Context Note'].forEach((n) => assert(deleted.includes(n), n + ' in ' + deleted));
  assert(!variable(mock, 'Primitives', 'color/purple/300'));
  assert(!find(mock, 0, 'Buttons/Icon Button'));
  assert.match(result.message, /Recreate items I deleted/);
  assert.strictEqual(mock.state.writes, writes, result.message);
  await run(mock, { type: 'apply', restore: true });
  assert(variable(mock, 'Primitives', 'color/purple/300'));
  assert(find(mock, 0, 'Buttons/Icon Button') && find(mock, 0, 'Class=redirect, Theme=dark'));
  assert(find(mock, 0, 'Patterns/Metric Cards/Section').findOne((n) => n.name === 'Context Note'));
  assert.match((await run(mock)).message, /already up to date/);
});

test('cancelling an update writes nothing', async () => {
  const mock = await library();
  editByHand(mock);
  const writes = mock.state.writes;
  const result = await run(mock, { type: 'cancel' }, conflicting());
  assert(result.list('conflict').length && result.message.includes('Cancelled'));
  assert.strictEqual(mock.state.writes, writes);
  assert.strictEqual(mock.state.history.length, 0);
});

test('a failed update deletes nothing and a later run finishes it', async () => {
  const mock = await library();
  const before = ids(mock);
  const source = nextVersion((tokens) => {
    token(tokens, 'primitives', 'space.2').value.value = 10;
  }, [["{ Shape: ['line', 'row', 'card'] }", "{ Shape: ['line', 'row', 'card', 'tile'] }"],
    ["var sizes = { line: [160, 12],", "var sizes = { tile: [64, 64], line: [160, 12],"]]);
  const original = mock.figma.createComponent;
  mock.figma.createComponent = () => { throw new Error('injected'); };
  const failed = await run(mock, null, source);
  assert.match(failed.message, /Update stopped partway.*not rolled back.*Undo/);
  assert.match(mock.state.errorText, /injected[\s\S]*At \d+ of \d+: /);
  const after = new Set(ids(mock));
  assert(before.every((id) => after.has(id)));
  mock.figma.createComponent = original;
  const retry = await run(mock, null, source);
  assert.match(retry.message, /updated/);
  assert.match(mock.state.previews[0].interrupted, /\d+ of \d+ .*injected/);
  await run(mock, null, source);
  assert.strictEqual(mock.state.previews[0].interrupted, undefined);
  assert.strictEqual(find(mock, 0, 'Feedback/Skeleton')._children.length, 8);
});

test('adding the Theme property in batches reaches the same library as one run', async () => {
  const dark = nextVersion(null, [["var THEMES = [THEME, THEME === 'dark' ? 'light' : 'dark'];", 'var THEMES = [THEME];']]);
  const mock = createMock();
  await run(mock, null, dark);
  const before = ids(mock);
  let batches = 0;
  let message = '';
  do {
    message = (await run(mock, { type: 'apply', batch: true })).message;
    assert(++batches < 20, message);
  } while (/Batch done/.test(message));
  assert(batches >= 4, 'batches: ' + batches);
  assert.match(message, /updated.*conflict 0, deleted 0/);
  assert(mock.state.progress.length > 0, 'the last batch reports progress');
  const after = new Set(ids(mock));
  assert(before.every((id) => after.has(id)));
  const again = await run(mock);
  assert.match(again.message, /already up to date.*add 0, update 0, keep 0, conflict 0/);
  const sets = rootFrame(mock, 1).findAll((n) => n.type === 'COMPONENT_SET');
  assert.strictEqual(sets.reduce((s, n) => s + n._children.length, 0), 922);
});

test('a record over the Figma size limit is split and read back', async () => {
  const many = nextVersion((tokens) => {
    for (let i = 0; i < 1500; i++) tokens.primitives.push({ path: 'space.extra-long-generated-token-name-' + i, type: 'dimension', value: { value: i, unit: 'px' } });
  });
  const mock = createMock();
  assert.match((await run(mock, null, many)).message, /library created/);
  assert.match(mock.figma.root.getPluginData('datasnoop-made'), /^#chunks:/);
  assert.match((await run(mock, null, many)).message, /already up to date.*add 0, update 0, keep 0, conflict 0, deleted 0/);
});

test('content the plugin did not create stops the run untouched', async () => {
  const mock = createMock({ pages: ['My work', 'Page 2'] });
  const note = mock.figma.createText();
  const before = snapshot(mock);
  const { message } = await run(mock);
  assert.match(message, /did not create/);
  assert.strictEqual(snapshot(mock), before);
  assert(!note.removed);
});

test('more than three empty pages stops', async () => {
  const mock = createMock({ pages: ['A', 'B', 'C', 'D'] });
  const { message } = await run(mock);
  assert.match(message, /at most 3/);
  assert.strictEqual(mock.variables.length, 0);
});

test('page limit failure rolls back the rename', async () => {
  const mock = createMock({ pageLimit: 1 });
  const { message } = await run(mock);
  assert.match(message, /refused to create page/);
  assert.deepStrictEqual(pages(mock).map((p) => p.name), ['Page 2']);
  assert.strictEqual(mock.collections.length, 0);
});

test('missing font stops before any change', async () => {
  const mock = createMock({ missingFont: 'JetBrains Mono' });
  const { message } = await run(mock);
  assert.match(message, /Font not available/);
  assert.deepStrictEqual(pages(mock).map((p) => p.name), ['Page 2']);
});

test('unexpected failure rolls back and a later run succeeds', async () => {
  const mock = createMock({ failOnVariable: 'button/gap' });
  const { message } = await run(mock);
  assert.match(message, /rolled back/);
  assert.deepStrictEqual(pages(mock).map((p) => p.name), ['Page 2']);
  assert.strictEqual(mock.collections.length + mock.variables.length, 0);
});

test('failure during component building leaves no nodes or styles', async () => {
  const mock = createMock();
  const original = mock.figma.combineAsVariants;
  let calls = 0;
  mock.figma.combineAsVariants = (n, p) => {
    if (++calls === 5) throw new Error('injected');
    return original(n, p);
  };
  const { message } = await run(mock);
  assert.match(message, /rolled back/);
  assert.deepStrictEqual(pages(mock).map((p) => [p.name, p.findAll().length]), [['Page 2', 0]]);
  assert.strictEqual(mock.textStyles.length + mock.effectStyles.length + mock.variables.length, 0);
  mock.figma.combineAsVariants = original;
  assert.match((await run(mock)).message, /library created/);
});

// ---- health components and the Home screen

const variantsOf = (mock, name) => rootFrame(mock, 1).findOne((n) => n.type === 'COMPONENT_SET' && n.name === name)._children;
const texts = (node) => node.findAll((n) => n.type === 'TEXT').map((n) => n.characters);
const shapeOf = (n) => [n.type, n.pointCount || '', n.rotation || 0, n.type === 'VECTOR' ? n.vectorPaths.length : ''].join(':');
const screens = (mock) => rootFrame(mock, 3)._children;
const mainName = (i) => {
  const main = i.mainComponentRef;
  return main.parent.type === 'COMPONENT_SET' ? main.parent.name : main.name;
};

test('each health state has its own word and shape', () => {
  ['Health/App Row', 'Health/Incident Row', 'Health/Summary'].forEach((name) => {
    variantsOf(built, name).forEach((variant) => {
      const lines = variant.findAll((n) => /^(State|Status) (Failing|Degraded|Healthy)$/.test(n.name));
      assert.strictEqual(lines.length, name === 'Health/Summary' ? 3 : 1, name);
      lines.forEach((line) => {
        const word = line.findOne((n) => n.name === 'State Label').characters;
        const state = line.name.split(' ')[1];
        assert.strictEqual(word, name === 'Health/Summary' && state === 'Failing' ? 'app failing' :
          name === 'Health/Summary' ? state.toLowerCase() : state);
      });
    });
  });
  const summary = variantsOf(built, 'Health/Summary')[0];
  const shapes = summary.findAll((n) => n.name === 'Shape').map(shapeOf);
  assert.strictEqual(new Set(shapes).size, 3, shapes.join(' '));
});

// Path data of the vectors inside an icon frame.
const glyphOf = (frame) => frame.findOne((n) => n.name === 'Glyph').vectorPaths.map((p) => p.data).join('|');
// The same icon drawn from the vendored file at `size` px.
const lucide = (name, size) => parseIcon(fs.readFileSync(path.join(__dirname, '..', 'icons', name + '.svg'), 'utf8'))
  .map((d) => d.replace(/[0-9.]+/g, (n) => String(Math.round(Number(n) * (size / 24) * 1000) / 1000))).join('|');
const xy = (vector) => {
  const numbers = vector.vectorPaths.map((p) => p.data.replace(/[A-Z]/g, ' ').trim().split(/\s+/).map(Number)).flat();
  return { x: numbers.filter((n, i) => i % 2 === 0), y: numbers.filter((n, i) => i % 2 === 1) };
};
const barHeight = (vector) => Math.max(...xy(vector).y) - Math.min(...xy(vector).y);
const textOf = (node, name) => node.findOne((n) => n.type === 'TEXT' && n.name === name).characters;

test('change indicators differ by icon and text', () => {
  const dark = variantsOf(built, 'Health/Change Indicator').filter((v) => v.name.endsWith('Theme=dark'));
  assert.deepStrictEqual(dark.map((v) => glyphOf(v.findOne((n) => n.name === 'Shape'))),
    ['arrow-up', 'arrow-down', 'minus', 'clock'].map((name) => lucide(name, 12)));
  assert.strictEqual(new Set(dark.map((v) => textOf(v, 'Change'))).size, 4);
});

test('the vendored Lucide icons appear in navigation, app rows and incident rows, with their license', () => {
  const license = fs.readFileSync(path.join(__dirname, '..', 'icons', 'LICENSE'), 'utf8');
  assert.match(license, /ISC License[\s\S]*Lucide/);
  assert.match(code, /Lucide, ISC license/);
  const nav = variantsOf(built, 'Navigation/Side Navigation')[0];
  assert.deepStrictEqual(nav.findAll((n) => n.name === 'Icon').map(glyphOf),
    ['house', 'siren', 'boxes', 'layout-dashboard', 'activity', 'settings'].map((name) => lucide(name, 18)));
  const badges = nav.findAll((n) => n.name === 'Badge' && n.visible);
  assert(badges.length === 1 && textOf(badges[0], 'Count') === '2' && badges[0].parent.name === 'Item Incidents', 'count');
  variantsOf(built, 'Health/App Row').forEach((row) => {
    assert.strictEqual(glyphOf(row.findOne((n) => n.name === 'Servers').findOne((n) => n.name === 'Icon')),
      lucide('server', 14));
  });
  variantsOf(built, 'Health/Incident Row').forEach((row) => {
    const icon = (layer) => glyphOf(row.findOne((n) => n.name === layer).findOne((n) => n.name === 'Icon'));
    assert.strictEqual(icon('Server'), lucide('server', 14));
    assert.strictEqual(icon('Age'), lucide('clock', 14));
    assert.strictEqual(glyphOf(row.findOne((n) => n.name === 'Open')), lucide('chevron-right', 16));
  });
});

test('pulse strips have 60 segmented minutes on their scale, and dashed gaps', () => {
  const byId = new Map(built.variables.map((v) => [v.id, v.name]));
  const paintName = (p) => byId.get(p.boundVariables.color.id);
  const tops = { failing: 40, degraded: 100, healthy: 50 };
  const expected = {
    failing: (i) => (i < 48 ? 1 + ((i * 7) % 11) / 4 : i === 59 ? 29 : 27 + (i * 5) % 5),
    degraded: (i) => (i === 20 || i === 21 ? null : i < 12 ? 82 + i % 3 : 85.5 + (i - 12) * 5.5 / 47),
    healthy: (i) => 24 + (i * 13) % 15
  };
  variantsOf(built, 'Health/Pulse Strip').forEach((strip) => {
    const state = /State=(\w+)/.exec(strip.name)[1];
    const minutes = strip._children.filter((n) => n.name === 'Minute' || n.name === 'Gap');
    assert.strictEqual(minutes.length, 60, strip.name);
    assert(strip.width === 60 * 8 + 59 * 3 && strip.width >= 1152 / 2, 'at least half of the row');
    minutes.forEach((bar, i) => {
      const value = expected[state](i);
      if (value === null) {
        assert(bar.name === 'Gap' && bar.fills.length === 0 && bar.dashPattern.length === 2 && barHeight(bar) === 70,
          'gap at ' + i);
        return;
      }
      // Height is proportional; a top that falls between two segments ends at the lower one.
      const h = value / tops[state] * 70;
      const drawn = barHeight(bar);
      assert(bar.name === 'Minute' && drawn <= h + 0.01 && drawn >= h - 2.01, strip.name + ' ' + i + ': ' + drawn + ' for ' + h);
      const ys = xy(bar).y;
      for (let at = 0; at < ys.length; at += 4) assert(ys[at + 2] - ys[at] <= 6.01, 'segments are 6 px');
    });
    const track = strip.findOne((n) => n.name === 'Track');
    assert(paintName(track.fills[0]).endsWith('meter/track') && track.layoutPositioning === 'ABSOLUTE');
  });
});

test('the limit is a dashed line, bars above it take the state color, and text says for how long', () => {
  const byId = new Map(built.variables.map((v) => [v.id, v.name]));
  const color = (bar) => byId.get(bar.fills[0].boundVariables.color.id);
  const cases = { failing: [40, 5, 'danger', 12, ''], degraded: [100, 85, 'warning', 48, ' · 2 min without data'] };
  variantsOf(built, 'Health/Pulse Strip').forEach((strip) => {
    const state = /State=(\w+)/.exec(strip.name)[1];
    const line = strip.findOne((n) => n.name === 'Limit');
    const minutes = strip._children.filter((n) => n.name === 'Minute' || n.name === 'Gap');
    if (state === 'healthy') {
      assert(!line && minutes.every((b) => color(b).endsWith('meter/fill')), 'no limit on a healthy application');
      return;
    }
    const [top, limit, tone, age, missing] = cases[state];
    assert(line.dashPattern.length === 2 && Math.abs(line.y - (70 - limit / top * 70)) < 0.01, 'limit at ' + line.y);
    minutes.forEach((bar, i) => {
      if (bar.name === 'Minute') {
        assert(color(bar).endsWith(i >= 60 - age ? tone + '/fg' : 'meter/fill'), strip.name + ' ' + i);
      }
    });
    variantsOf(built, 'Health/App Row').filter((v) => v.name.startsWith('State=' + state)).forEach((row) => {
      const note = row.findOne((n) => n.name === 'Duration');
      assert.strictEqual(textOf(note, 'Duration Text'), 'Above limit for ' + age + ' min' + missing);
      assert(note.findOne((n) => n.name === 'Shape'), 'state shape beside the duration');
      assert(textOf(row, 'Scale').includes('limit ' + limit + '%'));
    });
    variantsOf(built, 'Health/Incident Row').filter((v) => v.name.startsWith('State=' + state)).forEach((row) => {
      assert.strictEqual(textOf(row, 'Age Text'), age + ' min ago', 'incident age matches the chart');
    });
  });
  variantsOf(built, 'Health/App Row').filter((v) => v.name.startsWith('State=healthy')).forEach((row) => {
    assert(!row.findOne((n) => n.name === 'Duration') && !textOf(row, 'Scale').includes('limit'));
  });
});

test('every card has a neutral 1 px border and names and numbers use the large monospace styles', () => {
  const byId = new Map(built.variables.map((v) => [v.id, v.name]));
  const styles = new Map(built.textStyles.map((s) => [s.id, s.name]));
  const neutral = (n) => assert(n.strokes.length === 1 && n.strokeTopWeight !== 0 &&
    byId.get(n.strokes[0].boundVariables.color.id).endsWith('color/border/default'), 'border of ' + n.name);
  variantsOf(built, 'Health/App Row').forEach(neutral);
  screens(built).forEach((screen) => neutral(screen.findOne((n) => n.name === 'Incident List')));
  ['Health/App Row', 'Health/Incident Row'].forEach((name) => variantsOf(built, name).forEach((row) => {
    assert.strictEqual(styles.get(row.findOne((n) => n.name === 'App Name').textStyleId), 'text/code-large');
  }));
  const values = variantsOf(built, 'Health/App Row').map((row) => row.findAll((n) => n.name === 'Metric Value')).flat();
  assert(values.length >= 9);
  values.forEach((n) => assert.strictEqual(styles.get(n.textStyleId), 'text/metric-large'));
  [['text/code-large', 18, 24], ['text/metric-large', 28, 36]].forEach(([name, size, line]) => {
    const style = built.textStyles.find((s) => s.name === name);
    assert.deepStrictEqual([style.fontName.family, style.fontSize, style.lineHeight.value], ['JetBrains Mono', size, line]);
  });
});

test('the display style is used only for page titles, with three accent lines on Home', () => {
  const byId = new Map(built.variables.map((v) => [v.id, v.name]));
  const style = built.textStyles.find((s) => s.name === 'text/page-title');
  assert.deepStrictEqual([style.fontName.family, style.fontSize, style.lineHeight.value], ['Archivo Black', 36, 40]);
  built.textStyles.forEach((s) => assert(s === style || s.fontName.family !== 'Archivo Black', s.name));
  // The foundations type scale shows a specimen of every style; nothing else may use this one.
  const users = [1, 2, 3].map((i) => rootFrame(built, i).findAll((n) => n.textStyleId === style.id)).flat();
  assert.deepStrictEqual(users.map((n) => n.name + ':' + n.characters), ['Page Title:Home', 'Page Title:Home']);
  screens(built).forEach((screen) => {
    const lines = screen.findOne((n) => n.name === 'Title Detail');
    assert.strictEqual(lines.itemSpacing, 2);
    assert.deepStrictEqual(lines._children.map((l) => [l.width, l.height]), [[56, 2], [56, 2], [56, 2]]);
    lines._children.forEach((l) => assert(byId.get(l.fills[0].boundVariables.color.id).endsWith('color/accent/default')));
  });
});

test('the side navigation matches the product sections, with Home current', () => {
  variantsOf(built, 'Navigation/Side Navigation').forEach((nav) => {
    const items = nav.findAll((n) => n.type === 'INSTANCE');
    assert.deepStrictEqual(items.map((i) => i.findOne((n) => n.name === 'Label').characters),
      ['Home', 'Incidents', 'Apps', 'Dashboards', 'Platform', 'Settings']);
    assert.deepStrictEqual(items.map((i) => i.mainComponentRef.name.split(',')[0] === 'State=selected'),
      [true, false, false, false, false, false]);
  });
});

test('the side navigation is a neutral surface with inset, rounded items', () => {
  const byId = new Map(built.variables.map((v) => [v.id, v.name]));
  const surface = variable(built, 'Semantic · Light', 'color/bg/surface');
  const navBg = variable(built, 'Component', 'nav/bg');
  assert.strictEqual(byId.get(Object.values(navBg.valuesByMode)[0].id), 'color/bg/surface');
  const bound = variantsOf(built, 'Navigation/Side Navigation').map((nav) => nav.fills[0].boundVariables.color.id);
  assert.deepStrictEqual(bound.sort(), [navBg.id, surface.id].sort());
  variantsOf(built, 'Navigation/Side Navigation').forEach((nav) => {
    nav.findAll((n) => n.type === 'INSTANCE').forEach((item) => {
      assert(item.width === 200 && item.topLeftRadius === 6, item.name);
    });
  });
});

test('Home shows the logo in Dark and Light', () => {
  assert.deepStrictEqual(screens(built).map((s) => s.name), ['Screens/Home/Dark', 'Screens/Home/Light']);
  const [dark, light] = screens(built).map((screen) => screen.findOne((n) => n.name === 'DataSnoop Wordmark'));
  [dark, light].forEach((logo) => {
    assert.strictEqual(logo.type, 'VECTOR');
    assert(logo.vectorPaths.length > 9);
    const numbers = logo.vectorPaths.map((p) => p.data.replace(/[A-Z]/g, '').trim().split(/\s+/).map(Number)).flat();
    const x = numbers.filter((n, i) => i % 2 === 0);
    const y = numbers.filter((n, i) => i % 2 === 1);
    assert(Math.min(...x) >= 0 && Math.max(...x) <= 128 && Math.max(...x) > 120, 'width ' + Math.max(...x));
    assert(Math.min(...y) >= 0 && Math.max(...y) <= 24, 'height ' + Math.max(...y));
  });
  [[dark, 'Semantic · Dark'], [light, 'Semantic · Light']].forEach(([logo, collection]) => {
    const ink = variable(built, collection, 'color/text/primary');
    assert(logo.fills[0].boundVariables.color.id === ink.id, 'logo ink in ' + collection);
  });
});

test('Home is built from instances, text styles and variables, and is labelled as sample data', () => {
  const byId = new Map(built.variables.map((v) => [v.id, v]));
  screens(built).forEach((screen) => {
    const theme = screen.name.endsWith('Dark') ? 'dark' : 'light';
    assert.strictEqual(screen.width, 1440);
    const used = {};
    screen.findAll((n) => n.type === 'INSTANCE').forEach((i) => {
      used[mainName(i)] = (used[mainName(i)] || 0) + 1;
      assert(i.mainComponentRef.name.endsWith('Theme=' + theme), i.name + ' uses the other theme');
    });
    assert.strictEqual(used['Navigation/Side Navigation'], 1);
    assert.strictEqual(used['Health/Summary'], 1);
    assert.strictEqual(used['Health/Incident Row'], 2);
    assert.strictEqual(used['Health/App Row'], 3);
    assert.strictEqual(used['Health/Pulse Strip'], 3);
    assert.strictEqual(used['Health/Change Indicator'], 9);
    const all = [screen].concat(screen.findAll());
    all.filter((n) => n.type === 'TEXT').forEach((n) => assert(n.textStyleId, 'no text style on ' + n.name));
    all.forEach((n) => n.fills.concat(n.strokes).forEach((p) => {
      if (n.name === 'DataSnoop Wordmark') return;
      assert(p.boundVariables && p.boundVariables.color, 'unbound paint on ' + n.name);
      const wrong = theme === 'light' ? ['Component', 'Semantic · Dark'] : ['Semantic · Light'];
      assert(!wrong.includes(byId.get(p.boundVariables.color.id).collection.name), n.name + ' uses the other theme');
    }));
    const shown = texts(screen);
    ['Sample data', 'checkout', 'billing', 'catalog', 'Error rate 29% (limit 5%)', 'Disk 91% used (limit 85%)',
      '1,840', 'no change'].forEach((t) => assert(shown.includes(t), 'missing text ' + t));
  });
});

// The layout before Home: three pages, one root frame each, and no screen.
const threePages = () => nextVersion(null, [
  ["var PAGES = [{ key: 'page:1', name: '01 · Design System' }, { key: 'page:2', name: '02 · Screens' }];",
    "var PAGES = [{ key: 'page:0', name: '01 · Foundations' }, { key: 'page:1', name: '02 · Components' }," +
    " { key: 'page:2', name: '03 · Patterns & Overview' }];"],
  ["{ label: 'Components', page: 0 }", "{ label: 'Components', page: 1 }"],
  ["{ label: 'Patterns', page: 0, was: 'page:2' }", "{ label: 'Patterns', page: 2 }"],
  ["var OLD_PAGE = 'page:0';", "var OLD_PAGE = 'none';"],
  ['var rest = [0, 2, 3];', 'var rest = [0, 2];'],
  ['arrange(pages[1], [states[3]]);', '']
]);

async function oldLibrary() {
  const mock = createMock();
  assert.match((await run(mock, null, threePages())).message, /library created/);
  assert.deepStrictEqual(pages(mock).map((p) => p.name), ['01 · Foundations', '02 · Components', '03 · Patterns & Overview']);
  return mock;
}

test('a three-page file is updated to two pages, keeping ids and user edits', async () => {
  const mock = await oldLibrary();
  const edited = editByHand(mock);
  const note = mock.figma.createText();
  rootFrame(mock, 0).appendChild(note);
  note.name = 'My note';
  const loose = mock.figma.createRectangle();
  pages(mock)[2].appendChild(loose);
  loose.name = 'My sketch';
  const before = ids(mock);
  const result = await run(mock);
  assert.match(result.message, /updated/, result.message + result.errors.map((e) => String(e[0].stack || e[0])));
  assert.deepStrictEqual(pages(mock).map((p) => p.name), PAGES);
  const after = new Set(ids(mock));
  assert.deepStrictEqual(before.filter((id) => !after.has(id)), [], 'no node was recreated or removed');
  assert(!note.removed && note.parent === rootFrame(mock, 0) && loose.parent === pages(mock)[1]);
  assert.strictEqual(edited.banner.characters, 'My wording');
  assert.strictEqual(edited.layer.fills[0].color.g, 1);
  assert(result.list('update').some((l) => l.includes('empty page removed')), result.list('update').slice(0, 8).join('|'));
  assertNoOverlap(mock);
  const writes = mock.state.writes;
  assert.match((await run(mock)).message, /nothing changed/);
  assert.strictEqual(mock.state.writes, writes);
});

test('a layer redrawn as another type is replaced, not reported as deleted', async () => {
  const mock = await library();
  // A frame replaces a polygon: the preview must cope with the old layer having no children.
  const source = nextVersion(null, [["var arrow = shape(c, 'triangle', 'Sort Arrow', 8, 8, V('table.header-fg'));",
    "var arrow = icon(c, 'Sort Arrow', 'arrow-up', 12, V('table.header-fg'));"]]);
  const result = await run(mock, null, source);
  assert.strictEqual(result.list('deleted').length, 0, result.list('deleted').slice(0, 3).join(' | '));
  assert(find(mock, 0, 'Table/Header Cell')._children.every((v) => v.findOne((n) => n.name === 'Sort Arrow').type === 'FRAME'));
  assert.match((await run(mock, null, source)).message, /already up to date/);
});

test('a former page that holds the maintainer\'s content is kept', async () => {
  const mock = await oldLibrary();
  const former = pages(mock)[0];
  const mine = mock.figma.createText();
  former.appendChild(mine);
  mine.name = 'My research';
  const result = await run(mock);
  assert.match(result.message, /updated/, result.message);
  assert(!former.removed && !mine.removed && mine.parent === former);
  assert.strictEqual(former._children.length, 1);
  assert.strictEqual(pages(mock).length, 3);
  assert(result.list('keep').some((l) => l.includes(former.name)), result.list('keep').join('|'));
  const writes = mock.state.writes;
  await run(mock);
  assert.strictEqual(mock.state.writes, writes);
});

// The plugin as it was at an earlier commit, built from that commit's own sources and tokens.
const releases = {};
function release(commit) {
  if (releases[commit]) return releases[commit];
  const repo = path.join(__dirname, '..', '..', '..');
  // Shallow clones and squash merges drop these commits; the upgrade cannot be rebuilt without them.
  try {
    execFileSync('git', ['cat-file', '-e', commit + '^{commit}'], { cwd: repo, stdio: 'ignore' });
  } catch (e) {
    throw Object.assign(new Error('commit ' + commit + ' is not available'), { skip: true });
  }
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'datasnoop-' + commit + '-'));
  try {
    const paths = execFileSync('git', ['ls-tree', '-r', '--name-only', commit, '--',
      'tools/figma-plugin', 'design/tokens', 'design/logo/final'], { cwd: repo, encoding: 'utf8' }).trim().split('\n');
    paths.forEach((file) => {
      fs.mkdirSync(path.join(dir, path.dirname(file)), { recursive: true });
      fs.writeFileSync(path.join(dir, file), execFileSync('git', ['show', commit + ':' + file], { cwd: repo }));
    });
    execFileSync(process.execPath, [path.join(dir, 'tools', 'figma-plugin', 'build.js')], { stdio: 'ignore' });
    releases[commit] = fs.readFileSync(path.join(dir, 'tools', 'figma-plugin', 'code.js'), 'utf8');
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
  return releases[commit];
}

// Component sets are listed by name: a set added by an update follows the ones already there.
function layers(node, depth) {
  let children = node.children || [];
  if (children.some((c) => c.type === 'COMPONENT_SET' || c.type === 'COMPONENT')) {
    children = children.slice().sort((a, b) => a.name.localeCompare(b.name));
  }
  return children.reduce((all, child) => all.concat(layers(child, depth + 1)),
    ['  '.repeat(depth) + node.type + ' ' + node.name]);
}
// Home with the layers inside its instances, and every component variant.
const fileLayers = (mock) => ({ home: layers(rootFrame(mock, 3), 0), components: layers(rootFrame(mock, 1), 0) });
let fresh = null;
async function freshLayers() {
  if (!fresh) fresh = fileLayers(await library());
  return fresh;
}

// What the maintainer saw: placed layers of the first Home left beside their replacements.
const LEFTOVERS = ['Health Summary', 'Incident danger', 'Incident warning', 'App checkout-api',
  'App payments-worker', 'App catalog-api'];
const placed = (mock, name) => rootFrame(mock, 3).findAll((n) => n.type === 'INSTANCE' && n.name === name);

// A file built at the first Home, then updated once by each later commit given.
async function fileFrom(...later) {
  const mock = createMock();
  assert.match((await run(mock, null, release('b485e46'))).message, /library created/);
  for (const commit of later) assert.match((await run(mock, null, release(commit))).message, /updated/);
  return mock;
}

// Line by line: a failing comparison of whole trees would print thousands of lines.
function assertSameLayers(got, want) {
  Object.keys(want).forEach((part) => {
    const a = got[part];
    const b = want[part];
    const length = Math.max(a.length, b.length);
    let at = 0;
    while (at < length && a[at] === b[at]) at++;
    assert(at === length, part + ' differs from a fresh build at line ' + at + ': ' +
      a.slice(at, at + 3).join(' | ') + ' / ' + b.slice(at, at + 3).join(' | '));
  });
}

async function assertCleaned(mock) {
  const result = await run(mock);
  assert.match(result.message, /updated/, result.message + result.errors.map((e) => String(e[0].stack || e[0])));
  assert.strictEqual(result.errors.length, 0);
  LEFTOVERS.forEach((name) => assert.strictEqual(placed(mock, name).length, 0, name + ' was left on Home'));
  const old = rootFrame(mock, 1).findAll((n) => n.name === 'Numbers');
  assert.strictEqual(old.length, 0, 'old metrics were left in the row variants');
  assertSameLayers(fileLayers(mock), await freshLayers());
  const writes = mock.state.writes;
  assert.match((await run(mock)).message, /already up to date/);
  assert.strictEqual(mock.state.writes, writes);
}

test('updating the first Home removes the layers it replaces', async () => {
  await assertCleaned(await fileFrom());
});

test('a file that already holds replaced layers after a later update is cleaned', async () => {
  const mock = await fileFrom('c49d7e3');
  LEFTOVERS.forEach((name) => assert.strictEqual(placed(mock, name).length, 2, name + ' should be left over'));
  await assertCleaned(mock);
});

test('a file updated by every committed version is cleaned', async () => {
  await assertCleaned(await fileFrom('c49d7e3', '55831b4'));
});

test('replaced layers the maintainer deleted by hand stay deleted', async () => {
  const mock = await fileFrom('c49d7e3');
  // The row variants also kept their old metrics, beside the new ones.
  assert(rootFrame(mock, 1).findOne((n) => n.name === 'Numbers'), 'old metrics should be left in a row variant');
  const gone = LEFTOVERS.reduce((all, name) => all.concat(placed(mock, name)), []);
  assert.strictEqual(gone.length, 12);
  gone.forEach((n) => n.remove());
  await assertCleaned(mock);
});

test('a replaced layer the maintainer edited is kept and reported', async () => {
  const mock = await fileFrom('c49d7e3');
  const banner = placed(mock, 'Incident danger')[0];
  banner.findOne((n) => n.name === 'Message').characters = 'My wording';
  const hidden = placed(mock, 'App catalog-api')[0];
  hidden.visible = false;
  const restyled = placed(mock, 'App checkout-api')[0];
  restyled.paddingLeft = 99;
  const metrics = rootFrame(mock, 1).findOne((n) => n.name === 'Numbers');
  metrics.findOne((n) => n.name === 'Metric Value').characters = '7';
  const result = await run(mock);
  assert(!metrics.removed && metrics.findOne((n) => n.name === 'Metric Value').characters === '7');
  assert(result.list('keep').some((l) => l.includes(metrics.parent.name + ' › Numbers: no longer in the source')));
  assert(!banner.removed && !hidden.removed);
  assert.strictEqual(banner.findOne((n) => n.name === 'Message').characters, 'My wording');
  const keep = result.list('keep').join('\n');
  const edits = ['Incident danger', 'App catalog-api', 'App checkout-api'];
  assert(!restyled.removed && restyled.paddingLeft === 99);
  edits.forEach((name) => {
    assert.strictEqual(placed(mock, name).length, 1, name + ': only the edited layer stays');
    assert(keep.includes(name + ': no longer in the source'), keep);
  });
  LEFTOVERS.filter((name) => !edits.includes(name))
    .forEach((name) => assert.strictEqual(placed(mock, name).length, 0, name + ' was left on Home'));
});

test('incident rows and dividers fit inside the bordered list, also after an update', async () => {
  const fits = (mock) => {
    screens(mock).forEach((screen) => {
      const list = screen.findOne((n) => n.name === 'Incident List');
      const inner = list.width - list.strokeLeftWeight - list.strokeRightWeight;
      const layers = list.children;
      assert.strictEqual(layers.length, 3, 'two rows and a divider');
      layers.forEach((n) => assert(n.width <= inner, n.name + ' is ' + n.width + ' wide in ' + inner));
    });
    variantsOf(mock, 'Health/Incident Row').forEach((row) => {
      const content = row.children.reduce((sum, n) => sum + n.width, 0) +
        row.itemSpacing * (row.children.length - 1) + row.paddingLeft + row.paddingRight;
      assert(content <= row.width, row.name + ' content is ' + content + ' wide in ' + row.width);
    });
  };
  // Border weights are bound, not written, on the mock.
  const weigh = (mock) => screens(mock).forEach((screen) => {
    const list = screen.findOne((n) => n.name === 'Incident List');
    list.strokeLeftWeight = list.strokeRightWeight = list.strokeWeight;
  });
  const clean = await library();
  weigh(clean);
  fits(clean);
  const mock = createMock();
  assert.match((await run(mock, null, release('9f98a42'))).message, /library created/);
  const result = await run(mock);
  assert.match(result.message, /updated/);
  assert.strictEqual(result.errors.length, 0);
  assert.strictEqual(result.list('conflict').length, 0, result.list('conflict').join('|'));
  weigh(mock);
  fits(mock);
  assert.match((await run(mock)).message, /already up to date/);
});

(async () => {
  let failed = 0;
  let skipped = 0;
  // SMOKE_SHARD=i/n runs one slice, for time-limited environments. The first two tests build the
  // shared library, so every shard runs them.
  const [shard, shards] = (process.env.SMOKE_SHARD || '1/1').split('/').map(Number);
  const selected = tests.filter((t, at) => at < 2 || at % shards === shard - 1);
  for (const [name, fn] of selected) {
    try {
      await fn();
      console.log('ok   ' + name);
    } catch (e) {
      if (e.skip) {
        skipped++;
        console.log('skip ' + name + ' (' + e.message + ')');
        continue;
      }
      failed++;
      console.log('FAIL ' + name + '\n     ' + String(e.stack || e).split('\n').slice(0, 6).join('\n     '));
    }
  }
  console.log((selected.length - failed - skipped) + '/' + selected.length + ' passed' + (skipped ? ', ' + skipped + ' skipped' : ''));
  const count = (m) => m.variables.length;
  if (built) console.log('variables ' + built.collections.map((c) => c.name + '=' + built.variables.filter((v) => v.collection === c).length).join(', ') +
    ' | text styles ' + built.textStyles.length + ' | effect styles ' + built.effectStyles.length + ' | total ' + count(built));
  process.exit(failed ? 1 : 0);
})();
