"""Shared helpers for the analysis: loading results, statistics, plot style, tables."""
from __future__ import annotations

import json
import math
from pathlib import Path

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt  # noqa: E402
import numpy as np  # noqa: E402
import pandas as pd  # noqa: E402
from scipy import stats  # noqa: E402

# ── identity encoding ────────────────────────────────────────────────────────
# Fixed categorical order (validated: CVD ΔE ≥ 9.2, normal-vision ΔE ≥ 24 on white).
# Colour follows the mode everywhere; markers and dashes are the secondary channel
# so figures survive grayscale printing.
MODES = ["eventual", "causal"]
COLOR = {"eventual": "#2a78d6", "causal": "#eb6834"}
MARKER = {"eventual": "o", "causal": "s"}
DASH = {"eventual": "-", "causal": "--"}
INK, INK2, MUTED = "#0b0b0b", "#52514e", "#898781"
GRID, AXIS = "#e1e0d9", "#c3c2b7"
SEQ = ["#ffffff", "#cde2fb", "#9ec5f4", "#6da7ec", "#3987e5", "#256abf", "#184f95", "#0d366b"]

WORKLOAD_LABEL = {
    "workload_b": "B (5% writes)", "workload_a": "A (50% writes)", "workload_write_heavy": "W (90% writes)",
}
WORKLOAD_SHORT = {"workload_b": "B", "workload_a": "A", "workload_write_heavy": "W"}
WORKLOAD_ORDER = ["workload_b", "workload_a", "workload_write_heavy"]


def style() -> None:
    plt.rcParams.update({
        "font.family": "sans-serif",
        "font.sans-serif": ["Liberation Sans", "DejaVu Sans"],
        "font.size": 8, "axes.titlesize": 8.5, "axes.labelsize": 8,
        "xtick.labelsize": 7, "ytick.labelsize": 7, "legend.fontsize": 7,
        "text.color": INK, "axes.labelcolor": INK2, "xtick.color": INK2, "ytick.color": INK2,
        "axes.edgecolor": AXIS, "axes.linewidth": 0.8,
        "axes.spines.top": False, "axes.spines.right": False,
        "axes.grid": True, "grid.color": GRID, "grid.linewidth": 0.6, "grid.linestyle": "-",
        "axes.axisbelow": True,
        "lines.linewidth": 1.5, "lines.markersize": 5, "lines.solid_capstyle": "round",
        "legend.frameon": False, "figure.dpi": 150, "savefig.dpi": 300,
        "savefig.bbox": "tight", "savefig.pad_inches": 0.03,
        "figure.facecolor": "white", "axes.facecolor": "white",
    })


def mode_line(ax, x, y, mode, err=None, label=True, **kw):
    """Plot one mode's series with its colour, marker and dash; optional CI band."""
    x, y = np.asarray(x, float), np.asarray(y, float)
    ax.plot(x, y, color=COLOR[mode], marker=MARKER[mode], linestyle=DASH[mode],
            markeredgecolor="white", markeredgewidth=0.8, label=mode if label else None, **kw)
    if err is not None:
        e = np.asarray(err, float)
        ok = np.isfinite(e)
        if ok.any():
            ax.fill_between(x[ok], (y - e)[ok], (y + e)[ok], color=COLOR[mode], alpha=0.12, linewidth=0)


def _plain(v, _pos=None) -> str:
    if v >= 1000:
        return f"{v / 1000:g}k"
    return f"{v:g}"


def log_axis(ax, axis: str = "y") -> None:
    """Log scale with plain major labels (1, 10, 100, 1k) and unlabeled minor ticks."""
    from matplotlib.ticker import FuncFormatter, LogLocator, NullFormatter
    a = ax.yaxis if axis == "y" else ax.xaxis
    (ax.set_yscale if axis == "y" else ax.set_xscale)("log")
    lo, hi = ax.get_ylim() if axis == "y" else ax.get_xlim()
    narrow = lo > 0 and hi / lo < 100  # under two decades: also label 2× and 5× ticks
    a.set_major_locator(LogLocator(base=10, subs=(1.0, 2.0, 5.0) if narrow else (1.0,)))
    a.set_major_formatter(FuncFormatter(_plain))
    a.set_minor_formatter(NullFormatter())


def mode_handles(modes=None, markers=True):
    from matplotlib.lines import Line2D
    return [Line2D([], [], color=COLOR[m], marker=MARKER[m] if markers else None, linestyle=DASH[m],
                   markeredgecolor="white", markeredgewidth=0.8, label=m) for m in (modes or MODES)]


def mode_legend(ax, modes=None, **kw) -> None:
    """Legend listing every mode (identity never depends on which series a panel has)."""
    ax.legend(handles=mode_handles(modes), **kw)


def fig_legend(fig, extra=None, modes=None, markers=True, patches=False) -> None:
    """One legend row above all panels, so it never covers data. patches=True
    uses colour swatches (for bar charts) instead of line keys."""
    if patches:
        from matplotlib.patches import Patch
        handles = [Patch(color=COLOR[m], label=m) for m in (modes or MODES)] + list(extra or [])
    else:
        handles = mode_handles(modes, markers) + list(extra or [])
    fig.legend(handles=handles, loc="lower center", bbox_to_anchor=(0.5, 1.0), ncol=len(handles), frameon=False)


def save(fig, out: Path, name: str) -> list[str]:
    out.mkdir(parents=True, exist_ok=True)
    paths = []
    for ext in ("pdf", "png"):
        p = out / f"{name}.{ext}"
        # no creation date: regenerating a frozen campaign must reproduce its checksums
        fig.savefig(p, metadata={"CreationDate": None} if ext == "pdf" else None)
        paths.append(str(p))
    plt.close(fig)
    return paths


# ── loading ──────────────────────────────────────────────────────────────────

def load_runs(exp_dir: Path) -> pd.DataFrame | None:
    p = exp_dir / "runs.csv"
    if not p.exists():
        return None
    df = pd.read_csv(p, keep_default_na=True)
    if df.empty:
        return None
    df["error"] = df["error"].fillna("")
    df["workload_label"] = df["workload"].map(WORKLOAD_LABEL).fillna(df["workload"])
    return df


def load_summaries(exp_dir: Path):
    for p in sorted((exp_dir / "runs").glob("*/summary.json")):
        with open(p) as f:
            yield json.load(f)


def hist_cdf(snapshot: dict) -> tuple[np.ndarray, np.ndarray]:
    """CDF points (value, cumulative fraction) from a metrics.Snapshot."""
    b = snapshot.get("buckets") or []
    if not b:
        return np.array([]), np.array([])
    v = np.array([x[0] for x in b], float)
    c = np.cumsum([x[1] for x in b]).astype(float)
    return v, c / c[-1]


def merge_hist(snaps: list[dict]) -> dict:
    acc: dict[int, int] = {}
    for s in snaps:
        for v, c in s.get("buckets") or []:
            acc[v] = acc.get(v, 0) + c
    return {"buckets": sorted([k, c] for k, c in acc.items()), "count": sum(acc.values())}


def hist_quantile(snapshot: dict, q: float) -> float:
    v, c = hist_cdf(snapshot)
    if len(v) == 0:
        return float("nan")
    return float(v[np.searchsorted(c, q)])


# ── statistics ───────────────────────────────────────────────────────────────

def mean_ci(x, conf: float = 0.95) -> tuple[float, float, int]:
    """Mean and half-width of the Student-t confidence interval (NaN if n < 2)."""
    a = np.asarray(pd.Series(x).dropna(), float)
    n = len(a)
    if n == 0:
        return float("nan"), float("nan"), 0
    m = float(a.mean())
    if n < 2:
        return m, float("nan"), n
    h = float(stats.t.ppf((1 + conf) / 2, n - 1) * a.std(ddof=1) / math.sqrt(n))
    return m, h, n


def agg(df: pd.DataFrame, by: list[str], col: str) -> pd.DataFrame:
    """Group, then mean ± CI of col over repetitions."""
    rows = []
    for key, g in df.groupby(by, dropna=False):
        key = key if isinstance(key, tuple) else (key,)
        m, h, n = mean_ci(g[col])
        rows.append(dict(zip(by, key), mean=m, ci=h, n=n))
    return pd.DataFrame(rows)


def holm(pvals: list[float]) -> list[float]:
    order = np.argsort(pvals)
    m = len(pvals)
    adj = [0.0] * m
    running = 0.0
    for rank, i in enumerate(order):
        running = max(running, (m - rank) * pvals[i])
        adj[i] = min(1.0, running)
    return adj


def pairwise_modes(df: pd.DataFrame, col: str, within: list[str]) -> pd.DataFrame:
    """Compare every pair of modes within each group on the run means of col.

    Welch's t-test on log(col): the ratio of geometric means is the effect size
    and its 95% CI comes from the same t interval. p-values are Holm-adjusted
    across all comparisons. (Rank tests are unusable here: with 5 runs per group
    Mann-Whitney cannot go below p = 0.0079, which no correction survives.)"""
    rows = []
    for key, g in df.groupby(within, dropna=False):
        key = key if isinstance(key, tuple) else (key,)
        for i, a in enumerate(MODES):
            for b in MODES[i + 1:]:
                xa = np.log(g.loc[g["mode"] == a, col].dropna().astype(float))
                xb = np.log(g.loc[g["mode"] == b, col].dropna().astype(float))
                if len(xa) < 2 or len(xb) < 2:
                    continue
                t = stats.ttest_ind(xa, xb, equal_var=False)
                va, vb = xa.var(ddof=1) / len(xa), xb.var(ddof=1) / len(xb)
                se = math.sqrt(va + vb)
                dof = (va + vb) ** 2 / ((va**2 / (len(xa) - 1) if va else 0) + (vb**2 / (len(xb) - 1) if vb else 0) or 1e-300)
                diff = xa.mean() - xb.mean()
                h = stats.t.ppf(0.975, dof) * se if se > 0 else 0.0
                rows.append(dict(zip(within, key), a=a, b=b, ratio=math.exp(diff),
                                 lo=math.exp(diff - h), hi=math.exp(diff + h), p=float(t.pvalue)))
    out = pd.DataFrame(rows)
    if not out.empty:
        out["p_holm"] = holm(out["p"].fillna(1.0).tolist())
    return out


def fmt_ci(m: float, h: float, digits: int = 1) -> str:
    if not np.isfinite(m):
        return "–"
    if not np.isfinite(h):
        return f"{m:,.{digits}f}"
    return f"{m:,.{digits}f} ± {h:,.{digits}f}"


# ── tables ───────────────────────────────────────────────────────────────────

def write_table(df: pd.DataFrame, out: Path, name: str, caption: str) -> str:
    """Write df as Markdown and LaTeX (booktabs); return the Markdown."""
    out.mkdir(parents=True, exist_ok=True)
    cols = [str(c) for c in df.columns]
    cells = [[str(v) for v in row] for row in df.itertuples(index=False)]
    md = "| " + " | ".join(cols) + " |\n|" + "|".join("---" for _ in cols) + "|\n"
    md += "".join("| " + " | ".join(r) + " |\n" for r in cells)
    (out / f"{name}.md").write_text(f"{caption}\n\n{md}")

    def esc(s: str) -> str:
        return (s.replace("\\", "\\textbackslash{}").replace("&", "\\&").replace("%", "\\%")
                 .replace("_", "\\_").replace("±", "$\\pm$").replace("µ", "$\\mu$")
                 .replace("θ", "$\\theta$").replace("×", "$\\times$").replace("–", "--"))
    tex = ["\\begin{table}[t]", "\\centering", "\\small", f"\\caption{{{esc(caption)}}}",
           f"\\label{{tab:{name}}}", "\\begin{tabular}{" + "l" * len(cols) + "}", "\\toprule",
           " & ".join(esc(c) for c in cols) + " \\\\", "\\midrule"]
    tex += [" & ".join(esc(c) for c in r) + " \\\\" for r in cells]
    tex += ["\\bottomrule", "\\end{tabular}", "\\end{table}"]
    (out / f"{name}.tex").write_text("\n".join(tex) + "\n")
    return md
