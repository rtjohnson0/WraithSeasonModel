# V3 opportunity challenger

V2 remains the main board. V3 is a separate, zero-stake forward test, versioned
`v3-opportunity-v1`; game markets use `v3-game-calibration-v1`. This implementation
makes no claim of improved accuracy or a 60–62% hit rate.

## Numerical changes

Every eligible question is calculated four ways at the same real, paired quote:

- **Minutes:** the existing learned mean correction without additional minutes
  spread widening. It activates from verified earlier V2 workload errors, with
  existing shrinkage and a 1.5-minute maximum correction.
- **Context:** V3 learns residual minutes and per-minute production from its own
  earlier verified, frozen forecasts. Inputs include workload, allocation change,
  missing rotation minutes by guard/forward/center for both teams, opponent center
  workload, pregame spread, B2B/returning/uncertainty, opportunity rates and recent
  role matchup residuals. Missing context is not inferred from later box scores.
  Minutes regression needs 80 player-games and seven earlier dates; each count-rate
  regression needs 100 covered questions over ten dates. Strong ridge penalties,
  additional shrinkage and bounded corrections limit extrapolation. Count models
  fit actual production with actual minutes times the frozen V2 rate as exposure;
  log-transformed realized counts are not used as the target.
- **Opportunity:** available potential-assist, rebound-chance and three-point
  attempt histories separate opportunity volume from conversion. A prespecified
  25% experimental mixture, capped at a 15% rate change, retains the existing V2
  lineup/defense scaling. Count and conversion uncertainty inform dispersion.
  It does not silently substitute realized assists for missing potential assists.
- **Full:** contextual correction plus the opportunity mixture. This is the fixed
  V3 test forecast; the record never switches retrospectively to a winning variant.

The last-ten matchup feature compares players in the same broad provider role
(guard/forward/center) with their own strictly earlier production per minute.
It averages players within each distinct opponent game, takes up to ten recent
opponent games, requires five covered games, and shrinks toward neutral. It is a
feature for learned residual correction, **not** a standalone defense multiplier.
PF-specific labels are not invented where only F is available. Team-level on/off
changes already present in V2 are retained, not applied a second time.

Unknown tracking remains unavailable. Opportunity observations and revised box
scores downloaded after capture are excluded. No current-game outcome enters a
forecast. Foul/injury exits and shared minutes uncertainty already represented in
V2 are inherited; this change does not introduce an independently fitted foul or
live blowout simulator. The contextual feature model starts cold until V3's own
verified dates accumulate.

## Combos and selection

Combos require an actual paired full-game combo quote, three independent books,
and matching player/game V2 features. A deterministic simulation shares the
minutes draw across component stats and uses fixed research residual correlations.
The singles changes propagate into the combo forecast; these probabilities remain
uncalibrated research approximations. Missing combo lines are never made by adding
single-stat thresholds. The comparator for combos is the unchanged V2 distribution
priced with the same fixed simulation, not a claim to reproduce V2's separately
calibrated public combo probability.

Candidates rank by chosen-side probability with a penalty for disagreement across
variants. At most two singles and two combos per game with at least 55% become
**main paper tests**. A direction change across minutes/full versions stays CHECK.
All other eligible questions remain LEAN; no minimum number of main tests is forced.
V3 does not have selected stakes.

## Game markets

V3 inherits the fresh V2 pace/efficiency/lineup snapshot and tests separate strongly
regularized logistic intercept/slope corrections for ML, spreads and totals.
Each market requires 80 earlier verified decisions over 14 dates; otherwise its
calibration is identity and can match V2 exactly. Only earlier final-source downloads
available at capture enter the fit. These sample gates allow a research calculation,
not live promotion. The final book quote, side and probability are frozen again
under V3's own policy. All game forecasts remain PAPER/CHECK/LEAN.

## Independent record

- `data/v3_forecasts.jsonl`: append-only frozen props/combos, distributions and
  component probabilities. Exactly one first question per day/game/player/stat;
  later lines or opposite directions cannot replace it.
- `data/v3_settled.jsonl`: recalculated verified results, source provenance and
  actual minutes for descriptive loss accounting.
- `data/v3_gamepicklog.jsonl` and `data/v3_gamesettled.jsonl`: first pregame game
  decisions and matching official final-score grades.
- `data/v3_gameboard.json`: replaceable current V3 game snapshot.

No old V2 results or historical V3 recomputations become V3 wins. Pending/review
and pushes are excluded from win/loss percentages. The site exposes separate
props, combos and ML/spread/total records, with all-directions and main-paper views.
Diagnostics retain 7/14/30-day, stat, side, tier, confidence and daily breakdowns,
paired Brier/log loss comparisons and descriptive loss contributions. These are
not causal explanations. The primary V2 export can succeed if V3 export is unavailable.

## Execution and retention

`cmd/predict` automatically captures V3 after valid rotation-v5 sources are saved,
except `-nolog` runs. Completion time is checked again after calculations and
ranking; an after-tip or expired quote cannot become a pregame record.

`go run ./cmd/v3 -settle` grades saved V3 predictions without creating historical
forecasts. `go run ./cmd/v3` also captures current game markets after `cmd/gamepace`.
Daily and pretip (Bash/PowerShell) plus the Fast path run these steps. Fast grades
cached finals before an empty-slate exit; it does not fetch final box scores.
A full Daily is still needed to fetch the newest completed-game stats. Existing
bounded passing/rebounding data pulls supply opportunity coverage.

`cmd/export` publishes a sanitized V3 view through the existing public/private
board payload. Frozen distributions and model features stay in the raw ledger,
not a new public research endpoint. The state-sync allowlist and workflow artifacts
retain all V3 ledgers; concurrent runs preserve the earliest forecast even when
book, line or direction differs, then accept newer matching final corrections.

Use the normal Daily/Fast workflow after merging. The V3 record begins with the
next eligible pregame run; no past wins are backfilled. Promoting any V3 change to
V2 requires a separate decision based on later-date comparisons.

## Capture and first-run record repair

The first full run spent roughly 39 minutes on optional descriptive simulations
inside `predict`. Its 30-minute quotes had expired before V3 could freeze them.
`predict` now defaults to the existing fast-details path for every entry point,
including direct PowerShell invocations. The primary numeric forecast and minutes
sensitivity review are retained. Opt into slow descriptive scenarios with
`-fastdetails=false`; expired quotes still cannot enter V3. Exclusion reasons are
printed so an empty capture can be diagnosed instead of silently reported as only
an ineligible count.

The first V3 game run successfully froze 33 decisions, but its record read only
settlement rows generated before capture. Export now joins valid missing decisions
as PENDING immediately and replaces them with their matching settlement on later
runs. Pending directions never count as wins or losses. No forecast is backfilled
or relabeled to repair the display.
