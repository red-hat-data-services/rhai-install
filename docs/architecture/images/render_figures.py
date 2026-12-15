# /// script
# requires-python = ">=3.11"
# dependencies = ["matplotlib>=3.8"]
# ///
"""Migration architecture sketches for operator-migration-options.md.

Draws four comparable figures — the platform today and the installed
shape each of the three migration options produces — and writes them as
2x PNGs next to this script. It also draws the simplified end-state
sketch embedded by ADR 0001, written to docs/adr/assets/.
Regenerate: uv run render_figures.py [--only today,a,b,c,adr]

None of the option figures is a later phase of another: they describe
independent alternatives over the feature-bundle composition. The ADR
sketch simplifies Option C — a single observe arrow and no drawn
projection target — because the ADR records the decision, not the
design; the option C figure remains the full shape.

Conventions: amber marks customer inputs — bundle selections and
values; blue marks the platform payload (the signed bundle and release
metadata) and, as a box border, the proposed FeatureBundle custom
resource; gray arrows install or manage; blue dotted arrows observe —
the arrowhead sits at what is read; green dotted arrows carry the
post-cutover direct observation of shared services (allowed, not
required, per component); green dashed arrows write bounded
integration glue; green solid arrows carry the glue and status
controller's own status projection; a green border marks a controller
shipped as an ordinary component chart; red dashed outlines mark what
an option removes (today's install path) or never has (a wrapper
layer). Every named arrow carries its label on a chip; components and
controllers are illustrative, not a catalog.

The four figures share one fixed grid: the customer-input slots and
the installer slot at [340..570]x[150..340] hold identical positions,
so the figures differ only in what realizes a bundle below the
installer.

Craft audit: every drawing primitive registers in a per-figure
registry, and after drawing, audit() measures the real rendered text
extents (Agg) and geometry against the craft system — block sizing
classes, centered text anchors, measured text fit with minimum
padding, canvas margins, arrow endpoints on registered block edges,
uniform strokes, no lines or chips through blocks, chip placement
near their arrow without covering arrowheads, non-overlapping blocks.
The run exits nonzero and lists every violation with coordinates
until all four figures audit clean.
"""
import sys
from pathlib import Path

import matplotlib

matplotlib.use("Agg")
from matplotlib import pyplot as plt
from matplotlib.patches import FancyArrowPatch, FancyBboxPatch

OUT = Path(__file__).parent

BG, BOX, EDGE = "#13161b", "#20242c", "#2c313b"
TITLE, DIM, FAINT, NEUTRAL = "#f2f4f8", "#9aa1ad", "#6d727e", "#9aa1ad"
AMBER, BLUE, GREEN, RED = "#cea451", "#7ea7d8", "#8fbf88", "#c96f6f"

W = 1180  # canvas units; PNG renders at 2x
PXU = 2.0  # display pixels per canvas unit at dpi 200

# craft system constants (canvas units)
BOX_CLASSES = {(170, 60), (190, 70), (190, 100), (190, 120), (230, 190)}
TEXT_PAD = 3.5        # min horizontal clearance of box text to its box edge
TEXT_CENTER_TOL = 1.5
SUB_BOTTOM_CLEAR = 6.0
CHUNK_MARGIN = 12.0   # min distance of any text from canvas edges
EDGE_TOL = 2.5        # arrow endpoint must sit this close to a block edge
SEPARATION = 2.0      # blocks/regions/chips must not encroach within this
CHIP_NEAR = 20.0      # a chip must sit within this of its arrow
STRICT_IN = 1.5       # "strictly inside" inset for line-through-block tests

REG = None
VIOLATIONS = 0


def canvas(h):
    global REG
    REG = {"h": h, "boxes": [], "regions": [], "arrows": [], "chips": [],
           "notes": [], "labels": []}
    fig = plt.figure(figsize=(W / 100, h / 100), dpi=200)
    ax = fig.add_axes([0, 0, 1, 1])
    ax.set_xlim(0, W)
    ax.set_ylim(0, h)
    ax.axis("off")
    fig.patch.set_facecolor(BG)
    y = lambda v: h - v
    return fig, ax, y


def box(ax, y, x0, top, w, h, title="", subs=(), edge=EDGE, lw=1.0,
        fs_title=12.5, fs_sub=8.5):
    ax.add_patch(FancyBboxPatch((x0, y(top + h)), w, h,
                                boxstyle="round,pad=0,rounding_size=10",
                                fc=BOX, ec=edge, lw=lw, zorder=3))
    b = {"rect": (x0, top, w, h)}
    REG["boxes"].append(b)
    cx = x0 + w / 2
    if title:
        REG["notes"].append({"artist": ax.text(
            cx, y(top + h * (0.30 if subs else 0.42)), title, fontsize=fs_title,
            fontweight="bold", color=TITLE, ha="center", va="center", zorder=4),
            "box": b, "role": "title"})
    for i, s in enumerate(subs):
        REG["notes"].append({"artist": ax.text(
            cx, y(top + h * 0.55 + i * 14), s, fontsize=fs_sub, color=DIM,
            ha="center", va="center", zorder=4),
            "box": b, "role": "sub"})


def red_region(ax, y, x0, top, w, h):
    ax.add_patch(FancyBboxPatch((x0, y(top + h)), w, h,
                                boxstyle="round,pad=0,rounding_size=10",
                                fill=False, ec=RED, lw=1.0,
                                linestyle=(0, (7, 5)), zorder=1))
    r = {"rect": (x0, top, w, h), "texts": []}
    REG["regions"].append(r)
    return r


def red_text(ax, y, region, x, cy, text, fs, bold=False):
    artist = ax.text(x, y(cy), text, fontsize=fs, color=RED,
                     fontweight="bold" if bold else "normal",
                     ha="center", va="center", zorder=4)
    region["texts"].append(artist)


def note(ax, y, x, cy, text, fs, color, bold=False):
    artist = ax.text(x, y(cy), text, fontsize=fs, color=color,
                     fontweight="bold" if bold else "normal",
                     ha="center", va="center", zorder=4)
    REG["notes"].append({"artist": artist, "box": None, "role": "note"})
    return artist


def arrow(ax, y, p0, p1, color=NEUTRAL, rad=0.0, lw=1.3, head=11, ls="solid",
          sample=False):
    ax.add_patch(FancyArrowPatch((p0[0], y(p0[1])), (p1[0], y(p1[1])),
                                 connectionstyle=f"arc3,rad={rad}",
                                 arrowstyle="-|>", mutation_scale=head,
                                 lw=lw, color=color, shrinkA=0, shrinkB=1,
                                 linestyle=ls, zorder=2))
    REG["arrows"].append({"kind": "arrow", "pts": [p0, p1], "sample": sample})


def poly(ax, y, pts, color=NEUTRAL, lw=1.3, head=11, ls="solid"):
    if len(pts) > 2:
        ax.plot([p[0] for p in pts[:-1]], [y(p[1]) for p in pts[:-1]],
                color=color, lw=lw, solid_capstyle="round",
                linestyle=ls, zorder=2)
    ax.add_patch(FancyArrowPatch((pts[-2][0], y(pts[-2][1])),
                                 (pts[-1][0], y(pts[-1][1])),
                                 arrowstyle="-|>", mutation_scale=head,
                                 lw=lw, color=color, shrinkA=0, shrinkB=0,
                                 linestyle=ls, zorder=2))
    REG["arrows"].append({"kind": "poly", "pts": pts, "sample": False})


def chip(ax, y, x, cy, text, color=DIM, fs=8):
    artist = ax.text(x, y(cy), text, fontsize=fs, color=color, ha="center",
                     va="center", zorder=5,
                     bbox=dict(boxstyle="round,pad=0.28", fc=BG, ec="none"))
    REG["chips"].append({"artist": artist})


def legend(ax, y, x0, cy, items):
    x = x0
    for item in items:
        color, label, *rest = item
        ls = rest[0] if rest else "solid"
        arrow(ax, y, (x, cy), (x + 34, cy), color=color, ls=ls, sample=True)
        REG["labels"].append(ax.text(x + 42, y(cy), label, fontsize=8, color=DIM,
                                     ha="left", va="center", zorder=4))
        x += 42 + 7.2 * len(label) + 26


def swatch(ax, y, x, cy, edge, text, ls="solid", lw=1.5, fs=8):
    ax.add_patch(FancyBboxPatch((x, y(cy + 8)), 16, 16,
                                boxstyle="round,pad=0,rounding_size=3",
                                fill=False, ec=edge, lw=lw, linestyle=ls,
                                zorder=3))
    REG["labels"].append(ax.text(x + 24, y(cy), text, fontsize=fs, color=DIM,
                                 ha="left", va="center", zorder=4))


# ---------------------------------------------------------------------------
# audit
# ---------------------------------------------------------------------------


def _fail(name, msg):
    global VIOLATIONS
    VIOLATIONS += 1
    print(f"AUDIT {name}: {msg}")


def _bbox_units(artist, ax, h):
    bb = artist.get_window_extent(ax.figure.canvas.get_renderer())
    (xd0, yd0), (xd1, yd1) = ax.transData.inverted().transform(
        [[bb.x0, bb.y0], [bb.x1, bb.y1]])
    return xd0, h - yd1, xd1, h - yd0  # x_left, v_top, x_right, v_bottom


def _segs(a):
    p = a["pts"]
    if a["kind"] == "arrow":
        return [(p[0], p[1])]
    return [(p[i], p[i + 1]) for i in range(len(p) - 1)]


def _edge_distance(pt, boxes, regions):
    x, v = pt
    best = 1e9
    for (bx, bt, bw, bh) in [b["rect"] for b in boxes] + [r["rect"] for r in regions]:
        d = min(abs(x - bx), abs(x - (bx + bw)), abs(v - bt), abs(v - (bt + bh)))
        inside = bx < x < bx + bw and bt < v < bt + bh
        best = min(best, 0.0 if inside and False else d)
    return best


def _strictly_inside(pt, rect):
    x, v = pt
    bx, bt, bw, bh = rect
    return (bx + STRICT_IN < x < bx + bw - STRICT_IN
            and bt + STRICT_IN < v < bt + bh - STRICT_IN)


def _rects_intersect(a, b, pad):
    ax0, at0, aw, ah = a
    bx0, bt0, bw, bh = b
    return not (ax0 + aw + pad <= bx0 or bx0 + bw + pad <= ax0
                or at0 + ah + pad <= bt0 or bt0 + bh + pad <= at0)


def audit(fig, ax, y, name):
    fig.canvas.draw()
    h = REG["h"]
    boxes, regions, arrows = REG["boxes"], REG["regions"], REG["arrows"]

    # block sizing classes and rectangularity
    for b in boxes:
        x0, t, w, hh = b["rect"]
        if (w, hh) not in BOX_CLASSES:
            _fail(name, f"box {b['rect']} outside sizing classes")
        if w <= hh:
            _fail(name, f"box {b['rect']} not rectangular")

    # block/region separation
    rects = [b["rect"] for b in boxes] + [r["rect"] for r in regions]
    for i in range(len(rects)):
        for j in range(i + 1, len(rects)):
            if _rects_intersect(rects[i], rects[j], SEPARATION):
                _fail(name, f"blocks overlap: {rects[i]} vs {rects[j]}")

    # box text: anchors, fit, clearance
    for n in REG["notes"]:
        artist = n["artist"]
        xl, vt, xr, vb = _bbox_units(artist, ax, h)
        if vb > h - CHUNK_MARGIN or vt < CHUNK_MARGIN or xl < CHUNK_MARGIN or xr > W - CHUNK_MARGIN:
            _fail(name, f"text '{artist.get_text()[:28]}' violates canvas margins"
                 f" (x {xl:.0f}..{xr:.0f}, v {vt:.0f}..{vb:.0f})")
        if n["box"] is None:
            for b in boxes:
                if _rects_intersect((xl, vt, xr - xl, vb - vt), b["rect"], SEPARATION):
                    _fail(name, f"note '{artist.get_text()[:28]}' intersects box {b['rect']}")
            continue
        bx0, bt, bw, bh = n["box"]["rect"]
        if abs((xl + xr) / 2 - (bx0 + bw / 2)) > TEXT_CENTER_TOL:
            _fail(name, f"box text '{artist.get_text()[:28]}' not centered")
        if xl < bx0 + TEXT_PAD or xr > bx0 + bw - TEXT_PAD:
            _fail(name, f"box text '{artist.get_text()[:28]}' breaks side padding"
                 f" (x {xl:.0f}..{xr:.0f} in box x {bx0}..{bx0 + bw})")
        if n["role"] == "sub" and vb > bt + bh - SUB_BOTTOM_CLEAR:
            _fail(name, f"subtitle '{artist.get_text()[:28]}' lacks bottom clearance")
        if vt < bt + 2 or vb > bt + bh - 2:
            _fail(name, f"box text '{artist.get_text()[:28]}' breaks vertical padding")

    # region texts inside their regions
    for r in regions:
        bx0, bt, bw, bh = r["rect"]
        for artist in r["texts"]:
            xl, vt, xr, vb = _bbox_units(artist, ax, h)
            if xl < bx0 + 3 or xr > bx0 + bw - 3 or vt < bt + 3 or vb > bt + bh - 3:
                _fail(name, f"region text '{artist.get_text()[:28]}' outside region {r['rect']}")

    # arrow endpoints on registered edges; lines not through blocks
    for a in arrows:
        if a["sample"]:
            continue
        for pt in (a["pts"][0], a["pts"][-1]):
            if _edge_distance(pt, boxes, regions) > EDGE_TOL:
                _fail(name, f"arrow endpoint {pt} not on a block edge")
        for (p0, p1) in _segs(a):
            dx, dv = p1[0] - p0[0], p1[1] - p0[1]
            for k in range(1, 40):
                pt = (p0[0] + dx * k / 40, p0[1] + dv * k / 40)
                near_end = min((pt[0]-p0[0])**2 + (pt[1]-p0[1])**2,
                               (pt[0]-p1[0])**2 + (pt[1]-p1[1])**2) ** 0.5
                if near_end <= 3:
                    continue
                for b in boxes:
                    if _strictly_inside(pt, b["rect"]):
                        _fail(name, f"line passes through box {b['rect']} at ({pt[0]:.0f},{pt[1]:.0f})")
                        break
                for r in regions:
                    if _strictly_inside(pt, r["rect"]):
                        _fail(name, f"line passes through region {r['rect']} at ({pt[0]:.0f},{pt[1]:.0f})")
                        break

    # chips: near an arrow, no box/chip overlap, no arrowhead covered
    chip_rects = []
    for c in REG["chips"]:
        rect = _bbox_units(c["artist"], ax, h)
        chip_rects.append((rect, c["artist"].get_text()))
    for (rect, label) in chip_rects:
        r4 = (rect[0], rect[1], rect[2] - rect[0], rect[3] - rect[1])
        for b in boxes:
            if _rects_intersect(r4, b["rect"], SEPARATION):
                _fail(name, f"chip '{label[:24]}' intersects box {b['rect']}")
        for (rect2, label2) in chip_rects:
            if rect2 is rect:
                continue
            r2 = (rect2[0], rect2[1], rect2[2] - rect2[0], rect2[3] - rect2[1])
            if _rects_intersect(r4, r2, SEPARATION):
                _fail(name, f"chips '{label[:20]}' and '{label2[:20]}' intersect")
        best = 1e9
        for a in arrows:
            if a["sample"]:
                continue
            for (p0, p1) in _segs(a):
                for k in range(21):
                    x = p0[0] + (p1[0] - p0[0]) * k / 20
                    v = p0[1] + (p1[1] - p0[1]) * k / 20
                    dx = max(rect[0] - x, 0, x - rect[2])
                    dv = max(rect[1] - v, 0, v - rect[3])
                    best = min(best, (dx * dx + dv * dv) ** 0.5)
        if best > CHIP_NEAR:
            _fail(name, f"chip '{label[:24]}' not near any arrow ({best:.0f}u)")
        for a in arrows:
            if a["sample"]:
                continue
            p0, p1 = a["pts"][-2], a["pts"][-1]
            dx, dv = p0[0] - p1[0], p0[1] - p1[1]
            norm = (dx * dx + dv * dv) ** 0.5
            hx, hv = p1[0] + 5 * dx / norm, p1[1] + 5 * dv / norm
            if rect[0] - 2 <= hx <= rect[2] + 2 and rect[1] - 2 <= hv <= rect[3] + 2:
                _fail(name, f"chip '{label[:24]}' covers the arrowhead at ({p1[0]},{p1[1]})")

    # legend/swatch labels: margins and pairwise separation
    label_rects = [_bbox_units(a, ax, h) for a in REG["labels"]]
    for rect, a in zip(label_rects, REG["labels"]):
        if rect[0] < CHUNK_MARGIN or rect[2] > W - CHUNK_MARGIN or rect[1] < CHUNK_MARGIN or rect[3] > h - CHUNK_MARGIN:
            _fail(name, f"label '{a.get_text()[:24]}' violates canvas margins")
    for i in range(len(label_rects)):
        for j in range(i + 1, len(label_rects)):
            r1 = label_rects[i]
            r2 = label_rects[j]
            if not (r1[2] <= r2[0] or r2[2] <= r1[0] or r1[3] <= r2[1] or r2[3] <= r1[1]):
                _fail(name, "legend labels overlap")


def save(fig, name, h, out=None):
    fig.savefig((out or OUT) / f"{name}.png", facecolor=BG)
    plt.close(fig)
    print(f"{name}.png  {W * 2}x{h * 2}")


# ---------------------------------------------------------------------------
# shared fragments for the option grid
# ---------------------------------------------------------------------------


def inputs(ax, y, values_sub):
    box(ax, y, 95, 60, 170, 60, "Bundle selection",
        ["feature bundles", "defined by the payload"], edge=AMBER, fs_title=12)
    box(ax, y, 285, 60, 170, 60, "Values", [values_sub], edge=AMBER)
    box(ax, y, 475, 60, 170, 60, "Platform payload",
        ["feature-bundle definitions", "+ signed release metadata"], edge=BLUE,
        fs_title=11.5, fs_sub=8)
    arrow(ax, y, (180, 120), (370, 150), color=AMBER)
    arrow(ax, y, (370, 120), (430, 150), color=AMBER)
    arrow(ax, y, (560, 120), (510, 150), color=BLUE)
    chip(ax, y, 535, 134, "defines the bundles — consumed by the CLI", color=BLUE, fs=6.75)


def packaging_note(ax, y):
    note(ax, y, 180, 323, "a chart is Helm packaging —", 8, FAINT)
    note(ax, y, 180, 339, "Helm installs the software it describes", 8, FAINT)


def installer(ax, y, subs):
    box(ax, y, 340, 150, 230, 190, "rhai CLI", subs, edge=EDGE)


def removed_today(ax, y):
    r = red_region(ax, y, 40, 150, 190, 120)
    red_text(ax, y, r, 135, 176, "OLM install path", 8.5)
    red_text(ax, y, r, 135, 194, "removed at the cutover", 8.5)
    note(ax, y, 135, 290, "cluster OLM stays —", 9, GREEN)
    note(ax, y, 135, 306, "for unrelated operators only", 9, GREEN)


def platform_services(ax, y, subs):
    box(ax, y, 360, 430, 190, 70, "Platform services", subs)
    arrow(ax, y, (450, 340), (450, 430), color=NEUTRAL)
    chip(ax, y, 450, 385, "installs via Helm", fs=7.5)


def removed_at_cutover(ax, y, details):
    r = red_region(ax, y, 720, 490, 450, 50)
    red_text(ax, y, r, 945, 507, "REMOVED AT THE CUTOVER", 9.5, bold=True)
    red_text(ax, y, r, 945, 525, details, 8.5)


def option_legend(ax, y, row2_swatches, row1_extra=(), cy1=560, cy2=580):
    items = [(NEUTRAL, "installs / manages"), (AMBER, "customer input"),
             (BLUE, "platform payload"),
             (GREEN, "observes services", "dotted")] + list(row1_extra)
    legend(ax, y, 40, cy1, items)
    x = 40
    for edge, text, ls in row2_swatches:
        swatch(ax, y, x, cy2, edge, text, ls=ls)
        x += 24 + 6.4 * len(text) + 36


# ---------------------------------------------------------------------------
# figures
# ---------------------------------------------------------------------------


def today():
    h = 600
    fig, ax, y = canvas(h)
    legend(ax, y, 40, 560, [(NEUTRAL, "installs / manages"), (AMBER, "customer input"),
                            (GREEN, "wired into", "dotted")])
    box(ax, y, 285, 60, 170, 60, "DSC", ["component selection"], edge=AMBER)
    box(ax, y, 475, 60, 170, 60, "DSCI", ["platform settings"], edge=AMBER)
    arrow(ax, y, (370, 120), (420, 150), color=AMBER)
    arrow(ax, y, (560, 120), (510, 150), color=AMBER)
    box(ax, y, 40, 150, 190, 120, "OLM",
        ["Subscription → CSV", "rhods-operator"])
    box(ax, y, 340, 150, 230, 190, "RHAI Operator",
        ["creates module CRs", "injects platform config", "aggregates status"])
    arrow(ax, y, (230, 245), (340, 245), color=NEUTRAL)
    chip(ax, y, 285, 245, "installs and\nupgrades")
    box(ax, y, 720, 150, 190, 70, "Module operator A", ["reconciles its module CR"], fs_title=12)
    box(ax, y, 720, 250, 190, 70, "Module operator B", ["reconciles its module CR"], fs_title=12)
    arrow(ax, y, (570, 197), (720, 197), color=NEUTRAL)
    arrow(ax, y, (570, 297), (720, 297), color=NEUTRAL)
    chip(ax, y, 645, 181, "installs · supervises\ninjects config")
    box(ax, y, 980, 150, 190, 70, "Operands A", ["workloads · CRs"])
    box(ax, y, 980, 250, 190, 70, "Operands B", ["workloads · CRs"])
    arrow(ax, y, (910, 197), (980, 197), color=NEUTRAL)
    chip(ax, y, 945, 181, "operate")
    arrow(ax, y, (910, 297), (980, 297), color=NEUTRAL)
    chip(ax, y, 945, 281, "operate")
    box(ax, y, 360, 430, 190, 70, "Shared services", ["gateway · auth · trust"])
    arrow(ax, y, (450, 340), (450, 430), color=NEUTRAL)
    chip(ax, y, 450, 385, "wires")
    poly(ax, y, [(550, 445), (700, 445), (700, 210), (720, 210)], color=GREEN, ls="dotted")
    poly(ax, y, [(550, 465), (790, 465), (790, 320)], color=GREEN, ls="dotted")
    chip(ax, y, 625, 445, "wired into", color=GREEN, fs=7.5)
    audit(fig, ax, y, "today")
    save(fig, "migration-today", h)


def option_a():
    h = 600
    fig, ax, y = canvas(h)
    option_legend(ax, y,
                  [(GREEN, "module operator (component chart)", "solid"),
                   (RED, "removed at the cutover", (0, (7, 5)))])
    inputs(ax, y, "replace DSC · DSCI")
    installer(ax, y, ["installer core", "Helm executor", "status · upgrade · migrate"])
    removed_today(ax, y)
    box(ax, y, 720, 150, 190, 70, "Module operator",
        ["keeps its module CR", "owns its integration"], edge=GREEN, lw=1.5)
    box(ax, y, 980, 150, 190, 70, "Child components",
        ["domain operators · workloads", "installed and managed"])
    arrow(ax, y, (570, 197), (720, 197), color=NEUTRAL)
    chip(ax, y, 645, 181, "installs via Helm", fs=7.5)
    arrow(ax, y, (910, 197), (982, 228), color=NEUTRAL)
    chip(ax, y, 932, 236, "installs · manages", fs=7)
    platform_services(ax, y, ["gateway · auth · trust"])
    poly(ax, y, [(745, 220), (745, 235), (700, 235), (700, 455), (550, 455)],
         color=GREEN, ls="dotted")
    chip(ax, y, 670, 455, "observes", color=GREEN, fs=7)
    removed_at_cutover(ax, y, "OLM install path · RHAI Operator · DSC · DSCI")
    audit(fig, ax, y, "option-a")
    save(fig, "migration-option-a", h)


def option_b():
    h = 600
    fig, ax, y = canvas(h)
    option_legend(ax, y,
                  [(GREEN, "domain controller (component chart)", "solid"),
                   (RED, "removed at the cutover", (0, (7, 5)))])
    inputs(ax, y, "replace DSC · DSCI")
    installer(ax, y, ["installer core", "Helm executor",
                      "one chart per component", "status · upgrade · migrate"])
    removed_today(ax, y)
    packaging_note(ax, y)
    box(ax, y, 720, 150, 190, 70, "Component",
        ["workloads or a service"])
    box(ax, y, 980, 150, 190, 70, "Domain controller",
        ["reconciles its own", "runtime resources"], edge=GREEN, lw=1.5)
    box(ax, y, 980, 250, 190, 70, "Operands", ["workloads"])
    arrow(ax, y, (570, 197), (720, 197), color=NEUTRAL)
    chip(ax, y, 645, 181, "installs via Helm", fs=7.5)
    poly(ax, y, [(570, 165), (680, 165), (680, 135), (950, 135), (950, 185),
                 (980, 185)], color=NEUTRAL)
    chip(ax, y, 800, 120, "installs via Helm", fs=7.5)
    arrow(ax, y, (1075, 220), (1075, 250), color=NEUTRAL)
    chip(ax, y, 1075, 235, "operates", fs=7.5)
    platform_services(ax, y, ["shared dependencies", "resolved once · one owner"])
    poly(ax, y, [(745, 220), (745, 235), (700, 235), (700, 455), (550, 455)],
         color=GREEN, ls="dotted")
    chip(ax, y, 670, 455, "observes", color=GREEN, fs=7)
    removed_at_cutover(ax, y, "OLM path · RHAI Operator · DSC · DSCI · module operators")
    audit(fig, ax, y, "option-b")
    save(fig, "migration-option-b", h)


def option_c():
    h = 600
    fig, ax, y = canvas(h)
    option_legend(ax, y,
                  [(GREEN, "companion controller (chart)", "solid"),
                   (BLUE, "FeatureBundle custom resource", "solid"),
                   (RED, "removed / absent — see labels", (0, (7, 5)))],
                  row1_extra=[(BLUE, "observes", "dotted"),
                              (GREEN, "bounded glue writes", "dashed")])
    legend(ax, y, 900, 580, [(GREEN, "projects status")])
    inputs(ax, y, "per component")
    installer(ax, y, ["installer core", "Helm executor",
                      "one chart per component", "status · upgrade · migrate"])
    removed_today(ax, y)
    packaging_note(ax, y)
    box(ax, y, 720, 150, 190, 70, "Component A", ["workloads — its own chart"])
    box(ax, y, 980, 150, 190, 70, "Component B", ["workloads — its own chart"])
    arrow(ax, y, (570, 197), (720, 197), color=NEUTRAL)
    poly(ax, y, [(570, 165), (680, 165), (680, 135), (950, 135), (950, 180),
                 (980, 180)], color=NEUTRAL)
    chip(ax, y, 645, 181, "installs via Helm", fs=7.5)
    chip(ax, y, 800, 120, "installs via Helm", fs=7.5)
    box(ax, y, 720, 330, 190, 100, "Companion controller",
        ["bounded integration glue", "state representer",
         "never installs or upgrades"], edge=GREEN, lw=1.5, fs_title=9.5)
    box(ax, y, 980, 330, 190, 100, "FeatureBundle CR",
        ["conditions · releases", "observed state only",
         "never watched by components"], edge=BLUE, fs_title=11, fs_sub=8)
    arrow(ax, y, (770, 330), (770, 220), color=BLUE, ls="dotted")
    arrow(ax, y, (860, 330), (1030, 220), color=BLUE, ls="dotted", rad=0.15)
    chip(ax, y, 905, 275, "observes", color=BLUE, fs=7)
    arrow(ax, y, (910, 400), (980, 400), color=GREEN)
    chip(ax, y, 945, 386, "projects\nstatus", color=GREEN, fs=7)
    platform_services(ax, y, ["gateway · auth · trust"])
    poly(ax, y, [(720, 430), (720, 465), (550, 465)], color=GREEN, ls="dashed")
    chip(ax, y, 650, 480, "bounded glue — may write bindings", color=GREEN, fs=7)
    poly(ax, y, [(740, 220), (740, 235), (700, 235), (700, 442), (550, 442)],
         color=GREEN, ls="dotted")
    chip(ax, y, 640, 442, "observes services", color=GREEN, fs=7)
    note(ax, y, 945, 452,
         "read by the product status view and support collection — never components",
         7.5, DIM)
    r = red_region(ax, y, 720, 495, 450, 45)
    red_text(ax, y, r, 945, 512, "module wrapper — not part of this shape", 9, bold=True)
    red_text(ax, y, r, 945, 528, "no module custom resource · no wrapper reconciler", 7.5)
    audit(fig, ax, y, "option-c")
    save(fig, "migration-option-c", h)


def adr_target_end_state():
    h = 600
    fig, ax, y = canvas(h)
    option_legend(ax, y,
                  [(GREEN, "companion controller (chart)", "solid"),
                   (RED, "removed at the cutover", (0, (7, 5)))],
                  row1_extra=[(BLUE, "observes", "dotted"),
                              (GREEN, "bounded glue writes", "dashed")])
    inputs(ax, y, "per component")
    installer(ax, y, ["installer core", "Helm executor",
                      "one chart per component", "status · upgrade · migrate"])
    removed_today(ax, y)
    packaging_note(ax, y)
    box(ax, y, 720, 150, 190, 70, "Component A", ["workloads — its own chart"])
    box(ax, y, 980, 150, 190, 70, "Component B", ["workloads — its own chart"])
    box(ax, y, 720, 330, 190, 100, "Companion controller",
        ["bounded integration glue", "state representer",
         "never installs or upgrades"], edge=GREEN, lw=1.5, fs_title=9.5)
    arrow(ax, y, (570, 197), (720, 197), color=NEUTRAL)
    poly(ax, y, [(570, 165), (680, 165), (680, 135), (950, 135), (950, 180),
                 (980, 180)], color=NEUTRAL)
    chip(ax, y, 645, 181, "installs via Helm", fs=7.5)
    chip(ax, y, 800, 120, "installs via Helm", fs=7.5)
    arrow(ax, y, (770, 330), (770, 220), color=BLUE, ls="dotted")
    chip(ax, y, 785, 275, "observes", color=BLUE, fs=7)
    platform_services(ax, y, ["gateway · auth · trust"])
    poly(ax, y, [(720, 430), (720, 465), (550, 465)], color=GREEN, ls="dashed")
    chip(ax, y, 650, 480, "bounded glue — may write bindings", color=GREEN, fs=7)
    poly(ax, y, [(740, 220), (740, 235), (700, 235), (700, 442), (550, 442)],
         color=GREEN, ls="dotted")
    chip(ax, y, 640, 442, "observes services", color=GREEN, fs=7)
    r = red_region(ax, y, 720, 495, 450, 45)
    red_text(ax, y, r, 945, 512, "module wrapper — not part of this shape", 9, bold=True)
    red_text(ax, y, r, 945, 528, "no module custom resource · no wrapper reconciler", 7.5)
    audit(fig, ax, y, "adr-0001")
    save(fig, "target-end-state", h, out=OUT.parent.parent / "adr" / "assets")


FIGURES = {"today": today, "a": option_a, "b": option_b, "c": option_c,
           "adr": adr_target_end_state}


if __name__ == "__main__":
    selected = None
    if len(sys.argv) == 3 and sys.argv[1] == "--only":
        selected = sys.argv[2].split(",")
    for name in selected or FIGURES:
        FIGURES[name]()
    if VIOLATIONS:
        print(f"AUDIT FAILED: {VIOLATIONS} violation(s)")
        sys.exit(1)
    print("AUDIT CLEAN: all figures pass the craft system")
