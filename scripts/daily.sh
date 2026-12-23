#!/usr/bin/env bash
# Daily pipeline for macOS/Linux. Run from the project folder:  ./scripts/daily.sh [-l] [-s] [-f]
#   -l  include the teammates-out (lineup) features
#   -s  skip retraining
#   -f  re-download the whole current season instead of only new games
# Run it in the morning, then run ./scripts/pretip.sh an hour before tip-off.
set -euo pipefail
export PYTHONUTF8=1
# Time external commands without changing their success/failure semantics.
source "$(dirname "${BASH_SOURCE[0]}")/stage_timing.sh"
stage_timing_init
LINEUP=""; SKIP=0; NEW="-new"
for a in "$@"; do
  case "$a" in -l) LINEUP="-lineup";; -s) SKIP=1;; -f) NEW="";; esac
done
MONTH=$(date +%m); YEAR=$(date +%Y)
if [ "$((10#$MONTH))" -ge 8 ]; then SEASON=$YEAR; else SEASON=$((YEAR-1)); fi

echo "== refresh box scores ($SEASON) =="
timed_stage go run ./cmd/pull stats -seasons "$SEASON" $NEW
timed_stage go run ./cmd/pull advanced -seasons "$SEASON" $NEW || echo "advanced refresh skipped"
echo "== tracking opportunities (bounded, resumable) =="
timed_stage go run ./cmd/pull context -seasons "$SEASON,$((SEASON-1))" -feeds passing,rebounding -recentonly -maxminutes 2 || echo "Tracking refresh incomplete; cached data retained"
timed_stage go run ./cmd/pull context -seasons "$SEASON,$((SEASON-1))" -feeds possessions,drives,catchshoot,pullupshot,defense_rim,defense_threes,shooting_distance,lineup_stats,matchups -maxminutes 1 || echo "Additional context refresh incomplete"
echo "== audit quote provenance =="
timed_stage python3 scripts/audit_quotes.py --data data --apply
echo "== grade past picks =="
timed_stage go run ./cmd/settle || echo "settle skipped"
timed_stage go run ./cmd/combos settle || echo "combo settle skipped"
timed_stage go run ./cmd/games -settle || echo "game settlement unavailable"
timed_stage go run ./cmd/lines || echo "lines report skipped"
timed_stage go run ./cmd/v2 settle || echo "v2 settle skipped"
timed_stage go run ./cmd/v3 -settle || echo "V3 settlement unavailable; pending record retained"
timed_stage go run ./cmd/comboaudit -policy "${WRAITH_V2_ROTATION_POLICY:-rotation-v5}" || echo "Combo diagnostic unavailable; forecasts unchanged"
timed_stage go run ./cmd/comboaudit -singles -policy "${WRAITH_V2_ROTATION_POLICY:-rotation-v5}" -out run_evidence/v2-singles-audit/report.json || echo "V2 single-stat diagnostic unavailable"
timed_stage python3 scripts/v22_rolling_audit.py || echo "Rolling V2 diagnostic unavailable; forecasts unchanged"
echo "== review yesterday (csv) =="
timed_stage go run ./cmd/review || echo "review skipped"
echo "== train and verify independent V3 model =="
timed_stage python3 scripts/auto_train_v3.py --timeout 300
if [ "$SKIP" = 0 ]; then
  echo "== refresh prop model (bounded historical backfill) =="
  python3 scripts/refresh_models.py --season "$SEASON" ${LINEUP:+--lineup}
fi
echo "== calibrate game-v2 =="
timed_stage python3 scripts/calibrate_games.py --force --season "$((SEASON-1))"
echo "== snapshot lines and injuries =="
# Required current roster: never generate fresh picks from cached trade membership.
timed_stage go run ./cmd/pull players
timed_stage python3 scripts/active_roster_cache.py record
timed_stage go run ./cmd/pull snapshot
if python3 scripts/verify_pregame_injuries.py --empty-slate; then
  echo "No scheduled NBA games; original board preserved."
  exit 0
fi
timed_stage python3 scripts/verify_pregame_injuries.py
timed_stage go run ./cmd/pull context -live || echo "Projected lineups unavailable; no post-start lineups substituted"
timed_stage go run ./cmd/sgo snapshot || echo "sgo snapshot skipped"
echo "== player props =="
timed_stage go run ./cmd/accuracy
timed_stage python3 scripts/accuracy_report.py
timed_stage go run ./cmd/combos calibrate || echo "combo calibration unavailable; comparison mode retained"
# V2.2 rotation-v5 actually changes V2 projections; revert with WRAITH_V2_ROTATION_POLICY=rotation-v4.
timed_stage python3 scripts/verify_pregame_injuries.py
timed_stage go run ./cmd/predict -rotationpolicy "${WRAITH_V2_ROTATION_POLICY:-rotation-v5}"
# Read-only evidence: neither command changes picks, prices, or public site data.
# Fixed, zero-stake V2 research challenger; never publishes per-pick predictions.
echo "== game lines =="
# Independent v5 cohort: don't mix it with the three-date v4 evaluation.
# The private question file is consumed and deleted by the following aggregate-only shadow report.
timed_stage python3 scripts/phase3_v2_shadow.py || echo "Phase 3 shadow unavailable; production board unchanged"
timed_stage go run ./cmd/pull oddsrefresh || echo "Fresh game odds unavailable; stale prices remain ineligible"
timed_stage go run ./cmd/games || echo "game lines skipped"
timed_stage go run ./cmd/gamepace || echo "Game challenger unavailable; original game board retained"
timed_stage go run ./cmd/v3 || echo "V3 game capture/settlement unavailable; no historical forecasts invented"

timed_stage go run ./cmd/quarter || echo "quarter comparisons unavailable; full-game data was not substituted"

# Noncritical research follows fresh predictions; preserve every audit.
echo "== post-prediction research =="
timed_stage go run ./cmd/opportunitystudy || echo "Opportunity challenger unavailable; live V2 retained"
timed_stage python3 scripts/archive_forward_evidence.py || echo "Versioned evidence archive unavailable"
timed_stage python3 scripts/closing_line_audit.py || echo "Closing-line coverage audit unavailable"
timed_stage go run ./cmd/v3clv || echo "V3 exact-price closing audit unavailable"
timed_stage go run ./cmd/minutesaudit -legacy || echo "Minutes audit unavailable; live model unchanged"
timed_stage python3 scripts/minutes_context_diagnostic.py || echo "Minutes context diagnostic unavailable; live model unchanged"
timed_stage go run ./cmd/priceaudit || echo "Price audit unavailable; live model unchanged"
timed_stage go run ./cmd/rotationaudit -policy rotation-v2 -out run_evidence/rotation-v2 || echo "Prior V2 evaluation unavailable"
timed_stage go run ./cmd/rotationaudit -policy rotation-v3 -out run_evidence/absence-fallback || echo "Absence fallback evaluation unavailable"
timed_stage go run ./cmd/rotationaudit -policy rotation-v4 -phase3 -v21lab -out run_evidence/context-audit || echo "Context evaluation unavailable"
timed_stage go run ./cmd/rotationaudit -policy rotation-v5 -v22study -out run_evidence/guarded-v5 || echo "Guarded V5 evaluation unavailable"
timed_stage python3 scripts/v22_minutes_points.py || echo "V2.2 minutes diagnostic unavailable; live forecasts unchanged"
timed_stage go run ./cmd/rateupgrade || echo "Rate/minutes comparison unavailable; production unchanged"

timed_stage python3 scripts/run_tail_shadow.py || echo "Experimental shadow unavailable; primary board retained"
