#!/usr/bin/env python3
"""Generate DataSnoop token files, palette.json and tokens.css (stdlib only).

This script is the source of the token values. Edit it, run it, then run
check_tokens.py. Do not edit the generated files by hand. With --check it writes
nothing and fails if a committed file differs from the generated one.
"""
import json
import math
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
STEPS = ["50", "100", "200", "300", "400", "500", "600", "700", "800", "900", "950"]


def oklch_hex(L, C, h):
    """OKLCH to sRGB hex, reducing chroma until the color is in gamut."""
    while True:
        a, b = C * math.cos(math.radians(h)), C * math.sin(math.radians(h))
        l_ = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3
        m_ = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3
        s_ = (L - 0.0894841775 * a - 1.2914855480 * b) ** 3
        rgb = (4.0767416621 * l_ - 3.3077115913 * m_ + 0.2309699292 * s_,
               -1.2684380046 * l_ + 2.6097574011 * m_ - 0.3413193965 * s_,
               -0.0041960863 * l_ - 0.7034186147 * m_ + 1.7076147010 * s_)
        if C <= 0 or all(-1e-4 <= v <= 1.0001 for v in rgb):
            break
        C -= 0.002
    out = []
    for v in rgb:
        v = min(1.0, max(0.0, v))
        v = 12.92 * v if v <= 0.0031308 else 1.055 * v ** (1 / 2.4) - 0.055
        out.append(round(v * 255))
    return "#%02x%02x%02x" % tuple(out)


L_STD = [.975, .945, .900, .830, .750, .660, .570, .490, .400, .320, .230]
SCALES = {
    "neutral": [oklch_hex(L, C, 255) for L, C in zip(
        [.984, .962, .922, .870, .720, .600, .500, .340, .285, .215, .175],
        [.003, .004, .006, .008, .012, .014, .014, .013, .012, .010, .008])],
    "purple": [oklch_hex(L, C, h) for L, C, h in zip(
        [.953, .915, .845, .745, .641, .565, .495, .435, .373, .300, .219],
        [.028, .050, .095, .150, .200, .215, .220, .215, .201, .140, .063],
        [306, 307, 308, 309, 310, 307, 304, 301, 298.5, 302, 312])],
    "blue": [oklch_hex(L, C, 252) for L, C in zip(L_STD, [.014, .030, .060, .095, .130, .160, .170, .150, .115, .085, .055])],
    "amber": [oklch_hex(L, C, h) for L, C, h in zip(
        [.975, .950, .910, .860, .800, .700, .590, .500, .420, .340, .250],
        [.025, .055, .095, .130, .150, .150, .130, .110, .090, .070, .045],
        [90, 90, 88, 85, 80, 70, 65, 65, 65, 65, 65])],
    "red": [oklch_hex(L, C, 27) for L, C in zip(L_STD, [.014, .032, .062, .105, .165, .200, .200, .180, .140, .100, .060])],
    "magenta": [oklch_hex(L, C, 345) for L, C in zip(L_STD, [.015, .033, .065, .110, .165, .200, .200, .175, .140, .100, .065])],
    "green": [oklch_hex(L, C, 160) for L, C in zip(L_STD, [.018, .040, .075, .120, .150, .145, .130, .110, .085, .065, .045])],
}
# Steps tuned by hand so that accent, success, warning and danger stay apart
# under simulated color-vision deficiencies (see color-vision.json).
for _scale, _step, _hex in (("purple", "50", "#f4ebff"), ("purple", "400", "#b161e5"),
                            ("purple", "800", "#530099"), ("purple", "950", "#24102f"),
                            ("green", "200", "#81ffe5"), ("green", "700", "#235430"),
                            ("amber", "700", "#8a5a18"), ("red", "700", "#880000"),
                            ("red", "800", "#720000"),
                            ("green", "800", oklch_hex(.355, .072, 158)), ("green", "900", oklch_hex(.295, .060, 160))):
    SCALES[_scale][STEPS.index(_step)] = _hex
WHITE, BLACK = "#ffffff", "#000000"


# --- DTCG helpers -----------------------------------------------------------

def color(hex_value, alpha=1):
    comps = [round(int(hex_value[i:i + 2], 16) / 255, 4) for i in (1, 3, 5)]
    value = {"colorSpace": "srgb", "components": comps, "hex": hex_value}
    if alpha != 1:
        value["alpha"] = alpha
    return {"$type": "color", "$value": value}


def dim(px, unit="px"):
    return {"$type": "dimension", "$value": {"value": px, "unit": unit}}


def tok(type_, value):
    return {"$type": type_, "$value": value}


def nest(flat):
    root = {}
    for path, token in flat.items():
        node = root
        *groups, leaf = path.split(".")
        for g in groups:
            node = node.setdefault(g, {})
        node[leaf] = token
    return root


# --- Primitives -------------------------------------------------------------

P = {}
for name, steps in SCALES.items():
    for k, hx in zip(STEPS, steps):
        P[f"color.{name}.{k}"] = color(hx)
P["color.base.white"] = color(WHITE)
P["color.base.transparent"] = color(BLACK, 0)
for pct in (8, 12, 40, 60):
    P[f"color.alpha.black-{pct}"] = color(BLACK, pct / 100)
for n, px in {"0": 0, "1": 4, "2": 8, "3": 12, "4": 16, "5": 20, "6": 24, "8": 32, "10": 40, "12": 48, "16": 64}.items():
    P[f"space.{n}"] = dim(px)
for n, px in {"none": 0, "sm": 4, "control": 6, "card": 10, "full": 999}.items():
    P[f"radius.{n}"] = dim(px)
for n, px in {"hairline": 1, "thick": 2, "indicator": 3}.items():
    P[f"border-width.{n}"] = dim(px)
for px in (8, 12, 16, 20, 24, 28, 32, 36, 40, 56, 224, 320, 480, 1440):
    P[f"size.{px}"] = dim(px)
P["font.family.sans"] = tok("fontFamily", ["Inter", "system-ui", "-apple-system", "Segoe UI", "Roboto", "sans-serif"])
P["font.family.mono"] = tok("fontFamily", ["JetBrains Mono", "ui-monospace", "SFMono-Regular", "Menlo", "Consolas", "monospace"])
P["font.family.display"] = tok("fontFamily", ["Archivo Black", "Inter", "system-ui", "sans-serif"])
for px in (12, 13, 14, 16, 18, 20, 24, 28, 36):
    P[f"font.size.{px}"] = dim(px)
for px in (16, 20, 24, 28, 32, 36, 40):
    P[f"font.line-height.{px}"] = dim(px)
for n, w in {"regular": 400, "medium": 500, "semibold": 600}.items():
    P[f"font.weight.{n}"] = tok("fontWeight", w)
P["font.tracking.none"] = dim(0)
P["font.tracking.tight"] = dim(-0.2)
for n, ms in {"instant": 0, "fast": 100, "base": 160, "slow": 1200}.items():
    P[f"duration.{n}"] = tok("duration", {"value": ms, "unit": "ms"})
P["easing.standard"] = tok("cubicBezier", [0.2, 0, 0, 1])


# Tints: soft controls on a status-colored surface, and labels of selected items.
def mix(base, top, amount):
    """Blend `top` into `base` by `amount` (0 to 1) in sRGB."""
    return "#%02x%02x%02x" % tuple(
        round(int(base[i:i + 2], 16) * (1 - amount) + int(top[i:i + 2], 16) * amount) for i in (1, 3, 5))


def step(scale, name):
    return SCALES[scale][STEPS.index(name)]


# status: (hue, dark fg step, light fg step); must match the tone() calls below.
TINTS = {"success": ("green", "200", "700"), "warning": ("amber", "300", "700"),
         "danger": ("red", "400", "700"), "info": ("blue", "300", "700"),
         "interrupted": ("amber", "300", "700")}
TINT_FILLS = (("bg", .10), ("bg-hover", .16), ("bg-active", .22))
for status, (hue, dark_step, light_step) in TINTS.items():
    for mode, fg_step, bg_step in (("dark", dark_step, "950"), ("light", light_step, "50")):
        for part, amount in TINT_FILLS:
            P[f"color.tint.{status}.{mode}-{part}"] = color(mix(step(hue, bg_step), step(hue, fg_step), amount))
    # Pale label in Dark, deeper shade in Light.
    P[f"color.tint.{status}.dark-fg"] = color(mix(step("neutral", "100"), step(hue, dark_step), .5))
    P[f"color.tint.{status}.light-fg"] = color(mix(step(hue, light_step), step("neutral", "900"), .2))
P["color.tint.accent.dark-fg"] = color(mix(step("neutral", "100"), step("purple", "400"), .5))


# --- Semantic ---------------------------------------------------------------

def ref(path):
    return "{%s}" % path


def c(path):
    return {"$type": "color", "$value": ref("color." + path)}


THEME = {
    # name: (dark, light)
    "color.bg.canvas": ("neutral.950", "neutral.50"),
    "color.bg.surface": ("neutral.900", "base.white"),
    "color.bg.subtle": ("neutral.800", "neutral.100"),
    "color.bg.hover": ("neutral.800", "neutral.100"),
    "color.bg.active": ("neutral.700", "neutral.200"),
    "color.bg.selected": ("purple.950", "purple.50"),
    "color.bg.overlay": ("neutral.900", "base.white"),
    "color.bg.scrim": ("alpha.black-60", "alpha.black-40"),
    "color.text.primary": ("neutral.100", "neutral.900"),
    "color.text.secondary": ("neutral.400", "neutral.600"),
    "color.text.disabled": ("neutral.600", "neutral.400"),
    "color.text.link": ("neutral.100", "neutral.900"),
    "color.border.default": ("neutral.800", "neutral.200"),
    "color.border.strong": ("neutral.500", "neutral.500"),
    "color.border.disabled": ("neutral.700", "neutral.300"),
    "color.action.primary.bg": ("neutral.100", "neutral.900"),
    "color.action.primary.bg-hover": ("neutral.200", "neutral.800"),
    "color.action.primary.bg-active": ("neutral.300", "neutral.700"),
    "color.action.primary.fg": ("neutral.950", "base.white"),
    "color.action.danger.bg": ("red.300", "red.700"),
    "color.action.danger.bg-hover": ("red.200", "red.800"),
    "color.action.danger.fg": ("neutral.950", "base.white"),
    "color.accent.default": ("purple.400", "purple.800"),
    "color.accent.on": ("neutral.950", "base.white"),
    "color.accent.on-selected": ("tint.accent.dark-fg", "purple.800"),
    "color.focus.ring": ("purple.400", "purple.800"),
    "color.meter.track": ("neutral.800", "neutral.200"),
    "color.meter.fill": ("neutral.400", "neutral.600"),
    "color.shadow.floating": ("alpha.black-60", "alpha.black-12"),
    "color.shadow.raised": ("alpha.black-40", "alpha.black-8"),
}


def tone(name, hue, dark_fg="300", light_fg="700"):
    THEME[f"color.{name}.fg"] = (f"{hue}.{dark_fg}", f"{hue}.{light_fg}")
    THEME[f"color.{name}.bg"] = (f"{hue}.950", f"{hue}.50")
    THEME[f"color.{name}.border"] = (f"{hue}.{dark_fg}", f"{hue}.{light_fg}")


tone("severity.debug", "neutral", "400", "600")
tone("severity.info", "blue")
tone("severity.warn", "amber")
tone("severity.error", "red", "400", "700")
# FATAL is the only solid severity: filled background with inverse text.
THEME["color.severity.fatal.fg"] = ("neutral.950", "base.white")
THEME["color.severity.fatal.bg"] = ("magenta.300", "magenta.800")
THEME["color.severity.fatal.border"] = ("magenta.300", "magenta.800")
tone("status.success", "green", "200")
tone("status.warning", "amber")
tone("status.danger", "red", "400", "700")
tone("status.info", "blue")
tone("status.stale", "neutral", "400", "600")
tone("status.interrupted", "amber")
for status in TINTS:
    for part in ("bg", "bg-hover", "bg-active", "fg"):
        THEME[f"color.tint.{status}.{part}"] = (f"tint.{status}.dark-{part}", f"tint.{status}.light-{part}")

SHARED = {}


def alias(type_, path):
    return {"$type": type_, "$value": ref(path)}


def text_style(name, family, size, line, weight, tracking="none"):
    SHARED[f"text.{name}"] = tok("typography", {
        "fontFamily": ref(f"font.family.{family}"), "fontSize": ref(f"font.size.{size}"),
        "fontWeight": ref(f"font.weight.{weight}"), "letterSpacing": ref(f"font.tracking.{tracking}"),
        "lineHeight": ref(f"font.line-height.{line}")})


text_style("page-title", "display", 36, 40, "regular")
text_style("display", "sans", 24, 32, "semibold", "tight")
text_style("title", "sans", 20, 28, "semibold", "tight")
text_style("heading", "sans", 16, 24, "semibold")
text_style("body", "sans", 14, 20, "regular")
text_style("body-strong", "sans", 14, 20, "medium")
text_style("label", "sans", 13, 16, "medium")
text_style("label-soft", "sans", 13, 16, "regular")
text_style("caption", "sans", 12, 16, "regular")
text_style("code", "mono", 13, 20, "regular")
text_style("code-small", "mono", 12, 16, "regular")
text_style("code-large", "mono", 18, 24, "regular")
text_style("metric", "mono", 24, 32, "medium")
text_style("metric-large", "mono", 28, 36, "medium")
for n, s in {"tight": "1", "control": "2", "related": "3", "group": "4", "section": "6", "region": "8"}.items():
    SHARED[f"spacing.{n}"] = alias("dimension", f"space.{s}")
SHARED["corner.tag"] = alias("dimension", "radius.sm")
SHARED["corner.control"] = alias("dimension", "radius.control")
SHARED["corner.card"] = alias("dimension", "radius.card")
SHARED["corner.round"] = alias("dimension", "radius.full")
SHARED["stroke.default"] = alias("dimension", "border-width.hairline")
SHARED["stroke.focus"] = alias("dimension", "border-width.thick")
SHARED["stroke.focus-offset"] = alias("dimension", "border-width.thick")
SHARED["stroke.indicator"] = alias("dimension", "border-width.indicator")
for n, s in {"sm": 28, "md": 32, "lg": 40, "target-min": 24}.items():
    SHARED[f"control.{n}"] = alias("dimension", f"size.{s}")
SHARED["density.compact.row"] = alias("dimension", "size.28")
SHARED["density.default.row"] = alias("dimension", "size.36")
SHARED["density.compact.cell-inline"] = alias("dimension", "space.2")
SHARED["density.default.cell-inline"] = alias("dimension", "space.3")
SHARED["layout.sidebar"] = alias("dimension", "size.224")
SHARED["layout.panel"] = alias("dimension", "size.480")
SHARED["layout.content-max"] = alias("dimension", "size.1440")
SHARED["layout.gutter"] = alias("dimension", "space.6")
SHARED["motion.hover"] = alias("duration", "duration.fast")
SHARED["motion.enter"] = alias("duration", "duration.base")
SHARED["motion.pulse"] = alias("duration", "duration.slow")
SHARED["motion.easing"] = alias("cubicBezier", "easing.standard")


def shadow(name, y, blur):
    return tok("shadow", {"color": ref(f"color.shadow.{name}"), "offsetX": {"value": 0, "unit": "px"},
                          "offsetY": {"value": y, "unit": "px"}, "blur": {"value": blur, "unit": "px"},
                          "spread": {"value": 0, "unit": "px"}})


SHARED["elevation.raised"] = shadow("raised", 1, 2)
SHARED["elevation.floating"] = shadow("floating", 8, 24)


def semantic(index):
    flat = {k: c(v[index]) for k, v in THEME.items()}
    flat.update(SHARED)
    return flat


# --- Component --------------------------------------------------------------

K = {}


def comp(prefix, **entries):
    for key, path in entries.items():
        name = f"{prefix}.{key.replace('_', '-')}"
        if path.startswith("color."):
            K[name] = alias("color", path)
        elif path.startswith("text."):
            K[name] = alias("typography", path)
        elif path.startswith("elevation."):
            K[name] = alias("shadow", path)
        else:
            K[name] = alias("dimension", path)


comp("button", height_sm="control.sm", height_md="control.md", height_lg="control.lg", padding_inline="space.3",
     gap="spacing.control", radius="corner.control", type="text.label")
comp("button.primary", bg="color.action.primary.bg", bg_hover="color.action.primary.bg-hover",
     bg_active="color.action.primary.bg-active", fg="color.action.primary.fg")
comp("button.secondary", bg="color.bg.surface", bg_hover="color.bg.hover", bg_active="color.bg.active",
     fg="color.text.primary", border="color.border.strong")
comp("button.ghost", bg="color.bg.canvas", bg_hover="color.bg.hover",
     bg_active="color.bg.active", fg="color.text.primary")
comp("button.danger", bg="color.action.danger.bg", bg_hover="color.action.danger.bg-hover", fg="color.action.danger.fg")
comp("button.disabled", bg="color.bg.subtle", fg="color.text.disabled", border="color.border.disabled")
comp("button.tinted", type="text.label-soft")
for status in TINTS:
    comp(f"button.tinted.{status}", bg=f"color.tint.{status}.bg", bg_hover=f"color.tint.{status}.bg-hover",
         bg_active=f"color.tint.{status}.bg-active", fg=f"color.tint.{status}.fg")
comp("icon-button", size_sm="control.sm", size_md="control.md", icon="size.16", radius="corner.control",
     fg="color.text.secondary", fg_hover="color.text.primary", bg_hover="color.bg.hover")
comp("input", height="control.md", padding_inline="spacing.related", radius="corner.control", bg="color.bg.surface",
     fg="color.text.primary", placeholder="color.text.secondary", border="color.border.strong",
     border_error="color.status.danger.border", message_error="color.status.danger.fg",
     bg_disabled="color.bg.subtle", fg_disabled="color.text.disabled", type="text.body")
comp("search", icon="size.16", gap="spacing.control", width="size.320")
comp("select", menu_bg="color.bg.overlay", menu_border="color.border.default", menu_radius="corner.card",
     menu_shadow="elevation.floating", option_height="control.md", option_bg_hover="color.bg.hover",
     option_bg_selected="color.bg.selected", option_fg_selected="color.accent.on-selected",
     check="color.accent.default")
comp("time-range", height="control.md", radius="corner.control", border="color.border.strong",
     segment_bg_selected="color.bg.selected", segment_fg_selected="color.accent.on-selected",
     indicator="color.accent.default", type="text.label", type_selected="text.label-soft")
comp("filter-chip", height="control.sm", radius="corner.control", bg="color.bg.subtle", fg="color.text.primary",
     label="color.text.secondary", border="color.border.default", type="text.label")
comp("slider", target="control.target-min", track_height="space.1", thumb="size.16", track="color.meter.track",
     fill="color.accent.default", thumb_bg="color.accent.default", thumb_radius="corner.round")
comp("badge", height="size.20", padding_inline="spacing.tight", gap="spacing.tight", radius="corner.tag",
     icon="size.12", type="text.code-small")
for level in ("debug", "info", "warn", "error", "fatal"):
    comp(f"badge.severity.{level}", fg=f"color.severity.{level}.fg", bg=f"color.severity.{level}.bg",
         border=f"color.severity.{level}.border")
for cls, status in {"success": "success", "redirect": "info", "client-error": "warning", "server-error": "danger",
                    "unknown": "stale"}.items():
    comp(f"badge.http.{cls}", fg=f"color.status.{status}.fg", bg=f"color.status.{status}.bg",
         border=f"color.status.{status}.border")
comp("connection", dot="size.8", gap="spacing.control", type="text.label")
for state, status in {"connected": "success", "recovering": "info", "interrupted": "interrupted",
                      "not-observed": "stale"}.items():
    comp(f"connection.{state}", fg=f"color.status.{status}.fg")
comp("table", bg="color.bg.surface", border="color.border.default", radius="corner.card",
     header_fg="color.text.secondary", header_type="text.label", cell_type="text.body",
     cell_numeric_type="text.code", row_compact="density.compact.row", row_default="density.default.row",
     cell_inline_compact="density.compact.cell-inline", cell_inline_default="density.default.cell-inline",
     row_bg_hover="color.bg.hover", row_bg_selected="color.bg.selected", row_indicator="color.accent.default")
comp("log-row", height_compact="density.compact.row", height_default="density.default.row", gap="spacing.related",
     padding_inline="spacing.related", type="text.code-small", time="color.text.secondary",
     message="color.text.primary", bg_hover="color.bg.hover", bg_expanded="color.bg.subtle",
     border="color.border.default", stripe="stroke.indicator")
comp("metric-card", bg="color.bg.surface", border="color.border.default", radius="corner.card",
     padding="spacing.group", label="color.text.secondary", value="color.text.primary", value_type="text.metric",
     meter_track="color.meter.track", meter_fill="color.meter.fill", stale="color.status.stale.fg")
comp("tabs", height="control.lg", gap="spacing.group", fg="color.text.secondary", fg_selected="color.accent.on-selected",
     type_selected="text.label-soft", bg_hover="color.bg.hover", indicator="color.accent.default",
     indicator_size="stroke.focus")
comp("nav", width="layout.sidebar", item_height="control.md", bg="color.bg.surface",
     item_bg_selected="color.bg.selected", item_fg_selected="color.accent.on-selected",
     type_selected="text.label-soft", indicator="color.accent.default", border="color.border.default")
comp("banner", padding="spacing.related", gap="spacing.related", radius="corner.card", type="text.body",
     fg="color.text.primary")
for kind in ("interrupted", "warning", "danger", "info", "stale"):
    comp(f"banner.{kind}", bg=f"color.status.{kind}.bg", border=f"color.status.{kind}.border",
         icon=f"color.status.{kind}.fg")
comp("empty-state", padding="spacing.region", gap="spacing.related", title="color.text.primary",
     body="color.text.secondary", border="color.border.default", radius="corner.card")
comp("skeleton", bg="color.bg.subtle", radius="corner.tag", line="size.12")
comp("error-state", padding="spacing.section", gap="spacing.related", radius="corner.card",
     bg="color.status.danger.bg", border="color.status.danger.border", icon="color.status.danger.fg",
     title="color.text.primary", body="color.text.secondary")
# Logo ink in the product UI follows the theme text; the logo never takes accent or status color.
comp("logo", fg="color.text.primary")
comp("focus", ring="color.focus.ring", width="stroke.focus", offset="stroke.focus-offset")
# An element that carries a status color uses it for its ring; neutral ones keep `focus.ring`.
comp("focus", ring_success="color.status.success.fg", ring_warning="color.status.warning.fg",
     ring_danger="color.status.danger.fg", ring_info="color.status.info.fg",
     ring_interrupted="color.status.interrupted.fg", ring_fatal="color.severity.fatal.border",
     ring_action_danger="color.action.danger.bg")


# --- CSS --------------------------------------------------------------------

def css_name(path):
    return "--ds-" + path.replace(".", "-")


def var(reference):
    return f"var({css_name(reference[1:-1])})"


def css_lines(flat):
    out = []
    for path, t in flat.items():
        v, kind = t["$value"], t["$type"]
        name = css_name(path)
        if isinstance(v, str):
            if kind == "typography":
                target = css_name(v[1:-1])
                for suffix in ("", "-family", "-size", "-weight", "-tracking", "-line-height"):
                    out.append(f"{name}{suffix}: var({target}{suffix});")
            else:
                out.append(f"{name}: {var(v)};")
        elif kind == "color":
            alpha = v.get("alpha", 1)
            out.append(f"{name}: {v['hex']}{'' if alpha == 1 else '%02x' % round(alpha * 255)};")
        elif kind in ("dimension", "duration"):
            out.append(f"{name}: {v['value']}{v['unit']};")
        elif kind == "fontFamily":
            out.append(f"{name}: {', '.join(chr(34) + f + chr(34) if ' ' in f else f for f in v)};")
        elif kind == "fontWeight":
            out.append(f"{name}: {v};")
        elif kind == "cubicBezier":
            out.append(f"{name}: cubic-bezier({', '.join(map(str, v))});")
        elif kind == "typography":
            out += [f"{name}-family: {var(v['fontFamily'])};", f"{name}-size: {var(v['fontSize'])};",
                    f"{name}-weight: {var(v['fontWeight'])};", f"{name}-tracking: {var(v['letterSpacing'])};",
                    f"{name}-line-height: {var(v['lineHeight'])};",
                    f"{name}: var({name}-weight) var({name}-size) / var({name}-line-height) var({name}-family);"]
        elif kind == "shadow":
            px = " ".join(f"{v[k]['value']}px" for k in ("offsetX", "offsetY", "blur", "spread"))
            out.append(f"{name}: {px} {var(v['color'])};")
    return out


def block(selector, lines, indent=""):
    return "\n".join([f"{indent}{selector} {{"] + [f"{indent}  {line}" for line in lines] + [f"{indent}}}"])


def build_css():
    dark = css_lines({k: c(v[0]) for k, v in THEME.items()})
    light = css_lines({k: c(v[1]) for k, v in THEME.items()})
    parts = [
        "/* Generated by build_tokens.py. Do not edit. Dark is the default theme. */",
        block(":root", css_lines(P)),
        block(":root,\n[data-theme=\"dark\"]", ["color-scheme: dark;"] + dark),
        block("[data-theme=\"light\"]", ["color-scheme: light;"] + light),
        "@media (prefers-color-scheme: light) {\n"
        + block(":root:not([data-theme=\"dark\"])", ["color-scheme: light;"] + light, "  ") + "\n}",
        "/* Redeclared on themed subtrees so that nested themes resolve. */",
        block(":root,\n[data-theme]", css_lines(SHARED) + css_lines(K)),
        "@media (prefers-reduced-motion: reduce) {\n"
        + block(":root,\n  [data-theme]", ["--ds-motion-hover: 0ms;", "--ds-motion-enter: 0ms;",
                                           "--ds-motion-pulse: 0ms;"], "  ") + "\n}",
    ]
    return "\n\n".join(parts) + "\n"


# --- palette.json for the brand-identity color export -----------------------

ROLES = {
    "background": "color.bg.canvas", "surface": "color.bg.surface", "surfaceAlt": "color.bg.subtle",
    "border": "color.border.default", "text": "color.text.primary", "textMuted": "color.text.secondary",
    "primary": "color.action.primary.bg", "onPrimary": "color.action.primary.fg",
    "accent": "color.accent.default", "onAccent": "color.accent.on", "link": "color.text.link",
    "focus": "color.focus.ring", "success": "color.status.success.fg", "warning": "color.status.warning.fg",
    "danger": "color.status.danger.fg", "info": "color.status.info.fg",
}


def build_palette():
    scales = {n: {"steps": dict(zip(STEPS, s))} for n, s in SCALES.items()}
    # The palette contract requires a "primary" (brand) scale: the purple scale.
    scales["primary"] = {"anchor": "800", "steps": dict(zip(STEPS, SCALES["purple"]))}
    modes = {}
    for mode, i in (("light", 1), ("dark", 0)):
        modes[mode] = {role: P["color." + THEME[path][i]]["$value"]["hex"] for role, path in ROLES.items()}
    return {
        "schema": "brand-identity/palette@1",
        "name": "DataSnoop",
        "direction": "Neutral investigation surfaces, a restrained deep purple accent, separate status hues.",
        "brand": [{"id": "brand-1", "name": "Candy Purple", "hex": SCALES["purple"][8], "source": "chosen",
                   "locked": False, "usage": "focus, selection, current location; never a status"}],
        "scales": scales,
        "modes": modes,
    }


CHECK = "--check" in sys.argv[1:]
drifted = []


def write(name, data):
    text = data if isinstance(data, str) else json.dumps(data, indent=2) + "\n"
    path = HERE / name
    if not CHECK:
        path.write_text(text, encoding="utf-8", newline="\n")
    elif not path.exists() or path.read_bytes() != text.encode("utf-8"):
        drifted.append(name)


if __name__ == "__main__":
    write("primitives.tokens.json", nest(P))
    write("semantic.dark.tokens.json", nest(semantic(0)))
    write("semantic.light.tokens.json", nest(semantic(1)))
    write("component.tokens.json", nest(K))
    write("tokens.css", build_css())
    write("palette.json", build_palette())
    if drifted:
        sys.exit("differs from build_tokens.py output: " + ", ".join(drifted)
                 + ". Edit build_tokens.py and run it; do not edit generated files.")
    print(f"primitive={len(P)} semantic={len(THEME) + len(SHARED)} (color={len(THEME)}) component={len(K)}")
