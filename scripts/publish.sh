#!/usr/bin/env bash
# Regenerate figures, tables, numbers.tex and REPORT.md for a campaign and copy them into
# the report (latex-project-report/) and the paper (paper/generated/).
#
#   scripts/publish.sh results/campaign-2026-11-27
#
# For a frozen campaign (one with SHA256SUMS) the raw data must still match the
# checksums, or nothing is published. Derived files (REPORT.md, numbers.tex,
# figures/, tables/) are regenerated; if analysis/ changed since the freeze they
# differ from SHA256SUMS, and a warning says how to resolve that.
set -euo pipefail
cd "$(dirname "$0")/.."
source scripts/python.sh
dir="${1:?usage: publish.sh results/<campaign>}"
derived='  \./(REPORT\.md|numbers\.tex|figures/|tables/)'
if [[ -f "$dir/SHA256SUMS" ]]; then
  if ! (cd "$dir" && grep -Ev "$derived" SHA256SUMS | sha256sum -c --quiet --strict -); then
    echo "publish: raw data in $dir no longer match its SHA256SUMS; not publishing." >&2
    exit 1
  fi
  echo "publish: raw data of $dir verified against SHA256SUMS"
fi
"$PY" analysis/report.py "$dir" --publish
if [[ -f "$dir/SHA256SUMS" ]]; then
  changed="$(cd "$dir" && grep -E "$derived" SHA256SUMS | sha256sum -c --quiet - 2>/dev/null \
             | sed -n 's/: FAILED.*//p' | tr '\n' ' ' || true)"
  if [[ -n "$changed" ]]; then
    cat >&2 <<EOF
WARNING: derived files of the frozen campaign differ from its SHA256SUMS: $changed
  The raw data are intact; analysis/ changed since the campaign was frozen, so the published
  numbers come from the current analysis code, not the one in the source snapshot. Either
  - keep the new analysis: note it in $dir/NOTES.md, then refresh the checksums:
      (cd $dir && find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum > SHA256SUMS)
  - or restore the frozen analysis code and rerun this script.
EOF
  fi
fi
echo "Now re-read the statements listed in docs/RESEARCH_PLAN.md §4 against $dir/REPORT.md."
