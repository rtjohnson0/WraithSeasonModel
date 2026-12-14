# V3 board and Wraith Model Score

The default V3 prop/combo view shows the PAPER classifications saved at capture.
Riskier leans are available alongside it, limited to two non-PAPER forecasts
per game/day, from different players, ordered by the existing V3 strength rule.
The Research pool retains all eligible forecasts. Filters, chronological game
groups, Last 5/10 and expandable explanations remain available.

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

Changing display visibility does not change frozen forecasts, tiers, selection,
settlement, or historical records. Results & record defaults to all tracked
forecasts and retains the original main-paper scope. The compact lean shortlist
is display curation and does not claim a separately frozen selected-play record.
Its ordering never reads outcomes or actual stats.

For the December 14 checkout, 461 individual forecasts become 22 main paper
cards plus a separate 22-lean view. The 450 combos likewise have 22 main cards
and a separate 22-lean view. All 911 forecasts remain in research and the record.
This frontend-only update requires a site build/deployment, with no retraining
or historical data pull.
