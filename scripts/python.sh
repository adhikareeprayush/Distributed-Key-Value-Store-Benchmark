# Sourced by the scripts: sets PY to a Python 3 that has the analysis packages
# (numpy, scipy, pandas, matplotlib). Override with PYTHON=/path/to/python3.
for cand in "${PYTHON:-}" python3 /usr/bin/python3; do
  [[ -n "$cand" ]] || continue
  if "$cand" -c 'import numpy, scipy, pandas, matplotlib' 2>/dev/null; then PY="$cand"; break; fi
done
[[ -n "${PY:-}" ]] || { echo "need a python3 with numpy, scipy, pandas, matplotlib (set PYTHON=...)" >&2; exit 1; }
