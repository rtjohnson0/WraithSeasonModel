# V2.2 rolling evaluation repair — phase 1

This PR adds read-only monitoring; it does not refit probabilities, change selections, or remove leans.

## Run

`python scripts/v22_rolling_audit.py`

Defaults to the previous completed Eastern date. Use `--through YYYY-MM-DD` for a reproducible cutoff and `--input` / `--out` to redirect files. Output is private `run_evidence/v22/rolling.json`, retained with Daily artifacts. Both local Daily scripts and the publishing workflow run it as an optional diagnostic.

## Cohort and integrity

Only rotation-v5 full-game points, rebounds, assists and threes with verified identity, settlement provenance, fresh pregame quote timestamps and consistent final grades enter the report. Pushes and other policies are counted separately as exclusions. Each player/game/stat/period contributes its earliest eligible binary-settled forecast; this is intentionally different from the public record. For identical forecast duplicates, use the latest source-final revision deterministically.

Report 7/14/30 calendar-day windows, per-stat/side counts, forecast versus observed frequency, Brier, log loss and probability bins. Calibration error is not profitability or an edge over the sportsbook. Error estimates cluster by date with a conservative independent-question floor. Small slices (fewer than 50 questions or five dates) remain flagged; passing those cutoffs is not certification.

## Repository data check, through 2026-12-07

| Window | Questions | Dates | Hit rate | Mean forecast |
| --- | ---: | ---: | ---: | ---: |
| 7 days | 199 | 6 | 54.3% | 61.3% |
| 14 days | 440 | 11 | 54.5% | 61.3% |
| 30 days | 666 | 14 | 55.4% | 61.3% |

Seven-day points: 28/60 (46.7%) versus 59.8% forecast. Assists: 39/68 (57.4%) versus 62.5%. Rebounds: 36/64 (56.2%) versus 61.3%. Threes: 5/7; insufficient to diagnose a trend. These posted-forecast cohorts are descriptive, not an independent test of a newly chosen correction. The 30-day window contains only 14 observed dates.

Exclusions within 30 days: 958 wrong policy/period/stat, 56 non-binary outcomes, 104 quote/final timing; 355 eligible duplicate copies collapsed.

## Replay coverage and next phase

The checked-in V2.1 Lab is rotation-v4, through 2026-11-21, four dates: it is not current V5 evidence. This checkout contains no replay decision files or model checkpoints. Reports now expose those inventory gaps; counts alone do not establish valid replay coverage.

Retrieve immutable replay decisions and matching model checkpoints from retained workflow artifacts before running paired V5 ablations. Compare opportunity/rate, minutes and absence changes on identical questions with date-held-out evaluation. Fixing confidence display alone cannot improve which plays win; no accuracy improvement is claimed here. Do not reconstruct old forecasts with a newly trained model or weaken replay checks to populate the Lab.

## Validation

18 Python audit tests passed, including timing, identity, provenance, regrading, rolling windows and revision-order tests. Go tests passed for cmd/rotationaudit, internal/replay and internal/rotation. Bash daily syntax and git whitespace checks passed. PowerShell execution and hosted GitHub Actions are not validated locally.

## Dec. 11 continuation: recovered replay and component comparisons

Recovered GitHub workflow artifact `model-run-48779295226-1` (artifact 16520296517), including its retained `run_evidence/stats_2026.jsonl`, immutable replay decisions and matching checkpoints. Replayed with `-before 2026-12-11`. All 4,972 accepted V5 questions reproduced across 1,390 player-games and 17 dates; 123 captures were not yet on completed dates, and 185 lacked matching verified final data. No provenance or reproducibility failures were reported. The earlier missing-input finding described the checkout, not the retained artifacts.

The checked-in historical V4 Lab deliberately ends on Nov. 21; do not relabel those questions as V5. The frontend now explicitly identifies that historical comparison and directs readers to the independent V5 evidence. Coverage inventory now counts V5-specific replay inputs rather than letting unrelated policy files hide a V5 gap.

Added four fixed V5 component comparisons to the private rotation report: baseline, frozen minutes changes only, frozen rate changes only, and full V5. All variants share the exact verified questions, frozen model, quote and model/book weight. Reports include log loss, Brier, stat error and paired gain versus baseline with date-clustered uncertainty. Preserve the full minutes-distribution transformation, rather than substituting only its mean. The existing public export allowlist does not expose these new private fields.

| Stat | Full V5 log-loss gain vs baseline | Date-clustered SE |
| --- | ---: | ---: |
| Assists | +0.000703 | 0.001048 |
| Points | +0.000515 | 0.001601 |
| Rebounds | -0.000265 | 0.000708 |
| Threes | +0.000666 | 0.000760 |

None of those component gains is clear relative to its uncertainty. V5 minutes MAE is 4.11 versus baseline 4.02. Rebounds minutes-only scoring worsens log loss by 0.000574; rate-only improves it by 0.000284, both uncertain. This does not justify disabling absence features globally. Test a predeclared minutes refinement on future dates rather than promoting the best-looking historical slice.

Latest posted-forecast rolling cohort through Dec. 10: 7-day 96/167 (57.5%) versus 61.6% forecast; 14-day 210/387 (54.3%) versus 61.6%; 30-day 388/707 (54.9%) versus 61.4%. Seven-day points unders: 15/34 (44.1%) versus 60.3% forecast. Eight threes are still too few for a selection conclusion. Posted-question and all-replay populations are different and must not be mixed.

Validation on the continuation: 19 Python audit tests, six public V5 export tests, full `go test ./...`, 38 frontend tests and the frontend build passed; component tests verify exact frozen-policy reconstruction, equal question/date counts, deterministic aggregates and no-op score invariance. The prior commit’s hosted Audit integrity checks also passed (run 48211439446). This commit still requires hosted CI. Production predictions and weak leans remain unchanged.
