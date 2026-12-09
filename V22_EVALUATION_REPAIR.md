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
