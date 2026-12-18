#!/usr/bin/env bash
# Quick refresh close to tip-off: settle verified finals, refresh gated V3 recipe, then newest lines and injuries.
set -euo pipefail
python3 scripts/calibrate_games.py
YEAR=$(date +%Y); MONTH=$(date +%m)
if [ "$((10#$MONTH))" -ge 8 ]; then SEASON=$YEAR; else SEASON=$((YEAR-1)); fi
go run ./cmd/pull context -seasons "$SEASON" -feeds passing,rebounding -recentonly -maxminutes 1 || echo "Tracking refresh incomplete"
echo "== settle verified earlier finals before fitting V3 =="
go run ./cmd/v3 -settle || echo "V3 settlement unavailable; previous evidence retained"
echo "== refresh validated V3 production recipe =="
python3 scripts/auto_train_v3.py --timeout 90
# Required current roster: never generate fresh picks from cached trade membership.
go run ./cmd/pull players
go run ./cmd/pull snapshot
if python3 scripts/verify_pregame_injuries.py --empty-slate; then
  echo "No scheduled NBA games; original board preserved."
  exit 0
fi
python3 scripts/verify_pregame_injuries.py
go run ./cmd/pull context -live || echo "Projected lineups unavailable; no post-start lineups substituted"
go run ./cmd/sgo snapshot || echo "sgo snapshot skipped"
go run ./cmd/accuracy
python3 scripts/accuracy_report.py
go run ./cmd/combos calibrate || echo "combo calibration unavailable; comparison mode retained"
# V2.2 rotation-v5 actually changes V2 projections; revert with WRAITH_V2_ROTATION_POLICY=rotation-v4.
python3 scripts/verify_pregame_injuries.py
go run ./cmd/predict -rotationpolicy "${WRAITH_V2_ROTATION_POLICY:-rotation-v5}"
go run ./cmd/opportunitystudy || echo "Opportunity challenger unavailable; live V2 retained"
# Read-only evidence: neither command changes picks, prices, or public site data.
python3 scripts/archive_forward_evidence.py || echo "Versioned evidence archive unavailable"
python3 scripts/closing_line_audit.py || echo "Closing-line coverage audit unavailable"
go run ./cmd/minutesaudit -legacy || echo "Minutes audit unavailable; live model unchanged"
python3 scripts/minutes_context_diagnostic.py || echo "Minutes context diagnostic unavailable; live model unchanged"
# Fixed, zero-stake V2 research challenger; never publishes per-pick predictions.
go run ./cmd/priceaudit || echo "Price audit unavailable; live model unchanged"
go run ./cmd/rotationaudit -policy rotation-v2 -out run_evidence/rotation-v2 || echo "Prior V2 evaluation unavailable"
go run ./cmd/rotationaudit -policy rotation-v3 -out run_evidence/absence-fallback || echo "Absence fallback evaluation unavailable"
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
