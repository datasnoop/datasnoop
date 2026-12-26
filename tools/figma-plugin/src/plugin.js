// @ts-check
// DataSnoop library builder. Plain ES2017: no optional chaining, no object spread.
// build.js prepends `var TOKENS` and `var LOGO` and writes the result to code.js.

var MARK = 'datasnoop-ds';
// Page keys are stable across layouts, so a file built with three pages keeps its page ids.
var PAGES = [{ key: 'page:1', name: '01 · Design System' }, { key: 'page:2', name: '02 · Screens' }];
// One entry per root frame, in the order of describe(): its page, and where it was before.
var ROOTS = [
  { label: 'Foundations', page: 0, was: 'page:0' },
  { label: 'Components', page: 0 },
  { label: 'Patterns', page: 0, was: 'page:2' },
  { label: 'Home', page: 1 }
];
var OLD_PAGE = 'page:0'; // removed once nothing is left on it
var PAGE_LIMIT = 3; // Figma Starter
var COLLECTION_NAMES = {
  primitives: 'Primitives',
  light: 'Semantic · Light',
  dark: 'Semantic · Dark',
  component: 'Component'
};
var SEVERITIES = ['debug', 'info', 'warn', 'error', 'fatal'];

var THEME = TOKENS.componentTheme;
var tokenIndex = { primitives: {}, light: {}, dark: {}, component: {} };
var TYPE = {};
var fonts = {};
var sets = {};

// ---------------------------------------------------------------- tokens

['primitives', 'light', 'dark', 'component'].forEach(function (layer) {
  TOKENS[layer].forEach(function (t) { tokenIndex[layer][t.path] = t; });
});

function isAlias(value) {
  return typeof value === 'string' && value.charAt(0) === '{';
}

// Returns {layer, token} for a "{a.b}" reference seen from `layer`.
function lookup(ref, layer) {
  var path = ref.slice(1, -1);
  var order = [layer];
  if (layer === 'component') order.push(THEME);
  order.push('primitives');
  for (var i = 0; i < order.length; i++) {
    var token = tokenIndex[order[i]][path];
    if (token && !(order[i] === layer && token.value === ref)) return { layer: order[i], token: token };
  }
  throw new Error('Unresolved token reference ' + ref + ' in ' + layer);
}

function resolve(value, layer) {
  if (!isAlias(value)) return { value: value, layer: layer };
  var hit = lookup(value, layer);
  return resolve(hit.token.value, hit.layer);
}

function px(layer, path) {
  return resolve(tokenIndex[layer][path].value, layer).value.value;
}

function figmaName(path) {
  return path.split('.').join('/');
}

// References name a token; src/sync.js resolves them to the variables in the file.
function ref(layer, path) {
  if (!tokenIndex[layer][path]) throw new Error('Missing ' + layer + ' token ' + path);
  return { layer: layer, path: path };
}

// The theme of the variant being built. Component variables alias the default theme only,
// so the other theme binds component colors straight to its semantic variables.
var current = THEME;
var THEMES = [THEME, THEME === 'dark' ? 'light' : 'dark'];

function V(path) {
  var token = tokenIndex.component[path];
  if (current !== THEME && token && token.type === 'color' && isAlias(token.value)) {
    return ref(current, token.value.slice(1, -1));
  }
  return ref('component', path);
}
function S(path, theme) { return ref(theme || current, path); }
function P(path) { return ref('primitives', path); }

function rawValue(ref) {
  return resolve(tokenIndex[ref.layer][ref.path].value, ref.layer).value;
}

function rgba(colorValue) {
  var c = colorValue.components;
  return { r: c[0], g: c[1], b: c[2], a: colorValue.alpha === undefined ? 1 : colorValue.alpha };
}

// ---------------------------------------------------------------- description model
// A tiny stand-in for Figma nodes. Builders fill it in; src/sync.js applies it to the file.

function Spec(type, name) {
  this.type = type;
  this.name = name;
  this.parent = null;
  this.children = ['FRAME', 'COMPONENT', 'COMPONENT_SET', 'INSTANCE'].indexOf(type) >= 0 ? [] : null;
  this.width = 100;
  this.height = 100;
  this.visible = true;
  this.fills = [];
  this.strokes = [];
  this.dashPattern = [];
  this.strokeWeight = 1;
  this.strokeAlign = 'INSIDE';
  this.bindings = {};
  this.refs = {};
  this.props = [];
  this.values = {};
  this.layoutPositioning = 'AUTO';
  this.layoutAlign = 'INHERIT';
  this.layoutMode = 'NONE';
  this.layoutWrap = 'NO_WRAP';
  this.counterAxisSpacing = 0;
  this.primaryAxisAlignItems = 'MIN';
  this.counterAxisAlignItems = 'MIN';
  this.primaryAxisSizingMode = 'AUTO';
  this.counterAxisSizingMode = 'AUTO';
  this.itemSpacing = 0;
  this.paddingLeft = this.paddingRight = this.paddingTop = this.paddingBottom = 0;
  this.topLeftRadius = this.topRightRadius = this.bottomLeftRadius = this.bottomRightRadius = 0;
  if (type === 'TEXT') {
    this.characters = '';
    this.textStyle = 'body';
    this.textAutoResize = 'WIDTH_AND_HEIGHT';
    this.textDecoration = 'NONE';
    this.textAlignHorizontal = 'LEFT';
  }
}

Spec.prototype.appendChild = function (child) {
  if (child.parent) child.parent.children.splice(child.parent.children.indexOf(child), 1);
  child.parent = this;
  this.children.push(child);
};

Spec.prototype.resize = function (width, height) {
  if (width !== this.width) this.sizedWidth = true;
  if (height !== this.height) this.sizedHeight = true;
  this.width = width;
  this.height = height;
};

Spec.prototype.setBoundVariable = function (field, variableRef) {
  this.bindings[field] = variableRef;
};

Spec.prototype.findAll = function (predicate) {
  var out = [];
  (this.children || []).forEach(function (child) {
    if (predicate(child)) out.push(child);
    out = out.concat(child.findAll(predicate));
  });
  return out;
};

Spec.prototype.findOne = function (predicate) {
  return this.findAll(predicate)[0] || null;
};

Spec.prototype.addComponentProperty = function (name, type, value) {
  this.props.push({ name: name, type: type, value: value });
  return name;
};

Spec.prototype.clone = function () {
  var copy = new Spec(this.type, this.name);
  Object.assign(copy, this);
  copy.parent = null;
  copy.bindings = Object.assign({}, this.bindings);
  copy.values = Object.assign({}, this.values);
  if (this.children) {
    copy.children = [];
    this.children.forEach(function (child) { copy.appendChild(child.clone()); });
  }
  return copy;
};

Spec.prototype.createInstance = function () {
  var copy = this.clone();
  copy.type = 'INSTANCE';
  copy.main = this;
  copy.props = [];
  copy.values = {};
  copy.refs = {};
  copy.sizedWidth = false;
  copy.sizedHeight = false;
  return copy;
};

Spec.prototype.setProperties = function (values) {
  var self = this;
  Object.keys(values).forEach(function (name) {
    self.values[name] = values[name];
    self.findAll(function (n) { return n.refs.characters === name; }).forEach(function (n) { n.characters = values[name]; });
    self.findAll(function (n) { return n.refs.visible === name; }).forEach(function (n) { n.visible = values[name]; });
  });
};

var F = {
  createFrame: function () { return new Spec('FRAME', 'Frame'); },
  createRectangle: function () { return new Spec('RECTANGLE', 'Rectangle'); },
  createEllipse: function () { return new Spec('ELLIPSE', 'Ellipse'); },
  createPolygon: function () { return new Spec('POLYGON', 'Polygon'); },
  createVector: function () { return new Spec('VECTOR', 'Vector'); },
  createText: function () { return new Spec('TEXT', 'Text'); },
  createComponent: function () { return new Spec('COMPONENT', 'Component'); },
  combineAsVariants: function (nodes, parent) {
    var set = new Spec('COMPONENT_SET', 'Component Set');
    parent.appendChild(set);
    nodes.forEach(function (n) { set.appendChild(n); });
    return set;
  }
};

// ---------------------------------------------------------------- node helpers

function paint(ref_) {
  return ref_;
}

function fill(node, ref) {
  node.fills = ref ? [paint(ref)] : [];
}

function num(node, field, ref) {
  node.setBoundVariable(field, ref.variable);
}

function stroke(node, colorRef, weightRef) {
  var w = weightRef || S('stroke.default');
  // Only rectangle-like nodes have per-side stroke weights.
  var fields = node.type === 'ELLIPSE' || node.type === 'POLYGON' ? ['strokeWeight'] :
    ['strokeTopWeight', 'strokeRightWeight', 'strokeBottomWeight', 'strokeLeftWeight'];
  node.strokes = [paint(colorRef)];
  node.strokeAlign = 'INSIDE';
  node.strokeWeight = rawValue(w).value;
  fields.forEach(function (f) { num(node, f, w); });
}

function radius(node, ref) {
  ['topLeftRadius', 'topRightRadius', 'bottomLeftRadius', 'bottomRightRadius'].forEach(function (f) {
    node[f] = rawValue(ref).value;
    num(node, f, ref);
  });
}

function padding(node, horizontal, vertical) {
  [['paddingLeft', horizontal], ['paddingRight', horizontal], ['paddingTop', vertical], ['paddingBottom', vertical]]
    .forEach(function (pair) {
      if (!pair[1]) return;
      node[pair[0]] = rawValue(pair[1]).value;
      num(node, pair[0], pair[1]);
    });
}

function gap(node, ref) {
  node.itemSpacing = rawValue(ref).value;
  num(node, 'itemSpacing', ref);
}

function layout(node, direction) {
  node.layoutMode = direction;
  node.primaryAxisSizingMode = 'AUTO';
  node.counterAxisSizingMode = 'AUTO';
  node.clipsContent = false;
}

function box(parent, name, direction, spacing) {
  var f = F.createFrame();
  f.name = name;
  f.fills = [];
  layout(f, direction || 'VERTICAL');
  if (spacing) gap(f, spacing);
  if (parent) parent.appendChild(f);
  return f;
}

function centered(node) {
  node.primaryAxisAlignItems = 'CENTER';
  node.counterAxisAlignItems = 'CENTER';
}

function fixHeight(node, ref) {
  var h = rawValue(ref).value;
  node.resize(Math.max(node.width, 1), h);
  if (node.layoutMode === 'HORIZONTAL') {
    node.counterAxisSizingMode = 'FIXED';
    node.primaryAxisSizingMode = 'AUTO';
  } else {
    node.primaryAxisSizingMode = 'FIXED';
    node.counterAxisSizingMode = 'AUTO';
  }
  num(node, 'height', ref);
}

function fixWidth(node, width) {
  node.resize(width, Math.max(node.height, 1));
  if (node.layoutMode === 'HORIZONTAL') {
    node.primaryAxisSizingMode = 'FIXED';
    node.counterAxisSizingMode = 'AUTO';
  } else {
    node.counterAxisSizingMode = 'FIXED';
    node.primaryAxisSizingMode = 'AUTO';
  }
}

function text(parent, name, chars, style, colorRef) {
  var t = F.createText();
  t.textStyle = style;
  t.characters = chars;
  t.name = name;
  fill(t, colorRef || S('color.text.primary'));
  parent.appendChild(t);
  return t;
}

function wrapText(node, width) {
  node.resize(width, node.height);
  node.textAutoResize = 'HEIGHT';
}

// Fixed-size decorative shape, optionally bound to a size token.
function shape(parent, kind, name, width, height, colorRef, sizeRef) {
  if (GLYPHS[kind]) return glyph(parent, name, kind, width, colorRef);
  var n;
  if (kind === 'ellipse' || kind === 'ring' || kind === 'dashed-ring') n = F.createEllipse();
  else if (kind === 'triangle' || kind === 'octagon') {
    n = F.createPolygon();
    n.pointCount = kind === 'triangle' ? 3 : 8;
  } else n = F.createRectangle();
  n.name = name;
  n.resize(width, height);
  if (kind === 'ring' || kind === 'dashed-ring') {
    if (kind === 'dashed-ring') n.dashPattern = [2, 2];
    n.fills = [];
    n.strokes = [paint(colorRef)];
    n.strokeWeight = 2;
    n.strokeAlign = 'INSIDE';
  } else fill(n, colorRef);
  if (sizeRef) {
    num(n, 'width', sizeRef);
    num(n, 'height', sizeRef);
  }
  parent.appendChild(n);
  return n;
}

// A Lucide icon (build.js, icons/) in a square frame, so it keeps its optical size and place.
function icon(parent, name, iconName, size, colorRef) {
  var frame = box(parent, name, 'HORIZONTAL');
  centered(frame);
  frame.resize(size, size);
  frame.primaryAxisSizingMode = 'FIXED';
  frame.counterAxisSizingMode = 'FIXED';
  var scale = size / 24;
  var v = F.createVector();
  v.name = 'Glyph';
  v.vectorPaths = ICONS[iconName].map(function (data) {
    var scaled = data.replace(/[0-9.]+/g, function (n) { return String(Math.round(Number(n) * scale * 1000) / 1000); });
    return { windingRule: 'NONE', data: scaled };
  });
  v.fills = [];
  v.strokes = [paint(colorRef)];
  v.strokeWeight = Math.round(size * 2 / 24 * 100) / 100;
  v.strokeAlign = 'CENTER';
  v.strokeCap = 'ROUND';
  v.strokeJoin = 'ROUND';
  frame.appendChild(v);
  return frame;
}

// Status shapes from DESIGN.md that have no primitive node. Drawn on a 12 px grid.
var GLYPHS = {
  check: ['M 1 6 L 4.5 9.5 L 11 2.5'],
  'cross-square': ['M 1 1 L 11 1 L 11 11 L 1 11 Z', 'M 3.5 3.5 L 8.5 8.5', 'M 8.5 3.5 L 3.5 8.5'],
  info: ['M 6 1 C 8.76 1 11 3.24 11 6 C 11 8.76 8.76 11 6 11 C 3.24 11 1 8.76 1 6 C 1 3.24 3.24 1 6 1 Z',
    'M 6 5.5 L 6 8.5', 'M 6 3.25 L 6 3.75'],
  clock: ['M 6 1 C 8.76 1 11 3.24 11 6 C 11 8.76 8.76 11 6 11 C 3.24 11 1 8.76 1 6 C 1 3.24 3.24 1 6 1 Z',
    'M 6 3.5 L 6 6 L 8 7.5'],
  'broken-link': ['M 5 3 L 3 3 L 1 6 L 3 9 L 5 9', 'M 7 3 L 9 3 L 11 6 L 9 9 L 7 9']
};

function glyph(parent, name, kind, size, colorRef) {
  var v = F.createVector();
  v.name = name;
  var scale = size / 12;
  v.vectorPaths = GLYPHS[kind].map(function (data) {
    var scaled = data.replace(/[0-9.]+/g, function (n) { return String(Math.round(Number(n) * scale * 100) / 100); });
    return { windingRule: 'NONE', data: scaled };
  });
  v.fills = [];
  v.strokes = [paint(colorRef)];
  v.strokeWeight = 1.5;
  v.strokeCap = 'ROUND';
  parent.appendChild(v);
  return v;
}

// Focus indicator: an absolute child so it never moves the layout. Rows that live in
// scroll containers use an inset ring (DESIGN.md, Focus).
function focusRing(node, radiusRef, inset, ringRef) {
  var off = rawValue(V('focus.offset')).value + rawValue(V('focus.width')).value;
  if (inset) off = -rawValue(V('focus.width')).value;
  var ring = F.createRectangle();
  ring.name = 'Focus Ring';
  ring.fills = [];
  stroke(ring, ringRef || V('focus.ring'), V('focus.width'));
  ring.cornerRadius = Math.max(rawValue(radiusRef).value + off, 0);
  node.appendChild(ring);
  ring.layoutPositioning = 'ABSOLUTE';
  ring.ringOffset = off;
  ring.constraints = { horizontal: 'STRETCH', vertical: 'STRETCH' };
}

// ---------------------------------------------------------------- component helpers

function component(name, direction) {
  var c = F.createComponent();
  c.name = name;
  c.fills = [];
  layout(c, direction || 'HORIZONTAL');
  return c;
}

function combos(axes) {
  return Object.keys(axes).reduce(function (list, axis) {
    var next = [];
    list.forEach(function (combo) {
      axes[axis].forEach(function (value) {
        var copy = Object.assign({}, combo);
        copy[axis] = value;
        next.push(copy);
      });
    });
    return next;
  }, [{}]);
}

function variantName(props) {
  return Object.keys(props).map(function (k) { return k + '=' + props[k]; }).join(', ');
}

// `axes` is either {Prop: [values]} or an explicit list of variants for sparse sets.
function variantSet(section, name, axes, build, direction) {
  var variants = {};
  var base = Array.isArray(axes) ? axes : combos(axes);
  var list = [];
  THEMES.forEach(function (theme) {
    base.forEach(function (props) { list.push(Object.assign({}, props, { Theme: theme })); });
  });
  var nodes = list.map(function (props) {
    current = props.Theme;
    var c = component(variantName(props), direction);
    section.appendChild(c);
    build(c, props);
    // The set has one background, so the other theme carries its own to stay legible.
    if (current !== THEME && !c.fills.length) {
      fill(c, S('color.bg.canvas'));
      c.backdrop = true;
    }
    variants[c.name] = c;
    current = THEME;
    return c;
  });
  var set = F.combineAsVariants(nodes, section);
  set.name = name;
  layout(set, 'HORIZONTAL');
  set.layoutWrap = 'WRAP';
  set.resize(1200, set.height);
  set.primaryAxisSizingMode = 'FIXED';
  set.counterAxisSizingMode = 'AUTO';
  gap(set, S('spacing.section'));
  set.counterAxisSpacing = rawValue(S('spacing.section')).value;
  padding(set, S('spacing.section'), S('spacing.section'));
  fill(set, S('color.bg.canvas'));
  stroke(set, S('color.border.default'));
  radius(set, S('corner.card'));
  sets[name] = { node: set, variants: variants };
  return sets[name];
}

function eachVariant(entry, fn) {
  if (!entry.variants) return fn(entry.node);
  Object.keys(entry.variants).forEach(function (k) { fn(entry.variants[k]); });
}

// Layers inside a nested instance cannot take this component's properties.
function ownLayer(node, root) {
  for (var p = node.parent; p && p !== root; p = p.parent) {
    if (p.type === 'INSTANCE') return false;
  }
  return true;
}

function textProp(entry, prop, layer, value) {
  entry.node.addComponentProperty(prop, 'TEXT', value);
  eachVariant(entry, function (v) {
    v.findAll(function (n) { return n.type === 'TEXT' && n.name === layer && ownLayer(n, v); }).forEach(function (n) {
      n.refs = { characters: prop };
    });
  });
}

function boolProp(entry, prop, layer, value) {
  entry.node.addComponentProperty(prop, 'BOOLEAN', value);
  eachVariant(entry, function (v) {
    v.findAll(function (n) { return n.name === layer && ownLayer(n, v); }).forEach(function (n) {
      n.refs = { visible: prop };
      n.visible = value;
    });
  });
}

function instance(parent, name, props, layerName) {
  var themed = Object.assign({}, props, { Theme: current });
  var main = sets[name].variants[variantName(themed)];
  if (!main) throw new Error('Missing variant ' + name + ' ' + variantName(themed));
  var i = main.createInstance();
  // A nested instance must not paint over its parent's row or card color.
  if (main.backdrop) {
    i.fills = [];
    i.clearFill = true;
  }
  i.name = layerName || name;
  parent.appendChild(i);
  return i;
}

function setProps(node, name, values) {
  node.setProperties(values);
}

function setText(node, layer, value) {
  var t = node.findOne(function (n) { return n.type === 'TEXT' && n.name === layer; });
  if (!t) throw new Error('No text layer ' + layer + ' in ' + node.name);
  t.characters = value;
}

// Type metrics, shared by the text styles and the type scale documentation.
function typeSpecs() {
  TOKENS.light.forEach(function (t) {
    if (t.type !== 'typography') return;
    var family = resolve(t.value.fontFamily, 'light').value[0];
    var weight = resolve(t.value.fontWeight, 'light').value;
    TYPE[t.path.replace(/^text\./, '')] = {
      fontName: fonts[family + ' ' + weight],
      fontSize: resolve(t.value.fontSize, 'light').value.value,
      lineHeight: { unit: 'PIXELS', value: resolve(t.value.lineHeight, 'light').value.value },
      letterSpacing: { unit: 'PIXELS', value: resolve(t.value.letterSpacing, 'light').value.value }
    };
  });
}

// ---------------------------------------------------------------- page scaffolding

function pageRoot(name, theme) {
  var root = box(null, name, 'VERTICAL', S('spacing.region', theme));
  padding(root, S('spacing.region', theme), S('spacing.region', theme));
  fill(root, S('color.bg.canvas', theme));
  return root;
}

function section(parent, name, title) {
  var s = box(parent, name, 'VERTICAL', S('spacing.group'));
  text(s, 'Section Title', title, 'title');
  return s;
}

function row(parent, name, spacing) {
  var r = box(parent, name, 'HORIZONTAL', spacing || S('spacing.group'));
  r.counterAxisAlignItems = 'CENTER';
  return r;
}

// ---------------------------------------------------------------- 01 Foundations

function hex(value) {
  return value.hex + (value.alpha === undefined ? '' : ' · ' + Math.round(value.alpha * 100) + '%');
}

function swatch(parent, ref, theme) {
  var token = tokenIndex[ref.layer][ref.path];
  var item = box(parent, 'Swatch/' + figmaName(ref.path), 'VERTICAL', S('spacing.tight'));
  var chip = F.createRectangle();
  chip.name = 'Color';
  chip.resize(168, 40);
  fill(chip, ref);
  stroke(chip, S('color.border.strong', theme));
  radius(chip, S('corner.tag'));
  item.appendChild(chip);
  wrapText(text(item, 'Token Name', figmaName(ref.path), 'code-small', S('color.text.primary', theme)), 232);
  var value = hex(rawValue(ref));
  if (isAlias(token.value)) value = token.value.slice(1, -1) + ' · ' + value;
  wrapText(text(item, 'Token Value', value, 'code-small', S('color.text.secondary', theme)), 232);
  fixWidth(item, 232);
}

function wrapRow(parent, name, width) {
  var r = box(parent, name, 'HORIZONTAL', S('spacing.group'));
  r.layoutWrap = 'WRAP';
  r.resize(width, r.height);
  r.primaryAxisSizingMode = 'FIXED';
  r.counterAxisSizingMode = 'AUTO';
  r.counterAxisSpacing = 16;
  return r;
}

function colorFoundations(root) {
  var prim = section(root, 'Foundations/Color/Primitives', 'Primitive colors');
  var families = {};
  TOKENS.primitives.forEach(function (t) {
    if (t.type !== 'color') return;
    var family = t.path.split('.')[1];
    if (!families[family]) families[family] = wrapRow(prim, 'Foundations/Color/' + family, 2720);
    swatch(families[family], P(t.path), THEME);
  });

  var sem = section(root, 'Foundations/Color/Semantic', 'Semantic colors · Light and Dark');
  var columns = box(sem, 'Foundations/Color/Themes', 'HORIZONTAL', S('spacing.section'));
  ['light', 'dark'].forEach(function (theme) {
    var panel = box(columns, 'Foundations/Color/' + (theme === 'light' ? 'Light' : 'Dark'), 'VERTICAL', S('spacing.group'));
    padding(panel, S('spacing.section'), S('spacing.section'));
    fill(panel, S('color.bg.canvas', theme));
    stroke(panel, S('color.border.default', theme));
    radius(panel, S('corner.card'));
    text(panel, 'Theme Title', theme === 'light' ? 'Light' : 'Dark', 'heading', S('color.text.primary', theme));
    var grid = wrapRow(panel, 'Foundations/Color/Grid', 1232);
    TOKENS[theme].forEach(function (t) {
      if (t.type === 'color') swatch(grid, S(t.path, theme), theme);
    });
  });
}

function scaleFoundations(root) {
  var type = section(root, 'Foundations/Type/Scale', 'Type scale');
  Object.keys(TYPE).forEach(function (key) {
    var s = TYPE[key];
    var line = row(type, 'Type/' + key);
    var meta = text(line, 'Style Spec', 'text/' + key + ' · ' + s.fontName.family + ' ' + s.fontName.style +
      ' · ' + s.fontSize + '/' + s.lineHeight.value, 'code-small', S('color.text.secondary'));
    meta.resize(420, meta.height);
    meta.textAutoResize = 'HEIGHT';
    text(line, 'Sample', 'GET /orders/{id} · 1,204 ms · Il1 O0', key);
  });

  var spacing = section(root, 'Foundations/Spacing/Scale', 'Spacing');
  TOKENS.primitives.forEach(function (t) {
    if (t.path.indexOf('space.') !== 0) return;
    var line = row(spacing, 'Spacing/' + t.path.split('.')[1]);
    var label = text(line, 'Token', figmaName(t.path) + ' · ' + t.value.value + ' px', 'code-small');
    label.resize(160, label.height);
    label.textAutoResize = 'HEIGHT';
    if (t.value.value > 0) {
      var bar = shape(line, 'rectangle', 'Bar', t.value.value, 12, S('color.accent.default'));
      num(bar, 'width', P(t.path));
    }
  });

  var radii = section(root, 'Foundations/Radius/Scale', 'Radius');
  var radiusRow = row(radii, 'Radius/Samples');
  TOKENS.primitives.forEach(function (t) {
    if (t.path.indexOf('radius.') !== 0) return;
    var item = box(radiusRow, 'Radius/' + t.path.split('.')[1], 'VERTICAL', S('spacing.control'));
    var sample = F.createRectangle();
    sample.name = 'Sample';
    sample.resize(96, 64);
    fill(sample, S('color.bg.subtle'));
    stroke(sample, S('color.border.strong'));
    radius(sample, P(t.path));
    item.appendChild(sample);
    text(item, 'Token', figmaName(t.path) + ' · ' + t.value.value + ' px', 'code-small');
  });
}

function elevationFoundations(root) {
  var s = section(root, 'Foundations/Elevation/Scale', 'Elevation (borders first; shadows only on floating layers)');
  var line = row(s, 'Elevation/Themes', S('spacing.section'));
  ['light', 'dark'].forEach(function (theme) {
    var panel = row(line, 'Elevation/' + (theme === 'light' ? 'Light' : 'Dark'), S('spacing.section'));
    padding(panel, S('spacing.region'), S('spacing.region'));
    fill(panel, S('color.bg.canvas', theme));
    TOKENS[theme].forEach(function (t) {
      if (t.type !== 'shadow') return;
      var level = t.path.split('.')[1];
      var card = box(panel, 'Elevation/' + level, 'VERTICAL', S('spacing.tight'));
      padding(card, S('spacing.group'), S('spacing.group'));
      fill(card, S('color.bg.surface', theme));
      stroke(card, S('color.border.default', theme));
      radius(card, S('corner.card'));
      text(card, 'Token', theme + '/elevation/' + level, 'code-small', S('color.text.primary', theme));
      var v = t.value;
      text(card, 'Value', '0 ' + v.offsetY.value + ' ' + v.blur.value + ' ' + hex(resolve(v.color, theme).value),
        'code-small', S('color.text.secondary', theme));
      card.effectStyle = theme + '.' + level;
    });
  });
}

// ---------------------------------------------------------------- 02 Components
// Anatomy, variants and states follow the component rules in DESIGN.md.

var INTERACTIVE = ['default', 'hover', 'focus', 'active', 'disabled'];

function nodeNamed(root, name) {
  var n = root.findOne(function (x) { return x.name === name; });
  if (!n) throw new Error('No layer ' + name + ' in ' + root.name);
  return n;
}

function labelledInstance(parent, set, variant, layerName, label) {
  var i = instance(parent, set, variant, layerName);
  if (label !== undefined) setProps(i, set, { Label: label });
  return i;
}

function button(parent, variant, size, state, label, layerName) {
  return labelledInstance(parent, 'Buttons/Button', { Variant: variant, Size: size, State: state },
    layerName || 'Action', label);
}

// An action on a status surface takes its color; a stale surface keeps the neutral button.
function surfaceButton(parent, tone, size, state, label) {
  if (tone === 'stale') return button(parent, 'secondary', size, state, label, 'Action');
  return labelledInstance(parent, 'Buttons/Tinted Button', { Tone: tone, Size: size, State: state }, 'Action', label);
}

function iconButton(parent, state, layerName) {
  return instance(parent, 'Buttons/Icon Button', { Variant: 'ghost', Size: 'sm', State: state || 'default' },
    layerName);
}

function buildButtons(root) {
  var s = section(root, 'Components/Buttons/Section', 'Buttons');
  var set = variantSet(s, 'Buttons/Button', {
    Variant: ['primary', 'secondary', 'ghost', 'danger'],
    Size: ['sm', 'md', 'lg'],
    State: INTERACTIVE.concat('loading')
  }, function (c, p) {
    var k = 'button.' + p.Variant + '.';
    var bg = V(k + 'bg');
    if (p.State === 'hover') bg = V(k + 'bg-hover');
    if (p.State === 'active') bg = V(tokenIndex.component[k + 'bg-active'] ? k + 'bg-active' : k + 'bg-hover');
    var fg = V(k + 'fg');
    if (p.State === 'disabled') {
      bg = V('button.disabled.bg');
      fg = V('button.disabled.fg');
    }
    centered(c);
    gap(c, V('button.gap'));
    padding(c, V('button.padding-inline'), null);
    radius(c, V('button.radius'));
    fill(c, bg);
    if (p.State === 'disabled') stroke(c, V('button.disabled.border'));
    else if (p.Variant === 'secondary') stroke(c, V('button.secondary.border'));
    if (p.State === 'loading') shape(c, 'dashed-ring', 'Spinner', 16, 16, fg);
    var icon = shape(c, 'ring', 'Icon', 16, 16, fg);
    icon.visible = false;
    text(c, 'Label', 'Button', 'label', fg);
    fixHeight(c, V('button.height-' + p.Size));
    if (p.State === 'focus') {
      focusRing(c, V('button.radius'), false, p.Variant === 'danger' ? V('focus.ring-action-danger') : null);
    }
  });
  textProp(set, 'Label', 'Label', 'Button');
  boolProp(set, 'Show icon', 'Icon', false);

  // Soft buttons for actions inside a status surface (DESIGN.md, Button).
  var tinted = variantSet(s, 'Buttons/Tinted Button', {
    Tone: ['success', 'warning', 'danger', 'info', 'interrupted'],
    Size: ['sm', 'md', 'lg'],
    State: INTERACTIVE.concat('loading')
  }, function (c, p) {
    var k = 'button.tinted.' + p.Tone + '.';
    var bg = V(k + 'bg');
    if (p.State === 'hover') bg = V(k + 'bg-hover');
    if (p.State === 'active') bg = V(k + 'bg-active');
    var fg = V(k + 'fg');
    if (p.State === 'disabled') {
      bg = V('button.disabled.bg');
      fg = V('button.disabled.fg');
    }
    centered(c);
    gap(c, V('button.gap'));
    padding(c, V('button.padding-inline'), null);
    radius(c, V('button.radius'));
    fill(c, bg);
    if (p.State === 'loading') shape(c, 'dashed-ring', 'Spinner', 16, 16, fg);
    var icon = shape(c, 'ring', 'Icon', 16, 16, fg);
    icon.visible = false;
    text(c, 'Label', 'Button', 'label-soft', fg);
    fixHeight(c, V('button.height-' + p.Size));
    if (p.State === 'focus') focusRing(c, V('button.radius'), false, V('focus.ring-' + p.Tone));
  });
  textProp(tinted, 'Label', 'Label', 'Button');
  boolProp(tinted, 'Show icon', 'Icon', false);

  variantSet(s, 'Buttons/Icon Button', {
    Variant: ['ghost', 'secondary'],
    Size: ['sm', 'md'],
    State: INTERACTIVE.concat('loading')
  }, function (c, p) {
    centered(c);
    radius(c, V('icon-button.radius'));
    if (p.Variant === 'secondary') {
      fill(c, V('button.secondary.bg'));
      stroke(c, p.State === 'disabled' ? V('button.disabled.border') : V('button.secondary.border'));
    }
    if (p.State === 'hover') fill(c, V('icon-button.bg-hover'));
    if (p.State === 'active') fill(c, S('color.bg.active'));
    var fg = V('icon-button.fg');
    if (p.State === 'hover' || p.State === 'active') fg = V('icon-button.fg-hover');
    if (p.State === 'disabled') fg = V('button.disabled.fg');
    shape(c, p.State === 'loading' ? 'dashed-ring' : 'ring', 'Icon', 16, 16, fg, V('icon-button.icon'));
    var size = V('icon-button.size-' + p.Size);
    c.resize(rawValue(size).value, rawValue(size).value);
    c.primaryAxisSizingMode = 'FIXED';
    c.counterAxisSizingMode = 'FIXED';
    num(c, 'width', size);
    num(c, 'height', size);
    if (p.State === 'focus') focusRing(c, V('icon-button.radius'));
  });
}

// Shared chrome for text input, search, select triggers and number fields.
function field(parent, state, width, heightRef) {
  var f = box(parent, 'Field', 'HORIZONTAL', S('spacing.control'));
  f.counterAxisAlignItems = 'CENTER';
  padding(f, V('input.padding-inline'), null);
  radius(f, V('input.radius'));
  fill(f, V('input.bg'));
  var border = V('input.border');
  if (state === 'hover') border = S('color.text.secondary');
  if (state === 'error') border = V('input.border-error');
  if (state === 'disabled') {
    fill(f, V('input.bg-disabled'));
    border = S('color.border.disabled');
  }
  stroke(f, border);
  var height = heightRef || V('input.height');
  f.resize(width, rawValue(height).value);
  f.primaryAxisSizingMode = 'FIXED';
  f.counterAxisSizingMode = 'FIXED';
  num(f, 'height', height);
  return f;
}

function errorMessage(parent, message) {
  var line = row(parent, 'Error', S('spacing.tight'));
  shape(line, 'cross-square', 'Error Icon', 12, 12, V('input.message-error'));
  text(line, 'Message', message, 'caption', V('input.message-error'));
}

function buildFields(s) {
  var input = variantSet(s, 'Inputs/Text Input',
    { State: ['default', 'hover', 'focus', 'disabled', 'error', 'empty'] }, function (c, p) {
      gap(c, S('spacing.tight'));
      text(c, 'Label', 'Label', 'label');
      var f = field(c, p.State, 240);
      var fg = p.State === 'disabled' ? V('input.fg-disabled') : V('input.fg');
      if (p.State === 'empty') text(f, 'Placeholder', 'Placeholder', 'body', V('input.placeholder'));
      else text(f, 'Value', 'Value', 'body', fg);
      var help = text(c, 'Help', 'Help text', 'caption', S('color.text.secondary'));
      help.visible = false;
      if (p.State === 'error') errorMessage(c, 'Enter a valid value');
      if (p.State === 'focus') focusRing(f, V('input.radius'));
    }, 'VERTICAL');
  textProp(input, 'Label', 'Label', 'Label');
  textProp(input, 'Value', 'Value', 'Value');
  boolProp(input, 'Show help', 'Help', false);

  variantSet(s, 'Inputs/Search',
    { State: ['default', 'hover', 'focus', 'disabled', 'error', 'empty', 'loading'] }, function (c, p) {
      gap(c, S('spacing.tight'));
      var f = field(c, p.State, rawValue(V('search.width')).value);
      gap(f, V('search.gap'));
      num(f, 'width', V('search.width'));
      var disabled = p.State === 'disabled';
      var muted = disabled ? V('input.fg-disabled') : V('input.placeholder');
      shape(f, p.State === 'loading' ? 'dashed-ring' : 'ring', 'Search Icon', 16, 16, muted, V('search.icon'));
      var empty = p.State === 'empty';
      var value = text(f, 'Value', empty ? 'Search logs' : 'timeout', 'body',
        empty || disabled ? muted : V('input.fg'));
      value.resize(200, value.height);
      value.textAutoResize = 'HEIGHT';
      if (!empty) iconButton(f, disabled ? 'disabled' : 'default', 'Clear Button');
      if (p.State === 'error') errorMessage(c, 'Search failed. Try again.');
      if (p.State === 'focus') focusRing(f, V('input.radius'));
    }, 'VERTICAL');

  var select = variantSet(s, 'Inputs/Select', {
    Variant: ['single', 'multiple'],
    Size: ['sm', 'md'],
    State: INTERACTIVE.concat('error', 'empty', 'loading')
  }, function (c, p) {
    gap(c, S('spacing.tight'));
    text(c, 'Label', 'Service', 'label');
    var f = field(c, p.State, 200, V('button.height-' + p.Size));
    f.primaryAxisAlignItems = 'SPACE_BETWEEN';
    if (p.State === 'active') fill(f, S('color.bg.active'));
    var fg = p.State === 'disabled' ? V('input.fg-disabled') : V('input.fg');
    var value = p.State === 'empty' ? 'No services received yet' :
      p.Variant === 'multiple' ? '2 selected' : 'All services';
    text(f, 'Value', value, 'body', p.State === 'empty' ? V('input.placeholder') : fg);
    if (p.State === 'loading') shape(f, 'dashed-ring', 'Spinner', 12, 12, fg);
    else {
      var chevron = shape(f, 'triangle', 'Chevron', 8, 8, fg);
      chevron.rotation = p.State === 'active' ? 0 : 180;
    }
    if (p.State === 'error') errorMessage(c, 'Could not load services');
    if (p.State === 'focus') focusRing(f, V('input.radius'));
  }, 'VERTICAL');
  textProp(select, 'Label', 'Label', 'Service');

  var option = variantSet(s, 'Inputs/Select Option',
    { State: ['default', 'hover', 'focus', 'selected', 'disabled'] }, function (c, p) {
      c.counterAxisAlignItems = 'CENTER';
      c.primaryAxisAlignItems = 'SPACE_BETWEEN';
      padding(c, V('input.padding-inline'), null);
      if (p.State === 'hover') fill(c, V('select.option-bg-hover'));
      if (p.State === 'selected') fill(c, V('select.option-bg-selected'));
      text(c, 'Label', 'Option', 'body', p.State === 'disabled' ? V('input.fg-disabled') :
        p.State === 'selected' ? V('select.option-fg-selected') : S('color.text.primary'));
      var check = shape(c, 'check', 'Check', 12, 12, V('select.check'));
      check.visible = p.State === 'selected';
      c.resize(200, rawValue(V('select.option-height')).value);
      c.primaryAxisSizingMode = 'FIXED';
      c.counterAxisSizingMode = 'FIXED';
      num(c, 'height', V('select.option-height'));
      if (p.State === 'focus') focusRing(c, V('input.radius'), true);
    });
  textProp(option, 'Label', 'Label', 'Option');

  variantSet(s, 'Inputs/Select Menu', {}, function (c) {
    fill(c, V('select.menu-bg'));
    stroke(c, V('select.menu-border'));
    radius(c, V('select.menu-radius'));
    padding(c, S('spacing.tight'), S('spacing.tight'));
    [['selected', 'All services'], ['default', 'checkout-api'], ['default', 'payments-worker']].forEach(function (o) {
      labelledInstance(c, 'Inputs/Select Option', { State: o[0] }, 'Option', o[1]);
    });
    c.effectStyle = current + '.floating';
  }, 'VERTICAL');
}

function buildFilters(s) {
  var segment = variantSet(s, 'Filters/Time Range Segment',
    { State: ['default', 'hover', 'focus', 'active', 'selected', 'disabled'] }, function (c, p) {
      c.counterAxisAlignItems = 'CENTER';
      c.primaryAxisAlignItems = 'SPACE_BETWEEN';
      padding(c, S('spacing.related'), null);
      if (p.State === 'hover') fill(c, S('color.bg.hover'));
      if (p.State === 'active') fill(c, S('color.bg.active'));
      if (p.State === 'selected') fill(c, V('time-range.segment-bg-selected'));
      var spacer = shape(c, 'rectangle', 'Top Spacer', 24, 2, V('time-range.indicator'));
      spacer.fills = [];
      text(c, 'Label', 'Last hour', p.State === 'selected' ? 'label-soft' : 'label',
        p.State === 'disabled' ? S('color.text.disabled') :
          p.State === 'selected' ? V('time-range.segment-fg-selected') : S('color.text.primary'));
      var line = shape(c, 'rectangle', 'Selected Indicator', 48, 2, V('time-range.indicator'));
      if (p.State !== 'selected') line.fills = [];
      c.resize(120, rawValue(V('time-range.height')).value);
      c.primaryAxisSizingMode = 'FIXED';
      c.counterAxisSizingMode = 'FIXED';
      num(c, 'height', V('time-range.height'));
      if (p.State === 'focus') focusRing(c, V('time-range.radius'), true);
    }, 'VERTICAL');
  textProp(segment, 'Label', 'Label', 'Last hour');

  variantSet(s, 'Filters/Time Range',
    { Variant: ['presets', 'custom'], State: ['default', 'error', 'disabled'] }, function (c, p) {
      gap(c, S('spacing.tight'));
      var group = box(c, 'Segments', 'HORIZONTAL');
      stroke(group, p.State === 'error' ? V('input.border-error') : V('time-range.border'));
      radius(group, V('time-range.radius'));
      var labels = ['Last hour', 'Last 24 hours'];
      if (p.Variant === 'custom') labels.push('Custom');
      labels.forEach(function (label, index) {
        var state = p.State === 'disabled' ? 'disabled' : index === 0 ? 'selected' : 'default';
        labelledInstance(group, 'Filters/Time Range Segment', { State: state }, 'Segment', label);
      });
      if (p.State === 'error') errorMessage(c, 'End is before start');
    }, 'VERTICAL');

  var chips = INTERACTIVE.concat('error').map(function (st) { return { Variant: 'applied', State: st }; })
    .concat(INTERACTIVE.map(function (st) { return { Variant: 'add-filter', State: st }; }));
  var chip = variantSet(s, 'Filters/Filter Chip', chips, function (c, p) {
    var disabled = p.State === 'disabled';
    var applied = p.Variant === 'applied';
    c.counterAxisAlignItems = 'CENTER';
    gap(c, S('spacing.tight'));
    padding(c, S('spacing.control'), null);
    radius(c, V('filter-chip.radius'));
    if (applied) fill(c, V('filter-chip.bg'));
    if (p.State === 'hover') fill(c, S('color.bg.hover'));
    if (p.State === 'active') fill(c, S('color.bg.active'));
    stroke(c, disabled ? S('color.border.disabled') :
      p.State === 'error' ? V('input.border-error') : V('filter-chip.border'));
    if (!applied) c.dashPattern = [4, 4];
    var muted = disabled ? S('color.text.disabled') : V('filter-chip.label');
    var strong = disabled ? S('color.text.disabled') : V('filter-chip.fg');
    if (applied) {
      if (p.State === 'error') shape(c, 'cross-square', 'Error Icon', 12, 12, V('input.message-error'));
      text(c, 'Key', 'Status', 'label', muted);
      text(c, 'Value', '500', 'label', strong);
      if (p.State === 'error') text(c, 'Message', 'No match', 'caption', V('input.message-error'));
      var remove_ = box(c, 'Remove Button', 'HORIZONTAL');
      centered(remove_);
      text(remove_, 'Remove Glyph', '×', 'label', muted);
      remove_.resize(24, 24);
      remove_.primaryAxisSizingMode = 'FIXED';
      remove_.counterAxisSizingMode = 'FIXED';
    } else {
      shape(c, 'ring', 'Add Icon', 12, 12, muted);
      text(c, 'Add Label', 'Add filter', 'label', strong);
    }
    fixHeight(c, V('filter-chip.height'));
    if (p.State === 'focus') focusRing(c, V('filter-chip.radius'));
  });
  textProp(chip, 'Key', 'Key', 'Status');
  textProp(chip, 'Value', 'Value', '500');
}

function buildSlider(s) {
  var slider = variantSet(s, 'Inputs/Retention Slider',
    { State: INTERACTIVE.concat('error', 'loading') }, function (c, p) {
      gap(c, S('spacing.control'));
      var disabled = p.State === 'disabled';
      text(c, 'Label', 'Log retention', 'label');
      var controls = row(c, 'Controls', S('spacing.related'));
      var target = box(controls, 'Target', 'HORIZONTAL');
      target.counterAxisAlignItems = 'CENTER';
      var h = rawValue(V('slider.track-height')).value;
      var size = rawValue(V('slider.thumb')).value;
      var done = shape(target, 'rectangle', 'Track Fill', 24, h,
        disabled ? S('color.border.disabled') : V('slider.fill'));
      num(done, 'height', V('slider.track-height'));
      var thumb = shape(target, 'ellipse', 'Thumb', size, size,
        disabled ? S('color.border.disabled') : V('slider.thumb-bg'), V('slider.thumb'));
      if (p.State === 'hover') stroke(thumb, S('color.text.secondary'), S('stroke.focus'));
      if (p.State === 'active') stroke(thumb, S('color.text.primary'), S('stroke.focus'));
      if (!disabled) thumb.effectStyle = current + '.raised';
      var rest = shape(target, 'rectangle', 'Track Rest', 200 - 24 - size, h, V('slider.track'));
      num(rest, 'height', V('slider.track-height'));
      fixHeight(target, V('slider.target'));
      var number = field(controls, p.State === 'error' || disabled ? p.State : 'default', 64);
      text(number, 'Value', p.State === 'error' ? '400' : '30', 'code',
        disabled ? V('input.fg-disabled') : V('input.fg'));
      text(controls, 'Unit', 'days', 'label', S('color.text.secondary'));
      button(controls, 'secondary', 'md',
        p.State === 'loading' ? 'loading' : disabled ? 'disabled' : 'default', 'Save', 'Save Button');
      if (p.State === 'error') errorMessage(c, 'Enter a value from 1 to 365');
      if (p.State === 'focus') focusRing(target, S('corner.control'));
    }, 'VERTICAL');
  textProp(slider, 'Label', 'Label', 'Log retention');
}

function buildInputs(root) {
  var s = section(root, 'Components/Inputs/Section', 'Inputs & Filters');
  buildFields(s);
  buildFilters(s);
  buildSlider(s);
}

// Each severity and status has its own shape, so meaning never depends on color alone.
var SEVERITY_SHAPES = { debug: 'ring', info: 'ellipse', warn: 'triangle', error: 'rectangle', fatal: 'octagon' };
var HTTP_CLASSES = {
  success: ['200', 'check'], redirect: ['302', 'info'], 'client-error': ['404', 'triangle'],
  'server-error': ['500', 'cross-square'], unknown: ['No status', 'clock']
};
var CONNECTIONS = {
  connected: ['Connected', 'ellipse'], recovering: ['Recovering', 'ring'],
  interrupted: ['Interrupted', 'broken-link'], 'not-observed': ['Not observed', 'dashed-ring']
};

function badge(c, prefix, kind, label) {
  c.counterAxisAlignItems = 'CENTER';
  gap(c, V('badge.gap'));
  padding(c, V('badge.padding-inline'), null);
  radius(c, V('badge.radius'));
  fill(c, V(prefix + '.bg'));
  stroke(c, V(prefix + '.border'));
  var size = rawValue(V('badge.icon')).value;
  shape(c, kind, 'Shape', size, size, V(prefix + '.fg'), V('badge.icon'));
  text(c, 'Label', label, 'code-small', V(prefix + '.fg'));
  fixHeight(c, V('badge.height'));
}

function buildBadges(root) {
  var s = section(root, 'Components/Badges/Section', 'Badges / Severity');
  variantSet(s, 'Badges/Severity', { Severity: SEVERITIES }, function (c, p) {
    badge(c, 'badge.severity.' + p.Severity, SEVERITY_SHAPES[p.Severity], p.Severity.toUpperCase());
  });
  variantSet(s, 'Badges/HTTP Status', { Class: Object.keys(HTTP_CLASSES) }, function (c, p) {
    badge(c, 'badge.http.' + p.Class, HTTP_CLASSES[p.Class][1], HTTP_CLASSES[p.Class][0]);
    if (p.Class === 'unknown') c.dashPattern = [4, 4];
  });
  var connection = variantSet(s, 'Badges/Connection', { Status: Object.keys(CONNECTIONS) }, function (c, p) {
    c.counterAxisAlignItems = 'CENTER';
    gap(c, V('connection.gap'));
    var fg = V('connection.' + p.Status + '.fg');
    var size = rawValue(V('connection.dot')).value;
    if (p.Status === 'interrupted') size = 12;
    shape(c, CONNECTIONS[p.Status][1], 'Shape', size, size, fg);
    text(c, 'Label', CONNECTIONS[p.Status][0], 'label', fg);
    var seen = text(c, 'Last Seen', 'last item 12 s ago', 'caption', S('color.text.secondary'));
    seen.visible = false;
  });
  boolProp(connection, 'Show last seen', 'Last Seen', false);
}

var BANNERS = {
  interrupted: ['Live view interrupted', 'Live updates were interrupted and may be incomplete.', 'broken-link', 'Refresh history'],
  warning: ['Telemetry delayed', 'Some telemetry is delayed. Refresh history to reconcile.', 'triangle', 'Refresh history'],
  danger: ['Ingestion failing', 'New telemetry is being rejected.', 'cross-square', 'Open diagnostics'],
  info: ['Recovering', 'Reconciling with persisted history…', 'info', 'Details'],
  stale: ['Data is stale', 'Host measurements are older than expected.', 'clock', 'Refresh']
};

function statePanel(c, prefix, title, body, iconKind, iconColor) {
  c.counterAxisAlignItems = 'CENTER';
  gap(c, V(prefix + '.gap'));
  padding(c, V(prefix + '.padding'), V(prefix + '.padding'));
  radius(c, V(prefix + '.radius'));
  stroke(c, V(prefix + '.border'));
  if (iconKind) shape(c, iconKind, 'Icon', 24, 24, iconColor);
  text(c, 'Title', title, 'heading', V(prefix + '.title'));
  var copy = text(c, 'Body', body, 'body', V(prefix + '.body'));
  copy.textAlignHorizontal = 'CENTER';
  wrapText(copy, 320);
}

function buildFeedback(root) {
  var s = section(root, 'Components/Feedback/Section', 'Feedback / States');

  variantSet(s, 'Feedback/Skeleton', { Shape: ['line', 'row', 'card'] }, function (c, p) {
    var sizes = { line: [160, 12], row: [720, 28], card: [240, 120] };
    var bar = shape(c, 'rectangle', 'Placeholder', sizes[p.Shape][0], sizes[p.Shape][1], V('skeleton.bg'));
    radius(bar, V('skeleton.radius'));
    if (p.Shape === 'line') num(bar, 'height', V('skeleton.line'));
  });

  var banner = variantSet(s, 'Feedback/Banner',
    { Tone: Object.keys(BANNERS), State: ['default', 'busy'] }, function (c, p) {
      var info = BANNERS[p.Tone];
      c.counterAxisAlignItems = 'CENTER';
      gap(c, V('banner.gap'));
      padding(c, V('banner.padding'), V('banner.padding'));
      radius(c, V('banner.radius'));
      fill(c, V('banner.' + p.Tone + '.bg'));
      stroke(c, V('banner.' + p.Tone + '.border'));
      if (p.Tone === 'interrupted' || p.Tone === 'stale') c.dashPattern = [4, 4];
      shape(c, info[2], 'Icon', 16, 16, V('banner.' + p.Tone + '.icon'));
      var copy = box(c, 'Copy', 'VERTICAL', S('spacing.tight'));
      wrapText(text(copy, 'Title', info[0], 'body-strong', V('banner.fg')), 480);
      wrapText(text(copy, 'Message', info[1], 'body', V('banner.fg')), 480);
      surfaceButton(c, p.Tone, 'sm', p.State === 'busy' ? 'loading' : 'default', info[3]);
    });
  boolProp(banner, 'Show action', 'Action', true);

  var empty = variantSet(s, 'Feedback/Empty State', { Kind: ['no-data', 'no-results'] }, function (c, p) {
    var noData = p.Kind === 'no-data';
    statePanel(c, 'empty-state', noData ? 'No request activity' : 'No correlated logs',
      noData ? 'No request activity in this time window.' : 'No correlated logs were received for this operation.',
      null, null);
    button(c, 'secondary', 'md', 'default', noData ? 'Open diagnostics' : 'Widen time range', 'Action');
    fixWidth(c, 400);
  }, 'VERTICAL');
  boolProp(empty, 'Show action', 'Action', true);

  var failed = variantSet(s, 'Feedback/Error State', { State: ['default', 'retrying'] }, function (c, p) {
    fill(c, V('error-state.bg'));
    statePanel(c, 'error-state', 'Could not load data', 'The request failed. Try again.', 'cross-square',
      V('error-state.icon'));
    var detail = text(c, 'Detail', 'HTTP 503 · request_id 4bf92f35', 'code-small', V('error-state.body'));
    detail.visible = false;
    surfaceButton(c, 'danger', 'md', p.State === 'retrying' ? 'loading' : 'default', 'Retry');
    fixWidth(c, 400);
  }, 'VERTICAL');
  boolProp(failed, 'Show detail', 'Detail', false);
  return s;
}

var COLUMNS = [
  { key: 'route', title: 'Route', width: 280, type: 'route', sample: 'GET /orders/{id}' },
  { key: 'rate', title: 'Requests per second', width: 160, type: 'numeric', sample: '42.3' },
  { key: 'errors', title: 'Errors', width: 136, type: 'numeric', sample: '12 · 0.2%' },
  { key: 'duration', title: 'Duration', width: 112, type: 'numeric', sample: '84 ms' },
  { key: 'last', title: 'Last error', width: 144, type: 'timestamp', sample: '14:02:11' }
];
var CELL_TYPES = ['text', 'route', 'numeric', 'badge', 'timestamp', 'action'];

function cellBox(c, align, density) {
  c.counterAxisAlignItems = 'CENTER';
  c.primaryAxisAlignItems = align === 'end' ? 'MAX' : 'MIN';
  gap(c, S('spacing.tight'));
  padding(c, V('table.cell-inline-' + density), null);
  var h = V('table.row-' + density);
  c.resize(120, rawValue(h).value);
  c.primaryAxisSizingMode = 'FIXED';
  c.counterAxisSizingMode = 'FIXED';
  num(c, 'height', h);
}

function headerRow(parent) {
  var header = box(parent, 'Header Row', 'HORIZONTAL');
  header.paddingLeft = 3; // aligns with the row selection indicator
  COLUMNS.forEach(function (col) {
    var cell = instance(header, 'Table/Header Cell',
      { Align: col.type === 'numeric' ? 'end' : 'start', State: 'default' }, 'Header ' + col.title);
    cell.resize(col.width, cell.height);
    setText(cell, 'Title', col.title);
  });
  return header;
}

function setRow(rowNode, values) {
  COLUMNS.forEach(function (col) {
    setText(nodeNamed(rowNode, 'Cell ' + col.title), 'Value', values[col.key]);
  });
}

function buildTable(s) {
  var header = variantSet(s, 'Table/Header Cell',
    { Align: ['start', 'end'], State: ['default', 'hover', 'focus', 'active'] }, function (c, p) {
      cellBox(c, p.Align, 'default');
      if (p.State === 'hover') fill(c, V('table.row-bg-hover'));
      if (p.State === 'active') fill(c, S('color.bg.active'));
      text(c, 'Title', 'Column', 'label', V('table.header-fg'));
      var arrow = shape(c, 'triangle', 'Sort Arrow', 8, 8, V('table.header-fg'));
      arrow.visible = false;
      if (p.State === 'focus') focusRing(c, S('corner.tag'), true);
    });
  boolProp(header, 'Show sort', 'Sort Arrow', false);

  variantSet(s, 'Table/Cell', { Type: CELL_TYPES, Density: ['compact', 'default'] }, function (c, p) {
    cellBox(c, p.Type === 'numeric' ? 'end' : 'start', p.Density);
    if (p.Type === 'badge') instance(c, 'Badges/HTTP Status', { Class: 'success' }, 'Status Badge');
    else if (p.Type === 'action') iconButton(c, 'default', 'Cell Action');
    else {
      var samples = { text: ['Value', 'body'], route: ['GET /orders/{id}', 'code'], numeric: ['1,204', 'code'],
        timestamp: ['14:02:11', 'code'] };
      text(c, 'Value', samples[p.Type][0], samples[p.Type][1], V('log-row.message'));
    }
  });

  variantSet(s, 'Table/Row', {
    Density: ['compact', 'default'],
    State: ['default', 'hover', 'focus', 'active', 'selected']
  }, function (c, p) {
    c.counterAxisAlignItems = 'CENTER';
    fill(c, V('table.bg'));
    if (p.State === 'hover') fill(c, V('table.row-bg-hover'));
    if (p.State === 'active') fill(c, S('color.bg.active'));
    if (p.State === 'selected') fill(c, V('table.row-bg-selected'));
    var indicator = shape(c, 'rectangle', 'Selection Indicator', 3,
      rawValue(V('table.row-' + p.Density)).value, V('table.row-indicator'));
    if (p.State !== 'selected') indicator.fills = [];
    COLUMNS.forEach(function (col) {
      var cell = instance(c, 'Table/Cell', { Type: col.type, Density: p.Density }, 'Cell ' + col.title);
      cell.resize(col.width, cell.height);
      setText(cell, 'Value', col.sample);
    });
    if (p.State === 'focus') focusRing(c, S('corner.tag'), true);
  });

  variantSet(s, 'Table/Table', { State: ['default', 'loading', 'empty', 'error'] }, function (c, p) {
    fill(c, V('table.bg'));
    stroke(c, V('table.border'));
    radius(c, V('table.radius'));
    padding(c, S('spacing.tight'), S('spacing.tight'));
    headerRow(c);
    for (var i = 0; i < 3; i++) {
      if (p.State === 'default') instance(c, 'Table/Row', { Density: 'default', State: 'default' }, 'Body Row');
      if (p.State === 'loading') instance(c, 'Feedback/Skeleton', { Shape: 'row' }, 'Skeleton Row');
    }
    if (p.State === 'empty') instance(c, 'Feedback/Empty State', { Kind: 'no-data' }, 'Empty Body');
    if (p.State === 'error') instance(c, 'Feedback/Error State', { State: 'default' }, 'Error Body');
  }, 'VERTICAL');
}

function logLine(c, p) {
  var height = V('log-row.height-' + p.Density);
  var line = row(c, 'Entry Line', V('log-row.gap'));
  padding(line, V('log-row.padding-inline'), null);
  text(line, 'Time', '14:02:11.482', 'code-small', V('log-row.time'));
  var slot = box(line, 'Severity Slot', 'HORIZONTAL');
  instance(slot, 'Badges/Severity', { Severity: p.Severity }, 'Severity Badge');
  slot.resize(72, slot.height);
  slot.primaryAxisSizingMode = 'FIXED';
  var message = text(line, 'Message', 'Upstream request completed', 'code-small', V('log-row.message'));
  wrapText(message, 360);
  var link = text(line, 'Correlation', 'View request', 'label', S('color.text.link'));
  link.textDecoration = 'UNDERLINE';
  link.visible = false;
  var note = text(line, 'Not Correlated', 'Not correlated', 'caption', V('log-row.time'));
  note.visible = false;
  iconButton(line, 'default', 'Expand Button');
  line.resize(760, rawValue(height).value);
  line.primaryAxisSizingMode = 'FIXED';
  line.counterAxisSizingMode = 'FIXED';
  num(line, 'height', height);
}

function buildLogRow(s) {
  var list = combos({
    Severity: SEVERITIES,
    Density: ['compact', 'default'],
    State: ['default', 'hover', 'focus', 'active', 'expanded']
  }).concat(combos({ Severity: ['none'], Density: ['compact', 'default'], State: ['loading'] }));
  var log = variantSet(s, 'Logs/Log Row', list, function (c, p) {
    fill(c, V('table.bg'));
    if (p.State === 'hover') fill(c, V('log-row.bg-hover'));
    if (p.State === 'active') fill(c, S('color.bg.active'));
    if (p.State === 'expanded') fill(c, V('log-row.bg-expanded'));
    stroke(c, V('log-row.border'));
    if (p.State === 'loading') {
      var skeleton = instance(c, 'Feedback/Skeleton', { Shape: 'row' }, 'Skeleton Row');
      skeleton.resize(763, skeleton.height);
      return;
    }
    var stripe = shape(c, 'rectangle', 'Severity Stripe', 3, rawValue(V('log-row.height-' + p.Density)).value,
      V('badge.severity.' + p.Severity + '.border'));
    num(stripe, 'width', V('log-row.stripe'));
    stripe.layoutAlign = 'STRETCH';
    var body = box(c, 'Body', 'VERTICAL', S('spacing.tight'));
    logLine(body, p);
    if (p.State === 'expanded') {
      var detail = box(body, 'Attributes', 'VERTICAL', S('spacing.tight'));
      padding(detail, V('log-row.padding-inline'), S('spacing.control'));
      text(detail, 'Attribute', 'route = GET /orders/{id}', 'code-small', V('log-row.time'));
      text(detail, 'Attribute', 'trace_id = 4bf92f3577b34da6', 'code-small', V('log-row.time'));
    }
    if (p.State === 'focus') {
      var rings = { info: 'info', warn: 'warning', error: 'danger', fatal: 'fatal' };
      focusRing(c, S('corner.tag'), true, rings[p.Severity] ? V('focus.ring-' + rings[p.Severity]) : null);
    }
  });
  textProp(log, 'Time', 'Time', '14:02:11.482');
  textProp(log, 'Message', 'Message', 'Upstream request completed');
  boolProp(log, 'Show correlation', 'Correlation', false);
  boolProp(log, 'Show not correlated', 'Not Correlated', false);
}

var METRICS = { percentage: ['CPU usage', '42%'], count: ['Rejected items', '1,204'], duration: ['Request duration', '84 ms'] };

function buildMetricCard(s) {
  var card = variantSet(s, 'Metrics/Metric Card', {
    Variant: Object.keys(METRICS),
    State: ['default', 'stale', 'unavailable', 'error', 'loading']
  }, function (c, p) {
    var st = p.State;
    var degraded = st === 'stale' || st === 'unavailable';
    gap(c, S('spacing.control'));
    padding(c, V('metric-card.padding'), V('metric-card.padding'));
    radius(c, V('metric-card.radius'));
    fill(c, degraded ? S('color.status.stale.bg') : V('metric-card.bg'));
    stroke(c, st === 'error' ? V('error-state.border') : degraded ? V('metric-card.stale') : V('metric-card.border'));
    if (degraded) c.dashPattern = [4, 4];
    text(c, 'Source', 'Application host', 'caption', V('metric-card.label'));
    text(c, 'Label', METRICS[p.Variant][0], 'label', V('metric-card.label'));
    if (st === 'loading') {
      instance(c, 'Feedback/Skeleton', { Shape: 'line' }, 'Value Skeleton');
      instance(c, 'Feedback/Skeleton', { Shape: 'line' }, 'Detail Skeleton');
      fixWidth(c, 240);
      return;
    }
    var value = st === 'unavailable' ? 'Unavailable' : st === 'error' ? 'Not loaded' : METRICS[p.Variant][1];
    var valueColor = st === 'default' ? V('metric-card.value') : V('metric-card.stale');
    if (st === 'error') valueColor = V('error-state.icon');
    text(c, 'Value', value, st === 'unavailable' || st === 'error' ? 'heading' : 'metric', valueColor);
    if (p.Variant === 'percentage' && (st === 'default' || st === 'stale')) {
      var meter = box(c, 'Meter', 'HORIZONTAL');
      fill(meter, V('metric-card.meter-track'));
      shape(meter, 'rectangle', 'Meter Fill', 92, 4, V('metric-card.meter-fill'));
      meter.resize(208, 4);
      meter.primaryAxisSizingMode = 'FIXED';
      meter.counterAxisSizingMode = 'FIXED';
    }
    var details = {
      default: 'Measured 14:02:11',
      stale: 'Stale · measured 12 min ago',
      unavailable: 'No recent measurement',
      error: 'The metrics request failed'
    };
    var foot = row(c, 'Freshness', S('spacing.tight'));
    var footColor = st === 'default' ? V('metric-card.label') : st === 'error' ? V('error-state.icon') : V('metric-card.stale');
    if (degraded) shape(foot, 'clock', 'Clock Icon', 12, 12, footColor);
    if (st === 'error') shape(foot, 'cross-square', 'Error Icon', 12, 12, footColor);
    text(foot, 'Detail', details[st], 'caption', footColor);
    fixWidth(c, 240);
  }, 'VERTICAL');
  textProp(card, 'Source', 'Source', 'Application host');
}

var LOGO_WIDTH = 128;

// In the product UI the logo takes the primary text color of its theme (DESIGN.md).
function logo(parent) {
  var art = LOGO[current];
  var scale = LOGO_WIDTH / art.width;
  var v = F.createVector();
  v.name = 'DataSnoop Wordmark';
  v.vectorPaths = art.paths.map(function (p) {
    var data = p.data.replace(/[0-9.]+/g, function (n) { return String(Math.round(Number(n) * scale * 1000) / 1000); });
    return { windingRule: p.windingRule, data: data };
  });
  v.strokeCap = 'NONE';
  fill(v, S('color.text.primary'));
  parent.appendChild(v);
  return v;
}

var NAV_ITEMS = ['Home', 'Incidents', 'Apps', 'Dashboards'];
var NAV_FOOTER = ['Platform', 'Settings'];
var SCREEN_HEIGHT = 900;
var NAV_ITEM_WIDTH = 200; // the side navigation minus its padding

var NAV_ICONS = { Home: 'house', Incidents: 'siren', Apps: 'boxes', Dashboards: 'layout-dashboard',
  Platform: 'activity', Settings: 'settings' };
var OPEN_INCIDENTS = { Incidents: '2' }; // sample data, matches the incident list on Home

function navItem(parent, label) {
  var item = labelledInstance(parent, 'Navigation/Nav Item',
    { State: label === 'Home' ? 'selected' : 'default', Icon: NAV_ICONS[label] }, 'Item ' + label, label);
  if (OPEN_INCIDENTS[label]) {
    setProps(item, 'Navigation/Nav Item', { 'Show count': true, Count: OPEN_INCIDENTS[label] });
  }
}

function buildNavigation(s) {
  var states = INTERACTIVE.slice(0, 4).concat('selected', 'disabled');
  ['Navigation/Tab', 'Navigation/Nav Item'].forEach(function (name) {
    var isTab = name === 'Navigation/Tab';
    var axes = { State: states };
    // 'none' comes first, so the variants of an earlier library keep their identity.
    if (!isTab) axes.Icon = ['none'].concat(Object.keys(NAV_ICONS).map(function (k) { return NAV_ICONS[k]; }));
    var item = variantSet(s, name, axes, function (c, p) {
      var selected = p.State === 'selected';
      var fg = selected ? V(isTab ? 'tabs.fg-selected' : 'nav.item-fg-selected') :
        p.State === 'disabled' ? S('color.text.disabled') : V('tabs.fg');
      var type = selected ? 'label-soft' : 'label';
      c.counterAxisAlignItems = 'CENTER';
      if (!isTab) {
        fill(c, selected ? V('nav.item-bg-selected') : V('nav.bg'));
        radius(c, S('corner.control'));
      }
      if (p.State === 'hover') fill(c, V('tabs.bg-hover'));
      if (p.State === 'active') fill(c, S('color.bg.active'));
      if (isTab) {
        c.layoutMode = 'VERTICAL';
        c.primaryAxisAlignItems = 'SPACE_BETWEEN';
        padding(c, S('spacing.control'), null);
        var spacer = shape(c, 'rectangle', 'Top Spacer', 32, 2, V('tabs.indicator'));
        spacer.fills = [];
        text(c, 'Label', 'Overview', type, fg);
        var line = shape(c, 'rectangle', 'Indicator', 56, 2, V('tabs.indicator'));
        num(line, 'height', V('tabs.indicator-size'));
        if (!selected) line.fills = [];
        c.resize(112, rawValue(V('tabs.height')).value);
        c.primaryAxisSizingMode = 'FIXED';
        c.counterAxisSizingMode = 'FIXED';
        num(c, 'height', V('tabs.height'));
      } else {
        gap(c, S('spacing.control'));
        var mark = shape(c, 'rectangle', 'Indicator', 3, 16, V('nav.indicator'));
        if (!selected) mark.fills = [];
        if (p.Icon !== 'none') icon(c, 'Icon', p.Icon, 18, fg);
        var label = text(c, 'Label', 'Overview', type, fg);
        if (p.Icon !== 'none') {
          wrapText(label, 140);
          var badge = row(c, 'Badge', S('spacing.tight'));
          padding(badge, S('spacing.tight'), null);
          fill(badge, S('color.bg.subtle'));
          radius(badge, S('corner.tag'));
          text(badge, 'Count', '0', 'code-small');
        }
        c.resize(NAV_ITEM_WIDTH, rawValue(V('nav.item-height')).value);
        c.primaryAxisSizingMode = 'FIXED';
        c.counterAxisSizingMode = 'FIXED';
        num(c, 'height', V('nav.item-height'));
      }
      if (p.State === 'focus') focusRing(c, S('corner.control'), !isTab);
    });
    textProp(item, 'Label', 'Label', 'Overview');
    if (!isTab) {
      boolProp(item, 'Show count', 'Badge', false);
      textProp(item, 'Count', 'Count', '0');
    }
  });

  variantSet(s, 'Navigation/Side Navigation', {}, function (c) {
    fill(c, V('nav.bg')); // one step up from the page, as neutral as the cards
    stroke(c, V('nav.border'));
    padding(c, S('spacing.related'), S('spacing.related'));
    c.primaryAxisAlignItems = 'SPACE_BETWEEN';
    var top = box(c, 'Primary', 'VERTICAL', S('spacing.control'));
    var brand = box(top, 'Brand', 'VERTICAL');
    padding(brand, S('spacing.control'), S('spacing.related'));
    logo(brand);
    var items = box(top, 'Items', 'VERTICAL', S('spacing.tight'));
    NAV_ITEMS.forEach(function (label) { navItem(items, label); });
    var footer = box(c, 'Footer', 'VERTICAL', S('spacing.tight'));
    NAV_FOOTER.forEach(function (label) { navItem(footer, label); });
    c.resize(rawValue(V('nav.width')).value, SCREEN_HEIGHT);
    c.primaryAxisSizingMode = 'FIXED';
    c.counterAxisSizingMode = 'FIXED';
    num(c, 'width', V('nav.width'));
  }, 'VERTICAL');
}

function buildComponents(root) {
  buildButtons(root);
  buildInputs(root);
  buildBadges(root);
  var feedback = buildFeedback(root);
  var data = section(root, 'Components/Data Display/Section', 'Data Display / Table Primitives');
  buildTable(data);
  buildLogRow(data);
  buildMetricCard(data);
  buildNavigation(data);
  buildHealth(section(root, 'Components/Health/Section', 'Health Overview'));
  root.appendChild(feedback); // keep Feedback last
}

// ---------------------------------------------------------------- health overview

// Sample data only. Each application stands for one state, so its row is that state's variant.
var APP_STATES = {
  failing: { label: 'Failing', count: 'app failing', shape: 'cross-square', tone: 'danger' },
  degraded: { label: 'Degraded', count: 'degraded', shape: 'triangle', tone: 'warning' },
  healthy: { label: 'Healthy', count: 'healthy', shape: 'check', tone: 'success' }
};
var SAMPLE_APPS = {
  failing: { name: 'checkout', servers: '1 server', host: 'app-01',
    measure: 'Error rate', scale: '0–40%', top: 40, limit: 5, limitText: '5%', incident: 'Error rate 29% (limit 5%)',
    metrics: [['Requests', '224', 'up', '12%'], ['Error rate', '29%', 'up', '26 pts', 'alert'],
      ['Response', '88 ms', 'up', '40 ms']] },
  degraded: { name: 'billing', servers: '2 servers', host: 'db-02',
    measure: 'Disk used', scale: '0–100%', top: 100, limit: 85, limitText: '85%', incident: 'Disk 91% used (limit 85%)',
    metrics: [['Queue size', '18', 'down', '4'], ['Failed jobs', '0', 'flat', 'no change'],
      ['Disk used', '91%', 'up', '9 pts', 'alert']] },
  healthy: { name: 'catalog', servers: '1 server',
    measure: 'Requests per minute', scale: '0–50', top: 50,
    metrics: [['Requests', '1,840', 'up', '3%'], ['Error rate', '0.2%', 'flat', 'no change'],
      ['Response', '34 ms', 'down', '2 ms']] }
};

var MINUTES = 60;
var PULSE_HEIGHT = 70;
var BAR_WIDTH = 8;
var BAR_GAP = 3;
var SEGMENT = 6;
var SEGMENT_GAP = 2;
var PULSE_WIDTH = MINUTES * (BAR_WIDTH + BAR_GAP) - BAR_GAP; // over half of an app row

// One measured value per minute, oldest first; null when nothing was received.
function minuteValues(state) {
  var list = [];
  for (var i = 0; i < MINUTES; i++) {
    var value;
    if (state === 'failing') value = i < 48 ? 1 + ((i * 7) % 11) / 4 : i === 59 ? 29 : 27 + (i * 5) % 5;
    else if (state === 'degraded') {
      value = i < 12 ? 82 + i % 3 : 85.5 + (i - 12) * 5.5 / 47;
      if (i === 20 || i === 21) value = null;
    } else value = 24 + (i * 13) % 15;
    list.push(value);
  }
  return list;
}

// How long the value has been above the limit, counting minutes without data in between.
function aboveLimit(state) {
  var limit = SAMPLE_APPS[state].limit;
  var values = minuteValues(state);
  var from = values.length;
  while (from > 0 && limit !== undefined && (values[from - 1] === null || values[from - 1] > limit)) from--;
  var span = values.slice(from);
  return { minutes: span.length, missing: values.filter(function (v) { return v === null; }).length };
}

function round3(n) { return Math.round(n * 1000) / 1000; }

function rect(x, y, width, height) {
  var r = round3(x + width);
  var b = round3(y + height);
  return 'M ' + x + ' ' + y + ' L ' + r + ' ' + y + ' L ' + r + ' ' + b + ' L ' + x + ' ' + b + ' Z';
}

// Segments of a bar `height` px tall, as rectangles from the top of the bar down.
function segments(x, height) {
  var parts = [];
  for (var from = 0; from < height; from += SEGMENT + SEGMENT_GAP) {
    parts.push([from, Math.min(from + SEGMENT, height)]);
  }
  var top = parts[parts.length - 1][1];
  return parts.map(function (p) { return rect(x, round3(top - p[1]), BAR_WIDTH, round3(p[1] - p[0])); }).join(' ');
}

function vector(parent, name, data, fillRef, strokeRef) {
  var v = F.createVector();
  v.name = name;
  v.vectorPaths = [{ windingRule: fillRef ? 'NONZERO' : 'NONE', data: data }];
  v.strokeCap = 'NONE';
  v.fills = fillRef ? [paint(fillRef)] : [];
  if (strokeRef) {
    v.strokes = [paint(strokeRef)];
    v.strokeWeight = 1;
    v.strokeAlign = 'CENTER';
  }
  parent.appendChild(v);
  return v;
}

function pin(node, x, y) {
  node.layoutPositioning = 'ABSOLUTE';
  node.pin = { x: x, y: y };
}

// A status is always a shape and a word, in its own color.
function chip(parent, state) {
  var info = APP_STATES[state];
  var tone = 'color.status.' + info.tone;
  var line = row(parent, 'Status ' + info.label, S('spacing.tight'));
  padding(line, S('spacing.control'), S('spacing.tight'));
  fill(line, S(tone + '.bg'));
  stroke(line, S(tone + '.border'));
  radius(line, S('corner.tag'));
  shape(line, info.shape, 'Shape', 12, 12, S(tone + '.fg'));
  text(line, 'State Label', info.label, 'label', S(tone + '.fg'));
  return line;
}

// An icon beside a short text, such as a server or an age.
function iconText(parent, name, iconName, chars, style) {
  var line = row(parent, name, S('spacing.tight'));
  icon(line, 'Icon', iconName, 14, S('color.text.secondary'));
  text(line, name + ' Text', chars, style || 'caption', S('color.text.secondary'));
  return line;
}

var CHANGE_ICONS = { up: 'arrow-up', down: 'arrow-down', flat: 'minus', unavailable: 'clock' };

function buildChangeIndicator(s) {
  var samples = { up: '12%', down: '4', flat: 'no change', unavailable: 'No earlier data' };
  variantSet(s, 'Health/Change Indicator', { Direction: Object.keys(samples) }, function (c, p) {
    c.counterAxisAlignItems = 'CENTER';
    gap(c, S('spacing.tight'));
    // Neutral on purpose: whether a change is bad depends on the number, not on its direction.
    var color = S('color.text.secondary');
    icon(c, 'Shape', CHANGE_ICONS[p.Direction], 12, color);
    text(c, 'Change', samples[p.Direction], 'code-small', color);
  });
}

function buildPulseStrip(s) {
  variantSet(s, 'Health/Pulse Strip', { State: Object.keys(APP_STATES) }, function (c, p) {
    var app = SAMPLE_APPS[p.State];
    var over = S('color.status.' + APP_STATES[p.State].tone + '.fg');
    var values = minuteValues(p.State);
    c.counterAxisAlignItems = 'MAX';
    c.itemSpacing = BAR_GAP;
    var track = [];
    values.forEach(function (value, i) {
      if (value !== null) track.push(segments(i * (BAR_WIDTH + BAR_GAP), PULSE_HEIGHT));
    });
    pin(vector(c, 'Track', track.join(' '), S('color.meter.track')), 0, 0);
    values.forEach(function (value) {
      if (value === null) {
        var missing = vector(c, 'Gap', rect(0, 0, BAR_WIDTH, PULSE_HEIGHT), null, S('color.text.secondary'));
        missing.dashPattern = [3, 2];
        return;
      }
      var high = app.limit !== undefined && value > app.limit;
      vector(c, 'Minute', segments(0, round3(value / app.top * PULSE_HEIGHT)), high ? over : S('color.meter.fill'));
    });
    if (app.limit !== undefined) {
      var line = vector(c, 'Limit', 'M 0 0 L ' + PULSE_WIDTH + ' 0', null, S('color.text.primary'));
      line.dashPattern = [4, 3];
      pin(line, 0, round3(PULSE_HEIGHT - app.limit / app.top * PULSE_HEIGHT));
    }
    c.resize(PULSE_WIDTH, PULSE_HEIGHT);
    c.primaryAxisSizingMode = 'FIXED';
    c.counterAxisSizingMode = 'FIXED';
  });
}

function surface(node) {
  fill(node, S('color.bg.surface'));
  stroke(node, S('color.border.default'));
  radius(node, S('corner.card'));
}

var HOME_WIDTH = 1152; // 1440 minus the side navigation and the two gutters
// The list's 1 px border takes layout space on both sides, so its rows and dividers are narrower.
var INCIDENT_WIDTH = HOME_WIDTH - 2;

// The measure and its scale, then how long it has been above the limit, then where the strip ends.
function trendAxis(parent, state) {
  var app = SAMPLE_APPS[state];
  var axis = row(parent, 'Axis', S('spacing.control'));
  axis.primaryAxisAlignItems = 'SPACE_BETWEEN';
  var scale = app.measure + ', ' + app.scale + (app.limit === undefined ? '' : ' · limit ' + app.limitText);
  text(axis, 'Scale', scale, 'caption', S('color.text.secondary'));
  if (app.limit !== undefined) {
    var above = aboveLimit(state);
    var color = S('color.status.' + APP_STATES[state].tone + '.fg');
    var note = row(axis, 'Duration', S('spacing.tight'));
    shape(note, APP_STATES[state].shape, 'Shape', 12, 12, color);
    text(note, 'Duration Text', 'Above limit for ' + above.minutes + ' min' +
      (above.missing ? ' · ' + above.missing + ' min without data' : ''), 'caption', color);
  }
  text(axis, 'Axis End', 'now', 'caption', S('color.text.secondary'));
  fixWidth(axis, PULSE_WIDTH);
}

function buildAppRow(s) {
  variantSet(s, 'Health/App Row', { State: Object.keys(APP_STATES) }, function (c, p) {
    var app = SAMPLE_APPS[p.State];
    c.counterAxisAlignItems = 'CENTER';
    gap(c, S('spacing.related'));
    padding(c, S('spacing.group'), S('spacing.group'));
    surface(c); // the border stays neutral whatever the state
    var identity = box(c, 'Identity', 'VERTICAL', S('spacing.control'));
    text(identity, 'App Name', app.name, 'code-large');
    chip(identity, p.State);
    iconText(identity, 'Servers', 'server', app.servers);
    fixWidth(identity, 120);
    app.metrics.forEach(function (value) {
      var metric = box(c, 'Metric ' + value[0], 'VERTICAL', S('spacing.tight'));
      text(metric, 'Metric Name', value[0], 'caption', S('color.text.secondary'));
      text(metric, 'Metric Value', value[1], 'metric-large',
        value[4] ? S('color.status.' + APP_STATES[p.State].tone + '.fg') : S('color.text.primary'));
      var change = instance(metric, 'Health/Change Indicator', { Direction: value[2] }, 'Change');
      setText(change, 'Change', value[3]);
      fixWidth(metric, 96);
    });
    var trend = box(c, 'Trend', 'VERTICAL', S('spacing.tight'));
    instance(trend, 'Health/Pulse Strip', { State: p.State }, 'Pulse Strip');
    trendAxis(trend, p.State);
    c.resize(HOME_WIDTH, c.height);
    c.primaryAxisSizingMode = 'FIXED';
    c.counterAxisSizingMode = 'AUTO';
  });
}

var INCIDENT_STATES = ['failing', 'degraded'];

function buildIncidentRow(s) {
  variantSet(s, 'Health/Incident Row', { State: INCIDENT_STATES }, function (c, p) {
    var app = SAMPLE_APPS[p.State];
    c.counterAxisAlignItems = 'CENTER';
    gap(c, S('spacing.related'));
    padding(c, S('spacing.group'), S('spacing.related'));
    fixWidth(chip(c, p.State), 110);
    wrapText(text(c, 'App Name', app.name, 'code-large'), 90);
    wrapText(text(c, 'Message', app.incident, 'code'), 592);
    fixWidth(iconText(c, 'Server', 'server', app.host, 'label-soft'), 120);
    fixWidth(iconText(c, 'Age', 'clock', aboveLimit(p.State).minutes + ' min ago', 'label-soft'), 130);
    icon(c, 'Open', 'chevron-right', 16, S('color.text.secondary'));
    c.resize(INCIDENT_WIDTH, c.height);
    c.primaryAxisSizingMode = 'FIXED';
    c.counterAxisSizingMode = 'AUTO';
  });
}

function buildSummary(s) {
  variantSet(s, 'Health/Summary', {}, function (c) {
    c.counterAxisAlignItems = 'CENTER';
    gap(c, S('spacing.region'));
    Object.keys(APP_STATES).forEach(function (state) {
      var info = APP_STATES[state];
      var color = S('color.status.' + info.tone + '.fg');
      var count = row(c, 'State ' + info.label, S('spacing.control'));
      text(count, 'Count Value', '1', 'metric', color);
      shape(count, info.shape, 'Shape', 16, 16, color);
      text(count, 'State Label', info.count, 'heading', color);
    });
  });
}

function buildHealth(s) {
  buildChangeIndicator(s);
  buildPulseStrip(s);
  buildSummary(s);
  buildIncidentRow(s);
  buildAppRow(s);
}

// ---------------------------------------------------------------- screens

// Three short accent lines under a page title.
function titleDetail(parent) {
  var detail = box(parent, 'Title Detail', 'VERTICAL', P('border-width.thick'));
  for (var i = 0; i < 3; i++) {
    var line = shape(detail, 'rectangle', 'Accent Line', 56, 2, S('color.accent.default'));
    num(line, 'width', P('size.56'));
    num(line, 'height', P('border-width.thick'));
  }
}

function homeScreen(parent, theme) {
  current = theme;
  var screen = box(parent, 'Screens/Home/' + (theme === 'dark' ? 'Dark' : 'Light'), 'HORIZONTAL');
  fill(screen, S('color.bg.canvas'));
  instance(screen, 'Navigation/Side Navigation', {}, 'Side Navigation');

  var content = box(screen, 'Content', 'VERTICAL', S('spacing.group'));
  padding(content, S('spacing.region'), S('spacing.section'));
  var header = box(content, 'Title Bar', 'HORIZONTAL', S('spacing.group'));
  header.primaryAxisAlignItems = 'SPACE_BETWEEN';
  header.counterAxisAlignItems = 'MAX';
  var title = box(header, 'Title Block', 'VERTICAL', S('spacing.control'));
  text(title, 'Page Title', 'Home', 'page-title');
  titleDetail(title);
  var context = row(header, 'Context', S('spacing.control'));
  text(context, 'Period', 'Current values and the last hour, compared with one hour ago ·', 'label-soft',
    S('color.text.secondary'));
  text(context, 'Sample Label', 'Sample data', 'label-soft', S('color.text.secondary'));
  fixWidth(header, HOME_WIDTH);
  instance(content, 'Health/Summary', {}, 'State Counts');

  var incidents = box(content, 'Open Incidents', 'VERTICAL', S('spacing.control'));
  text(incidents, 'Incidents Title', 'Open incidents', 'heading');
  var list = box(incidents, 'Incident List', 'VERTICAL');
  surface(list);
  INCIDENT_STATES.forEach(function (state, index) {
    if (index) {
      var divider = shape(list, 'rectangle', 'Divider', INCIDENT_WIDTH, 1, S('color.border.default'));
      num(divider, 'height', S('stroke.default'));
    }
    instance(list, 'Health/Incident Row', { State: state }, 'Incident ' + SAMPLE_APPS[state].name);
  });
  fixWidth(list, HOME_WIDTH);

  var apps = box(content, 'Applications', 'VERTICAL', S('spacing.control'));
  Object.keys(APP_STATES).forEach(function (state) {
    instance(apps, 'Health/App Row', { State: state }, 'App ' + SAMPLE_APPS[state].name);
  });

  screen.resize(1440, SCREEN_HEIGHT);
  screen.primaryAxisSizingMode = 'FIXED';
  screen.counterAxisSizingMode = 'AUTO';
  current = THEME;
}

function buildScreens(root) {
  THEMES.forEach(function (theme) { homeScreen(root, theme); });
}

// ---------------------------------------------------------------- patterns

function panel(parent, name, direction, spacing) {
  var p = box(parent, name, direction, spacing || S('spacing.related'));
  padding(p, S('spacing.group'), S('spacing.group'));
  fill(p, S('color.bg.surface'));
  stroke(p, S('color.border.default'));
  radius(p, S('corner.card'));
  return p;
}

// DESIGN.md order: service, time range, search, filter chips, clear all. 8 px gaps.
function filterBar(parent) {
  var bar = panel(parent, 'Patterns/Filter Bar/Default', 'HORIZONTAL', S('spacing.control'));
  bar.counterAxisAlignItems = 'MAX';
  var select = instance(bar, 'Inputs/Select', { Variant: 'single', Size: 'md', State: 'default' }, 'Service Select');
  setText(select, 'Value', 'checkout-api');
  instance(bar, 'Filters/Time Range', { Variant: 'presets', State: 'default' }, 'Time Range');
  instance(bar, 'Inputs/Search', { State: 'empty' }, 'Search');
  [['Route', '/checkout'], ['Status', '500'], ['Severity', 'ERROR']].forEach(function (f) {
    var chip = instance(bar, 'Filters/Filter Chip', { Variant: 'applied', State: 'default' }, f[0] + ' Chip');
    setProps(chip, 'Filters/Filter Chip', { Key: f[0], Value: f[1] });
  });
  button(bar, 'ghost', 'md', 'default', 'Clear all', 'Clear Button');
}

function logEntry(parent, d) {
  var r = instance(parent, 'Logs/Log Row', { Severity: d[0], Density: 'compact', State: 'default' }, 'Log Entry');
  setProps(r, 'Logs/Log Row', { Time: d[1], Message: d[2] });
}

function buildPatterns(root) {
  var intro = section(root, 'Overview/Library/Intro', 'DataSnoop design library');
  text(intro, 'Description', 'Foundations hold the tokens, Components hold the variant sets, ' +
    'and the patterns below are composed from component instances. Components have a Theme property; ' +
    'patterns use ' + (THEME === 'dark' ? 'Dark' : 'Light') + '. Sample data only.', 'body', S('color.text.secondary'));

  var filters = section(root, 'Patterns/Filter Bar/Section', 'Filter bar');
  filterBar(filters);

  var endpoints = section(root, 'Patterns/Endpoint Overview/Section', 'Endpoint overview row (degraded data)');
  var view = box(endpoints, 'Patterns/Endpoint Overview/Default', 'VERTICAL', S('spacing.related'));
  instance(view, 'Feedback/Banner', { Tone: 'warning', State: 'default' }, 'Delayed Banner');
  var table = box(view, 'Endpoint Table', 'VERTICAL');
  fill(table, V('table.bg'));
  stroke(table, V('table.border'));
  radius(table, V('table.radius'));
  padding(table, S('spacing.tight'), S('spacing.tight'));
  headerRow(table);
  [['POST /checkout', '3.1', '148 · 4.8%', '912 ms', '14:02:11'],
    ['GET /orders/{id}', '42.3', '12 · 0.2%', '84 ms', '13:58:40'],
    ['GET /health', '1.0', '0 · 0.0%', '3 ms', 'None received']].forEach(function (d) {
    var r = instance(table, 'Table/Row', { Density: 'default', State: 'default' }, 'Endpoint Row');
    setRow(r, { route: d[0], rate: d[1], errors: d[2], duration: d[3], last: d[4] });
  });

  var logs = section(root, 'Patterns/Log List/Section', 'Log row list (compact, chronological)');
  var list = box(logs, 'Patterns/Log List/Compact', 'VERTICAL');
  [['info', '14:02:09.120', 'Request accepted POST /checkout'],
    ['debug', '14:02:09.388', 'Cache miss for cart 8812'],
    ['warn', '14:02:10.004', 'Payment provider latency above 800 ms'],
    ['error', '14:02:11.482', 'Payment authorization failed: upstream timeout'],
    ['fatal', '14:02:11.900', 'Worker stopped: out of memory']].forEach(function (d) { logEntry(list, d); });

  var metrics = section(root, 'Patterns/Metric Cards/Section', 'Host context: healthy, stale, unavailable');
  var cards = box(metrics, 'Patterns/Metric Cards/Default', 'HORIZONTAL', S('spacing.group'));
  [['default', 'CPU usage'], ['stale', 'Memory usage'], ['unavailable', 'Disk usage']].forEach(function (d) {
    var card = instance(cards, 'Metrics/Metric Card', { Variant: 'percentage', State: d[0] }, 'Metric ' + d[1]);
    setText(card, 'Label', d[1]);
  });
  text(metrics, 'Context Note', 'This is context, not a cause.', 'caption', S('color.text.secondary'));

  var live = section(root, 'Patterns/Live View Header/Section', 'Live view with interrupted banner');
  var header = panel(live, 'Patterns/Live View Header/Interrupted', 'VERTICAL');
  var titleRow = row(header, 'Title Row', S('spacing.group'));
  text(titleRow, 'Title', 'Live View', 'title');
  var status = instance(titleRow, 'Badges/Connection', { Status: 'interrupted' }, 'Connection Status');
  setProps(status, 'Badges/Connection', { 'Show last seen': true });
  button(titleRow, 'secondary', 'md', 'default', 'Pause', 'Pause Button');
  instance(header, 'Feedback/Banner', { Tone: 'interrupted', State: 'default' }, 'Interrupted Banner');
  var entries = box(header, 'Live Entries', 'VERTICAL');
  logEntry(entries, ['error', '14:02:11.482', 'Payment authorization failed: upstream timeout']);
  text(entries, 'Gap Marker', '— Gap: entries after 14:02:11 may be missing —', 'caption',
    V('banner.interrupted.icon'));
  logEntry(entries, ['info', '14:02:40.017', 'Request accepted POST /checkout']);
  text(header, 'List Limit', 'Showing the latest 500 entries (sample limit).', 'caption', S('color.text.secondary'));
}

// ---------------------------------------------------------------- description

function describe() {
  typeSpecs();
  var foundations = pageRoot('Foundations/Page/Root', THEME);
  colorFoundations(foundations);
  scaleFoundations(foundations);
  elevationFoundations(foundations);
  var components = pageRoot('Components/Page/Root', THEME);
  buildComponents(components);
  var patterns = pageRoot('Patterns/Page/Root', THEME);
  buildPatterns(patterns);
  var screens = box(null, 'Screens/Page/Root', 'VERTICAL', S('spacing.region', THEME));
  buildScreens(screens);
  return [foundations, components, patterns, screens];
}
