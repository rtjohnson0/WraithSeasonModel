#!/usr/bin/env bash
# Daily pipeline for macOS/Linux. Run from the project folder:  ./scripts/daily.sh [-l] [-s] [-f]
#   -l  include the teammates-out (lineup) features
#   -s  skip retraining
#   -f  re-download the whole current season instead of only new games
# Run it in the morning, then run ./scripts/pretip.sh an hour before tip-off.
set -euo pipefail
export PYTHONUTF8=1
LINEUP=""; SKIP=0; NEW="-new"
for a in "$@"; do
  case "$a" in -l) LINEUP="-lineup";; -s) SKIP=1;; -f) NEW="";; esac
done
MONTH=$(date +%m); YEAR=$(date +%Y)
if [ "$((10#$MONTH))" -ge 8 ]; then SEASON=$YEAR; else SEASON=$((YEAR-1)); fi

echo "== refresh box scores ($SEASON) =="
go run ./cmd/pull stats -seasons "$SEASON" $NEW
go run ./cmd/pull advanced -seasons "$SEASON" $NEW || echo "advanced refresh skipped"
echo "== tracking opportunities (bounded, resumable) =="
go run ./cmd/pull context -seasons "$SEASON,$((SEASON-1))" -feeds passing,rebounding -recentonly -maxminutes 2 || echo "Tracking refresh incomplete; cached data retained"
go run ./cmd/pull context -seasons "$SEASON,$((SEASON-1))" -feeds possessions,drives,catchshoot,pullupshot,defense_rim,defense_threes,shooting_distance,lineup_stats,matchups -maxminutes 1 || echo "Additional context refresh incomplete"
echo "== current rosters =="
go run ./cmd/pull players
echo "== audit quote provenance =="
python3 scripts/audit_quotes.py --data data --apply
echo "== grade past picks =="
go run ./cmd/settle || echo "settle skipped"
go run ./cmd/combos settle || echo "combo settle skipped"
go run ./cmd/games -settle || echo "game settlement unavailable"
go run ./cmd/lines || echo "lines report skipped"
go run ./cmd/v2 settle || echo "v2 settle skipped"
go run ./cmd/v3 -settle || echo "V3 settlement unavailable; pending record retained"
go run ./cmd/comboaudit -policy "${WRAITH_V2_ROTATION_POLICY:-rotation-v5}" || echo "Combo diagnostic unavailable; forecasts unchanged"
go run ./cmd/comboaudit -singles -policy "${WRAITH_V2_ROTATION_POLICY:-rotation-v5}" -out run_evidence/v2-singles-audit/report.json || echo "V2 single-stat diagnostic unavailable"
python3 scripts/v22_rolling_audit.py || echo "Rolling V2 diagnostic unavailable; forecasts unchanged"
echo "== review yesterday (csv) =="
go run ./cmd/review || echo "review skipped"
echo "== train and verify independent V3 model =="
python3 scripts/auto_train_v3.py --timeout 300
if [ "$SKIP" = 0 ]; then
  echo "== refresh prop model (bounded historical backfill) =="
  python3 scripts/refresh_models.py --season "$SEASON" ${LINEUP:+--lineup}
fi
echo "== calibrate game-v2 =="
python3 scripts/calibrate_games.py --force --season "$((SEASON-1))"
echo "== snapshot lines and injuries =="
go run ./cmd/pull snapshot
go run ./cmd/pull context -live || echo "Projected lineups unavailable; no post-start lineups substituted"
go run ./cmd/sgo snapshot || echo "sgo snapshot skipped"
echo "== player props =="
go run ./cmd/accuracy
python3 scripts/accuracy_report.py
go run ./cmd/combos calibrate || echo "combo calibration unavailable; comparison mode retained"
# V2.2 rotation-v5 actually changes V2 projections; revert with WRAITH_V2_ROTATION_POLICY=rotation-v4.
go run ./cmd/predict -rotationpolicy "${WRAITH_V2_ROTATION_POLICY:-rotation-v5}"
go run ./cmd/opportunitystudy || echo "Opportunity challenger unavailable; live V2 retained"
# Read-only evidence: neither command changes picks, prices, or public site data.
python3 scripts/archive_forward_evidence.py || echo "Versioned evidence archive unavailable"
python3 scripts/closing_line_audit.py || echo "Closing-line coverage audit unavailable"
go run ./cmd/v3clv || echo "V3 exact-price closing audit unavailable"
go run ./cmd/minutesaudit -legacy || echo "Minutes audit unavailable; live model unchanged"
python3 scripts/minutes_context_diagnostic.py || echo "Minutes context diagnostic unavailable; live model unchanged"
# Fixed, zero-stake V2 research challenger; never publishes per-pick predictions.
go run ./cmd/priceaudit || echo "Price audit unavailable; live model unchanged"
go run ./cmd/rotationaudit -policy rotation-v2 -out run_evidence/rotation-v2 || echo "Prior V2 evaluation unavailable"
go run ./cmd/rotationaudit -policy rotation-v3 -out run_evidence/absence-fallback || echo "Absence fallback evaluation unavailable"
echo "== game lines =="
go run ./cmd/rotationaudit -policy rotation-v4 -phase3 -v21lab -out run_evidence/context-audit || echo "Context evaluation unavailable"
# Independent v5 cohort: don't mix it with the three-date v4 evaluation.
go run ./cmd/rotationaudit -policy rotation-v5 -v22study -out run_evidence/guarded-v5 || echo "Guarded V5 evaluation unavailable"
python3 scripts/v22_minutes_points.py || echo "V2.2 minutes diagnostic unavailable; live forecasts unchanged"
go run ./cmd/rateupgrade || echo "Rate/minutes comparison unavailable; production unchanged"
# The private question file is consumed and deleted by the following aggregate-only shadow report.
python3 scripts/phase3_v2_shadow.py || echo "Phase 3 shadow unavailable; production board unchanged"
go run ./cmd/pull oddsrefresh || echo "Fresh game odds unavailable; stale prices remain ineligible"
go run ./cmd/games || echo "game lines skipped"
go run ./cmd/gamepace || echo "Game challenger unavailable; original game board retained"
go run ./cmd/v3 || echo "V3 game capture/settlement unavailable; no historical forecasts invented"

go run ./cmd/quarter || echo "quarter comparisons unavailable; full-game data was not substituted"

python3 scripts/run_tail_shadow.py || echo "Experimental shadow unavailable; primary board retained"
