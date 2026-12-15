# V3 production repair, December 15, 2026

The deployed base prop model was trained through November 17. The research refresh trained disposable models but did not install their weights. V3's independent calibration also lacked enough dates and kept its inherited linear model/book blend. This change installs a separate, bounded V3 recipe without replacing the V2 model/calibration pair.

## Earlier-data comparisons

Recovered run artifacts supply exact frozen V2 features, model checkpoints, paired book quotes, final-stat identities and tracking captures. The available reproducible replay covers December 11–14. Each fold retrains only on earlier completed box scores downloaded before that date's first prediction. Same-day games and advanced inputs without download provenance are excluded. Duplicate questions use their earliest reproducible pregame capture. These are retrospective comparisons on V2 questions, not a live V3 record, an untouched final holdout, or independent observations for every player/line.

| Stat | Selected method | Baseline hits | Candidate hits | Log loss before → after | Mean absolute stat error before → after |
| --- | --- | --- | --- | --- | --- |
| Assists | Fresh rate + historical calibration | 159/280 | 164/280 | 0.690852 → 0.681031 | 1.7128 → 1.6265 |
| Rebounds | Fresh rate + historical calibration | 169/320 | 189/320 | 0.694021 → 0.684422 | 2.1490 → 2.0727 |
| Threes | Opportunity volume/conversion repair | 154/275 | 156/275 | 0.679294 → 0.677239 | 1.2316 → 1.2280 |

Brier scores also improved for these three methods. Rebounds improved log loss on all four dates; assists and threes on three. Aggregate and daily figures are saved in the companion JSON. Threes' gain is small and remains uncertain. Fresh points, fresh threes and empirical dispersion-only candidates did not pass; they are not applied. No 60–62% live accuracy claim follows from these results. The complete new V3 stack still needs prospective grading.

## Installed behavior

- `go run ./cmd/v3repair -refresh` compares a fixed set of methods over at most 14 earlier replay dates. A method needs 100 questions on three dates, better log loss/Brier, non-worse hit count and stat error, and improvement on a majority of dates. The fixed preference is combined, rate-only, opportunity, dispersion. This is component selection, not proof of the whole V3 stack.
- The command retains a fresh, strictly earlier box-score model with an identity-matched recipe. Refreshed rate ratios are bounded to 0.8–1.2. Inherited V2 absence/defense effects and V3's joint minutes/role stage remain. New minutes weights are not silently substituted.
- Opportunity repair separates chance volume and conversion, shrinks halfway toward the estimate and caps the rate change. It replaces the old V3 opportunity factor instead of stacking the same correction twice. Unknown coverage retains the previous method.
- Assists/rebounds can use the matching historical v6 raw/book calibration when their combined replay passes. A transferred prior from verified frozen V2 tickets can separately activate for each exact stat/combo after date-based walk-forward checks. It verifies both book prices, line, source, timestamps, final availability and the original blend. Combo priors never borrow a singles calibration. An active independently fitted V3 calibration takes precedence.
- Fitted, earlier-dated positive-definite combo correlations replace hardcoded defaults when available. The bounded simulation cache preserves every draw and includes minutes weights, rates, alpha, correlations, sample count and seed in its key. This is an efficiency/correctness change; a standalone correlation accuracy gain has not been established.
- As-of tracking loading selects the latest version available at capture, so a later correction cannot hide the earlier valid observation.
- FGA + 0.44 FTA exposure already present in the inherited V2 context is frozen for points loss decomposition. This adds diagnostic coverage, not a new points multiplier.

## Records and workflow

The repaired cohort writes `v3_production_forecasts.jsonl` and `v3_production_settled.jsonl`. Existing initial/joint forecasts stay immutable and accessible through chained record archives. New cards freeze model identity, training cutoff, rate/dispersion changes, method evidence, calibration source and correlation inputs. V2 wins are never imported into V3 records. Grading uses matching full-game final stats and actual minutes.

Daily, pretip, PowerShell and fast paths refresh the recipe before fetching current quotes. The fast refresh is limited to 90 seconds and input-matched recipes are reused. A missing/invalid recipe falls back to the preceding V3 method; it cannot install mismatched model weights. State synchronization retains the recipe/model as a pair and preserves first questions/latest matching grades. Artifacts retain the new ledgers and model files.

The main board remains top 15 per selected prop/combo view, six shown initially. Last 5/10 and riskier leans remain. The record opens the latest revision with completed results when the newest has only pending forecasts; all revisions stay selectable.

After merging, run Daily/Fast to fit the recipe and capture fresh pregame quotes. No previously posted pick should be replaced. Next-day grading is the prospective test; compare by stat, direction and date before expanding or promoting the repaired cohort. Game spread, total and moneyline forecasts are unchanged by this prop repair.

## Verification

All Go packages pass. Focused race tests cover V3, opportunities and the shared combo cache. Python state/workflow tests (109), JavaScript unit tests (65), frontend interaction checks (59), the V3-specific UI suite, and public/private builds pass. Real-feature integration produced 24 props and four combos across eight stat families using explicitly synthetic fresh quote timestamps, writing only a temporary test ledger. Those outputs are not live picks or sportsbook evidence. Browser checks at 320, 390, 768, 1024 and 1440 pixels cover expanded model evidence, initial-six/top-15 behavior, record archives, actuals/minutes and combo/game results without page errors or horizontal overflow.
