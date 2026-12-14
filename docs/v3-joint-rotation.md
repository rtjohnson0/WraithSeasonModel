# V3 joint rotation and evidence revision

This change adds `v3-joint-role-v1` for props/combos and `v3-games-scores-v3` for game scores. V2 remains the live baseline. V3 remains a separately graded paper test. The change does not establish a new live accuracy rate.

## Prop and combo calculation

The existing V3 stage still starts from the exact pregame V2 distribution and its offense, defense, absences, opportunity and workload inputs. A second slate-wide stage then:

- Freezes the complete projected team and opponent rotations, including unchanged players. Earlier snapshots containing only changed replacements are not assumed to be complete.
- Reconciles covered team workloads to 240 regulation minutes, preserves unavailable players at zero, and rebuilds each eligible player's minutes distribution before calculating the same quoted line. Incomplete or inconsistent rosters retain the earlier workload.
- Compares recent three-game minutes with the preceding five games. When a role changes by at least four minutes, comparable earlier workloads can inform bounded per-minute opportunity corrections. Points/threes use covered shot attempts; assists/rebounds use covered opportunity counts. Missing counts remain unknown.
- Reconciles covered FGA/3PA against earlier complete-team production, with small, shrunk adjustments rather than allocating unlimited production to every player.
- Uses complete explicit opponent FGM/FGA and covered projected shots for a bounded rebound-miss environment. This does not infer contested rebound shares, missed free throws, or a causal absence effect from a single matchup.
- Saves player shot-style and projected-defender tracking as descriptive evidence. No unfitted defense multiplier is added. Existing fitted defense effects remain in the inherited model.
- Fits an independent probability calibration for each stat and each exact combo market. It needs 200 verified earlier questions across 14 dates, with at least 50 questions across four later validation dates, and improved log loss with nonworse Brier score. Until then, the inherited model/book blend remains.

Probabilities and prices are recalculated at the frozen book/line. Combos retain their component simulation. No plays are fabricated from absent quotes. Selection remains uncapped: Wraith Score 55+ main plays without direction disagreement; 52+ risk ideas. Games stay in time order. Last 5/10 and exact-line analytics remain.

## Game score differences

The new candidate combines opponent-adjusted offense/defense ratings with a bounded margin correction and conditional error scales by margin/pace band. The existing total correction is still evaluated separately. ML and spreads use a shared margin distribution; totals use the total distribution.

Candidate ratings and error scales do not activate on MAE alone. Exact frozen spread lines must show better later-date cover log loss and Brier score across at least 30 questions and seven dates. Cards distinguish a saved candidate from an applied correction. A missing possession, rating or validation input is shown as unavailable.

The read-only review against this checkout found 116 earlier score-training games across 19 dates. The existing score-correction walk-forward slice covered only 15 games across three dates: margin MAE 10.1646 to 10.1161, total MAE 14.9336 to 15.2517. This small slice does not establish an improvement; in particular the total candidate was worse. Existing prop diagnostics excluded 911 unverified questions rather than inventing causes or treating them as validated results. These numbers describe the local checkout, not the latest deployed site. No new-revision live outcomes exist in this checkout.

## Independent records and daily operation

New prop/combo forecasts use `data/v3_joint_forecasts.jsonl` and grades use `data/v3_joint_settled.jsonl`. Earlier V3 files are preserved and remain separately accessible through the record revision selector. The first valid pregame question in each revision is frozen; later runs do not select a better historical quote. No retrospective forecasts or previous-revision wins are imported.

Existing predict, V3 settlement, export, workflow artifacts and state-sync paths now handle the new ledgers. After merge, the normal daily workflow captures fresh eligible forecasts, grades exact matching final results, and exports the evidence. There is no historical backfill step. Without a fresh eligible quote, a new capture cannot be generated. The prior V3 report remains available until the first new-revision capture.

Game records retain revision identifiers and offer a score-revision filter. Props, combos, moneyline, spreads and totals have their own views; pushes and unverified results never inflate the hit rate.

## Frontend and verification

The redesigned V3 workspace provides a visible model read, Wraith Score, minutes sensitivity, Last 5/10, component opportunities, joint rotation/shot budgets, calibration provenance, and separate game distribution evidence. Detailed analysis starts closed. Player portraits retain their existing identity mapping/fallback behavior.

Verification includes the full Go suite; frontend unit/UI tests; public/private production builds; Python state-merge tests; and browser checks at 320, 390, 768, 1024 and 1440 pixels. Browser fixtures are explicitly marked sample data and do not alter production records.
