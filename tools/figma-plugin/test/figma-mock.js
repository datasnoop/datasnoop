'use strict';
// A small in-memory stand-in for the parts of the Figma Plugin API the builder uses.
// It enforces the constraints that are cheap to check; it is not a layout engine.

const RECT_LIKE = ['FRAME', 'COMPONENT', 'COMPONENT_SET', 'INSTANCE', 'RECTANGLE'];
const CONTAINERS = ['FRAME', 'COMPONENT', 'COMPONENT_SET', 'INSTANCE'];

function assert(condition, message) {
  if (!condition) throw new Error('mock: ' + message);
}

function createMock(options) {
  const opts = options || {};
  let nextId = 1;
  const loadedFonts = new Set();
  const collections = [];
  const variables = [];
  const textStyles = [];
  const effectStyles = [];
  const created = [];
  const state = { closed: null, writes: 0, history: [], previews: [], progress: [], errorText: null };
  // Every assignment on a document object is counted, so tests can prove a run wrote nothing.
  // As in Figma, instances follow their component: each write inside a component marks it changed,
  // and each write inside an instance is an override that later changes leave alone.
  let following = false;
  function changed(node) {
    for (let n = node; n; n = n.parent) {
      if (n.type === 'COMPONENT') n._revision = (n._revision || 0) + 1;
    }
  }
  const tracked = {
    set(target, key, value) {
      if (following || key === '_loaded' || key === '_revision') return Reflect.set(target, key, value);
      state.writes++;
      if (target._source) target._overrides.add(key.replace(/^_/, ''));
      changed(target.parent);
      const done = Reflect.set(target, key, value);
      changed(target.type === 'COMPONENT' ? target : target.parent);
      return done;
    }
  };
  let done;
  state.done = new Promise((resolve) => { done = resolve; });

  const fontKey = (f) => f.family + '/' + f.style;

  class Base {
    constructor(type) {
      this.id = 'id:' + nextId++;
      this.type = type;
      this.removed = false;
      this.pluginData = {};
      this.description = '';
      return new Proxy(this, tracked);
    }
    setPluginData(k, v) {
      // Figma's limit per entry.
      if (Buffer.byteLength(k + v) > 100 * 1024) throw new Error('in setPluginData: This pluginData entry exceeds 100 kB per entry limit.');
      state.writes++;
      this.pluginData[k] = v;
    }
    // Instances and their layers inherit the plugin data of what they were made from.
    getPluginData(k) {
      if (k in this.pluginData) return this.pluginData[k];
      return this._source ? this._source.getPluginData(k) : '';
    }
  }

  class Node extends Base {
    constructor(type, name) {
      super(type);
      this.name = name;
      this.parent = null;
      this.width = 100;
      this.height = 100;
      this.x = 0;
      this.y = 0;
      this.boundVariables = {};
      this.visible = true;
      this.fills = [];
      this.strokes = [];
      this.dashPattern = [];
      this.componentPropertyReferences = null;
      if (CONTAINERS.includes(type) || type === 'PAGE') {
        this._children = [];
        this.layoutMode = 'NONE';
      }
      this._loaded = false;
      this._positioning = 'AUTO';
    }
    get children() {
      if (!this._children) return undefined;
      if (this.mainComponentRef) follow(this);
      assert(this.type !== 'PAGE' || this._loaded || this === figma.currentPage, 'page read before loadAsync');
      return this._children;
    }
    async loadAsync() { this._loaded = true; }
    appendChild(child) { this.insertChild(this._children.length, child); }
    insertChild(index, child) {
      assert(this._children, this.type + ' cannot have children');
      assert(this.type !== 'INSTANCE', 'cannot add children to an instance');
      if (child.parent) child.parent._children.splice(child.parent._children.indexOf(child), 1);
      child.parent = this;
      this._children.splice(index, 0, child);
    }
    remove() {
      assert(this !== figma.currentPage, 'cannot remove the current page');
      this.removed = true;
      if (this.parent) this.parent._children.splice(this.parent._children.indexOf(this), 1);
      this.parent = null;
    }
    resize(w, h) {
      assert(w >= 0.01 && h >= 0.01, 'invalid size ' + w + 'x' + h + ' on ' + this.name);
      this.width = w;
      this.height = h;
      // Figma fixes both sizes of an auto layout node that is resized.
      if (this.primaryAxisSizingMode === 'AUTO') this.primaryAxisSizingMode = 'FIXED';
      if (this.counterAxisSizingMode === 'AUTO') this.counterAxisSizingMode = 'FIXED';
    }
    set layoutPositioning(v) {
      assert(v !== 'ABSOLUTE' || (this.parent && this.parent.layoutMode !== 'NONE'), 'ABSOLUTE needs auto layout parent');
      this._positioning = v;
    }
    get layoutPositioning() { return this._positioning; }
    setBoundVariable(field, variable) {
      state.writes++;
      if (variable === null) return void delete this.boundVariables[field];
      assert(variable && variable.resolvedType === 'FLOAT', 'bound variable must be FLOAT: ' + field);
      const rectOnly = /^(stroke(Top|Right|Bottom|Left)Weight|(top|bottom)(Left|Right)Radius)$/;
      const frameOnly = /^(padding|itemSpacing)/;
      assert(!rectOnly.test(field) || RECT_LIKE.includes(this.type), field + ' not allowed on ' + this.type);
      assert(!frameOnly.test(field) || CONTAINERS.includes(this.type), field + ' not allowed on ' + this.type);
      assert(['width', 'height', 'itemSpacing', 'strokeWeight'].includes(field) || rectOnly.test(field) || /^padding/.test(field),
        'unsupported field ' + field);
      this.boundVariables[field] = { type: 'VARIABLE_ALIAS', id: variable.id };
    }
    findAll(predicate) {
      const out = [];
      const walk = (n) => ((n.mainComponentRef ? n.children : n._children) || []).forEach((c) => {
        if (!predicate || predicate(c)) out.push(c);
        walk(c);
      });
      walk(this);
      return out;
    }
    findOne(predicate) { return this.findAll(predicate)[0] || null; }
    async setEffectStyleIdAsync(id) {
      assert(effectStyles.some((s) => s.id === id), 'unknown effect style');
      this.effectStyleId = id;
    }
  }

  class Text extends Node {
    constructor() {
      super('TEXT', 'Text');
      this._fontName = { family: 'Inter', style: 'Regular' };
      this._characters = '';
    }
    set fontName(f) { assert(loadedFonts.has(fontKey(f)), 'font not loaded ' + fontKey(f)); this._fontName = f; }
    get fontName() { return this._fontName; }
    set characters(c) {
      assert(loadedFonts.has(fontKey(this._fontName)), 'font not loaded for characters');
      assert(typeof c === 'string', 'characters must be a string');
      this._characters = c;
    }
    get characters() { return this._characters; }
    set textStyleId(v) { throw new Error('mock: use setTextStyleIdAsync with dynamic-page'); }
    get textStyleId() { return this._styleId; }
    async setTextStyleIdAsync(id) {
      const style = textStyles.find((s) => s.id === id);
      assert(style, 'unknown text style');
      assert(loadedFonts.has(fontKey(style.fontName)), 'style font not loaded');
      this._styleId = id;
    }
  }

  const OWN_FIELDS = ['id', 'type', 'parent', '_children', '_defs', 'pluginData', 'removed', 'description', 'values',
    'mainComponentRef', 'componentProperties', '_loaded', '_revision', '_seen', '_source', '_overrides', 'x', 'y'];

  // Copies every field of `source` that the copy has not overridden.
  function copyFields(source, node) {
    for (const key of Object.keys(source)) {
      if (OWN_FIELDS.includes(key) || typeof source[key] === 'function') continue;
      if (node._overrides.has(key.replace(/^_/, ''))) continue;
      const value = source[key];
      node[key] = value && typeof value === 'object' && !Array.isArray(value) ? Object.assign({}, value) : value;
    }
  }

  // A layer of an instance, made from the layer `source` of its component.
  function clone(source, type) {
    const node = source.type === 'TEXT' ? new Text() : new Node(type || source.type, source.name);
    const was = following;
    following = true;
    node._source = source;
    node._overrides = new Set();
    copyFields(source, node);
    node.x = source.x;
    node.y = source.y;
    (source.children || []).forEach((child) => {
      const copy = clone(child, child.type);
      copy.parent = node;
      node._children.push(copy);
    });
    if (source.type === 'INSTANCE') instanceMethods(node, source.mainComponentRef);
    following = was;
    return node;
  }

  // Brings the layers below `copy` up to date with `source`, matching them by name and order.
  function followChildren(source, copy) {
    const byName = (list) => {
      const seen = {};
      return list.map((n) => {
        seen[n.name] = (seen[n.name] || 0) + 1;
        return [n.name + '#' + seen[n.name], n];
      });
    };
    const old = new Map(byName(copy._children));
    copy._children = byName(source.children || []).map(([key, from]) => {
      let child = old.get(key);
      if (child && child.type === from.type) {
        child._source = from;
        copyFields(from, child);
        if (child.type === 'INSTANCE') child.mainComponentRef = from.mainComponentRef;
        if (child._children) followChildren(from, child);
      } else child = clone(from, from.type);
      child.parent = copy;
      return child;
    });
  }

  // Changes to a component, or to the components placed inside it.
  function revision(node) {
    const own = node.type === 'INSTANCE' ? revision(node.mainComponentRef) : node._revision || 0;
    return (node._children || []).reduce((sum, child) => sum + revision(child), own);
  }

  function follow(instance) {
    // An instance inside another one follows through the outer one.
    for (let n = instance.parent; n; n = n.parent) if (n.type === 'INSTANCE') return;
    const main = instance.mainComponentRef;
    const now = revision(main);
    if (instance._seen === now) return;
    const was = following;
    following = true;
    instance._seen = now;
    // The instance's own name, place and visibility are not the component's.
    const own = ['name', 'visible', 'layoutAlign', 'layoutPositioning'];
    own.forEach((key) => instance._overrides.add(key.replace(/^_/, '')));
    copyFields(main, instance);
    followChildren(main, instance);
    following = was;
  }

  const propertyOwner = (c) => (c.parent && c.parent.type === 'COMPONENT_SET' ? c.parent : c);

  function instanceMethods(i, main) {
    i._seen = revision(main);
    i.mainComponentRef = main;
    i.values = {};
    i.getMainComponentAsync = async () => i.mainComponentRef;
    Object.defineProperty(i, 'componentProperties', {
      configurable: true,
      get() {
        const defs = propertyOwner(i.mainComponentRef)._defs;
        const out = {};
        Object.keys(defs).forEach((key) => {
          out[key] = { type: defs[key].type, value: key in i.values ? i.values[key] : defs[key].defaultValue };
        });
        return out;
      }
    });
    i.setProperties = (values) => {
      const defs = propertyOwner(i.mainComponentRef)._defs;
      Object.keys(values).forEach((key) => {
        assert(defs[key], 'unknown property ' + key + ' on ' + i.name);
        i.values = Object.assign({}, i.values, { [key]: values[key] });
        applyProperty(i, key, values[key], defs[key].type);
      });
    };
    i.swapComponent = (component) => {
      const next = clone(component, 'INSTANCE');
      i._source = component;
      i._seen = revision(component);
      i._children = next._children;
      i._children.forEach((c) => { c.parent = i; });
      i.mainComponentRef = component;
    };
  }

  function propertyMethods(owner) {
    owner._defs = {};
    owner.addComponentProperty = (name, type, value) => {
      assert(propertyOwner(owner) === owner, 'add properties on the component set');
      assert(type === 'TEXT' ? typeof value === 'string' : typeof value === 'boolean', 'bad default for ' + name);
      const key = name + '#' + nextId++;
      owner._defs[key] = { type, defaultValue: value };
      state.writes++;
      return key;
    };
    owner.editComponentProperty = (key, change) => {
      assert(owner._defs[key], 'unknown property ' + key);
      owner._defs[key] = Object.assign({}, owner._defs[key], { defaultValue: change.defaultValue });
      state.writes++;
      applyProperty(owner, key, change.defaultValue, owner._defs[key].type);
      return key;
    };
    Object.defineProperty(owner, 'componentPropertyDefinitions', { configurable: true, get: () => Object.assign({}, owner._defs) });
  }

  function makeComponent() {
    const c = new Node('COMPONENT', 'Component');
    propertyMethods(c);
    c.createInstance = () => {
      const i = clone(c, 'INSTANCE');
      i.name = propertyOwner(c).name;
      instanceMethods(i, c);
      figma.currentPage.appendChild(i);
      created.push(i);
      return i;
    };
    return c;
  }

  function applyProperty(root, key, value, type) {
    root.findAll((n) => n.componentPropertyReferences && Object.values(n.componentPropertyReferences).includes(key))
      .forEach((n) => {
        if (type === 'TEXT') n.characters = value;
        else n.visible = value;
      });
  }

  function onCanvas(node) {
    figma.currentPage.appendChild(node);
    created.push(node);
    return node;
  }

  const root = new Node('PAGE', 'Document');
  root.type = 'DOCUMENT';
  root._loaded = true;

  function makePage(name) {
    const page = new Node('PAGE', name);
    root.appendChild(page);
    return page;
  }

  const figma = {
    root,
    currentPage: null,
    createPage() {
      assert(root._children.length < (opts.pageLimit || 3), 'The Starter plan only comes with 3 pages');
      return makePage('Page ' + (root._children.length + 1));
    },
    async setCurrentPageAsync(page) {
      assert(!page.removed, 'page removed');
      page._loaded = true;
      this.currentPage = page;
    },
    createFrame: () => onCanvas(new Node('FRAME', 'Frame 1')),
    createRectangle: () => onCanvas(new Node('RECTANGLE', 'Rectangle 1')),
    createEllipse: () => onCanvas(new Node('ELLIPSE', 'Ellipse 1')),
    createPolygon: () => onCanvas(new Node('POLYGON', 'Polygon 1')),
    createVector() {
      const v = onCanvas(new Node('VECTOR', 'Vector 1'));
      Object.defineProperty(v, 'vectorPaths', {
        enumerable: true,
        configurable: true,
        set(paths) {
          paths.forEach((p) => assert(/^M [-0-9.]+ [-0-9.]+( (L|C|Z|Q|M)( [-0-9.]+)*)*$/.test(p.data), 'bad path ' + p.data));
          this._paths = paths;
        },
        get() { return this._paths; }
      });
      return v;
    },
    createText: () => onCanvas(new Text()),
    createComponent: () => onCanvas(makeComponent()),
    combineAsVariants(nodes, parent) {
      assert(nodes.length && nodes.every((n) => n.type === 'COMPONENT'), 'variants must be components');
      assert(new Set(nodes.map((n) => n.name)).size === nodes.length, 'duplicate variant names');
      const set = new Node('COMPONENT_SET', 'Component 1');
      propertyMethods(set);
      nodes.forEach((n) => set.appendChild(n));
      parent.appendChild(set);
      created.push(set);
      return set;
    },
    async listAvailableFontsAsync() {
      const fonts = [];
      ['Inter', 'JetBrains Mono', 'Archivo Black'].filter((f) => f !== opts.missingFont).forEach((family) => {
        const styles = family === 'Archivo Black' ? ['Regular'] :
          ['Regular', 'Medium', family === 'Inter' ? 'Semi Bold' : 'SemiBold'];
        styles.forEach((style) => {
          fonts.push({ fontName: { family, style } });
        });
      });
      return fonts;
    },
    async loadFontAsync(f) { loadedFonts.add(fontKey(f)); },
    createTextStyle() {
      const s = new Base('TEXT_STYLE');
      s.remove = () => { textStyles.splice(textStyles.indexOf(s), 1); s.removed = true; };
      textStyles.push(s);
      return s;
    },
    createEffectStyle() {
      const s = new Base('EFFECT_STYLE');
      s.remove = () => { effectStyles.splice(effectStyles.indexOf(s), 1); s.removed = true; };
      effectStyles.push(s);
      return s;
    },
    async getLocalTextStylesAsync() { return textStyles.slice(); },
    async getLocalEffectStylesAsync() { return effectStyles.slice(); },
    closePlugin(message) { state.closed = message; done(message); },
    commitUndo() {},
    async saveVersionHistoryAsync(title) { state.history.push(title); },
    ui: {
      onmessage: null,
      postMessage(preview) {
        if (preview.type === 'progress') return void state.progress.push(preview);
        if (preview.type === 'error') {
          state.errorText = preview.text;
          return void Promise.resolve().then(() => figma.ui.onmessage({ type: 'cancel' }));
        }
        state.previews.push(JSON.parse(JSON.stringify(preview)));
        const reply = state.reply || { type: 'apply' };
        Promise.resolve().then(() => figma.ui.onmessage(typeof reply === 'function' ? reply(preview) : reply));
      }
    },
    showUI(html) {
      assert(typeof html === 'string' && html.includes('Cancel') && html.includes('type:"ready"'), 'ui');
      Promise.resolve().then(() => figma.ui.onmessage({ type: 'ready' }));
    },
    variables: {
      createVariableCollection(name) {
        const c = new Base('COLLECTION');
        c.name = name;
        c.modes = [{ modeId: 'mode:' + c.id, name: 'Mode 1' }];
        c.renameMode = (id, n) => { c.modes[0].name = n; };
        c.remove = () => {
          c.removed = true;
          collections.splice(collections.indexOf(c), 1);
          for (let i = variables.length - 1; i >= 0; i--) if (variables[i].collection === c) variables.splice(i, 1);
        };
        collections.push(c);
        return c;
      },
      createVariable(name, collection, type) {
        assert(typeof collection === 'object', 'dynamic-page requires a collection object');
        assert(!/[.{}]/.test(name), 'invalid variable name ' + name);
        assert(!variables.some((v) => v.collection === collection && v.name === name), 'duplicate variable ' + name);
        if (opts.failOnVariable === name) throw new Error('injected failure');
        const v = new Base('VARIABLE');
        Object.assign(v, { name, collection, resolvedType: type, valuesByMode: {}, codeSyntax: {} });
        v.setValueForMode = (mode, value) => {
          assert(mode === collection.modes[0].modeId, 'unknown mode');
          if (value && value.type === 'VARIABLE_ALIAS') {
            const target = variables.find((x) => x.id === value.id);
            assert(target && target.resolvedType === type, 'bad alias for ' + name);
          } else if (type === 'COLOR') assert(['r', 'g', 'b', 'a'].every((k) => value[k] >= 0 && value[k] <= 1), 'bad color ' + name);
          else assert(typeof value === (type === 'FLOAT' ? 'number' : 'string'), 'bad value for ' + name);
          v.valuesByMode[mode] = value;
          state.writes++;
        };
        v.setVariableCodeSyntax = (platform, syntax) => { state.writes++; v.codeSyntax[platform] = syntax; };
        v.remove = () => { variables.splice(variables.indexOf(v), 1); v.removed = true; };
        variables.push(v);
        return v;
      },
      async getLocalVariablesAsync() { return variables.slice(); },
      createVariableAlias: (v) => ({ type: 'VARIABLE_ALIAS', id: v.id }),
      async getLocalVariableCollectionsAsync() { return collections.slice(); },
      setBoundVariableForPaint(paint, field, variable) {
        assert(paint.type === 'SOLID' && field === 'color' && variable.resolvedType === 'COLOR', 'bad paint binding');
        assert(Object.keys(paint.color).join('') === 'rgb', 'solid paint color must be rgb only');
        return Object.assign({}, paint, { boundVariables: { color: { type: 'VARIABLE_ALIAS', id: variable.id } } });
      },
      setBoundVariableForEffect(effect, field, variable) {
        assert(field === 'color' && variable.resolvedType === 'COLOR', 'bad effect binding');
        return Object.assign({}, effect, { boundVariables: { color: { type: 'VARIABLE_ALIAS', id: variable.id } } });
      }
    }
  };

  (opts.pages || ['Page 2']).forEach((name) => makePage(name));
  figma.currentPage = root._children[0];
  figma.currentPage._loaded = true;

  return { figma, state, collections, variables, textStyles, effectStyles, created };
}

module.exports = { createMock };
