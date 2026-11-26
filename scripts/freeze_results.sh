#!/usr/bin/env bash
# Freeze a finished campaign so later runs cannot overwrite it, and package it
# for archiving (e.g. Zenodo).
#
#   scripts/freeze_results.sh campaign-2026-10-06              # moves results/latest
#   SRC=results/pilot-latest scripts/freeze_results.sh pilot-2026-10-06
#
# Produces:
#   results/<name>/                        experiment dirs, figures, tables, REPORT.md
#   results/<name>/SHA256SUMS              checksums of every file in the campaign
#   results/<name>/CAMPAIGN.md             what, when, environment, code version
#   results/archives/<name>.tar.gz         the whole campaign (raw data included)
#   results/archives/<name>-source.tar.gz  the exact source tree that produced it
set -euo pipefail
cd "$(dirname "$0")/.."

name="${1:?usage: freeze_results.sh <name>}"
src="${SRC:-results/latest}"
dst="results/$name"
[[ -d "$src" ]] || { echo "no campaign at $src" >&2; exit 1; }
[[ -e "$dst" ]] && { echo "$dst already exists" >&2; exit 1; }

mv "$src" "$dst"
python3 analysis/report.py "$dst" >/dev/null

commit="$(git rev-parse HEAD 2>/dev/null || echo none)"
dirty="$(git status --porcelain 2>/dev/null | grep -qv '^?? results/' && echo yes || echo no)"
first_manifest="$(ls "$dst"/e*/manifest.json 2>/dev/null | head -1 || true)"

{
  echo "# Campaign $name"
  echo
  echo "Frozen $(date -Iseconds) by scripts/freeze_results.sh."
  echo
  echo "| Item | Value |"
  echo "|---|---|"
  echo "| Experiments | $(ls -d "$dst"/e*_*/ 2>/dev/null | xargs -n1 basename | tr '\n' ' ') |"
  echo "| Runs | $(cat "$dst"/e*_*/runs.csv 2>/dev/null | grep -vc '^id,' || true) |"
  echo "| Git commit | $commit (uncommitted changes: $dirty) |"
  echo "| Source snapshot | results/archives/$name-source.tar.gz |"
  if [[ -n "$first_manifest" ]]; then
    python3 - "$first_manifest" <<'PY'
import json, sys
m = json.load(open(sys.argv[1]))
for k in ["cpu", "num_cpu", "mem_total", "kernel", "go_version", "cpu_governor", "cpu_boost"]:
    print(f"| {k} | {m.get(k, '')} |")
PY
  fi
  echo
  echo "Regenerate figures, tables and REPORT.md: \`python3 analysis/report.py $dst\`."
  echo "Verify integrity: \`(cd $dst && sha256sum -c SHA256SUMS)\`."
} > "$dst/CAMPAIGN.md"
[[ -f "$dst/NOTES.md" ]] && { echo; cat "$dst/NOTES.md"; } >> "$dst/CAMPAIGN.md"

(cd "$dst" && find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS)

mkdir -p results/archives
tar -C results -czf "results/archives/$name.tar.gz" "$name"
snapshot_files() { # tracked + untracked source files that exist on disk
  git ls-files -co --exclude-standard -z \
    | grep -zv -e '^results/' -e '^_legacy/' -e '^docs/reference/' \
    | while IFS= read -r -d '' f; do if [[ -f "$f" ]]; then printf '%s\0' "$f"; fi; done
}
snapshot_files | tar --null -czf "results/archives/$name-source.tar.gz" -T -
(cd results/archives && sha256sum "$name.tar.gz" "$name-source.tar.gz" > "$name.sha256")

echo "frozen: $dst"
ls -lh "results/archives/$name"*
