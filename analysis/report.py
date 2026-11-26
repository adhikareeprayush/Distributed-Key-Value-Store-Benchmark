#!/usr/bin/env python3
"""Build figures, tables and REPORT.md from runner results.

    python3 analysis/report.py results/latest     # campaign in progress
    python3 analysis/report.py results/campaign-2026-10-06   # a frozen campaign

Expects <root>/<experiment>/runs.csv (+ runs/*/summary.json) for any subset of
e1_throughput_latency … e8_triangle_sweep; missing experiments are skipped. Outputs go to
<root>/figures, <root>/tables and <root>/REPORT.md.
"""
from __future__ import annotations

import json
import sys
from datetime import datetime
from pathlib import Path

import matplotlib.pyplot as plt
import numpy as np
import pandas as pd
from scipy import stats

sys.path.insert(0, str(Path(__file__).resolve().parent))
from common import (COLOR, DASH, INK2, MARKER, MODES, MUTED, SEQ, agg, fig_legend, fmt_ci, hist_cdf,  # noqa: E402
                    load_runs, load_summaries, log_axis, mean_ci, merge_hist, mode_legend, mode_line,
                    pairwise_modes, save, style, write_table)


class Ctx:
    def __init__(self, root: Path):
        self.root = root
        self.fig = root / "figures"
        self.tab = root / "tables"
        self.sections: list[str] = []
        self.warnings: list[str] = []

    def rel(self, p: str) -> str:
        return str(Path(p).relative_to(self.root))

    def figure(self, paths: list[str], caption: str) -> str:
        png = [p for p in paths if p.endswith(".png")][0]
        return f"![{caption}]({self.rel(png)})\n\n*{caption}*\n"


def go_seconds(d: str) -> float:
    """Seconds in a simple Go duration such as "10s", "500ms", "1m"."""
    import re
    m = re.fullmatch(r"([0-9.]+)(ms|s|m|h)", d.strip())
    if not m:
        raise ValueError(f"unsupported duration {d!r}")
    return float(m.group(1)) * {"ms": 1e-3, "s": 1.0, "m": 60.0, "h": 3600.0}[m.group(2)]


def run_of(summary: dict) -> dict:
    """The run spec of a summary with lower-case keys (early results used Go field names)."""
    return {k.lower(): v for k, v in summary["run"].items()}


def ok_runs(ctx: Ctx, df: pd.DataFrame, name: str) -> pd.DataFrame:
    bad = df[df["error"] != ""]
    if len(bad):
        ctx.warnings.append(f"{name}: {len(bad)} run(s) failed — e.g. `{bad.iloc[0]['id']}`: {bad.iloc[0]['error']}")
    return df[df["error"] == ""].copy()


def facts_table(rows: list[tuple[str, str]]) -> str:
    return "| Check | Measured |\n|---|---|\n" + "".join(f"| {a} | {b} |\n" for a, b in rows)


# ── E1: throughput–latency ───────────────────────────────────────────────────

def e1(ctx: Ctx, df: pd.DataFrame) -> str:
    df = ok_runs(ctx, df, "E1")
    wls = [w for w in ["workload_a", "workload_b", "workload_f"] if w in set(df["workload"])]
    delays = sorted(df["delay_ms"].unique())
    fig, axes = plt.subplots(len(delays), len(wls), figsize=(7.0, 2.3 * len(delays)), squeeze=False)
    for r, d in enumerate(delays):
        for c, wl in enumerate(wls):
            ax = axes[r][c]
            sub = df[(df["delay_ms"] == d) & (df["workload"] == wl)]
            for m in MODES:
                g = sub[sub["mode"] == m].groupby("threads").agg(tput=("throughput", "mean"), p99=("lat_p99_us", "mean")).reset_index()
                if g.empty:
                    continue
                mode_line(ax, g["tput"], g["p99"] / 1000, m, label=False)
            log_axis(ax, "x")
            log_axis(ax, "y")
            ax.set_title(f"{df.loc[df['workload'] == wl, 'workload_label'].iloc[0]}, one-way delay {d:g} ms")
            ax.set_xlabel("throughput (ops/s)")
            if c == 0:
                ax.set_ylabel("p99 latency (ms)")
    fig.tight_layout()
    fig_legend(fig)
    p = save(fig, ctx.fig, "fig03_throughput_latency")

    t = []
    for (wl, d, m), g in df[df["threads"] == df["threads"].max()].groupby(["workload_label", "delay_ms", "mode"]):
        tm, th, n = mean_ci(g["throughput"])
        lm, lh, _ = mean_ci(g["lat_p99_us"] / 1000)
        t.append({"workload": wl, "delay (ms)": f"{d:g}", "mode": m, "throughput (ops/s)": fmt_ci(tm, th, 0),
                  "p99 (ms)": fmt_ci(lm, lh, 2), "runs": n})
    md = write_table(pd.DataFrame(t), ctx.tab, "tab04_throughput_peak",
                     f"Throughput and p99 latency at {df['threads'].max()} clients (mean ± 95% CI over runs).")
    return ("## E1 — Throughput vs latency\n\n" + ctx.figure(p, "Fig. 3/4: throughput vs p99 latency (log–log); "
            "points along each line are 1, 4, 16 and 64 closed-loop clients, left to right.") + "\n" + md)


# ── E2: delay sweep ──────────────────────────────────────────────────────────

def e2(ctx: Ctx, df: pd.DataFrame) -> str:
    df = ok_runs(ctx, df, "E2")
    a = df[df["workload"] == "workload_a"]
    fig, axes = plt.subplots(1, 3, figsize=(7.0, 2.3))
    for ax, col, title, k in [(axes[0], "read_p50_us", "read p50", 2), (axes[1], "update_p50_us", "write p50", 4)]:
        for m in MODES:
            g = agg(a[a["mode"] == m], ["delay_ms"], col).sort_values("delay_ms")
            if not g.empty:
                mode_line(ax, g["delay_ms"], g["mean"] / 1000, m, err=g["ci"] / 1000, label=False)
        d = np.array(sorted(a["delay_ms"].unique()), float)
        d = d[d > 0]
        if len(d):
            ax.plot(d, k * d, color=MUTED, linestyle=":", linewidth=1)
            ax.annotate(f"model {k}d", (d[-1], k * d[-1]), textcoords="offset points", xytext=(-30, 4), fontsize=6, color=MUTED)
        log_axis(ax, "y")
        ax.set_xlabel("one-way delay d (ms)")
        ax.set_ylabel("latency (ms)")
        ax.set_title(f"Workload A: {title}")
    ax = axes[2]
    for m in MODES:
        g = agg(a[a["mode"] == m], ["delay_ms"], "throughput").sort_values("delay_ms")
        if not g.empty:
            mode_line(ax, g["delay_ms"], g["mean"], m, err=g["ci"], label=False)
    log_axis(ax, "y")
    ax.set_xlabel("one-way delay d (ms)")
    ax.set_ylabel("throughput (ops/s)")
    ax.set_title("Workload A: throughput")
    from matplotlib.lines import Line2D
    fig.tight_layout()
    fig_legend(fig, [Line2D([], [], color=MUTED, linestyle=":", linewidth=1, label="ABD model")])
    p = save(fig, ctx.fig, "fig05_latency_vs_delay")

    # H1: regression slopes of p50 latency (ms) on delay (ms).
    facts = []
    for m in MODES:
        for col, name, expect in [("read_p50_us", "read", {"strong": 2}), ("update_p50_us", "write", {"strong": 4})]:
            g = a[a["mode"] == m].dropna(subset=[col])
            if g["delay_ms"].nunique() < 2:
                continue
            r = stats.linregress(g["delay_ms"], g[col] / 1000)
            exp = expect.get(m, 0)
            facts.append((f"{m} {name}: slope of p50 vs d (model {exp})",
                          f"{r.slope:.2f} (95% CI ± {1.96 * r.stderr:.2f}), intercept {r.intercept:.2f} ms, R² {r.rvalue**2:.3f}"))

    rows = []
    for (wl, d, m), g in df.groupby(["workload_label", "delay_ms", "mode"]):
        rm, rh, n = mean_ci(g["read_p50_us"] / 1000)
        wm, wh, _ = mean_ci(g["update_p50_us"] / 1000)
        tm, th, _ = mean_ci(g["throughput"])
        rows.append({"workload": wl, "d (ms)": f"{d:g}", "mode": m, "read p50 (ms)": fmt_ci(rm, rh, 2),
                     "write p50 (ms)": fmt_ci(wm, wh, 2), "throughput (ops/s)": fmt_ci(tm, th, 0), "runs": n})
    md = write_table(pd.DataFrame(rows), ctx.tab, "tab05_latency_vs_delay",
                     "Latency and throughput vs one-way delay (mean ± 95% CI).")
    pw = pairwise_modes(df, "throughput", ["workload", "delay_ms"])
    if not pw.empty:
        pw2 = pw.assign(**{"delay (ms)": pw["delay_ms"].map(lambda v: f"{v:g}"),
                           "throughput ratio a/b [95% CI]": [f"{r:.3f} [{lo:.3f}, {hi:.3f}]" for r, lo, hi in zip(pw["ratio"], pw["lo"], pw["hi"])],
                           "p (Holm)": pw["p_holm"].map(lambda v: f"{v:.2g}")})[["workload", "delay (ms)", "a", "b", "throughput ratio a/b [95% CI]", "p (Holm)"]]
        md += "\n" + write_table(pw2, ctx.tab, "tab09_pairwise_throughput",
                                 "Pairwise throughput comparison: ratio of geometric means with 95% CI (Welch t on log throughput, Holm-adjusted p over all comparisons).")
    return ("## E2 — Latency vs network delay (H1)\n\n" + ctx.figure(p, "Fig. 5/6: p50 read and write latency and throughput "
            "vs one-way delay, Workload A; dotted grey lines are the ABD model (read 2d, write 4d).")
            + "\n" + facts_table(facts) + "\n" + md)


# ── cost per operation (from E2) ─────────────────────────────────────────────

def cost(ctx: Ctx, df: pd.DataFrame) -> str:
    df = ok_runs(ctx, df, "E2")
    a = df[df["workload"] == "workload_a"]
    delays = [d for d in [0.0, 10.0] if d in set(a["delay_ms"])]
    if not delays:
        return ""
    metrics = [("cpu_us_per_op", "CPU per op (µs, all replicas)"), ("peer_msgs_per_op", "inter-replica messages per op"),
               ("peer_bytes_per_op", "inter-replica bytes per op")]
    fig, axes = plt.subplots(1, 3, figsize=(7.0, 2.1))
    width = 0.8 / len(MODES)
    for ax, (col, title) in zip(axes, metrics):
        for i, m in enumerate(MODES):
            g = agg(a[a["mode"] == m], ["delay_ms"], col).set_index("delay_ms").reindex(delays)
            x = np.arange(len(delays)) + (i - 1) * width
            ax.bar(x, g["mean"], width * 0.9, color=COLOR[m],
                   yerr=g["ci"].fillna(0), error_kw={"elinewidth": 0.8, "ecolor": INK2, "capsize": 0})
        ax.set_xticks(range(len(delays)), [f"d = {d:g} ms" for d in delays])
        ax.set_title(title)
        ax.grid(axis="x", visible=False)
    fig.tight_layout()
    fig_legend(fig, patches=True)
    p = save(fig, ctx.fig, "fig09_cost_per_op")
    rows = []
    for (d, m), g in a[a["delay_ms"].isin(delays)].groupby(["delay_ms", "mode"]):
        r = {"d (ms)": f"{d:g}", "mode": m}
        for col, title in metrics + [("dep_entries_per_update", "dependency entries per update")]:
            mm, hh, _ = mean_ci(g[col])
            r[title] = fmt_ci(mm, hh, 2)
        rows.append(r)
    md = write_table(pd.DataFrame(rows), ctx.tab, "tab03_cost_per_op", "Resource cost per client operation, Workload A.")
    return "### Cost per operation\n\n" + ctx.figure(p, "Fig. 9: CPU, messages and bytes per client operation.") + "\n" + md


# ── E3: causal cost ──────────────────────────────────────────────────────────

TOPO_ORDER = ["uniform", "asym3", "asym6", "geo3"]


def e3(ctx: Ctx, df: pd.DataFrame, exp_dir: Path) -> str:
    df = ok_runs(ctx, df, "E3")
    topos = [t for t in TOPO_ORDER if t in set(df["topology"])]
    a = df[(df["workload"] == "workload_a")]
    fig, axes = plt.subplots(1, 3, figsize=(7.0, 2.2))
    width = 0.38
    for i, m in enumerate(["eventual", "causal"]):
        g = agg(a[(a["mode"] == m) & (a["affinity"] == "sticky")], ["topology"], "visibility_p99_us").set_index("topology").reindex(topos)
        axes[0].bar(np.arange(len(topos)) + (i - 0.5) * width, g["mean"] / 1000, width * 0.9, color=COLOR[m], label=m,
                    yerr=(g["ci"] / 1000).fillna(0), error_kw={"elinewidth": 0.8, "ecolor": INK2})
    axes[0].set_title("p99 update visibility (ms), sticky, A")
    c = a[(a["mode"] == "causal") & (a["affinity"] == "sticky")]
    g = agg(c, ["topology"], "buffered_fraction").set_index("topology").reindex(topos)
    axes[1].bar(range(len(topos)), g["mean"] * 100, 0.5, color=COLOR["causal"], yerr=(g["ci"] * 100).fillna(0),
                error_kw={"elinewidth": 0.8, "ecolor": INK2})
    axes[1].set_title("updates held in causal buffer (%)")
    r = a[(a["mode"] == "causal") & (a["affinity"] == "random")]
    g = agg(r, ["topology"], "session_wait_p99_us").set_index("topology").reindex(topos)
    axes[2].bar(range(len(topos)), g["mean"] / 1000, 0.5, color=COLOR["causal"], yerr=(g["ci"] / 1000).fillna(0),
                error_kw={"elinewidth": 0.8, "ecolor": INK2})
    axes[2].set_title("p99 session wait, migrating clients (ms)")
    for ax in axes:
        ax.set_xticks(range(len(topos)), topos)
        ax.grid(axis="x", visible=False)
    fig.tight_layout()
    fig_legend(fig, modes=["eventual", "causal"], patches=True)
    p1 = save(fig, ctx.fig, "fig08_causal_cost")

    # Visibility CDFs from histograms, merged over repetitions.
    hists: dict[tuple[str, str], list[dict]] = {}
    for s in load_summaries(exp_dir):
        run = run_of(s)
        if s.get("error") or Path(run["workload"]).stem != "workload_a" or run["affinity"] != "sticky":
            continue
        for n in s.get("nodes") or []:
            hists.setdefault((run["mode"], run["topology"]), []).append(n["histograms"]["visibility_ns"])
    shown = [t for t in ["uniform", "asym6", "geo3"] if t in topos]
    fig, axes = plt.subplots(1, len(shown), figsize=(7.0, 2.1), squeeze=False)
    for ax, t in zip(axes[0], shown):
        for m in ["eventual", "causal"]:
            v, cdf = hist_cdf(merge_hist(hists.get((m, t), [])))
            if len(v):
                ax.plot(v / 1e6, cdf, color=COLOR[m], linestyle=DASH[m], label=m)
        ax.set_title(f"topology {t}")
        ax.set_xlabel("update visibility latency (ms)")
        ax.set_ylim(0, 1.01)
    axes[0][0].set_ylabel("CDF")
    fig.tight_layout()
    fig_legend(fig, modes=["eventual", "causal"], markers=False)
    p2 = save(fig, ctx.fig, "fig07_visibility_cdf")

    rows = []
    for (t, m, aff), g in a.groupby(["topology", "mode", "affinity"]):
        row = {"topology": t, "mode": m, "affinity": aff}
        for col, name, k in [("throughput", "throughput (ops/s)", 1), ("visibility_p50_us", "visibility p50 (ms)", 1e-3),
                             ("visibility_p99_us", "visibility p99 (ms)", 1e-3), ("buffered_fraction", "buffered (%)", 100),
                             ("session_wait_p99_us", "session wait p99 (ms)", 1e-3), ("peer_bytes_per_op", "bytes/op", 1)]:
            mm, hh, _ = mean_ci(g[col] * k)
            row[name] = fmt_ci(mm, hh, 1 if k != 1e-3 else 2)
        rows.append(row)
    md = write_table(pd.DataFrame(rows), ctx.tab, "tab07_causal_cost", "Causal-consistency cost decomposition, Workload A.")
    return ("## E3 — Where causal consistency's cost comes from (H2)\n\n" +
            ctx.figure(p1, "Fig. 8: visibility, buffering and session-wait cost of causal mode by topology.") + "\n" +
            ctx.figure(p2, "Fig. 7: update-visibility CDFs, eventual vs causal.") + "\n" + md)


# ── E4: anomaly matrix ───────────────────────────────────────────────────────

CHECKS = [("nonlin_keys", "non-linearizable\nkeys"), ("causal_violation_rate", "causal violations\n(per read)"),
          ("ryw_rate", "read-your-writes\nviolations"), ("mr_rate", "monotonic-read\nviolations"),
          ("stale_rate", "stale reads\n(per read)")]


def e4(ctx: Ctx, df: pd.DataFrame, exp_dir: Path) -> str:
    df = ok_runs(ctx, df, "E4")
    df["nonlin_keys"] = df["lin_illegal"] / df["lin_keys"]
    groups = [(m, aff) for m in MODES for aff in ["sticky", "random"] if ((df["mode"] == m) & (df["affinity"] == aff)).any()]
    mat = np.full((len(groups), len(CHECKS)), np.nan)
    for i, (m, aff) in enumerate(groups):
        g = df[(df["mode"] == m) & (df["affinity"] == aff)]
        for j, (col, _) in enumerate(CHECKS):
            mat[i, j] = g[col].mean()
    fig, ax = plt.subplots(figsize=(7.0, 0.32 * len(groups) + 0.9))
    from matplotlib.colors import LinearSegmentedColormap, PowerNorm
    cmap = LinearSegmentedColormap.from_list("seq", SEQ)
    ax.imshow(np.nan_to_num(mat), cmap=cmap, norm=PowerNorm(0.4, vmin=0, vmax=max(1e-9, np.nanmax(mat))), aspect="auto")
    for i in range(len(groups)):
        for j in range(len(CHECKS)):
            v = mat[i, j]
            pct = 100 * v
            txt = ("–" if not np.isfinite(v) else "0" if v == 0 else
                   f"{pct:.0f}%" if pct >= 10 else f"{pct:.1f}%" if pct >= 1 else f"{pct:.2g}%")
            ax.text(j, i, txt, ha="center", va="center", fontsize=7.5,
                    color="white" if np.isfinite(v) and v > 0.25 * np.nanmax(mat) else "#0b0b0b")
    ax.set_xticks(range(len(CHECKS)), [c[1] for c in CHECKS], rotation=0, fontsize=7)
    ax.set_yticks(range(len(groups)), [f"{m}, {aff} clients" for m, aff in groups])
    ax.grid(False)
    # 2 px surface gaps between cells
    ax.set_xticks(np.arange(len(CHECKS) + 1) - 0.5, minor=True)
    ax.set_yticks(np.arange(len(groups) + 1) - 0.5, minor=True)
    ax.grid(which="minor", color="white", linewidth=2)
    ax.tick_params(which="minor", length=0)
    for s in ax.spines.values():
        s.set_visible(False)
    ax.tick_params(length=0)
    ax.xaxis.tick_top()
    fig.tight_layout()
    p1 = save(fig, ctx.fig, "fig10_anomaly_matrix")

    # t-staleness CDFs.
    th: dict[str, list[dict]] = {}
    for s in load_summaries(exp_dir):
        v = s.get("verify")
        if v and not s.get("error"):
            th.setdefault(run_of(s)["mode"], []).append(v["staleness"]["t_staleness_hist"])
    fig, ax = plt.subplots(figsize=(3.4, 2.1))
    for m in ["eventual", "causal"]:
        v, c = hist_cdf(merge_hist(th.get(m, [])))
        if len(v):
            ax.plot(v / 1e6, c, color=COLOR[m], linestyle=DASH[m], label=m)
    ax.set_xscale("symlog", linthresh=1)
    ax.set_xlabel("t-staleness of stale reads (ms)")
    ax.set_ylabel("CDF")
    ax.legend(loc="lower right")
    fig.tight_layout()
    p2 = save(fig, ctx.fig, "fig11_staleness_cdf")

    rows = []
    for (m, aff, topo), g in df.groupby(["mode", "affinity", "topology"]):
        lin = g["linearizable"].astype(str).str.lower().eq("true")
        rows.append({"mode": m, "clients": aff, "topology": topo, "runs": len(g),
                     "linearizable runs": f"{int(lin.sum())}/{len(g)}",
                     "causal viol.": int(g["causal_violations"].sum()), "RYW viol.": int(g["ryw_violations"].sum()),
                     "MR viol.": int(g["mr_violations"].sum()),
                     "stale reads (%)": fmt_ci(*mean_ci(100 * g["stale_rate"])[:2], 2),
                     "unknown keys": int(g["lin_unknown"].fillna(0).sum()),
                     "histories capped": f"{int(g['history_truncated'].astype(str).str.lower().eq('true').sum())}/{len(g)}"})
    md = write_table(pd.DataFrame(rows), ctx.tab, "tab06_anomalies",
                     "Anomalies found by the history checkers (sums over runs). Capped histories were verified on their "
                     "first 400 000 operations; dropping operations cannot create violations, so counts are lower bounds.")
    facts = []
    for m in MODES:
        g = df[df["mode"] == m]
        if g.empty:
            continue
        lin = g["linearizable"].astype(str).str.lower().eq("true")
        facts.append((f"{m}: runs linearizable / causal violations / session violations",
                      f"{int(lin.sum())}/{len(g)} / {int(g['causal_violations'].sum())} / "
                      f"{int(g['ryw_violations'].sum() + g['mr_violations'].sum())}"))
    return ("## E4 — Anomaly matrix (H3)\n\n" + ctx.figure(p1, "Fig. 10: anomaly rates per mode and client affinity "
            "(mean over runs; 0 = never observed).") + "\n" + ctx.figure(p2, "Fig. 11: how stale the stale reads were.")
            + "\n" + facts_table(facts) + "\n" + md)


# ── E5: partition ────────────────────────────────────────────────────────────

def e5(ctx: Ctx, df: pd.DataFrame, exp_dir: Path) -> str:
    df = ok_runs(ctx, df, "E5")
    series: dict[str, dict[str, list[np.ndarray]]] = {}
    part = None
    for s in load_summaries(exp_dir):
        if s.get("error"):
            continue
        run, b = run_of(s), s["bench"]
        part = run.get("partition") or part
        homes = b.get("timeline_by_home") or []
        if not homes:
            continue
        n = max(len(h) for h in homes)

        def ok(h):
            return np.array([x["ok"] for x in h] + [0] * (n - len(h)), float) * 10  # per 100 ms → ops/s
        iso = int(run["partition"].split("@")[0]) - 1 if run.get("partition") else len(homes) - 1
        maj = sum(ok(h) for i, h in enumerate(homes) if i != iso)
        d = series.setdefault(run["mode"], {"majority side": [], "isolated replica": []})
        d["majority side"].append(maj)
        d["isolated replica"].append(ok(homes[iso]))
    modes = [m for m in MODES if m in series]
    if not modes:
        return ""
    fig, axes = plt.subplots(1, len(modes), figsize=(7.0, 2.1), sharey=False, squeeze=False)
    frm = to = None
    if part:
        span = part.split("@")[1].split("-")
        frm, to = (go_seconds(x) for x in span)
    for ax, m in zip(axes[0], modes):
        top = 0.0
        for side, ls in [("majority side", "-"), ("isolated replica", "--")]:
            arrs = series[m][side]
            n = min(len(x) for x in arrs) - 1  # drop the final, partial 100 ms slice
            y = np.mean([x[:n] for x in arrs], axis=0)
            top = max(top, float(y.max()) if len(y) else 0)
            ax.plot(np.arange(n) / 10, y, color=COLOR[m], linestyle=ls, linewidth=1.2)
        ax.set_ylim(0, top * 1.15 if top > 0 else 1)
        if frm is not None:
            ax.axvspan(frm, to, color="#f0efec", zorder=0)
            ax.text((frm + to) / 2, top * 1.12, "partition", ha="center", va="top", fontsize=6.5, color=MUTED)
        ax.set_title(m)
        ax.set_xlabel("time (s)")
    axes[0][0].set_ylabel("successful ops/s")
    from matplotlib.lines import Line2D
    fig.tight_layout()
    fig.legend(handles=[Line2D([], [], color=INK2, linestyle="-", linewidth=1.2, label="clients of replicas 1–2 (majority side)"),
                        Line2D([], [], color=INK2, linestyle="--", linewidth=1.2, label="clients of replica 3 (isolated)")],
               loc="lower center", bbox_to_anchor=(0.5, 1.0), ncol=2, frameon=False)
    p = save(fig, ctx.fig, "fig12_partition_timeline")

    rows = []
    for m in modes:
        g = df[df["mode"] == m]
        av = {}
        for side in ["majority side", "isolated replica"]:
            arrs = series[m][side]
            vals = []
            for x in arrs:
                if frm is not None:
                    before = x[int(2 * 10):int(frm * 10)].mean() if frm > 2 else x[: int(frm * 10)].mean()
                    during = x[int(frm * 10) + 5:int(to * 10)].mean()
                    vals.append(100 * during / before if before > 0 else np.nan)
            av[side] = mean_ci(vals)
        rec = {}
        for side in ["majority side", "isolated replica"]:
            vals = []
            for x in series[m][side]:
                if frm is None:
                    continue
                before = x[min(20, int(frm * 10) - 1):int(frm * 10)].mean()
                after = x[int(to * 10):]
                ok = np.nonzero(after >= 0.9 * before)[0]
                # recovery: from the heal until a 100 ms slice is back within 10% of the pre-partition rate
                vals.append(ok[0] / 10 if len(ok) else np.nan)
            rec[side] = mean_ci(vals)
        lin = g["linearizable"].astype(str).str.lower().eq("true")
        rows.append({"mode": m, "majority throughput during partition (% of before)": fmt_ci(*av["majority side"][:2], 0),
                     "isolated replica (% of before)": fmt_ci(*av["isolated replica"][:2], 0),
                     "recovery after heal, majority / isolated (s)": f"{fmt_ci(*rec['majority side'][:2], 1)} / {fmt_ci(*rec['isolated replica'][:2], 1)}",
                     "linearizable runs": f"{int(lin.sum())}/{len(g)}" if g["lin_keys"].notna().any() else "–",
                     "causal viol.": int(g["causal_violations"].sum())})
    md = write_table(pd.DataFrame(rows), ctx.tab, "tab08_partition", "Availability during a partition isolating replica 3.")
    return ("## E5 — Partition (H4)\n\n" + ctx.figure(p, "Fig. 12: successful operations per second on each side "
            "of the partition (mean over runs).") + "\n" + md)


# ── E8: triangle-inequality sweep ────────────────────────────────────────────

def e8(ctx: Ctx, df: pd.DataFrame) -> str:
    df = ok_runs(ctx, df, "E8")
    df["k"] = df["topology"].str.replace("asym", "", regex=False).astype(float)
    ks = sorted(df["k"].unique())
    fig, axes = plt.subplots(1, 3, figsize=(7.0, 2.2))
    c = df[df["mode"] == "causal"]
    g = agg(c, ["k"], "buffered_fraction").sort_values("k")
    mode_line(axes[0], g["k"], g["mean"] * 100, "causal", err=g["ci"] * 100, label=False)
    axes[0].set_title("updates held in causal buffer (%)")
    for m in ["eventual", "causal"]:
        g = agg(df[df["mode"] == m], ["k"], "visibility_p50_us").sort_values("k")
        mode_line(axes[1], g["k"], g["mean"] / 1000, m, err=g["ci"] / 1000, label=False)
    axes[1].set_title("median update visibility (ms)")
    e = df[df["mode"] == "eventual"]
    g = agg(e, ["k"], "causal_violations").sort_values("k")
    mode_line(axes[2], g["k"], g["mean"], "eventual", err=g["ci"], label=False)
    axes[2].set_title("eventual: causal violations per run")
    for ax in axes:
        ax.axvline(2, color=MUTED, linestyle=":", linewidth=1)
        ax.set_xlabel("slow-link factor k  (d13 = k·d)")
        ax.set_ylim(bottom=0)
    # Counts span 0 to ~1000: symmetric log keeps zero at zero and shows each decade.
    from matplotlib.ticker import FuncFormatter
    axes[2].set_yscale("symlog", linthresh=1)
    axes[2].set_ylim(0, max(1.0, float((g["mean"] + g["ci"].fillna(0)).max())) * 2)
    axes[2].yaxis.set_major_formatter(FuncFormatter(lambda v, _p: f"{v:g}"))
    fig.tight_layout()
    fig_legend(fig, modes=["eventual", "causal"])
    p = save(fig, ctx.fig, "fig15_triangle_sweep")

    rows, facts = [], []
    for k in ks:
        row = {"k": f"{k:g}", "TIV": "yes" if k > 2 else "no"}
        gc, ge = c[c["k"] == k], e[e["k"] == k]
        bm, bh, n = mean_ci(100 * gc["buffered_fraction"])
        row["causal buffered (%)"] = fmt_ci(bm, bh, 2)
        row["causal visibility p50 (ms)"] = fmt_ci(*mean_ci(gc["visibility_p50_us"] / 1000)[:2], 2)
        row["eventual visibility p50 (ms)"] = fmt_ci(*mean_ci(ge["visibility_p50_us"] / 1000)[:2], 2)
        row["eventual runs with causal violations"] = f"{int((ge['causal_violations'] > 0).sum())}/{len(ge)}"
        row["causal violations (causal mode)"] = int(gc["causal_violations"].sum())
        rows.append(row)
    no, yes = e[e["k"] <= 2], e[e["k"] > 2]
    if len(no) and len(yes):
        a, b = int((yes["causal_violations"] > 0).sum()), int((no["causal_violations"] > 0).sum())
        p_f = stats.fisher_exact([[a, len(yes) - a], [b, len(no) - b]]).pvalue
        facts.append(("eventual runs with causal violations, k > 2 vs k ≤ 2", f"{a}/{len(yes)} vs {b}/{len(no)} (Fisher exact p = {p_f:.2g})"))
    cb_no, cb_yes = c[c["k"] <= 2]["buffered_fraction"], c[c["k"] > 2]["buffered_fraction"]
    if len(cb_no) and len(cb_yes):
        facts.append(("causal buffered fraction, k ≤ 2 (max) vs k > 2 (min)", f"{100 * cb_no.max():.3f}% vs {100 * cb_yes.min():.2f}%"))
    md = write_table(pd.DataFrame(rows), ctx.tab, "tab12_triangle_sweep",
                     "Triangle-inequality sweep: one link k times slower (base 10 ms one-way), sticky clients, Workload A.")
    return ("## E8 — Triangle-inequality sweep\n\n" + ctx.figure(p, "Fig. 15: causal buffering, visibility and eventual-mode "
            "anomalies as one link slows down; the dotted line marks k = 2, beyond which the triangle inequality is violated.")
            + "\n" + facts_table(facts) + "\n" + md)


# ── E6 / E7: scale and skew ──────────────────────────────────────────────────

def dot_plot(ctx: Ctx, df: pd.DataFrame, xcol: str, xorder: list, xlabels: list[str], panels: list[tuple], name: str, caption: str) -> str:
    fig, axes = plt.subplots(1, len(panels), figsize=(7.0, 2.1), squeeze=False)
    for ax, (filt, col, k, title, logy) in zip(axes[0], panels):
        sub = df[filt(df)]
        for m in MODES:
            g = agg(sub[sub["mode"] == m], [xcol], col).set_index(xcol).reindex(xorder)
            if g["mean"].notna().any():
                mode_line(ax, range(len(xorder)), g["mean"] * k, m, err=g["ci"] * k, label=False)
        ax.set_xticks(range(len(xorder)), xlabels)
        ax.set_title(title)
        if logy:
            log_axis(ax, "y")
    fig.tight_layout()
    fig_legend(fig)
    return ctx.figure(save(fig, ctx.fig, name), caption)


def e6(ctx: Ctx, df: pd.DataFrame) -> str:
    df = ok_runs(ctx, df, "E6")
    panels = []
    for d in sorted(df["delay_ms"].unique()):
        panels.append((lambda x, d=d: x["delay_ms"] == d, "throughput", 1, f"throughput, d = {d:g} ms", True))
        panels.append((lambda x, d=d: x["delay_ms"] == d, "update_p50_us", 1e-3, f"write p50 (ms), d = {d:g} ms", True))
    fig = dot_plot(ctx, df, "nodes", [3, 5], ["3 replicas", "5 replicas"], panels, "fig13_cluster_size",
                   "Fig. 13: effect of cluster size.")
    rows = []
    for (d, n, m), g in df.groupby(["delay_ms", "nodes", "mode"]):
        rows.append({"d (ms)": f"{d:g}", "replicas": n, "mode": m, "throughput": fmt_ci(*mean_ci(g["throughput"])[:2], 0),
                     "write p50 (ms)": fmt_ci(*mean_ci(g["update_p50_us"] / 1000)[:2], 2),
                     "msgs/op": fmt_ci(*mean_ci(g["peer_msgs_per_op"])[:2], 2)})
    return "## E6 — Cluster size (H5)\n\n" + fig + "\n" + write_table(pd.DataFrame(rows), ctx.tab, "tab10_cluster_size", "3 vs 5 replicas.")


def e7(ctx: Ctx, df: pd.DataFrame) -> str:
    df = ok_runs(ctx, df, "E7")
    df["skew"] = np.where(df["distribution"] == "uniform", "uniform", "zipf " + df["theta"].astype(str))
    order = [s for s in ["uniform", "zipf 0.5", "zipf 0.99"] if s in set(df["skew"])]
    panels = [(lambda x: x.index == x.index, "throughput", 1, "throughput (ops/s)", True),
              (lambda x: x.index == x.index, "update_p99_us", 1e-3, "write p99 (ms)", True),
              (lambda x: x.index == x.index, "stale_rate", 100, "stale reads (%)", False)]
    fig = dot_plot(ctx, df, "skew", order, order, panels, "fig14_skew", "Fig. 14: sensitivity to key skew (Workload A, d = 10 ms).")
    rows = []
    for (s, m), g in df.groupby(["skew", "mode"]):
        rows.append({"keys": s, "mode": m, "throughput": fmt_ci(*mean_ci(g["throughput"])[:2], 0),
                     "write-back rate (%)": fmt_ci(*mean_ci(100 * g["writeback_rate"])[:2], 2),
                     "stale reads (%)": fmt_ci(*mean_ci(100 * g["stale_rate"])[:2], 2),
                     "causal viol.": int(g["causal_violations"].sum())})
    return "## E7 — Key skew\n\n" + fig + "\n" + write_table(pd.DataFrame(rows), ctx.tab, "tab11_skew", "Key-skew sensitivity.")


# ── report ───────────────────────────────────────────────────────────────────

EXPERIMENTS = ["e1_throughput_latency", "e2_delay_sweep", "e3_causal_cost", "e4_anomalies",
               "e5_partition", "e6_cluster_size", "e7_skew", "e8_triangle_sweep"]


def environment(root: Path) -> str:
    """Testbed table from the campaign's own manifests (never the smoke test's)."""
    ms = [json.loads((root / e / "manifest.json").read_text()) for e in EXPERIMENTS if (root / e / "manifest.json").exists()]
    if not ms:
        return ""
    e = ms[0]
    gov = sorted({m.get("cpu_governor") or "–" for m in ms})
    rows = [("CPU", f"{e.get('cpu')} ({e.get('num_cpu')} logical CPUs)"), ("Memory", e.get("mem_total", "")),
            ("Kernel", e.get("kernel", "")), ("Go", e.get("go_version", "")),
            ("CPU governor / boost", f"{', '.join(gov)} / {e.get('cpu_boost') or '–'}" + (" ⚠ differs between experiments" if len(gov) > 1 else "")),
            ("Git commit", f"{(e.get('git_commit') or '')[:12]}{' (dirty)' if e.get('git_dirty') else ''}"),
            ("Experiments", f"{len(ms)} ({', '.join(m['spec'] for m in ms)})")]
    return "## Testbed\n\n" + facts_table(rows)


def main() -> None:
    root = Path(sys.argv[1] if len(sys.argv) > 1 else "results")
    style()
    ctx = Ctx(root)
    parts = [f"# TriConsist — experiment report\n\nGenerated {datetime.now():%Y-%m-%d %H:%M} from `{root}`. "
             "Numbers are mean ± 95% CI over repetitions (no CI when a configuration ran once).\n", environment(root)]
    plan = [("e1_throughput_latency", lambda df, d: e1(ctx, df)),
            ("e2_delay_sweep", lambda df, d: e2(ctx, df) + "\n" + cost(ctx, df)),
            ("e3_causal_cost", lambda df, d: e3(ctx, df, d)),
            ("e4_anomalies", lambda df, d: e4(ctx, df, d)),
            ("e5_partition", lambda df, d: e5(ctx, df, d)),
            ("e6_cluster_size", lambda df, d: e6(ctx, df)),
            ("e7_skew", lambda df, d: e7(ctx, df)),
            ("e8_triangle_sweep", lambda df, d: e8(ctx, df))]
    for name, fn in plan:
        d = root / name
        df = load_runs(d)
        if df is None:
            continue
        try:
            parts.append(fn(df, d))
            print(f"{name}: {len(df)} runs")
        except Exception as exc:  # keep going: a partial report beats none
            ctx.warnings.append(f"{name}: analysis failed: {exc!r}")
            print(f"{name}: FAILED {exc!r}", file=sys.stderr)
    if ctx.warnings:
        parts.append("## Warnings\n\n" + "".join(f"- {w}\n" for w in ctx.warnings))
    (root / "REPORT.md").write_text("\n".join(p for p in parts if p))
    print(f"wrote {root / 'REPORT.md'}")


if __name__ == "__main__":
    main()
