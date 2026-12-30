#!/usr/bin/env bash
# Fast pregame path. Reuse the most recent cached season/tracking/model state.
# Never downloads an entire season or backfills odds. V2 weights stay fixed;
# V3 reuses its cached recipe or attempts a bounded earlier-data repair.
# The bounded game step reuses a recent study, or tries to seed it if absent.
# Fresh injuries, prices and lines remain mandatory for a valid pick update.
set -euo pipefail
export PYTHONUTF8=1
source "$(dirname "${BASH_SOURCE[0]}")/stage_timing.sh"
export STAGE_TIMING_FILE=run_evidence/runtime/fast.tsv
stage_timing_init

year=$(date +%Y)
month=$((10#$(date +%m)))
if [ "$month" -ge 8 ]; then season=$year; else season=$((year-1)); fi
policy="${WRAITH_V2_ROTATION_POLICY:-rotation-v5}"
case "$policy" in
  rotation-v4|rotation-v5) ;;
  *) echo "Unknown V2 policy: $policy" >&2; exit 2 ;;
esac

echo "== FAST: verify cached season stats and trained model =="
test -s "data/stats_${season}.jsonl" || { echo "Cached season stats absent; run full Daily once to seed data before using Fast." >&2; exit 1; }
test -s data/model.json || { echo "Missing trained model; run the full Daily/bootstrap." >&2; exit 1; }
test -s data/calibration.json || { echo "Missing calibration; run the full Daily/bootstrap." >&2; exit 1; }

echo "== FAST: grade V2 singles and combos from cached final box scores =="
# Bounded recovery before quote capture if scheduled settlement missed games.
if python3 scripts/final_coverage.py "data/stats_${season}.jsonl"; then
  echo "No missing prior-slate games detected"
else
  coverage_status=$?
  if [ "$coverage_status" = 3 ]; then
    timed_stage timeout 120s go run ./cmd/pull stats -seasons "$season" -new || echo "::warning::Final stats refresh unavailable; grades may remain pending"
    python3 scripts/final_coverage.py "data/stats_${season}.jsonl" || echo "::warning::Prior slate still incomplete; unresolved games remain pending"
  else
    echo "::warning::Could not check final coverage; using verified cached grades only"
  fi
fi
# Run before the empty-slate exit so yesterday's combos still get graded off-night.
timed_stage go run ./cmd/v2 settle || echo "V2 settlement unavailable; previous record retained"
timed_stage go run ./cmd/v3 -settle -quick || echo "V3 settlement unavailable; record remains pending"
timed_stage go run ./cmd/games -settle || echo "Game-market settlement unavailable; previous record retained"

echo "== FAST: refresh independent V3 recipe (cached when inputs match) =="
timed_stage python3 scripts/auto_train_v3.py --timeout 90 --reuse-verified
# Keep Go compilation outside the quote age and prediction budgets.
predict_bin=$(mktemp)
trap 'rm -f "$predict_bin"' EXIT
timed_stage go build -o "$predict_bin" ./cmd/predict
echo "== FAST: fetch NEW pregame sportsbook lines, game odds and injury statuses =="
# Do not fall back to yesterday's sportsbook odds if this fails.
# Only a complete roster with a verified capture <=30 minutes old can be reused.
# On a miss, refresh fail-closed; allow for provider Retry-After delays.
if ! timed_stage python3 scripts/active_roster_cache.py reuse; then
  timed_stage timeout 240s go run ./cmd/pull players
  timed_stage python3 scripts/active_roster_cache.py record
fi
timed_stage timeout 360s go run ./cmd/pull snapshot

# Off-night: a legitimately empty game slate does not require a fake injury
# receipt. Do not generate/overwrite a new predictions board in that case.
if python3 scripts/verify_pregame_injuries.py --empty-slate
then
  echo "FAST: no scheduled NBA games tonight; original board and models preserved."
  exit 0
fi

# Complete current BDL injuries for ALL scheduled teams are mandatory.
# This check fails closed if the API was throttled, the report is older than
# 30 minutes, or the schedule lacks a home/away team. Never reuse yesterday's.
timed_stage python3 scripts/verify_pregame_injuries.py

echo "== FAST: latest projected lineups (bounded; missing context remains unknown) =="
timed_stage timeout 90s go run ./cmd/pull context -live || echo "Projected lineups unavailable; only verified earlier context is usable"

echo "== FAST: extra sportsbook quotes (bounded, optional) =="
timed_stage timeout 90s go run ./cmd/sgo snapshot || echo "Supplemental quotes unavailable; primary freshly collected odds remain"

echo "== FAST: generate current player props, combos and V2 =="
# The predictor validates quote capture freshness; missing/stale quotes fail closed.
# Skip only research-only alternative scenario simulations. Same quotes, rotations, primary and V5 probabilities.
timed_stage python3 scripts/verify_pregame_injuries.py
capture_started=$(date -u +%Y-%m-%dT%H:%M:%SZ)
export WRAITH_FAST_SKIP_V22=1
if timed_stage timeout --kill-after=30s 1260s "$predict_bin" -rotationpolicy "$policy" -fastdetails; then
  echo "Prediction completed"
else
  status=$?
  if [ "$status" -eq 124 ]; then
    echo "::error::Prediction exceeded 21 minutes. Inspect the retained model-run artifact before recovering frozen forecasts via recover_v3_run."
  fi
  exit "$status"
fi
if [ "$policy" = rotation-v5 ]; then
  python3 scripts/verify_fast_capture.py "$capture_started"
fi

echo "== FAST: refresh live moneyline, spread and totals =="
# Player projections can take longer than the 30-minute quote window.
# Refresh ONLY whole-game odds immediately before game model evaluation.
timed_stage timeout 120s go run ./cmd/pull oddsrefresh || echo "Fresh game odds unavailable; game markets stay empty rather than using stale prices"
timed_stage go run ./cmd/games
timed_stage timeout 120s go run ./cmd/gamepace -fast || echo "V2 game model unavailable; no retired forecast substituted"

# The merged export calls ReportFor after state synchronization. Avoid
# assembling the entire archive here just to print three row counts.
timed_stage go run ./cmd/v3 -defer-report || echo "V3 game capture unavailable; V2 remains active"

echo "== FAST: current boards generated; V2 weights and historical quotes preserved =="
