# /// script
# requires-python = ">=3.11"
# dependencies = ["matplotlib>=3.8"]
# ///
"""Migration architecture sketches for operator-migration-options.md.

Draws the three figures (today, 3.7 cutover, later 3.x) and writes them
as 2x PNGs next to this script. Regenerate: uv run render_figures.py

Conventions: amber arrows are customer inputs (values), blue arrows are
the platform payload, gray arrows install or manage, green dotted
arrows are the platform-services relationship — pointing from the
service into each module today (wired in by the operator, the OLM
way) and from each module or component to the service after the
cutover (direct consumption, the rhai way). Arrows are straight where
alignment carries the meaning and curved only where a bend clarifies
the flow; orthogonal poly-lines are used where a single arc cannot
clear the layout deterministically. Every named arrow carries its
label on a chip. Blocks share a size system: inputs 170x60, components
190x70, regulators at least 190x120. The three migration figures share
one fixed grid: the input slots (DSC/DSCI today, values and platform
payload later), the manager slot at [340..570]x[100..290] (RHAI Operator
today, rhai CLI after), the module and operand rows, and the
platform-services box all hold identical positions — side by side, the
figures differ only in what changes.
"""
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


def canvas(h):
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
    cx = x0 + w / 2
    if title:
        ax.text(cx, y(top + h * (0.30 if subs else 0.42)), title, fontsize=fs_title,
                fontweight="bold", color=TITLE, ha="center", va="center", zorder=4)
    for i, s in enumerate(subs):
        ax.text(cx, y(top + h * 0.58 + i * 15), s, fontsize=fs_sub, color=DIM,
                ha="center", va="center", zorder=4)


def arrow(ax, y, p0, p1, color=NEUTRAL, rad=0.0, lw=1.3, head=11, ls="solid"):
    ax.add_patch(FancyArrowPatch((p0[0], y(p0[1])), (p1[0], y(p1[1])),
                                 connectionstyle=f"arc3,rad={rad}",
                                 arrowstyle="-|>", mutation_scale=head,
                                 lw=lw, color=color, shrinkA=0, shrinkB=1,
                                 linestyle=ls, zorder=2))


def poly(ax, y, pts, color=NEUTRAL, lw=1.3, head=11, ls="solid"):
    xs = [p[0] for p in pts]
    ys = [y(p[1]) for p in pts]
    ax.plot(xs, ys, color=color, lw=lw, solid_capstyle="round", zorder=2)
    ax.add_patch(FancyArrowPatch((pts[-2][0], y(pts[-2][1])),
                                 (pts[-1][0], y(pts[-1][1])),
                                 arrowstyle="-|>", mutation_scale=head,
                                 lw=lw, color=color, shrinkA=0, shrinkB=0,
                                 linestyle=ls, zorder=2))


def chip(ax, y, x, cy, text, color=DIM, fs=8):
    ax.text(x, y(cy), text, fontsize=fs, color=color, ha="center",
            va="center", zorder=5,
            bbox=dict(boxstyle="round,pad=0.28", fc=BG, ec="none"))


def legend(ax, y, x0, cy, items):
    x = x0
    for item in items:
        color, label, *rest = item
        ls = rest[0] if rest else "solid"
        arrow(ax, y, (x, cy), (x + 34, cy), color=color, ls=ls)
        ax.text(x + 42, y(cy), label, fontsize=8, color=DIM, ha="left",
                va="center", zorder=4)
        x += 42 + 7.2 * len(label) + 26


def save(fig, name, h):
    fig.savefig(OUT / f"{name}.png", facecolor=BG)
    plt.close(fig)
    print(f"{name}.png  {W * 2}x{h * 2}")


def module_row(ax, y, x0, top, title, sub):
    box(ax, y, x0, top, 190, 70, title, [sub])


def today():
    h = 430
    fig, ax, y = canvas(h)
    legend(ax, y, 680, 16, [(NEUTRAL, "installs / manages"), (AMBER, "customer input"),
                           (GREEN, "wired", "dotted")])
    box(ax, y, 285, 28, 170, 60, "DSC", ["component selection"], edge=AMBER)
    box(ax, y, 475, 28, 170, 60, "DSCI", ["platform settings"], edge=AMBER)
    arrow(ax, y, (370, 88), (420, 100), color=AMBER)
    arrow(ax, y, (560, 88), (510, 100), color=AMBER)
    box(ax, y, 40, 140, 190, 120, "OLM",
        ["Subscription → CSV", "rhods-operator"])
    box(ax, y, 340, 100, 230, 190, "RHAI Operator",
        ["creates module CRs", "injects platform config", "aggregates status"])
    arrow(ax, y, (230, 200), (340, 200), color=NEUTRAL)
    chip(ax, y, 285, 200, "installs and\nupgrades")
    module_row(ax, y, 720, 112, "Module operator A", "reconciles its module CR")
    module_row(ax, y, 720, 212, "Module operator B", "reconciles its module CR")
    arrow(ax, y, (570, 147), (720, 147), color=NEUTRAL)
    arrow(ax, y, (570, 247), (720, 247), color=NEUTRAL)
    chip(ax, y, 610, 131, "installs · supervises\ninjects config")
    module_row(ax, y, 980, 112, "Operands A", "workloads · CRs")
    module_row(ax, y, 980, 212, "Operands B", "workloads · CRs")
    arrow(ax, y, (910, 147), (980, 147), color=NEUTRAL)
    chip(ax, y, 945, 131, "operate")
    arrow(ax, y, (910, 247), (980, 247), color=NEUTRAL)
    chip(ax, y, 945, 231, "operate")
    box(ax, y, 360, 330, 190, 70, "Shared services", ["gateway · auth · trust"])
    arrow(ax, y, (460, 290), (460, 330), color=NEUTRAL)
    chip(ax, y, 460, 310, "wires")
    poly(ax, y, [(550, 345), (700, 345), (700, 160), (720, 160)], color=GREEN, ls="dotted")
    poly(ax, y, [(550, 365), (790, 365), (790, 286)], color=GREEN, ls="dotted")
    chip(ax, y, 625, 345, "wired into", color=GREEN)
    save(fig, "migration-today", h)


def cutover():
    h = 540
    fig, ax, y = canvas(h)
    legend(ax, y, 340, 16, [(NEUTRAL, "installs via Helm"), (AMBER, "values"),
                            (BLUE, "platform payload"), (GREEN, "consumes", "dotted"),
                            (RED, "removed")])
    box(ax, y, 285, 28, 170, 60, "Values", ["replaces DSC · DSCI"], edge=AMBER)
    box(ax, y, 475, 28, 170, 60, "Platform payload",
        ["parent · variant ·\npromotion"], edge=BLUE)
    arrow(ax, y, (370, 88), (420, 100), color=AMBER)
    arrow(ax, y, (560, 88), (510, 100), color=BLUE)
    box(ax, y, 340, 100, 230, 190, "rhai CLI",
        ["installer core", "Helm executor", "status · upgrade · migrate"],
        edge=GREEN, lw=1.5)
    ax.add_patch(FancyBboxPatch((40, y(260)), 190, 120,
                                boxstyle="round,pad=0,rounding_size=10",
                                fill=False, ec=RED, lw=1.0,
                                linestyle=(0, (7, 5)), zorder=1))
    ax.text(135, y(166), "OLM install path", fontsize=8.5, color=RED,
            ha="center", va="center", zorder=4)
    ax.text(135, y(184), "removed", fontsize=8.5, color=RED,
            ha="center", va="center", zorder=4)
    module_row(ax, y, 720, 112, "Module operator A", "owns its integration")
    module_row(ax, y, 720, 212, "Module operator B", "owns its integration")
    arrow(ax, y, (570, 147), (720, 147), color=NEUTRAL)
    chip(ax, y, 645, 131, "installs via Helm")
    arrow(ax, y, (570, 247), (720, 247), color=NEUTRAL)
    chip(ax, y, 645, 231, "installs via Helm")
    module_row(ax, y, 980, 112, "Operands A", "unchanged")
    module_row(ax, y, 980, 212, "Operands B", "unchanged")
    arrow(ax, y, (910, 147), (980, 147), color=NEUTRAL)
    chip(ax, y, 945, 131, "operate")
    arrow(ax, y, (910, 247), (980, 247), color=NEUTRAL)
    chip(ax, y, 945, 231, "operate")
    box(ax, y, 360, 330, 190, 70, "Platform services", ["trust · certificates"])
    arrow(ax, y, (460, 290), (460, 330), color=NEUTRAL)
    chip(ax, y, 460, 310, "installs via Helm")
    poly(ax, y, [(720, 160), (700, 160), (700, 345), (550, 345)], color=GREEN, ls="dotted")
    poly(ax, y, [(790, 284), (790, 365), (550, 365)], color=GREEN, ls="dotted")
    chip(ax, y, 625, 345, "consumes", color=GREEN)
    ax.add_patch(FancyBboxPatch((720, y(510)), 450, 60,
                                boxstyle="round,pad=0,rounding_size=10",
                                fill=False, ec=RED, lw=1.0,
                                linestyle=(0, (7, 5)), zorder=1))
    ax.text(945, y(478), "REMOVED AT THE CUTOVER", fontsize=9.5, color=RED,
            fontweight="bold", ha="center", va="center", zorder=4)
    ax.text(945, y(496), "OLM install path · RHAI Operator · DSC · DSCI",
            fontsize=8.5, color=RED, ha="center", va="center", zorder=4)
    ax.text(340, y(487), "cluster OLM stays — for unrelated operators only",
            fontsize=9, color=GREEN, ha="center", va="center", zorder=4)
    save(fig, "migration-3.7-cutover", h)


def steady():
    h = 540
    fig, ax, y = canvas(h)
    legend(ax, y, 440, 16, [(NEUTRAL, "installs via Helm"), (AMBER, "values"),
                            (BLUE, "platform payload"), (GREEN, "consumes", "dotted")])
    box(ax, y, 285, 28, 170, 60, "Values", ["customer configuration"], edge=AMBER)
    box(ax, y, 475, 28, 170, 60, "Platform payload",
        ["per-component\nmanager map"], edge=BLUE)
    arrow(ax, y, (370, 88), (420, 100), color=AMBER)
    arrow(ax, y, (560, 88), (510, 100), color=BLUE)
    box(ax, y, 340, 100, 230, 190, "rhai CLI",
        ["installer core", "Helm executor", "status · upgrade · migrate"],
        edge=GREEN, lw=1.5)
    ax.add_patch(FancyBboxPatch((40, y(260)), 190, 120,
                                boxstyle="round,pad=0,rounding_size=10",
                                fill=False, ec=RED, lw=1.0,
                                linestyle=(0, (7, 5)), zorder=1))
    ax.text(135, y(166), "OLM install path", fontsize=8.5, color=RED,
            ha="center", va="center", zorder=4)
    ax.text(135, y(184), "removed", fontsize=8.5, color=RED,
            ha="center", va="center", zorder=4)
    module_row(ax, y, 720, 112, "Module operator A", "owns its integration")
    module_row(ax, y, 980, 112, "Operands A", "unchanged")
    arrow(ax, y, (570, 147), (720, 147), color=NEUTRAL)
    chip(ax, y, 645, 131, "installs via Helm")
    arrow(ax, y, (910, 147), (980, 147), color=NEUTRAL)
    chip(ax, y, 945, 131, "operate")
    ax.add_patch(FancyBboxPatch((720, y(282)), 190, 70,
                                boxstyle="round,pad=0,rounding_size=10",
                                fill=False, ec=RED, lw=1.0,
                                linestyle=(0, (7, 5)), zorder=1))
    ax.text(815, y(238), "module operator B", fontsize=8.5, color=RED,
            ha="center", va="center", zorder=4)
    ax.text(815, y(256), "retired", fontsize=8.5, color=RED,
            ha="center", va="center", zorder=4)
    module_row(ax, y, 980, 212, "Operands B", "installed directly")
    poly(ax, y, [(350, 290), (350, 430), (1120, 430), (1120, 286)], color=NEUTRAL)
    chip(ax, y, 640, 430, "installs via Helm")
    box(ax, y, 360, 330, 190, 70, "Platform services", ["trust · certificates"])
    arrow(ax, y, (460, 290), (460, 330), color=NEUTRAL)
    chip(ax, y, 460, 310, "installs via Helm")
    poly(ax, y, [(720, 160), (700, 160), (700, 345), (550, 345)], color=GREEN, ls="dotted")
    poly(ax, y, [(1020, 284), (1020, 385), (550, 385)], color=GREEN, ls="dotted")
    chip(ax, y, 625, 345, "consumes", color=GREEN)
    ax.text(590, y(470), "THE MANAGER MAP DECIDES A COMPONENT'S SHAPE — NEVER HOW IT IS INSTALLED",
            fontsize=9, color=FAINT, ha="center", va="center", zorder=4)
    save(fig, "migration-3.x-steady", h)


if __name__ == "__main__":
    today()
    cutover()
    steady()
