#!/usr/bin/env bash
# Independent settlement path: ingest final stats, grade immutable forecasts,
# then let the shared daily workflow synchronize and publish. No odds capture,
# training, V3 selection, or replacement of frozen lines is performed.
set -euo pipefail
export PYTHONUTF8=1
export TZ=America/New_York
source "$(dirname "${BASH_SOURCE[0]}")/stage_timing.sh"
export STAGE_TIMING_FILE=run_evidence/runtime/settle.tsv
stage_timing_init
year=$(date +%Y)
month=$((10#$(date +%m)))
if [ "$month" -ge 8 ]; then season=$year; else season=$((year-1)); fi
# Do not fall back to a full-season download in the short settlement workflow.
test -s "data/stats_${season}.jsonl" || { echo "Cached season missing; full Daily bootstrap required" >&2; exit 1; }
echo "== SETTLE: refresh final stats with overlapping recent dates =="
# Retry only the incremental input stage. Never repeat settlement writes.
refresh_finals() {
  local attempt status usable=0
  for attempt in 1 2 3; do
    if go run ./cmd/pull stats -seasons "$season" -new; then
      usable=1
      if python3 scripts/final_coverage.py "data/stats_${season}.jsonl"; then
        return 0
      else
        status=$?
      fi
      if (( status != 3 )); then
        echo "::warning::Final coverage could not be verified. Keeping strict graders enabled."
        return 0
      fi
    else
      status=$?
    fi
    if (( attempt == 3 )); then
      if (( usable )); then
        echo "::warning::Incomplete final coverage after three attempts. Grade verified rows only."
        return 0
      fi
      echo "::error::Final stats ingestion failed after three attempts; grading stopped"
      return "$status"
    fi
    echo "::warning::Final stats attempt $attempt failed ($status), retrying"
    sleep "$((30 * attempt))"
  done
}
export -f refresh_finals
export season
timed_stage timeout 720s bash -eu -c refresh_finals
echo "== SETTLE: verify and grade original forecasts =="
timed_stage go run ./cmd/settle
timed_stage go run ./cmd/combos settle
timed_stage go run ./cmd/v2 settle
timed_stage go run ./cmd/v3 -settle
timed_stage go run ./cmd/games -settle
echo "== SETTLE: complete; publication handled by shared serialized workflow =="
