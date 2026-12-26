// ---------------------------------------------------------------- reconcile
// The builders above only describe the library. This file reads the Figma document, compares
// three versions of every managed property (last written, current, source) and writes only
// what is safe. The preview and the apply step run the same code; `run.dry` blocks all writes.

var BASE = 'datasnoop-base'; // per object: what was last written, per property
var MADE = 'datasnoop-made'; // on the document: everything ever created, to notice deletions
var DEPRECATED = '[Deprecated: no longer in the DataSnoop source] ';
var run = null;
var PROGRESS = 'datasnoop-progress'; // on the document: the step an unfinished update was on
var BATCH = 150; // variants written per run of an update; a component set is never split

function stop(message) {
  /** @type {Error & {expected?: boolean}} */
  var e = new Error(message);
  e.expected = true;
  return e;
}

function newRun(found, options, dry) {
  return {
    dry: dry, update: found.update, overwrite: Boolean(options.overwrite), restore: Boolean(options.restore),
    made: readJson(figma.root, MADE, {}), writes: 0, created: [], renamed: [], pending: [],
    lists: { add: {}, update: {}, keep: {}, conflict: {}, deleted: {}, deprecated: {} }, seen: {},
    vars: { primitives: {}, light: {}, dark: {}, component: {} },
    textStyles: {}, effectStyles: {}, index: {}, components: new Map(), containers: new Map(), moved: new Set()
  };
}

// Every document mutation goes through here.
function act(fn) {
  run.writes++;
  if (!run.dry) return fn();
}

function note(category, label, detail) {
  var list = run.lists[category];
  if (!list[label]) list[label] = [];
  if (detail && list[label].indexOf(detail) < 0) list[label].push(detail);
}

// Figma rejects entries over 100 kB, so long records are split over `key#1`, `key#2`, …
var CHUNK = 30000; // characters; at most 3 bytes each

function readText(object, key) {
  var text_ = object.getPluginData(key);
  if (text_.indexOf('#chunks:') !== 0) return text_;
  var count = Number(text_.slice(8));
  var parts = [];
  for (var i = 1; i <= count; i++) parts.push(object.getPluginData(key + '#' + i));
  return parts.join('');
}

function readJson(object, key, fallback) {
  var text_ = readText(object, key);
  return text_ ? JSON.parse(text_) : fallback;
}

function writeJson(object, key, value) {
  var text_ = JSON.stringify(value);
  if (readText(object, key) === text_) return;
  act(function () {
    if (text_.length <= CHUNK) return object.setPluginData(key, text_);
    var count = Math.ceil(text_.length / CHUNK);
    // The header goes last, so a failure partway leaves the previous record readable or obviously new.
    for (var i = 0; i < count; i++) object.setPluginData(key + '#' + (i + 1), text_.slice(i * CHUNK, (i + 1) * CHUNK));
    object.setPluginData(key, '#chunks:' + count);
  });
}

// Ownership is a key plus the object's own id, so copies made by the user are not ours.
function stamp(object, key) {
  var value = key + '\n' + object.id;
  if (object.getPluginData(MARK) !== value) act(function () { object.setPluginData(MARK, value); });
}

function owned(object) {
  var parts = object.getPluginData(MARK).split('\n');
  return parts.length === 2 && parts[1] === object.id ? parts[0] : null;
}

function same(a, b) {
  if (typeof a === 'number' && typeof b === 'number') return Math.abs(a - b) < 0.001;
  if (a === null || b === null || typeof a !== 'object' || typeof b !== 'object') return a === b;
  if (Array.isArray(a) !== Array.isArray(b)) return false;
  var keys = Object.keys(a);
  return keys.length === Object.keys(b).length && keys.every(function (k) { return same(a[k], b[k]); });
}

function deletedByUser(id) {
  return Boolean(run.made[id]) && !run.restore;
}

function remember(id) {
  run.made[id] = 1;
}

function setDeprecated(object, deprecated, label) {
  var current = object.description || '';
  var marked = current.indexOf(DEPRECATED) === 0;
  if (deprecated === marked) return;
  act(function () { object.description = deprecated ? DEPRECATED + current : current.slice(DEPRECATED.length); });
  if (deprecated) note('deprecated', label);
}

// ---- reading current values

var BINDABLE = ['width', 'height', 'itemSpacing', 'paddingLeft', 'paddingRight', 'paddingTop', 'paddingBottom',
  'topLeftRadius', 'topRightRadius', 'bottomLeftRadius', 'bottomRightRadius',
  'strokeTopWeight', 'strokeRightWeight', 'strokeBottomWeight', 'strokeLeftWeight', 'strokeWeight'];

function boundId(node, field) {
  var b = node.boundVariables && node.boundVariables[field];
  return b ? b.id : null;
}

function plain(value) {
  if (typeof value === 'symbol') return 'mixed';
  if (value === undefined) return null;
  return value === null ? null : JSON.parse(JSON.stringify(value));
}

function paintState(paint_) {
  var b = paint_.boundVariables && paint_.boundVariables.color;
  var state = b ? { v: b.id } : { t: paint_.type, c: plain(paint_.color), o: paint_.opacity === undefined ? 1 : paint_.opacity };
  if (paint_.visible === false) state.hidden = true;
  return state;
}

function effectState(e) {
  var b = e.boundVariables && e.boundVariables.color;
  return { t: e.type, c: b ? b.id : plain(e.color), o: plain(e.offset), r: e.radius, s: e.spread || 0, visible: e.visible !== false };
}

function read(object, name) {
  if (BINDABLE.indexOf(name) >= 0 && boundId(object, name)) return { v: boundId(object, name) };
  if (name === 'fills' || name === 'strokes') {
    return Array.isArray(object[name]) ? object[name].map(paintState) : 'mixed';
  }
  if (name === 'effects') return object.effects.map(effectState);
  if (name === 'textStyle') return plain(object.textStyleId || null);
  if (name === 'effectStyle') return plain(object.effectStyleId || null);
  if (name === 'refs') return plain(object.componentPropertyReferences || {});
  if (name === 'vectorPaths') return object.vectorPaths.map(function (p) { return p.data; });
  if (name === 'codeSyntax') return (object.codeSyntax || {}).WEB || null;
  if (name === 'value') {
    var value = object.valuesByMode[Object.keys(object.valuesByMode)[0]];
    return value && value.type === 'VARIABLE_ALIAS' ? { v: value.id } : plain(value);
  }
  if (name.indexOf('prop:') === 0) {
    var bag = object.type === 'INSTANCE' ? object.componentProperties : object.componentPropertyDefinitions;
    var key = propertyKey(Object.keys(bag), name.slice(5));
    if (!key) return null;
    return object.type === 'INSTANCE' ? bag[key].value : bag[key].defaultValue;
  }
  if (name.indexOf('text:') === 0) {
    var layer = nested(object, name.slice(5));
    return layer ? layer.characters : null;
  }
  return plain(object[name]);
}

// Puts back a property that Figma changed as a side effect of another write.
function capture(object, name) {
  if (name === 'main' || name === 'refs' || name === 'codeSyntax' || name === 'value' || name === 'effects' ||
      name.indexOf('prop:') === 0 || name.indexOf('text:') === 0) return null;
  if (name === 'width' || name === 'height') {
    var size = object[name];
    return function () {
      object.resize(name === 'width' ? size : object.width, name === 'height' ? size : object.height);
    };
  }
  if (name === 'textStyle') {
    var id = object.textStyleId;
    return id ? function () { return object.setTextStyleIdAsync(id); } : null;
  }
  if (name === 'effectStyle') return null;
  var value = object[name];
  if (value === undefined || typeof value === 'symbol') return null;
  return function () { object[name] = value; };
}

// ---- the three-way merge

// `fields` is a list of {n: name, s: source value, w: write function, r: optional reader}.
async function merge(object, fields, fresh, label) {
  var base = readJson(object, BASE, {});
  var writes = [];
  var others = [];
  fields.forEach(function (f) {
    f.read = f.r || function () { return read(object, f.n); };
    f.s = plain(f.s);
    var entry = base[f.n];
    var action = 'none';
    // A property that was automatic until now cannot hold a hand edit.
    if (fresh) action = 'write';
    else if (!entry && f.automatic && f.automatic(base)) action = 'update';
    else {
      var current = f.read();
      var edited = !entry || !same(current, entry.c);
      var changed = !entry || !same(f.s, entry.s);
      if (edited && changed) action = same(current, f.s) ? 'adopt' : 'conflict';
      else if (changed) action = 'update';
      else if (edited) action = 'keep';
    }
    if (action === 'update') note('update', label, f.n);
    if (action === 'keep') note('keep', label, f.n);
    if (action === 'conflict') note('conflict', label, f.n);
    f.action = action;
    if (action === 'write' || action === 'update' || (action === 'conflict' && run.overwrite)) writes.push(f);
    else others.push(f);
  });

  if (run.dry) {
    // An edit that now equals the source still needs its new baseline recorded.
    run.writes += writes.length + (others.some(function (f) { return f.action === 'adopt'; }) ? 1 : 0);
    return;
  }
  others.forEach(function (f) {
    f.before = f.read();
    f.undo = writes.length ? capture(object, f.n) : null;
  });
  for (var i = 0; i < writes.length; i++) {
    run.writes++;
    await writes[i].w();
  }
  for (var j = 0; j < others.length; j++) {
    var other = others[j];
    if (other.undo && !same(other.read(), other.before)) await other.undo();
  }
  writes.concat(others.filter(function (f) { return f.action === 'adopt'; })).forEach(function (f) {
    base[f.n] = { s: f.s, c: f.read() };
  });
  writeJson(object, BASE, base);
}

// True when nothing the plugin wrote on this node, or inside it, was edited since.
async function untouched(node) {
  if (node.type === 'INSTANCE') return untouchedInstance(node);
  var base = readJson(node, BASE, {});
  var clean = Object.keys(base).every(function (name) {
    return name === 'main' || name === 'children' || same(read(node, name), base[name].c);
  });
  if (!clean) return false;
  if (!node.children) return true;
  for (var i = 0; i < node.children.length; i++) {
    if (!owned(node.children[i]) || !(await untouched(node.children[i]))) return false;
  }
  return true;
}

// An instance follows its component: layers, styles and sizes change when the component does.
// It also inherits the component's record, so a value counts as an edit only if it differs both
// from what was recorded and from what the component has now. Name and placement are its own.
async function untouchedInstance(node) {
  var base = readJson(node, BASE, {});
  var main = await node.getMainComponentAsync();
  if (base.main && (!main || main.id !== base.main.c)) return false; // swapped by the user
  return Object.keys(base).every(function (name) {
    // Resizing an instance also fixes its sizing modes; the sizes themselves are compared.
    if (name === 'main' || name === 'children' || /SizingMode$/.test(name)) return true;
    var isProp = name.indexOf('prop:') === 0;
    var current = read(node, name);
    if (same(current, base[name].c)) return true;
    // The component no longer has this layer or property, so there is nothing left to have edited.
    if ((isProp || name.indexOf('text:') === 0) && current === null) return true;
    if (!main || name === 'name' || name.indexOf('layout') === 0) return false;
    var owner = isProp && main.parent.type === 'COMPONENT_SET' ? main.parent : main;
    return same(current, read(owner, name));
  });
}

// ---- preflight

var VARIABLE_TYPES = {
  color: 'COLOR', dimension: 'FLOAT', duration: 'FLOAT', fontWeight: 'FLOAT',
  fontFamily: 'STRING', cubicBezier: 'STRING'
};
var LAYERS = ['primitives', 'light', 'dark', 'component'];

function variableTokens(layer) {
  return TOKENS[layer].filter(function (t) { return VARIABLE_TYPES[t.type]; });
}

function styleSpecs() {
  var list = [];
  TOKENS.light.forEach(function (t) {
    if (t.type === 'typography') {
      list.push({ kind: 'text', key: 'text:' + t.path, short: t.path.replace(/^text\./, ''), name: figmaName(t.path), token: t });
    }
  });
  ['light', 'dark'].forEach(function (theme) {
    TOKENS[theme].forEach(function (t) {
      if (t.type !== 'shadow') return;
      list.push({ kind: 'effect', key: 'effect:' + theme + '.' + t.path, short: theme + '.' + t.path.replace(/^elevation\./, ''),
        name: theme + '/' + figmaName(t.path), theme: theme, token: t });
    });
  });
  return list;
}

// Read only.
async function preflight() {
  var pages = figma.root.children.slice();
  for (var i = 0; i < pages.length; i++) await pages[i].loadAsync();

  var collections = await figma.variables.getLocalVariableCollectionsAsync();
  var variables = await figma.variables.getLocalVariablesAsync();
  var textList = await figma.getLocalTextStylesAsync();
  var effectList = await figma.getLocalEffectStylesAsync();
  var found = { pages: PAGES.map(function () { return null; }), byKey: {}, spare: [], collections: {}, variables: {}, styles: {}, update: false };
  var made = readJson(figma.root, MADE, {});

  pages.forEach(function (page) {
    var key = owned(page);
    if (!key || key.indexOf('page:') !== 0) return;
    found.byKey[key] = page;
    PAGES.forEach(function (spec, index) { if (spec.key === key) found.pages[index] = page; });
  });
  function collect(into) {
    return function (object) {
      var key = owned(object);
      if (key) into[key] = object;
    };
  }
  collections.forEach(collect(found.collections));
  variables.forEach(collect(found.variables));
  textList.forEach(collect(found.styles));
  effectList.forEach(collect(found.styles));
  found.update = Object.keys(found.byKey).length > 0 || Object.keys(found.collections).length > 0 || Object.keys(made).length > 0;

  if (!found.update) {
    pages.forEach(function (page) {
      if (page.isPageDivider || page.children.length) {
        throw stop('Page "' + page.name + '" has content that this plugin did not create. ' +
          'Nothing was changed. Run the plugin in a new empty file.');
      }
    });
    if (pages.length > PAGE_LIMIT) {
      throw stop('This file has ' + pages.length + ' pages; the library needs at most ' + PAGE_LIMIT + '. ' +
        'Nothing was changed. Run the plugin in a new empty file.');
    }
  }
  pages.forEach(function (page) {
    if (!found.byKey[owned(page)] && !page.isPageDivider && !page.children.length) found.spare.push(page);
  });
  // Empty pages that already carry a target name are matched first.
  PAGES.forEach(function (spec, index) {
    found.spare.forEach(function (page, at) {
      if (!found.pages[index] && !made[spec.key] && page.name === spec.name) {
        found.pages[index] = found.spare.splice(at, 1)[0];
      }
    });
  });

  LAYERS.forEach(function (layer) {
    if (!found.collections[layer] && !made['collection:' + layer] &&
        collections.some(function (c) { return c.name === COLLECTION_NAMES[layer]; })) {
      throw stop('Variable collection "' + COLLECTION_NAMES[layer] + '" already exists and is not owned by this plugin. Nothing was changed.');
    }
    variableTokens(layer).forEach(function (t) {
      var v = found.variables[layer + ':' + t.path];
      if (v && v.resolvedType !== VARIABLE_TYPES[t.type]) {
        throw stop('Token ' + t.path + ' changed type, which Figma variables cannot do. Rename the token. Nothing was changed.');
      }
    });
  });
  styleSpecs().forEach(function (spec) {
    if (found.styles[spec.key] || made[spec.key]) return;
    var list = spec.kind === 'text' ? textList : effectList;
    if (list.some(function (s) { return s.name === spec.name; })) {
      throw stop('Style "' + spec.name + '" already exists and is not owned by this plugin. Nothing was changed.');
    }
  });
  return found;
}

function normalize(s) {
  return s.toLowerCase().replace(/[\s-]/g, '');
}

async function loadFonts() {
  var available = await figma.listAvailableFontsAsync();
  var weights = { 400: 'regular', 500: 'medium', 600: 'semibold' };
  var wanted = [{ family: 'Inter', weight: 400 }];
  TOKENS.light.forEach(function (t) {
    if (t.type !== 'typography') return;
    var family = resolve(t.value.fontFamily, 'light').value[0];
    wanted.push({ family: family, weight: resolve(t.value.fontWeight, 'light').value });
  });
  for (var i = 0; i < wanted.length; i++) {
    var w = wanted[i];
    var key = w.family + ' ' + w.weight;
    if (fonts[key]) continue;
    var match = available.filter(function (f) {
      return f.fontName.family === w.family && normalize(f.fontName.style) === weights[w.weight];
    })[0];
    if (!match) throw stop('Font not available in Figma: ' + w.family + ' ' + weights[w.weight] + '. Nothing was changed.');
    await figma.loadFontAsync(match.fontName);
    fonts[key] = match.fontName;
  }
}

// ---- pages, variables, styles

async function ensurePages(found) {
  var pages = [];
  for (var i = 0; i < PAGES.length; i++) {
    var id = PAGES[i].key;
    var name = PAGES[i].name;
    var page = found.pages[i];
    var fresh = false;
    if (!page && deletedByUser(id)) {
      note('deleted', 'page ' + name);
      pages.push(null);
      continue;
    }
    if (!page) {
      fresh = true;
      note('add', 'page ' + name);
      page = found.spare.shift();
      if (page) run.renamed.push({ page: page, name: page.name, mark: page.getPluginData(MARK) });
      else if (run.dry) {
        if (figma.root.children.length + pages.filter(function (p) { return p === 'new'; }).length >= PAGE_LIMIT) {
          throw stop('There is no room for page "' + name + '" (' + PAGE_LIMIT + '-page limit). Nothing was changed.');
        }
        run.writes++;
        pages.push('new');
        continue;
      } else {
        try {
          page = act(function () { return figma.createPage(); });
        } catch (e) {
          throw stop('Figma refused to create page "' + name + '" (page limit?): ' + e.message);
        }
        run.created.push(page);
        await page.loadAsync();
      }
    }
    stamp(page, id);
    remember(id);
    await merge(page, [plainField(page, 'name', name)], fresh, 'page ' + name);
    pages.push(page);
  }
  if (!run.update && !run.dry) {
    pages.forEach(function (p, index) {
      if (figma.root.children.indexOf(p) !== index) figma.root.insertChild(index, p);
    });
  }
  return pages;
}

function plainField(object, name, value) {
  return { n: name, s: value, w: function () { object[name] = value; } };
}

function literal(token) {
  if (token.type === 'color') return rgba(token.value);
  if (token.type === 'dimension' || token.type === 'duration') return token.value.value;
  if (token.type === 'fontFamily') return token.value[0];
  if (token.type === 'cubicBezier') return 'cubic-bezier(' + token.value.join(', ') + ')';
  return token.value;
}

async function syncVariables(found) {
  var modes = {};
  var fresh = {};
  for (var i = 0; i < LAYERS.length; i++) {
    var layer = LAYERS[i];
    var id = 'collection:' + layer;
    var collection = found.collections[layer];
    var label = 'collection ' + COLLECTION_NAMES[layer];
    if (!collection && deletedByUser(id)) {
      note('deleted', label);
      continue;
    }
    var newCollection = !collection;
    if (newCollection) {
      note('add', label);
      collection = act(function () { return figma.variables.createVariableCollection(COLLECTION_NAMES[layer]); });
      if (collection) {
        run.created.push(collection);
        collection.renameMode(collection.modes[0].modeId,
          layer === 'light' ? 'Light' : layer === 'dark' ? 'Dark' : 'Value');
      }
    }
    remember(id);
    if (collection) {
      stamp(collection, layer);
      modes[layer] = collection.modes[0].modeId;
      await merge(collection, [plainField(collection, 'name', COLLECTION_NAMES[layer])], newCollection, label);
    }
    var tokens = variableTokens(layer);
    for (var j = 0; j < tokens.length; j++) {
      var t = tokens[j];
      var key = layer + ':' + t.path;
      var v = newCollection ? null : found.variables[key];
      if (!v && !newCollection && deletedByUser('var:' + key)) {
        note('deleted', 'variable ' + key);
        continue;
      }
      if (!v) {
        note('add', 'variable ' + key);
        fresh[key] = true;
        v = act(function () { return figma.variables.createVariable(figmaName(t.path), collection, VARIABLE_TYPES[t.type]); });
        if (!v) v = { id: 'new:' + key, placeholder: true };
      }
      remember('var:' + key);
      run.vars[layer][t.path] = v;
    }
  }
  // Values are set after every variable exists, so aliases can point anywhere.
  for (var k = 0; k < LAYERS.length; k++) {
    var tokens_ = variableTokens(LAYERS[k]);
    for (var n = 0; n < tokens_.length; n++) await syncVariable(LAYERS[k], tokens_[n], modes[LAYERS[k]], fresh);
  }
  Object.keys(found.variables).forEach(function (key) {
    var split = key.indexOf(':');
    var has = TOKENS[key.slice(0, split)].some(function (t) { return t.path === key.slice(split + 1); });
    if (!has) setDeprecated(found.variables[key], true, 'variable ' + key);
  });
}

async function syncVariable(layer, t, modeId, fresh) {
  var v = run.vars[layer][t.path];
  if (!v || v.placeholder) return;
  var key = layer + ':' + t.path;
  stamp(v, key);
  setDeprecated(v, false);
  var syntax = 'var(--ds-' + t.path.split('.').join('-') + ')';
  var fields = [plainField(v, 'name', figmaName(t.path)),
    { n: 'codeSyntax', s: syntax, w: function () { v.setVariableCodeSyntax('WEB', syntax); } }];
  var target = null;
  if (isAlias(t.value)) {
    var hit = lookup(t.value, layer);
    target = run.vars[hit.layer][hit.token.path];
  }
  if (!isAlias(t.value) || target) {
    var value = target ? { v: target.id } : literal(t);
    fields.push({ n: 'value', s: value, w: function () {
      v.setValueForMode(modeId, target ? figma.variables.createVariableAlias(target) : literal(t));
    } });
  }
  await merge(v, fields, Boolean(fresh[key]), 'variable ' + key);
}

async function syncStyles(found) {
  var specs = styleSpecs();
  for (var i = 0; i < specs.length; i++) await syncStyle(found, specs[i]);
  var wanted = specs.map(function (s) { return s.key; });
  Object.keys(found.styles).forEach(function (key) {
    if (wanted.indexOf(key) < 0) setDeprecated(found.styles[key], true, 'style ' + found.styles[key].name);
  });
}

async function syncStyle(found, spec) {
  var style = found.styles[spec.key];
  var label = 'style ' + spec.name;
  var store = spec.kind === 'text' ? run.textStyles : run.effectStyles;
  if (!style && deletedByUser(spec.key)) {
    note('deleted', label);
    return;
  }
  var fresh = !style;
  if (fresh) {
    note('add', label);
    style = act(function () { return spec.kind === 'text' ? figma.createTextStyle() : figma.createEffectStyle(); });
    if (style) run.created.push(style);
  }
  remember(spec.key);
  if (!style) {
    store[spec.short] = { id: 'new:' + spec.key };
    return;
  }
  stamp(style, spec.key);
  setDeprecated(style, false);
  store[spec.short] = style;
  var fields = [plainField(style, 'name', spec.name)];
  var t = spec.token;
  if (spec.kind === 'text') {
    var type = TYPE[spec.short];
    fields.push(plainField(style, 'fontName', type.fontName), plainField(style, 'fontSize', type.fontSize),
      plainField(style, 'lineHeight', type.lineHeight), plainField(style, 'letterSpacing', type.letterSpacing));
  } else {
    var variable = run.vars[spec.theme][t.value.color.slice(1, -1)];
    if (variable) {
      /** @type {DropShadowEffect} */
      var effect = {
        type: 'DROP_SHADOW',
        color: rgba(resolve(t.value.color, spec.theme).value),
        offset: { x: t.value.offsetX.value, y: t.value.offsetY.value },
        radius: t.value.blur.value,
        spread: t.value.spread.value,
        visible: true,
        blendMode: 'NORMAL'
      };
      fields.push({
        n: 'effects',
        s: [{ t: effect.type, c: variable.id, o: effect.offset, r: effect.radius, s: effect.spread, visible: true }],
        w: function () { style.effects = [figma.variables.setBoundVariableForEffect(effect, 'color', variable)]; }
      });
    }
  }
  await merge(style, fields, fresh, label);
}

// ---- node properties

var CONTAINER_TYPES = ['FRAME', 'COMPONENT', 'COMPONENT_SET'];
var RADII = ['topLeftRadius', 'topRightRadius', 'bottomLeftRadius', 'bottomRightRadius'];

function realVariable(ref_) {
  return run.vars[ref_.layer][ref_.path] || null;
}

function bind(node, name, variable) {
  if (variable) node.setBoundVariable(name, variable);
  else if (boundId(node, name)) node.setBoundVariable(name, null);
}

// A property that may be bound to a variable. Skipped when the user deleted that variable.
function boundField(node, spec, name, raw, fresh, write) {
  var ref_ = spec.bindings[name];
  var variable = ref_ ? realVariable(ref_) : null;
  if (ref_ && !variable && !fresh) return null;
  return {
    n: name,
    s: variable ? { v: variable.id } : raw,
    w: function () {
      if (!variable) bind(node, name, null);
      write(raw);
      if (variable) bind(node, name, variable);
    }
  };
}

function simpleBound(node, spec, name, raw, fresh) {
  return boundField(node, spec, name, raw, fresh, function (value) { node[name] = value; });
}

function paintColor(ref_) {
  return ref_.literal || rgba(rawValue(ref_));
}

function paintField(node, name, refs, fresh) {
  var variables = refs.map(function (ref_) { return ref_.literal ? null : realVariable(ref_); });
  if (!fresh && refs.some(function (ref_, i) { return !ref_.literal && !variables[i]; })) return null;
  return {
    n: name,
    s: refs.map(function (ref_, i) {
      var c = paintColor(ref_);
      return variables[i] ? { v: variables[i].id } : { t: 'SOLID', c: { r: c.r, g: c.g, b: c.b }, o: c.a };
    }),
    w: function () {
      node[name] = refs.map(function (ref_, i) {
        var c = paintColor(ref_);
        /** @type {SolidPaint} */
        var solid = { type: 'SOLID', color: { r: c.r, g: c.g, b: c.b }, opacity: c.a };
        return variables[i] ? figma.variables.setBoundVariableForPaint(solid, 'color', variables[i]) : solid;
      });
    }
  };
}

function fixedAxes(spec) {
  if (spec.type === 'TEXT') return { width: spec.textAutoResize === 'HEIGHT', height: false };
  if (spec.type === 'INSTANCE') return { width: spec.sizedWidth, height: spec.sizedHeight };
  if (spec.type === 'VECTOR' || spec.ringOffset) return { width: false, height: false };
  if (CONTAINER_TYPES.indexOf(spec.type) >= 0) {
    var horizontal = spec.layoutMode === 'HORIZONTAL';
    var primary = spec.primaryAxisSizingMode === 'FIXED';
    var counter = spec.counterAxisSizingMode === 'FIXED';
    return { width: horizontal ? primary : counter, height: horizontal ? counter : primary };
  }
  return { width: true, height: spec.layoutAlign !== 'STRETCH' };
}

function sizeFields(node, spec, fresh) {
  var axes = fixedAxes(spec);
  return ['width', 'height'].map(function (axis) {
    if (!axes[axis] && !spec.bindings[axis]) return null;
    return boundField(node, spec, axis, spec[axis], fresh, function (value) {
      node.resize(axis === 'width' ? value : node.width, axis === 'height' ? value : node.height);
    });
  });
}

function nodeFields(node, spec, fresh) {
  var type = spec.type;
  var container = CONTAINER_TYPES.indexOf(type) >= 0;
  var list = [plainField(node, 'name', spec.name)];
  if (!spec.refs.visible || fresh) list.push(plainField(node, 'visible', spec.visible));
  if (container) {
    ['layoutMode', 'primaryAxisAlignItems', 'counterAxisAlignItems'].forEach(function (f) {
      list.push(plainField(node, f, spec[f]));
    });
    if (spec.layoutMode === 'HORIZONTAL') list.push(plainField(node, 'layoutWrap', spec.layoutWrap));
    if (spec.layoutWrap === 'WRAP') list.push(plainField(node, 'counterAxisSpacing', spec.counterAxisSpacing));
    ['itemSpacing', 'paddingLeft', 'paddingRight', 'paddingTop', 'paddingBottom'].forEach(function (f) {
      list.push(simpleBound(node, spec, f, spec[f], fresh));
    });
    list.push(plainField(node, 'clipsContent', false));
    list = list.concat(sizeFields(node, spec, fresh));
    list.push(plainField(node, 'primaryAxisSizingMode', spec.primaryAxisSizingMode));
    list.push(plainField(node, 'counterAxisSizingMode', spec.counterAxisSizingMode));
  }
  if (type === 'TEXT') list = list.concat(textFields(node, spec, fresh));
  if (type === 'POLYGON') list.push(plainField(node, 'pointCount', spec.pointCount));
  if (type === 'VECTOR') {
    list.push({ n: 'vectorPaths', s: spec.vectorPaths.map(function (p) { return p.data; }),
      w: function () { node.vectorPaths = spec.vectorPaths; } });
    list.push(plainField(node, 'strokeCap', spec.strokeCap));
    if (spec.strokeJoin) list.push(plainField(node, 'strokeJoin', spec.strokeJoin));
  }
  list.push(paintField(node, 'fills', spec.fills, fresh));
  if (type !== 'TEXT') {
    list.push(paintField(node, 'strokes', spec.strokes, fresh));
    list.push(plainField(node, 'dashPattern', spec.dashPattern));
  }
  if (spec.strokes.length) {
    list.push(plainField(node, 'strokeAlign', spec.strokeAlign));
    var sides = BINDABLE.filter(function (f) { return f.indexOf('stroke') === 0 && spec.bindings[f]; });
    if (!sides.length) list.push(plainField(node, 'strokeWeight', spec.strokeWeight));
    sides.forEach(function (f) { list.push(simpleBound(node, spec, f, spec.strokeWeight, fresh)); });
  }
  if (type === 'RECTANGLE' && spec.ringOffset) list.push(plainField(node, 'cornerRadius', spec.cornerRadius));
  else if (type === 'RECTANGLE' || container) {
    RADII.forEach(function (f) { list.push(simpleBound(node, spec, f, spec[f], fresh)); });
  }
  if (!container) {
    var sizes = sizeFields(node, spec, fresh);
    if (type === 'TEXT') {
      sizes.forEach(function (f) {
        if (f) {
          f.automatic = function (base) {
            var was = base.textAutoResize;
            return Boolean(was) && was.c === 'WIDTH_AND_HEIGHT' && node.textAutoResize === was.c;
          };
        }
      });
    }
    list = list.concat(sizes);
    if (type === 'TEXT') list.push(plainField(node, 'textAutoResize', spec.textAutoResize));
  }
  if (spec.effectStyle && run.effectStyles[spec.effectStyle]) {
    var effectId = run.effectStyles[spec.effectStyle].id;
    list.push({ n: 'effectStyle', s: effectId, w: function () { return node.setEffectStyleIdAsync(effectId); } });
  }
  return list.filter(Boolean);
}

function textFields(node, spec, fresh) {
  var style = run.textStyles[spec.textStyle];
  var list = [];
  if (style) {
    list.push({ n: 'textStyle', s: style.id, w: async function () {
      if (style.fontName) await figma.loadFontAsync(style.fontName);
      await node.setTextStyleIdAsync(style.id);
      if (spec.textDecoration !== 'NONE') node.textDecoration = spec.textDecoration;
    } });
  }
  if (!spec.refs.characters || fresh) {
    list.push({ n: 'characters', s: spec.characters, w: async function () {
      if (typeof node.fontName !== 'symbol') await figma.loadFontAsync(node.fontName);
      node.characters = spec.characters;
    } });
  }
  list.push(plainField(node, 'textDecoration', spec.textDecoration));
  list.push(plainField(node, 'textAlignHorizontal', spec.textAlignHorizontal));
  return list;
}

// Settings that only exist once the node is inside an Auto Layout parent.
async function syncPlacement(node, spec, parent, fresh, label) {
  var list = [plainField(node, 'layoutPositioning', spec.layoutPositioning), plainField(node, 'layoutAlign', spec.layoutAlign)];
  if (spec.rotation !== undefined) list.push(plainField(node, 'rotation', spec.rotation));
  // Absolute layers with a fixed place, written after the positioning mode.
  if (spec.pin) list.push(plainField(node, 'x', spec.pin.x), plainField(node, 'y', spec.pin.y));
  await merge(node, list, fresh, label);
  if (!spec.ringOffset || !fresh) return;
  // Set once. The constraints keep the ring around its parent from then on.
  var off = spec.ringOffset;
  act(function () {
    node.resize(Math.max(parent.width + off * 2, 0.01), Math.max(parent.height + off * 2, 0.01));
    node.x = -off;
    node.y = -off;
    node.constraints = spec.constraints;
  });
}

// ---- trees

function childKeys(spec) {
  var seen = {};
  return spec.children.map(function (child) {
    seen[child.name] = (seen[child.name] || 0) + 1;
    return child.name + '#' + seen[child.name];
  });
}

function ownedChildren(node) {
  var out = {};
  node.children.forEach(function (child) {
    var key = owned(child);
    if (key) out[key] = child;
  });
  return out;
}

function isComponentSpec(spec) {
  return spec.type === 'COMPONENT' || spec.type === 'COMPONENT_SET';
}

async function createNode(spec) {
  if (spec.type === 'INSTANCE') {
    var main = await realMain(spec);
    return main && !main.placeholder ? act(function () { return main.createInstance(); }) : null;
  }
  var make = { FRAME: 'createFrame', TEXT: 'createText', RECTANGLE: 'createRectangle', ELLIPSE: 'createEllipse',
    POLYGON: 'createPolygon', VECTOR: 'createVector', COMPONENT: 'createComponent' };
  return act(function () { return figma[make[spec.type]](); });
}

// Matches the children of `spec` to the owned children of `node`. User layers are left alone.
async function syncChildren(node, spec, fresh, label) {
  var existing = ownedChildren(node);
  var base = readJson(node, BASE, {});
  var had = base.children || [];
  var has = had.slice();
  var keys = childKeys(spec);
  var previous = null;
  for (var i = 0; i < spec.children.length; i++) {
    var childSpec = spec.children[i];
    var key = keys[i];
    if (isComponentSpec(childSpec)) {
      var component = run.components.get(childSpec);
      if (component && component.parent === node) previous = component;
      continue;
    }
    var child = existing[key];
    delete existing[key];
    var at = label + ' › ' + childSpec.name;
    var replaced = false; // ours, removed to be drawn as another layer type: not a deletion
    if (child && child.type !== childSpec.type) {
      if (!(await untouched(child))) {
        note('conflict', at, 'layer type');
        if (!run.overwrite) continue;
      }
      note('update', at, 'layer type');
      var old = child;
      act(function () { old.remove(); });
      child = null;
      replaced = true;
    }
    var isNew = !child;
    if (isNew) {
      if (!fresh && !replaced && had.indexOf(key) >= 0 && !run.restore && !existing[key]) {
        note('deleted', at);
        continue;
      }
      if (!fresh) note('add', at);
      child = await createNode(childSpec);
      if (has.indexOf(key) < 0) has.push(key);
      if (!child) continue;
      var into = child;
      act(function () { node.insertChild(previous ? node.children.indexOf(previous) + 1 : 0, into); });
      stamp(child, key);
    } else if (has.indexOf(key) < 0) has.push(key);
    // A section prepared a moment ago by ensureContainers still needs its first write.
    var first = isNew || run.freshContainers.has(child);
    await syncTree(child, childSpec, first, at);
    await syncPlacement(child, childSpec, node, first, at);
    previous = child;
  }
  // Layers that are no longer in the source are removed only if nobody touched them.
  async function removeObsolete(key, child) {
    if (key.indexOf('#') < 0 || child.type === 'COMPONENT' || child.type === 'COMPONENT_SET') return;
    if (containsComponent(child) || !(await untouched(child))) note('keep', label + ' › ' + child.name, 'no longer in the source');
    else {
      note('update', label + ' › ' + child.name, 'obsolete layer removed');
      act(function () { child.remove(); });
      has = has.filter(function (k) { return k !== key; });
    }
  }
  var left = Object.keys(existing);
  for (var k = 0; k < left.length; k++) await removeObsolete(left[k], existing[left[k]]);
  if (!run.dry) {
    base = readJson(node, BASE, {});
    base.children = has;
    writeJson(node, BASE, base);
  }
}

function containsComponent(node) {
  if (node.type === 'COMPONENT' || node.type === 'COMPONENT_SET') return true;
  return node.type !== 'INSTANCE' && Boolean(node.children) && node.children.some(containsComponent);
}

async function syncTree(node, spec, fresh, label) {
  if (spec.type === 'INSTANCE') return syncInstance(node, spec, fresh, label);
  await merge(node, nodeFields(node, spec, fresh), fresh, label);
  if (spec.children) await syncChildren(node, spec, fresh, label);
}

// ---- instances

async function realMain(spec) {
  var parent = spec.main.parent;
  await ensureComponent(parent.type === 'COMPONENT_SET' ? parent : spec.main);
  return run.components.get(spec.main) || null;
}

function nested(node, path) {
  var names = path.split('/~/');
  for (var i = 0; i < names.length && node; i++) {
    var seen = {};
    var next = null;
    var children = node.children || [];
    for (var j = 0; j < children.length; j++) {
      seen[children[j].name] = (seen[children[j].name] || 0) + 1;
      if (children[j].name + '#' + seen[children[j].name] === names[i]) next = children[j];
    }
    node = next;
  }
  return node;
}

// Text inside an instance that no component property drives.
function overrideTexts(spec, path, out) {
  var keys = childKeys(spec);
  spec.children.forEach(function (child, i) {
    var at = path.concat(keys[i]);
    if (child.type === 'TEXT') {
      if (!child.refs.characters) out.push({ path: at.join('/~/'), characters: child.characters });
    } else if (child.children) overrideTexts(child, at, out);
  });
  return out;
}

async function syncInstance(node, spec, fresh, label) {
  var main = await realMain(spec);
  var current = await node.getMainComponentAsync();
  var mainId = current ? current.id : null;
  var previousId = mainId;
  var fields = [plainField(node, 'name', spec.name), plainField(node, 'visible', spec.visible)];
  if (main) {
    fields.push({ n: 'main', s: main.id, r: function () { return mainId; }, w: function () {
      if (mainId !== main.id) node.swapComponent(main);
      mainId = main.id;
    } });
  }
  if (spec.clearFill) fields.push({ n: 'fills', s: [], w: function () { node.fills = []; } });
  await merge(node, fields, fresh, label);
  // If the user swapped the component, its properties and layers are theirs.
  if (!main || (!run.dry && mainId !== main.id) || (run.dry && !main.placeholder && mainId !== main.id)) return;

  var owner = spec.main.parent.type === 'COMPONENT_SET' ? spec.main.parent : spec.main;
  var values = [];
  owner.props.forEach(function (prop) {
    var want = spec.values[prop.name] === undefined ? prop.value : spec.values[prop.name];
    var key = propertyKey(Object.keys(node.componentProperties), prop.name);
    if (!key) return;
    values.push({ n: 'prop:' + prop.name, s: want, w: function () {
      var change = {};
      change[key] = want;
      node.setProperties(change);
    } });
  });
  var swapped = mainId !== previousId;
  await merge(node, values.concat(sizeFields(node, spec, fresh).filter(Boolean)), fresh || swapped, label);

  var texts = overrideTexts(spec, [], []).filter(function (t) { return nested(node, t.path); });
  await merge(node, texts.map(function (t) {
    return { n: 'text:' + t.path, s: t.characters, w: async function () {
      var layer = nested(node, t.path);
      if (layer.characters === t.characters) return;
      if (typeof layer.fontName !== 'symbol') await figma.loadFontAsync(layer.fontName);
      layer.characters = t.characters;
    } };
  }), fresh, label);
}

// ---- components

function propertyKey(keys, name) {
  return keys.filter(function (k) { return k.split('#')[0] === name; })[0];
}

async function syncProperties(node, spec, fresh, label) {
  var definitions = node.componentPropertyDefinitions;
  var base = readJson(node, BASE, {});
  var keys = {};
  var fields = [];
  spec.props.forEach(function (prop) {
    var name = 'prop:' + prop.name;
    var key = propertyKey(Object.keys(definitions), prop.name);
    if (!key && !fresh && base[name] && !run.restore) {
      note('deleted', label + ' › property ' + prop.name);
      return;
    }
    if (!key) {
      if (!fresh) note('add', label + ' › property ' + prop.name);
      key = act(function () { return node.addComponentProperty(prop.name, prop.type, prop.value); });
      if (!key) return;
      if (!run.dry) {
        var entry = readJson(node, BASE, {});
        entry[name] = { s: prop.value, c: prop.value };
        writeJson(node, BASE, entry);
      }
    } else {
      fields.push({ n: name, s: prop.value, w: function () {
        keys[prop.name] = node.editComponentProperty(keys[prop.name], { defaultValue: prop.value });
      } });
    }
    keys[prop.name] = key;
  });
  await merge(node, fields, false, label);
  Object.keys(definitions).forEach(function (key) {
    var name = key.split('#')[0];
    var ours = base['prop:' + name] && !spec.props.some(function (p) { return p.name === name; });
    if (ours) note('deprecated', label + ' › property ' + name + ' (kept)');
  });
  return keys;
}

async function syncReferences(node, spec, keys, fresh, label) {
  var want = {};
  Object.keys(spec.refs).forEach(function (f) {
    if (keys[spec.refs[f]]) want[f] = keys[spec.refs[f]];
  });
  if (Object.keys(want).length) {
    var base = readJson(node, BASE, {});
    await merge(node, [plainField(node, 'componentPropertyReferences', want)].map(function (f) {
      f.n = 'refs';
      return f;
    }), fresh || !base.refs, label);
  }
  // In a preview, or after a conflict, a layer can still be of its former type, without children.
  if (spec.type === 'INSTANCE' || !spec.children || !node.children) return;
  var names = childKeys(spec);
  var actual = ownedChildren(node);
  for (var i = 0; i < spec.children.length; i++) {
    if (actual[names[i]]) {
      await syncReferences(actual[names[i]], spec.children[i], keys, fresh, label + ' › ' + spec.children[i].name);
    }
  }
}

function parseVariant(name) {
  var out = {};
  name.split(', ').forEach(function (pair) {
    var at = pair.indexOf('=');
    out[pair.slice(0, at)] = pair.slice(at + 1);
  });
  return out;
}

// A variant keeps its identity when a new axis is added: it becomes the axis' first value.
function findRenamedVariant(set, setSpec, variantSpec, claimed) {
  var want = parseVariant(variantSpec.name);
  var first = parseVariant(setSpec.children[0].name);
  return set.children.filter(function (child) {
    var key = owned(child);
    if (!key || claimed[key]) return false;
    var have = parseVariant(key.slice(key.indexOf('|') + 1));
    if (Object.keys(have).length >= Object.keys(want).length) return false;
    return Object.keys(want).every(function (axis) {
      return have[axis] === undefined ? want[axis] === first[axis] : have[axis] === want[axis];
    });
  })[0];
}

async function ensureComponent(spec) {
  if (run.components.has(spec)) return;
  run.components.set(spec, null);
  // A new component goes to its section, or to the page root if the user removed the section.
  var parent = run.containers.get(spec.parent) || run.containers.get(spec.parent.parent) || null;
  if (spec.type === 'COMPONENT') await ensureSingle(spec, parent);
  else await ensureSet(spec, parent);
}

async function ensureSingle(spec, parent) {
  var key = 'c:' + spec.name;
  var label = spec.name;
  var node = run.index[key];
  var fresh = !node;
  if (fresh) {
    if (deletedByUser(key)) return void note('deleted', label);
    note('add', label);
    remember(key);
    node = await createNode(spec);
    if (!node) return void run.components.set(spec, { id: 'new:' + key, placeholder: true });
    if (!parent) return void note('deleted', label + ' (its page is gone)');
    act(function () { parent.appendChild(node); });
    stamp(node, key);
  }
  remember(key);
  run.components.set(spec, node);
  setDeprecated(node, false);
  await syncTree(node, spec, fresh, label);
  await syncReferences(node, spec, await syncProperties(node, spec, fresh, label), fresh, label);
}

async function ensureSet(spec, parent) {
  var key = 's:' + spec.name;
  var set = run.index[key];
  var setFresh = !set;
  if (setFresh && deletedByUser(key)) return void note('deleted', spec.name);
  if (setFresh && !parent && !run.dry) return void note('deleted', spec.name + ' (its page is gone)');
  if (setFresh) note('add', spec.name, String(spec.children.length) + ' variants');
  remember(key);
  var nodes = [];
  var claimed = {};
  var states = [];
  for (var i = 0; i < spec.children.length; i++) {
    var variant = spec.children[i];
    var variantKey = 'v:' + spec.name + '|' + variant.name;
    var label = spec.name + ' › ' + variant.name;
    var node = set ? run.index[variantKey] || findRenamedVariant(set, spec, variant, claimed) : null;
    var fresh = !node;
    if (fresh) {
      if (!setFresh && deletedByUser(variantKey)) {
        note('deleted', label);
        continue;
      }
      if (!setFresh) note('add', label);
      remember(variantKey);
      node = await createNode(variant);
      if (!node) {
        run.components.set(variant, { id: 'new:' + variantKey, placeholder: true });
        continue;
      }
      var added = node;
      act(function () { (set || parent).appendChild(added); });
      run.pending.push(node);
    }
    remember(variantKey);
    stamp(node, variantKey);
    claimed[variantKey] = true;
    run.components.set(variant, node);
    setDeprecated(node, false);
    await syncTree(node, variant, fresh, label);
    nodes.push(node);
    states.push({ node: node, spec: variant, fresh: fresh, label: label });
  }
  if (setFresh) set = act(function () { return figma.combineAsVariants(nodes, parent); });
  run.pending = [];
  if (!set) return void run.components.set(spec, { id: 'new:' + key, placeholder: true });
  stamp(set, key);
  run.components.set(spec, set);
  setDeprecated(set, false);
  await merge(set, nodeFields(set, spec, setFresh), setFresh, spec.name);
  var keys = await syncProperties(set, spec, setFresh, spec.name);
  for (var j = 0; j < states.length; j++) {
    await syncReferences(states[j].node, states[j].spec, keys, states[j].fresh, states[j].label);
  }
  set.children.forEach(function (child) {
    var childKey = owned(child);
    var used = states.some(function (s) { return s.node === child; });
    if (childKey && !claimed[childKey] && !used) setDeprecated(child, true, spec.name + ' › ' + child.name);
  });
}

// ---- documents

function indexComponents(pages) {
  pages.forEach(function (page) {
    page.findAll(function (n) { return n.type === 'COMPONENT' || n.type === 'COMPONENT_SET'; }).forEach(function (n) {
      var key = owned(n);
      if (key) run.index[key] = n;
    });
  });
}

function hasComponents(spec) {
  return isComponentSpec(spec) || Boolean(spec.children && spec.children.some(hasComponents));
}

// Plain frames are prepared first so components always have their section to go into.
function ensureContainers(node, spec, fresh) {
  run.containers.set(spec, node);
  var existing = node ? ownedChildren(node) : {};
  var had = node && !fresh ? readJson(node, BASE, {}).children || [] : [];
  var keys = childKeys(spec);
  var previous = null;
  spec.children.forEach(function (childSpec, i) {
    if (childSpec.type !== 'FRAME' || !hasComponents(childSpec)) return;
    var child = existing[keys[i]] || null;
    var isNew = false;
    if (!child && node && (had.indexOf(keys[i]) < 0 || run.restore)) {
      isNew = true;
      child = act(function () { return figma.createFrame(); });
      if (child) {
        var into = child;
        act(function () {
          node.insertChild(previous ? node.children.indexOf(previous) + 1 : node.children.length, into);
        });
        stamp(child, keys[i]);
        var base = readJson(node, BASE, {});
        base.children = (base.children || []).concat(keys[i]);
        writeJson(node, BASE, base);
        run.freshContainers.add(child);
      }
    }
    if (child) previous = child;
    ensureContainers(child, childSpec, isNew);
  });
}

function findRoot(page, key) {
  return page.children.filter(function (n) { return owned(n) === key; })[0] || null;
}

// Finds or creates a root frame. One that still sits on its former page is moved, whole.
function preparePage(found, pages, spec, index) {
  var page = pages[ROOTS[index].page];
  if (!page || page === 'new') return { root: null, fresh: false, skip: !page };
  var key = 'root:' + index;
  var label = ROOTS[index].label;
  var former = found.byKey[ROOTS[index].was];
  var root = findRoot(page, key) || (former ? findRoot(former, key) : null);
  var fresh = false;
  if (!root && deletedByUser(key)) {
    note('deleted', label + ' › ' + spec.name);
    return { root: null, fresh: false, skip: true };
  }
  if (root && root.parent !== page) {
    var moving = root;
    note('update', label, 'moved to ' + PAGES[ROOTS[index].page].name);
    run.moved.add(moving);
    act(function () { page.appendChild(moving); });
  }
  if (!root) {
    fresh = true;
    root = act(function () { return figma.createFrame(); });
    if (root) {
      var created = root;
      act(function () { page.appendChild(created); });
      stamp(root, key);
    }
  }
  remember(key);
  ensureContainers(root, spec, fresh);
  return { root: root, fresh: fresh, skip: false };
}

async function syncPage(state, spec, index) {
  if (state.skip) return;
  var label = ROOTS[index].label;
  if (!state.root) return void note('add', label + ' › content');
  await syncTree(state.root, spec, state.fresh, label);
}

function apart(a, b) {
  return a.x >= b.x + b.width || a.x + a.width <= b.x || a.y >= b.y + b.height || a.y + a.height <= b.y;
}

// Root frames of one page sit side by side. A root moves only when it overlaps an earlier one,
// or, when it has just arrived, one of the user's layers.
function arrange(page, states) {
  if (!page || page === 'new') return;
  var others = page.children.filter(function (n) { return !owned(n); });
  var placed = [];
  states.forEach(function (state) {
    var root = state.root;
    if (!root || root.parent !== page) return;
    var obstacles = state.fresh || run.moved.has(root) ? placed.concat(others) : placed;
    if (obstacles.some(function (o) { return !apart(root, o); })) {
      var right = Math.max.apply(null, placed.concat(others).map(function (o) { return o.x + o.width; }));
      note('update', 'section ' + root.name, 'moved to avoid an overlap');
      act(function () {
        root.x = right + 100;
        root.y = placed.length ? placed[0].y : 0;
      });
    }
    placed.push(root);
  });
  if (!run.update) return;
  others.forEach(function (n) {
    if (!placed.every(function (root) { return apart(n, root); })) {
      note('keep', 'your layer "' + n.name + '" on ' + page.name, 'overlaps the library; move it');
    }
  });
}

// The former foundations page goes only when nothing is left on it.
async function removeOldPage(found, pages) {
  var page = found.byKey[OLD_PAGE];
  if (!page) return;
  var left = page.children.filter(function (n) { return !run.moved.has(n); });
  if (left.length) return void note('keep', 'page ' + page.name, 'holds content, so it stays');
  note('update', 'page ' + page.name, 'empty page removed');
  var next = pages[0] || pages[1];
  if (!run.dry && figma.currentPage === page && next) await figma.setCurrentPageAsync(next);
  act(function () { page.remove(); });
}

function deprecateMissingComponents(specs) {
  var wanted = {};
  specs.forEach(function (root) {
    (function visit(spec) {
      if (spec.type === 'COMPONENT_SET') wanted['s:' + spec.name] = true;
      else if (spec.type === 'COMPONENT') wanted['c:' + spec.name] = true;
      else (spec.children || []).forEach(visit);
    })(root);
  });
  Object.keys(run.index).forEach(function (key) {
    if (key.indexOf('v:') !== 0 && !wanted[key]) setDeprecated(run.index[key], true, key.slice(2));
  });
}

function componentSpecs(spec) {
  if (isComponentSpec(spec)) return [spec];
  return (spec.children || []).reduce(function (all, child) { return all.concat(componentSpecs(child)); }, []);
}

// The window and the file both keep the current step, so a hang or a crash can be located.
async function progress(done, total, label) {
  if (run.dry) return;
  figma.root.setPluginData(PROGRESS, JSON.stringify({ done: done, total: total, label: label }));
  figma.ui.postMessage({ type: 'progress', done: done, total: total, label: label });
  if (typeof setTimeout === 'function') await new Promise(function (r) { setTimeout(r, 0); });
}

// A component is synced after the ones it instantiates, so stopping between two leaves none incomplete.
// An update stops once `batch` variants have been written; the next run picks up from there.
async function syncComponents(spec, batch) {
  var all = componentSpecs(spec);
  var written = 0;
  for (var i = 0; i < all.length; i++) {
    if (run.update && written >= batch) {
      run.partial = { done: i, total: all.length };
      return;
    }
    await progress(i, all.length, all[i].name);
    var before = run.writes;
    await ensureComponent(all[i]);
    if (run.writes > before) written += all[i].type === 'COMPONENT_SET' ? all[i].children.length : 1;
  }
}

// Reads the file and plans (dry) or applies the changes.
async function reconcile(specs, options, dry) {
  var found = await preflight();
  run = newRun(found, options, dry);
  run.freshContainers = new Set();
  if (!dry) figma.commitUndo();
  var pages = await ensurePages(found);
  indexComponents(figma.root.children);
  await syncVariables(found);
  await syncStyles(found);
  // Components before anything else: patterns and screens hold instances of them.
  var states = [];
  states[1] = preparePage(found, pages, specs[1], 1);
  await syncComponents(specs[1], !dry && options.batch ? BATCH : Infinity);
  if (run.partial) {
    // Pages and deprecations need every component, so they wait for the last batch.
    writeJson(figma.root, MADE, run.made);
    return run;
  }
  await progress(1, 1, 'pages');
  await syncPage(states[1], specs[1], 1);
  var rest = [0, 2, 3];
  for (var i = 0; i < rest.length; i++) {
    var index = rest[i];
    states[index] = preparePage(found, pages, specs[index], index);
    await syncPage(states[index], specs[index], index);
  }
  arrange(pages[0], [states[1], states[0], states[2]]);
  arrange(pages[1], [states[3]]);
  await removeOldPage(found, pages);
  deprecateMissingComponents(specs);
  writeJson(figma.root, MADE, run.made);
  if (!dry && pages[0]) await figma.setCurrentPageAsync(pages[0]);
  return run;
}

// ---------------------------------------------------------------- preview UI and main

var TITLES = {
  add: 'Add', update: 'Update (source changed)', keep: 'Keep (your edits)',
  conflict: 'Conflict (changed in both)', deleted: 'Deleted by you', deprecated: 'Deprecated (kept)'
};

function describeResult(result) {
  var sections = Object.keys(TITLES).map(function (key) {
    var list = result.lists[key];
    var labels = Object.keys(list);
    return {
      key: key, title: TITLES[key], count: labels.length,
      lines: labels.slice(0, 200).map(function (label) {
        return list[label].length ? label + ': ' + list[label].join(', ') : label;
      })
    };
  });
  return { update: result.update, writes: result.writes, sections: sections };
}

function counts(description) {
  return description.sections.map(function (s) { return s.key + ' ' + s.count; }).join(', ');
}

var UI = [
  '<style>body{font:12px Inter,sans-serif;margin:12px;color:#161a1e}h3{margin:10px 0 4px;font-size:12px}',
  'ul{margin:0;padding-left:16px;max-height:110px;overflow:auto}label{display:block;margin:6px 0}',
  'button{font:inherit;padding:6px 14px;margin-right:8px}p{margin:6px 0}</style>',
  '<p id="head">Reading the file…</p><div id="lists"></div>',
  '<label><input type="checkbox" id="overwrite"> Overwrite conflicts with source values</label>',
  '<label><input type="checkbox" id="restore"> Recreate items I deleted</label>',
  '<label><input type="checkbox" id="batch" checked> Update in batches (run again after each one)</label>',
  '<p><button id="apply">Apply</button><button id="cancel">Cancel</button></p>',
  '<script>',
  'function send(m){parent.postMessage({pluginMessage:m},"*")}',
  'var $=function(id){return document.getElementById(id)};',
  '$("apply").onclick=function(){this.disabled=true;$("head").textContent="Applying…";',
  'send({type:"apply",overwrite:$("overwrite").checked,restore:$("restore").checked,batch:$("batch").checked})};',
  '$("cancel").onclick=function(){send({type:"cancel"})};',
  'onmessage=function(e){var p=e.data.pluginMessage;if(!p)return;',
  'if(p.type==="progress"){$("head").textContent="Applying… "+p.done+" of "+p.total+" · "+p.label;return}',
  'if(p.type==="error"){$("head").textContent="Stopped. Copy the text below before closing.";$("lists").textContent="";',
  'var a=document.createElement("textarea");a.readOnly=true;a.rows=14;a.style.width="100%";a.value=p.text;$("lists").appendChild(a);a.select();',
  '$("apply").style.display="none";$("cancel").textContent="Close";return}',
  'var shown=p.sections.filter(function(s){return s.count});',
  '$("head").textContent=!p.update?"First build. Nothing has been written yet.":',
  'shown.length?"Preview. Nothing has been written yet.":"Already up to date.";',
  'if(p.interrupted)$("head").textContent+=" The last update did not finish: it was at "+p.interrupted+".";',
  '$("lists").textContent="";shown.forEach(function(s){var h=document.createElement("h3");',
  'h.textContent=s.title+" · "+s.count;var u=document.createElement("ul");s.lines.forEach(function(t){',
  'var li=document.createElement("li");li.textContent=t;u.appendChild(li)});$("lists").appendChild(h);$("lists").appendChild(u)})};',
  'send({type:"ready"});',
  '</script>'
].join('');

function ask(preview) {
  return new Promise(function (resolve_) {
    figma.ui.onmessage = function (message) {
      if (message.type === 'ready') figma.ui.postMessage(preview);
      else resolve_(message);
    };
    figma.showUI(UI, { width: 460, height: 560 });
  });
}

// First build only: the target pages were empty, so everything on them is ours to remove.
async function rollback() {
  var touched = run.renamed.map(function (r) { return r.page; })
    .concat(run.created.filter(function (item) { return item.type === 'PAGE'; }));
  for (var i = 0; i < touched.length; i++) {
    await touched[i].loadAsync();
    touched[i].children.slice().reverse().forEach(remove);
  }
  if (run.renamed.length) await figma.setCurrentPageAsync(run.renamed[0].page);
  run.renamed.forEach(function (r) {
    r.page.name = r.name;
    r.page.setPluginData(MARK, r.mark);
    r.page.setPluginData(BASE, '');
  });
  run.created.slice().reverse().forEach(remove);
  figma.root.setPluginData(MADE, '');
}

function remove(item) {
  try {
    if (!item.removed) item.remove();
  } catch (e) {
    console.error('Rollback could not remove an item', e);
  }
}

function finalMessage(result, choice) {
  var text_ = describeResult(result);
  var conflicts = Object.keys(result.lists.conflict).length;
  var deleted = Object.keys(result.lists.deleted).length;
  var message;
  if (!result.update) message = 'DataSnoop library created.';
  else if (!result.writes) message = 'DataSnoop library is already up to date; nothing changed.';
  else if (result.partial) {
    message = 'Batch done: ' + result.partial.done + ' of ' + result.partial.total +
      ' components checked. Run the plugin again to continue.';
  } else message = 'DataSnoop library updated.';
  message += ' ' + counts(text_) + '.';
  if (conflicts) message += choice.overwrite ? ' Conflicts were overwritten.' : ' Conflicts kept your version.';
  if (deleted && !choice.restore) message += ' Deleted items stay deleted; tick "Recreate items I deleted" to restore them.';
  return message;
}

// Keeps the error on screen until the user closes the window.
async function showError(message, details) {
  var last = readJson(figma.root, PROGRESS, null);
  if (last) {
    last.error = message.slice(0, 500);
    figma.root.setPluginData(PROGRESS, JSON.stringify(last));
  }
  var where = last ? '\nAt ' + last.done + ' of ' + last.total + ': ' + last.label : '';
  await new Promise(function (resolve_) {
    figma.ui.onmessage = resolve_;
    figma.ui.postMessage({ type: 'error', text: message + where + (details ? '\n\n' + details : '') });
  });
}

async function main() {
  var message;
  var applying = false;
  try {
    await loadFonts();
    var specs = describe(); // pure: a failure here leaves the file untouched
    var preview = await reconcile(specs, {}, true);
    var shown = describeResult(preview);
    var last = readJson(figma.root, PROGRESS, null);
    if (last) shown.interrupted = last.done + ' of ' + last.total + ' (' + last.label + ')' + (last.error ? ': ' + last.error : '');
    var choice = await ask(shown);
    if (choice.type !== 'apply') {
      figma.closePlugin('Cancelled. Nothing was written.');
      return;
    }
    // Read again: the file may have been edited while the preview was open.
    var check = await reconcile(specs, choice, true);
    if (check.update && check.writes) {
      try {
        await figma.saveVersionHistoryAsync('Before DataSnoop library update');
      } catch (e) {
        console.log('Could not save a version history entry: ' + e.message);
      }
    }
    applying = true;
    var result = check.writes ? await reconcile(specs, choice, false) : check;
    console.log(JSON.stringify(describeResult(result), null, 1));
    message = finalMessage(result, choice);
    if (figma.root.getPluginData(PROGRESS)) figma.root.setPluginData(PROGRESS, '');
  } catch (error) {
    var details = error && error.stack ? String(error.stack) : '';
    message = error && error.message ? error.message : String(error);
    if (!error || !error.expected) console.error(error);
    if (applying && run.update) {
      run.pending.forEach(remove);
      message = 'Update stopped partway: ' + message + ' Nothing existing was deleted by this failure, but changes made ' +
        'before it are not rolled back. Use Undo (Ctrl+Z) or version history, or fix the cause and run again.';
    } else if (applying) {
      await rollback();
      if (!error || !error.expected) message = 'DataSnoop build failed and was rolled back: ' + message;
    }
    if (applying) await showError(message, details);
  }
  figma.closePlugin(message);
}

main();
