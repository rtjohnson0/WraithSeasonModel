# V2.2 phase 2: minutes challenger and points-under diagnostics

PR #32 supplied the evaluation engine. This phase adds a fixed research challenger and prospective capture, without changing live V5 predictions, selection, leans, combos or units. No production accuracy improvement is claimed.

## Challenger declaration

Policy: `v22-half-minutes-v1`.

For every frozen baseline/V5 minutes node, take their arithmetic midpoint. Keep V5 per-minute rates, dispersion, node weights, exact quoted line and model/book blend. This halves the adjustment rather than discarding teammate/opponent absence features. No knobs are fitted from the evaluation outcomes. A smaller minutes error is not sufficient for promotion.

The predictor freezes fresh pre-tip candidate probabilities during normal V5 runs, including Fast. It reuses one baseline forecast per player-game; it never downloads data, retrains or runs a historical audit there. Candidate records live in ignored `data/v22_shadow/forecasts_<UTC run timestamp>.json` files. They bind to the SHA-256 of the exact replay record and its original model checkpoint. Existing files cannot be overwritten.

Daily/Pre-tip audits verify original model checkpoints, frozen forecast reproduction, production context, quotes and final identities before exporting private `run_evidence/guarded-v5/v22_questions.jsonl`. A separate report joins those questions to exact candidate captures. Only matching math captured before the original tip contributes to **prospective** scores. Older replays contribute only to **exploratory historical** scores. Missing, mismatched, stale or post-tip captures cannot become prospective evidence. The earliest-replay rule may leave the merge-day slate without a matched candidate; do not substitute a later better-looking quote to fill that gap.

Workflow caches and 90-day artifacts retain the new ignored directory; cache version 3 falls back to older decision caches. Public export allowlists remain unchanged. Question-level records and private diagnostics are not copied into the public Lab.

## Reproduce

Use a checkout with retained replay checkpoints and provenance-checked final stats restored into `data/`:

```powershell
go run ./cmd/rotationaudit -policy rotation-v5 -v22study -out run_evidence/guarded-v5
python scripts/v22_minutes_points.py
```

Normal `go run ./cmd/predict` captures the new shadow automatically when V5 is active and logging is enabled. Daily Bash, PowerShell and Pre-tip Bash include the read-only report. Report locations can be overridden with `--input`, `--forward` and `--out`.

## Historical findings, through Dec. 10

Source: retained artifact `model-run-48804100246-1` (16532566636), including immutable replay checkpoints and its `run_evidence/stats_2026.jsonl`. Accepted cohort: 4,972 questions, 1,390 player-games, 17 dates. Earliest eligible verified replay per player/game/stat; not the public posted-play record.

| Metric | Live V5 | Half-minutes challenger |
| --- | ---: | ---: |
| Minutes MAE | 4.1107 | 4.0329 |
| All-question log loss | 0.685466 | 0.685440 |
| Points-under log loss (884 questions) | 0.688450 | 0.688831 |

All-question log-loss gain is only +0.000026, with date-clustered standard error 0.000271. Points-under scoring slightly worsens despite lower minutes error. These results do **not** support production promotion. Forward results are initially absent, not a zero-percent hit rate.

For losing points-under forecasts across the full replay cohort, actual minutes averaged +3.30 over projected. The signed points miss decomposes into +1.68 from minutes and +4.55 from production per minute. These conditional-on-loss quantities are accounting diagnostics, not causal findings or proof of systematic bias. Do not automatically boost every projection by those amounts.

Pregame slices flag another hypothesis: points unders in games with absolute spreads of 10+ went 70/155 (45.2%) versus 55.0% mean forecast; close-game unders went 209/362 (57.7%) versus 55.0%. The wide-spread group still played +1.68 minutes over projected on average. This suggests investigating how expected fourth-quarter workload and scoring rates interact, rather than assuming every large favorite sits early. These overlapping slices are exploratory; no new selection veto is enabled. Absence flags, supported/unsupported context, minutes bands and adjustment direction are also reported.

Only 16 earliest replay questions carry matching exact-quote posted points-under metadata (7 wins, 9 losses). That subset is distinct from the public record and cannot be used as its replacement. Older or alternate-quote metadata remains explicitly separate.

## Validation and next decision

Tests cover fixed-node midpoint math, preserved rate assumptions, immutable file creation, pre-tip/freshness/checkpoint gates, probability reproduction, private-field serialization, exact forward joins, conflicting finals, small samples and duplicate/player-game counts. Full `go test ./...`, 19 Python audit tests, seven new report tests, six public V5 export tests, four Fast-path tests, Bash syntax, workflow YAML parsing and whitespace checks passed locally. PowerShell runtime and hosted CI require their respective environments.

Evaluate the frozen challenger on new dates after merge. Investigate points scoring opportunities and large-spread workload next; the available evidence does not justify removing absence features, suppressing leans or deploying a global minutes or rate boost.
