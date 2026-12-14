# V3 board and Wraith Model Score

The default V3 prop/combo view shows every eligible Wraith Model Score of 55+
without a direction-change flag. The main board has no per-game or per-player
quota and displays all qualifying cards, ordered by tip time and then score.
A minimum-score filter (55/58/60/63/66/70) can narrow the display further.
Riskier leans require a score of 52+ and either fall below the main score bar or
carry a CHECK flag. They also have no game/player quota. Lower-score or missing-
score forecasts remain available in Research pool. Last 5/10 and explanations
remain available in every view.

The numerical Wraith Model Score uses the existing backend `v3.Rank` arithmetic:

```
100 × chosen-side probability − 50 × range(four saved Over probabilities)
```

For example, a 64% chosen-side probability with a four-point disagreement range
scores 62.0 / 100. The score is a ranking measure, not a calibrated hit percentage.
Defense, lineups and opportunities already enter the forecast; no extra rank,
injury, recent-result or price bonuses are added by this display score. Missing
probability or variant inputs display an unavailable score rather than invented
agreement. Every prop/combo card exposes the formula under its breakdown.

New backend captures use `v3-score-threshold-v1`: a score of 55+ qualifies
as PAPER unless CHECK. Every qualifying prop and combo is kept; no two-play
cap remains. Probability, projection and quote eligibility are unchanged.
Historical forecasts, tiers, settlement and records are never rewritten.
Results & record retains all tracked forecasts and the original main-paper scope.
The report includes selection-policy slices separating earlier capped captures
from new score-qualified captures. A current score-qualified display entry does
not retroactively become a historical main-paper selection.

The December 14 source contains many more than two score-qualified rows per
game. The minimum-score control provides selectivity without a fixed game quota.
A frontend deployment updates existing display views; the next normal daily run
freezes the new selection policy for newly captured questions. No retraining or
historical data pull is needed.
