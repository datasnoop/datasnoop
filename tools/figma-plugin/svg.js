'use strict';
// Turns a DataSnoop logo SVG into the path data Figma vectors accept: absolute M, L, C and Z only.
// Covers what the files in design/logo/final/ use (groups with translate and scale, filled paths);
// anything else fails the build instead of drawing a wrong logo.

const ARGS = { M: 2, L: 2, H: 1, V: 1, C: 6, A: 7, Z: 0 };

// SVG arc (endpoint form) as cubic segments of at most 90 degrees.
function arcToCubics(x1, y1, rx, ry, rotation, large, sweep, x2, y2) {
  if (rotation !== 0) throw new Error('Rotated arcs are not supported');
  if (!rx || !ry || (x1 === x2 && y1 === y2)) throw new Error('Degenerate arc');
  rx = Math.abs(rx);
  ry = Math.abs(ry);
  const dx = (x1 - x2) / 2;
  const dy = (y1 - y2) / 2;
  const grow = Math.sqrt(Math.max((dx * dx) / (rx * rx) + (dy * dy) / (ry * ry), 1));
  rx *= grow;
  ry *= grow;
  const num = rx * rx * ry * ry - rx * rx * dy * dy - ry * ry * dx * dx;
  const den = rx * rx * dy * dy + ry * ry * dx * dx;
  const k = (large === sweep ? -1 : 1) * Math.sqrt(Math.max(num / den, 0));
  const cxp = (k * rx * dy) / ry;
  const cyp = (-k * ry * dx) / rx;
  const cx = cxp + (x1 + x2) / 2;
  const cy = cyp + (y1 + y2) / 2;
  const from = Math.atan2((dy - cyp) / ry, (dx - cxp) / rx);
  let delta = Math.atan2((-dy - cyp) / ry, (-dx - cxp) / rx) - from;
  if (sweep && delta < 0) delta += 2 * Math.PI;
  if (!sweep && delta > 0) delta -= 2 * Math.PI;
  const count = Math.ceil(Math.abs(delta) / (Math.PI / 2) - 1e-6);
  const step = delta / count;
  const handle = (4 / 3) * Math.tan(step / 4);
  const out = [];
  for (let i = 0; i < count; i++) {
    const a = from + i * step;
    const b = a + step;
    out.push([
      cx + rx * (Math.cos(a) - handle * Math.sin(a)), cy + ry * (Math.sin(a) + handle * Math.cos(a)),
      cx + rx * (Math.cos(b) + handle * Math.sin(b)), cy + ry * (Math.sin(b) - handle * Math.cos(b)),
      cx + rx * Math.cos(b), cy + ry * Math.sin(b)
    ]);
  }
  return out;
}

// Returns [command, ...absolute points] entries.
function parsePath(d) {
  const tokens = d.match(/[A-Za-z]|-?(\d*\.\d+|\d+)/g);
  const out = [];
  let x = 0;
  let y = 0;
  let start = [0, 0];
  let command = '';
  let i = 0;
  while (i < tokens.length) {
    if (/[A-Za-z]/.test(tokens[i])) command = tokens[i++];
    const kind = command.toUpperCase();
    if (!(kind in ARGS)) throw new Error('Unsupported path command ' + command);
    const n = tokens.slice(i, i + ARGS[kind]).map(Number);
    if (n.length !== ARGS[kind] || n.some(Number.isNaN)) throw new Error('Bad path data ' + d);
    i += ARGS[kind];
    const ox = command === kind ? 0 : x;
    const oy = command === kind ? 0 : y;
    if (kind === 'Z') {
      out.push(['Z']);
      [x, y] = start;
    } else if (kind === 'M' || kind === 'L') {
      x = ox + n[0];
      y = oy + n[1];
      out.push([kind, x, y]);
      if (kind === 'M') {
        start = [x, y];
        command = command === 'M' ? 'L' : 'l';
      }
    } else if (kind === 'H' || kind === 'V') {
      if (kind === 'H') x = ox + n[0];
      else y = oy + n[0];
      out.push(['L', x, y]);
    } else if (kind === 'C') {
      out.push(['C', ox + n[0], oy + n[1], ox + n[2], oy + n[3], ox + n[4], oy + n[5]]);
      x = ox + n[4];
      y = oy + n[5];
    } else {
      const end = [ox + n[5], oy + n[6]];
      arcToCubics(x, y, n[0], n[1], n[2], n[3], n[4], end[0], end[1]).forEach((c) => out.push(['C'].concat(c)));
      [x, y] = end;
    }
  }
  return out;
}

// `matrix` is [scaleX, scaleY, translateX, translateY].
function compose(matrix, transform) {
  let [sx, sy, tx, ty] = matrix;
  const rest = transform.replace(/(translate|scale)\(([^)]*)\)/g, (all, name, list) => {
    const [a, b] = list.trim().split(/[\s,]+/).map(Number);
    if (name === 'translate') {
      tx += sx * a;
      ty += sy * (b || 0);
    } else {
      sx *= a;
      sy *= b === undefined ? a : b;
    }
    return '';
  });
  if (rest.trim()) throw new Error('Unsupported transform ' + transform);
  return [sx, sy, tx, ty];
}

const round = (n) => String(Math.round(n * 1000) / 1000);

function parseLogo(svg) {
  const view = /viewBox="0 0 ([\d.]+) ([\d.]+)"/.exec(svg);
  if (!view) throw new Error('Logo needs a viewBox starting at 0 0');
  const color = /<svg[^>]*\sfill="#([0-9a-f]{6})"/i.exec(svg);
  if (!color) throw new Error('Logo needs a hex fill on <svg>');
  const paths = [];
  const stack = [[1, 1, 0, 0]];
  const tags = svg.match(/<[^>]+>/g);
  tags.forEach((tag) => {
    const name = /^<\/?([a-z]+)/i.exec(tag)[1];
    const transform = /\stransform="([^"]*)"/.exec(tag);
    const top = stack[stack.length - 1];
    if (tag === '</g>') stack.pop();
    else if (name === 'g') stack.push(transform ? compose(top, transform[1]) : top);
    else if (name === 'path') {
      const [sx, sy, tx, ty] = transform ? compose(top, transform[1]) : top;
      const data = parsePath(/\sd="([^"]*)"/.exec(tag)[1]).map(([command, ...n]) =>
        [command].concat(n.map((v, i) => round(i % 2 ? v * sy + ty : v * sx + tx))).join(' ')).join(' ');
      paths.push({ windingRule: /fill-rule="evenodd"/.test(tag) ? 'EVENODD' : 'NONZERO', data });
    } else if (name !== 'svg' && name !== 'title') throw new Error('Unsupported logo element ' + name);
  });
  return {
    width: Number(view[1]), height: Number(view[2]),
    color: [0, 2, 4].map((at) => parseInt(color[1].slice(at, at + 2), 16) / 255),
    paths
  };
}

const toData = ([command, ...n]) => [command].concat(n.map(round)).join(' ');

// A rounded rectangle or a circle as path commands.
function roundedRect(x, y, w, h, r) {
  if (!r) return `M${x} ${y}H${x + w}V${y + h}H${x}Z`;
  return `M${x + r} ${y}H${x + w - r}A${r} ${r} 0 0 1 ${x + w} ${y + r}V${y + h - r}` +
    `A${r} ${r} 0 0 1 ${x + w - r} ${y + h}H${x + r}A${r} ${r} 0 0 1 ${x} ${y + h - r}V${y + r}` +
    `A${r} ${r} 0 0 1 ${x + r} ${y}Z`;
}

// A Lucide icon (stroked, 24 by 24 grid) as one path data string per element. Elements the
// vendored icons do not use fail the build.
function parseIcon(svg) {
  if (!/viewBox="0 0 24 24"/.test(svg)) throw new Error('Icon needs a 24 by 24 viewBox');
  const paths = [];
  const tags = svg.replace(/<!--[\s\S]*?-->/g, '').match(/<[^>]+>/g);
  tags.forEach((tag) => {
    const name = /^<\/?([a-z]+)/i.exec(tag)[1];
    if (name === 'svg') return;
    const attr = (key, fallback) => {
      const found = new RegExp('\\s' + key + '="([^"]*)"').exec(tag);
      if (!found && fallback === undefined) throw new Error('Icon <' + name + '> needs ' + key);
      return found ? Number(found[1]) : fallback;
    };
    let d;
    if (name === 'path') d = /\sd="([^"]*)"/.exec(tag)[1];
    else if (name === 'line') d = `M${attr('x1')} ${attr('y1')}L${attr('x2')} ${attr('y2')}`;
    else if (name === 'rect') d = roundedRect(attr('x', 0), attr('y', 0), attr('width'), attr('height'), attr('rx', 0));
    else if (name === 'circle') {
      const cx = attr('cx');
      const cy = attr('cy');
      const r = attr('r');
      d = `M${cx - r} ${cy}A${r} ${r} 0 1 1 ${cx + r} ${cy}A${r} ${r} 0 1 1 ${cx - r} ${cy}Z`;
    } else throw new Error('Unsupported icon element ' + name);
    // Lucide starts some relative paths with a lowercase m, which SVG reads as absolute.
    paths.push(parsePath(d).map(toData).join(' '));
  });
  if (!paths.length) throw new Error('Icon has no paths');
  return paths;
}

module.exports = { parseLogo, parsePath, parseIcon };
