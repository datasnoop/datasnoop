#!/usr/bin/env python3
"""Verify the DataSnoop design tokens (stdlib only). Exits non-zero on failure.

Usage: python3 design/tokens/check_tokens.py [-v]
"""
import json
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
DESIGN = HERE.parent.parent / "DESIGN.md"
THEMES = ("dark", "light")
REF = re.compile(r"^\{([^{}]+)\}$")
errors = []


def fail(message):
    errors.append(message)


def load(name):
    return json.loads((HERE / name).read_text(encoding="utf-8"))


def flatten(node, prefix=()):
    out = {}
    for key, child in node.items():
        if key.startswith("$"):
            continue
        if not isinstance(child, dict):
            fail(f"{'.'.join(prefix + (key,))}: not a token or group")
        elif "$value" in child:
            if "$type" not in child:
                fail(f"{'.'.join(prefix + (key,))}: missing $type")
            out[".".join(prefix + (key,))] = child
        else:
            out.update(flatten(child, prefix + (key,)))
    return out


def resolve(value, tokens, seen=()):
    """Replace every {alias}, including those inside composite values."""
    if isinstance(value, str):
        match = REF.match(value)
        if not match:
            return value
        path = match.group(1)
        if path in seen:
            fail("reference cycle: " + " -> ".join(seen + (path,)))
            return None
        if path not in tokens:
            fail(f"unresolved reference {{{path}}}" + (f" in {seen[-1]}" if seen else ""))
            return None
        return resolve(tokens[path]["$value"], tokens, seen + (path,))
    if isinstance(value, dict):
        return {k: resolve(v, tokens, seen) for k, v in value.items()}
    if isinstance(value, list):
        return [resolve(v, tokens, seen) for v in value]
    return value


primitives = flatten(load("primitives.tokens.json"))
semantic = {t: flatten(load(f"semantic.{t}.tokens.json")) for t in THEMES}
component = flatten(load("component.tokens.json"))
merged = {t: {**primitives, **semantic[t], **component} for t in THEMES}
if set(primitives) & (set(semantic["dark"]) | set(component)) or set(semantic["dark"]) & set(component):
    fail("token names collide across layers")

# Theme parity.
for name in sorted(set(semantic["dark"]) ^ set(semantic["light"])):
    fail(f"theme parity: {name} exists in only one theme")
for name in set(semantic["dark"]) & set(semantic["light"]):
    d, l = semantic["dark"][name], semantic["light"][name]
    if d["$type"] != l["$type"]:
        fail(f"theme parity: {name} has different types")
    if d["$type"] != "color" and d["$value"] != l["$value"]:
        fail(f"theme parity: non-color token {name} differs between themes")

# References, cycles and types.
for theme, tokens in merged.items():
    for name, token in tokens.items():
        resolve(token["$value"], tokens, (name,))
        match = isinstance(token["$value"], str) and REF.match(token["$value"])
        if match and match.group(1) in tokens and tokens[match.group(1)]["$type"] != token["$type"]:
            fail(f"{name}: type {token['$type']} aliases a {tokens[match.group(1)]['$type']}")

# Layer purity.
for theme in THEMES:
    for name, token in semantic[theme].items():
        value = token["$value"]
        if isinstance(value, str):
            refs = [value]
        elif token["$type"] == "typography":
            refs = list(value.values())
        elif token["$type"] == "shadow":
            refs = [value["color"]]
        else:
            refs = [value]
        for r in refs:
            match = isinstance(r, str) and REF.match(r)
            # A shadow composite may take its color from a semantic color token,
            # which itself must reference a primitive.
            allowed = semantic[theme] if token["$type"] == "shadow" else primitives
            if not match or match.group(1) not in allowed:
                fail(f"semantic {theme} {name}: must reference a primitive, got {r!r}")
for name, token in component.items():
    match = isinstance(token["$value"], str) and REF.match(token["$value"])
    if not match:
        fail(f"component {name}: raw value {token['$value']!r}")
    elif token["$type"] == "color" and match.group(1) not in semantic["dark"]:
        fail(f"component {name}: color must reference a semantic token")
    elif match.group(1) not in semantic["dark"] and match.group(1) not in primitives:
        fail(f"component {name}: must reference a semantic token or scale primitive")


# Colors and contrast.
def rgba(theme, name):
    value = resolve("{%s}" % name, merged[theme])
    if not isinstance(value, dict):
        return None
    return value["hex"], value.get("alpha", 1)


def luminance(hex_value):
    channels = [int(hex_value[i:i + 2], 16) / 255 for i in (1, 3, 5)]
    lin = [v / 12.92 if v <= 0.04045 else ((v + 0.055) / 1.055) ** 2.4 for v in channels]
    return 0.2126 * lin[0] + 0.7152 * lin[1] + 0.0722 * lin[2]


def ratio(a, b):
    hi, lo = sorted((luminance(a), luminance(b)), reverse=True)
    return (hi + 0.05) / (lo + 0.05)


def names(prefix, keys):
    return [f"color.{prefix}.{k}" for k in keys.split()]


SURFACES = names("bg", "canvas surface subtle hover active selected overlay")
BASE = names("bg", "canvas surface subtle hover selected")
SEVERITIES = "debug info warn error fatal".split()
STATUSES = "success warning danger info stale interrupted".split()
TEXT, UI = 4.5, 3.0
PAIRS = []


def pairs(foregrounds, backgrounds, minimum):
    PAIRS.extend((f, b, minimum) for f in foregrounds for b in backgrounds)


pairs(names("text", "primary secondary link"), SURFACES, TEXT)
pairs(["color.action.primary.fg"], names("action.primary", "bg bg-hover bg-active"), TEXT)
pairs(["color.action.danger.fg"], names("action.danger", "bg bg-hover"), TEXT)
pairs(["color.accent.on"], ["color.accent.default"], TEXT)
for s in SEVERITIES:
    pairs([f"color.severity.{s}.fg"], [f"color.severity.{s}.bg"], TEXT)
    if s != "fatal":
        pairs([f"color.severity.{s}.fg"], BASE, TEXT)
        pairs([f"color.severity.{s}.border"], BASE, UI)
pairs(["color.severity.fatal.bg", "color.severity.fatal.border"], BASE, UI)
for s in STATUSES:
    pairs([f"color.status.{s}.fg"], [f"color.status.{s}.bg"] + BASE, TEXT)
    pairs(names("text", "primary secondary"), [f"color.status.{s}.bg"], TEXT)
    pairs([f"color.status.{s}.border"], BASE, UI)
    pairs(["color.focus.ring"], [f"color.status.{s}.bg"], UI)
pairs(["color.border.strong"], names("bg", "canvas surface overlay"), UI)
pairs(["color.focus.ring", "color.accent.default"], SURFACES, UI)
pairs(["color.accent.default", "color.meter.fill"], ["color.meter.track"], UI)
for s in "success warning danger info interrupted".split():
    pairs([f"color.tint.{s}.fg"], names(f"tint.{s}", "bg bg-hover bg-active"), TEXT)
    pairs([f"color.status.{s}.fg"], SURFACES + [f"color.status.{s}.bg"], UI)
pairs(["color.severity.fatal.border", "color.action.danger.bg"], SURFACES, UI)
pairs(["color.accent.on-selected"], names("bg", "canvas surface hover selected"), TEXT)
# Exempt by WCAG 2.2 and not checked: color.text.disabled, color.border.disabled,
# and color.border.default (decorative divider; never the only cue).

results = []
for theme in THEMES:
    for fg, bg, minimum in PAIRS:
        f, b = rgba(theme, fg), rgba(theme, bg)
        if f is None or b is None:
            continue
        if f[1] != 1 or b[1] != 1:
            fail(f"contrast {theme}: {fg} on {bg} uses a translucent color")
            continue
        r = ratio(f[0], b[0])
        results.append((r / minimum, r, minimum, theme, fg, bg))
        if r < minimum:
            fail(f"contrast {theme}: {fg} on {bg} is {r:.2f}:1, needs {minimum}:1")


# tokens.css consistency.
def css_blocks(text):
    text = re.sub(r"/\*.*?\*/", "", text, flags=re.S)
    blocks, stack, buffer = [], [], ""
    for char in text:
        if char == "{":
            stack.append(" ".join(buffer.split()))
            buffer = ""
        elif char == "}":
            if buffer.strip():
                decls = dict(d.strip().split(":", 1) for d in buffer.split(";") if ":" in d)
                blocks.append((tuple(stack), {k.strip(): v.strip() for k, v in decls.items()}))
            stack.pop()
            buffer = ""
        else:
            buffer += char
    return blocks


def css_value(token_type, value):
    if token_type == "color":
        alpha = value.get("alpha", 1)
        return value["hex"] + ("" if alpha == 1 else "%02x" % round(alpha * 255))
    if token_type in ("dimension", "duration"):
        return f"{value['value']}{value['unit']}"
    if token_type == "fontFamily":
        return ", ".join(f'"{f}"' if " " in f else f for f in value)
    if token_type == "cubicBezier":
        return f"cubic-bezier({', '.join(map(str, value))})"
    return str(value)


def css_expand(text, env, depth=0):
    if depth > 20:
        return "<cycle>"
    return re.sub(r"var\((--[\w-]+)\)",
                  lambda m: css_expand(env[m.group(1)], env, depth + 1) if m.group(1) in env else "<missing>", text)


blocks = css_blocks((HERE / "tokens.css").read_text(encoding="utf-8"))
select = {sel: decls for sel, decls in blocks}
root = select.get((":root",), {})
shared = select.get((":root, [data-theme]",), {})
themed = {
    "dark": [select.get((':root, [data-theme="dark"]',))],
    "light": [select.get(('[data-theme="light"]',)),
              select.get(("@media (prefers-color-scheme: light)", ':root:not([data-theme="dark"])'))],
}
for theme, variants in themed.items():
    for decls in variants:
        if decls is None:
            fail(f"tokens.css: missing {theme} block")
            continue
        env = {**root, **decls, **shared}
        expected = {}
        for name, token in merged[theme].items():
            css = "--ds-" + name.replace(".", "-")
            value = resolve(token["$value"], merged[theme])
            if value is None:
                continue
            if token["$type"] == "typography":
                for suffix, key in (("family", "fontFamily"), ("size", "fontSize"), ("weight", "fontWeight"),
                                    ("tracking", "letterSpacing"), ("line-height", "lineHeight")):
                    kind = {"family": "fontFamily", "weight": "fontWeight"}.get(suffix, "dimension")
                    expected[f"{css}-{suffix}"] = css_value(kind, value[key])
                expected[css] = (f"{expected[css + '-weight']} {expected[css + '-size']} / "
                                 f"{expected[css + '-line-height']} {expected[css + '-family']}")
            elif token["$type"] == "shadow":
                px = " ".join(f"{value[k]['value']}px" for k in ("offsetX", "offsetY", "blur", "spread"))
                expected[css] = f"{px} {css_value('color', value['color'])}"
            else:
                expected[css] = css_value(token["$type"], value)
        for css, want in expected.items():
            got = css_expand(env[css], env) if css in env else None
            if got != want:
                fail(f"tokens.css {theme}: {css} is {got!r}, expected {want!r}")
        for css in sorted(set(env) - set(expected) - {"color-scheme"}):
            fail(f"tokens.css {theme}: {css} has no token")

# Color export (brand-identity export_tokens.py) agreement.
ROLES = {
    "background": "color.bg.canvas", "surface": "color.bg.surface", "surface-alt": "color.bg.subtle",
    "border": "color.border.default", "text": "color.text.primary", "text-muted": "color.text.secondary",
    "primary": "color.action.primary.bg", "on-primary": "color.action.primary.fg",
    "accent": "color.accent.default", "on-accent": "color.accent.on", "link": "color.text.link",
    "focus": "color.focus.ring", "success": "color.status.success.fg", "warning": "color.status.warning.fg",
    "danger": "color.status.danger.fg", "info": "color.status.info.fg",
}
for theme in THEMES:
    export = flatten(load(f"tokens.{theme}.tokens.json"))
    for role, name in ROLES.items():
        token = export.get(f"role.{role}")
        value = token and resolve(token["$value"], export)
        if not value or value["hex"] != rgba(theme, name)[0]:
            fail(f"export {theme}: role.{role} differs from {name}")
    for name, token in export.items():
        if name.startswith("color.") and not name.startswith("color.brand."):
            own = name.replace("color.primary.", "color.purple.")
            if own not in primitives or primitives[own]["$value"]["hex"] != token["$value"]["hex"]:
                fail(f"export {theme}: {name} differs from primitive {own}")

# DESIGN.md: cited hex values and custom properties must exist.
if DESIGN.exists():
    doc = DESIGN.read_text(encoding="utf-8")
    known_hex = {t["$value"]["hex"] for t in primitives.values() if t["$type"] == "color"}
    for hex_value in set(re.findall(r"#[0-9a-fA-F]{6}\b", doc)):
        if hex_value.lower() not in known_hex:
            fail(f"DESIGN.md: {hex_value} is not a primitive color")
    declared = {css for _, decls in blocks for css in decls}
    for css in set(re.findall(r"--ds-[a-z0-9-]*[a-z0-9]", doc)):
        if css not in declared:
            fail(f"DESIGN.md: {css} is not declared in tokens.css")
    # Color table rows: | `color.x` | `#dark` | `#light` |
    for name, dark, light in re.findall(r"\| `(color\.[a-z0-9.-]+)` \| `(#\w{6})` \| `(#\w{6})` \|", doc):
        for theme, cited in (("dark", dark), ("light", light)):
            found = rgba(theme, name)
            if not found or found[0] != cited:
                fail(f"DESIGN.md: {name} {theme} cites {cited}, token is {found and found[0]}")

if "-v" in sys.argv:
    for _, r, minimum, theme, fg, bg in sorted(results)[:20]:
        print(f"{theme:5} {r:5.2f}:1 (min {minimum}) {fg} on {bg}")
for message in errors[:60]:
    print("FAIL", message)
print(f"tokens: primitive={len(primitives)} semantic={len(semantic['dark'])} component={len(component)}; "
      f"contrast pairs={len(results)}; errors={len(errors)}")
sys.exit(1 if errors else 0)
