# V2.2 rate and learned-minutes calculations

Implements three numerical changes, not another dashboard. These run beside V5 during normal prediction and are frozen before tip-off. Live V5 selection, leans, probabilities and units remain unchanged: the completed comparison does not justify promoting the combined change.

## Calculations

- **Minutes:** learn actual-minus-projected errors from earlier verified player-games, pooled by projected workload (<26, 26–32, 32+). Shrink individual-player residuals toward the pooled estimate, cap the mean correction at ±1.5 minutes and retain bounded minutes nodes. Estimate residual dispersion with a 100-observation prior; widen a narrow distribution at most 25%, without collapsing existing tails. Applying these nodes changes the entire stat mixture, not just the displayed minutes number. V5's existing absence and matchup assumptions remain in the starting forecast.
- **Points calibration:** fit a logistic intercept and slope to earlier points probabilities/outcomes with an identity prior (penalty 100). Require 100 distinct points questions over seven dates. Calibration is monotonic and bounded. This component calibrates original V5 points probabilities; it is evaluated separately, not incorrectly presented as calibration for the new minutes pipeline.
- **Assists:** use earlier potential-assist counts, beta-shrunk conversion, opportunity-count overdispersion and conversion uncertainty from the existing CountModel. Integrate the moment-matched count distribution over EVERY adjusted minutes node, then remove push mass after mixing. Keep the original quote and model/book weight. Missing tracking falls back to V5. This is a count-distribution approximation, not an exact beta-negative-binomial calculation.

Minutes corrections require 50 player-games across seven dates. These are numerical fallback thresholds, not claims of a validated advantage. No fixed upward points boost, stronger opportunity agreement veto, or lean removal is introduced.

## Chronology and integrity

Historical training uses only verified V5 settlements. Final stats must match the exact saved SHA-256, identity, date, capture timestamp, actual value and grade. Missing/revised sources are excluded instead of silently replacing old minutes with newer ones. Final data must have existed before the original prediction timestamp, and training dates must precede the prediction date. Repeated stat/book/side copies count once for player-game minutes and once for points calibration. Timestamps are parsed, including fractional seconds.

Historical evaluation additionally requires the canonical question IDs emitted by the strict rotation audit, hash-matching checkpoints, training cutoffs, reproduced frozen probabilities, fresh quotes and identity-checked finals. Counter `strict rotation audit` includes alternative/duplicate captures outside that canonical cohort; it is not a count of corrupt forecasts.

Assists tracking and box-score successes both obey their original capture cutoff. The tracking index retains only the latest observation per identity, so an unavailable earlier revision can reduce historical coverage. It is not backfilled with later knowledge.

## Integration and replay

Normal V5 prediction enriches existing immutable `data/v22_shadow/forecasts_*.json` records with optional `rateUpgrade` data. The original half-minutes fields and record identity are preserved. Extra fitting is cached per date and opportunity count models per player-game. There are no new API calls or downloads in the prediction path. A private snapshot preserves the adjusted minutes prediction, conversion model, calibration coefficients and each component's probability; prospective evaluation validates that saved math rather than refitting it using later data.

Daily Bash, Pre-tip Bash, PowerShell Daily and site-only evidence rebuilding run the comparison after the existing strict V5 audit. The existing ignored-directory cache and artifact retention cover the new forecasts. No individual research forecasts are exported publicly.

```powershell
go run ./cmd/rotationaudit -policy rotation-v5 -v22study -out run_evidence/guarded-v5
go run ./cmd/rateupgrade
```

Default evaluation cutoff is today Eastern, excluding the current slate. `--data`, `--questions`, `--before` and `--out` support restored artifact evaluation. The private report separates chronological historical scores from genuinely frozen prospective scores. Zero prospective observations are labeled `awaiting_verified_results`, not interpreted as perfect scores.

## Completed comparison through Dec. 11

Inputs: retained workflow artifacts 16613000439 (current finals and settlements) and 16532566636 (older guarded replay/checkpoint history), restored together without overwriting current replay files. 1,106 training ledger copies passed the exact-final checks before question/player-game deduplication.

| Component and metric | Questions / dates | V5 | New calculation | Date-clustered SE of paired gain |
| --- | ---: | ---: | ---: | ---: |
| Minutes MAE | 446 player-games / 8 | 4.14359 | 4.01558 | 0.04827 |
| Minutes effect on stat log loss | 1,598 / 8 | 0.681497 | 0.682288 | 0.000272 |
| Points calibration log loss | 442 / 8 | 0.694273 | 0.694808 | 0.000929 |
| Assists count-mixture log loss | 1,113 / 18 | 0.687922 | 0.687445 | 0.003432 |

Lower is better. Learned minutes improve the playing-time estimate, but their stat probabilities worsen. The points calibrator also worsens this comparison. Assists gain is small compared with its uncertainty. This is a chronological retrospective comparison after design work informed by earlier analysis; it is not an untouched final test or proof of improved pick selection.

**Decision:** do not replace live V5 with this combined calculation. Preserve the implementation and its pre-tip outputs so these specific numerical changes can be graded independently on new dates. New forecasts are not automatically used by picks, combos or the public record. No probability/accuracy improvement is claimed from the minutes MAE alone.

## Validation

Go tests cover chronology and delayed finals, deterministic duplicate handling, learned monotonic calibration, bounded minutes shifts and propagation into stat probabilities, integer-line push mixing, missing-tracking fallback, late box-score exclusion, unchanged source history and frozen-output tampering. An exact-final loader regression rejects incorrect actuals, grades and hashes. Full repository Go tests, existing Python audits, private V2.2 report tests, public V5 export tests, Bash syntax, YAML parsing and whitespace checks passed locally. PowerShell runtime and hosted CI are separately verified in their environments.
