# V3 expanded forecasts — December 14, 2026

V2 remains the production model. New V3 prop/combo forecasts save revision
`v3-context-opportunities-v2`; new game score evidence saves `v3-games-scores-v2`.
The V3 record family and earliest pregame question keys remain unchanged. No
existing line, direction, probability, tier or result is replaced after tip.
Revision slices and the previous V3 calculation at the same new question allow
paired comparisons without importing earlier model wins.

## 1. Workload distributions

Up to 20 distinct, earlier, complete final player games shape the inherited
minutes distribution. At least eight recent games are required. The existing
weighted nodes are blended conservatively with the player's centered empirical
minutes residuals, then recentered exactly to the target mean in [1, 48].

With a known pregame spread, a fixed Normal(13-point error) approximation estimates
15+ point final-margin risk. This is not a calibrated probability a player sits.
Where the player has at least ten games, including five competitive and three
lopsided games, the difference between those workloads supplies a shrunk mean
correction, capped at 1.5 minutes. Return/questionable context widens uncertainty.
The lower tail includes unidentified role/injury/foul effects; there is no
individual foul-cause model without explicit foul observations. All prop and
combo probabilities integrate the resulting distribution; combo components share
the same minutes draw.

## 2. Opportunities and conversion

Assists use potential assists when covered, threes use explicit attempts, and
rebounds use tracked chances. Covered league-wide earlier outcomes supply a
conversion prior (50 attempts for threes, 30 chances for the other stats).
Volume and beta conversion uncertainty stay separate until moment matching.
The bounded rate blend is coverage-dependent and capped at ±15%; V2's existing
lineup/context scale remains. Missing coverage retains the inherited rate.

No same-game tracking is used for prediction. Its postgame API is separate.
The UI displays expected opportunities, conversion, coverage and the rate change.
These are count-distribution approximations, not independently calibrated win
probabilities or a guarantee of better accuracy.

## 3. Lineup composition

Outgoing and incoming projected workloads are combined with covered earlier
per-minute scoring, rebounding, creation, 3PA and opponent block production.
Both teams' replacement quality matters. Rebounds and blocks are defensive
proxies, not direct position-rank or injury bonuses. Coverage is explicit.

A separate ridge count-residual model learns additional effects only from new,
verified, strictly earlier frozen V3 examples: at least 100 covered examples
across ten dates per stat. Missing lineup evidence does not trigger it. Existing
V2 absence effects remain throughout. The UI identifies this model as collecting
examples until it activates; no later injury labels reconstruct earlier inputs.

## 4. Moneyline, spreads and totals

Frozen V2 score forecasts and available verified finals supply distinct margin
and total residual regressions. Complete, timestamp-available possession box
scores additionally supply pace and home/away efficiency residuals. The models
need at least 80 earlier games across 14 dates; point changes are strongly
shrunk and bounded (margin ±3, total ±6). Error scales use earlier forecast
errors with neutral priors, not in-sample reduced residuals. ML and spread use
one home-margin distribution; whole lines retain push probability.

The models are built and studied independently. Score corrections are promoted
separately only when a strictly earlier walk-forward evaluation covers 30 games
across seven dates and lowers that market's score error. Otherwise the score
center stays at V2; V3 still freezes its own distribution and decisions. A new
revision's probability calibration learns only its own earlier verified outcomes
and stays at identity until 80 games across 14 dates. This avoids applying a V2
probability calibration to a different score model.

Frozen game evidence retains both V2 and V3 scores, error scales, correction
status, training/evaluation coverage and uncalibrated V3 probability. Integrity
validation reproduces the exact quote probability. Existing game logs and V2
snapshots are preserved.

### Initial read-only replay

The checkout contains 116 eligible earlier frozen game forecasts across 19 dates,
with 116 covered possession games. Only 15 games across three later evaluation
dates were eligible after the training minimum. Candidate margin MAE was 10.12
versus V2's 10.16 points; total MAE was 15.25 versus 14.93. This does not establish
an improvement. The promotion minimum is not met, so neither score correction
is promoted from this sample. No 60–62% accuracy claim is made.

## 5. Automated postgame review

`cmd/v3` updates `data/v3_diagnostics.json` during the existing daily/pretip flow.
Props/combos reconcile actual-minus-projected production into minutes,
opportunity volume, conversion and remaining rate/unknown conversion terms.
Where tracking is missing, the review does not invent a conversion diagnosis.
Groups include wins and losses by stat, direction, role, workload, absence context
and revision. Close misses and reduced workload in lopsided finals are flags,
not causal explanations. Game totals can separate pace, efficiency and remaining
score contributions when matched final possession data is available.

The Insights page shows coverage, exclusions, update time, groups and individual
reviews. The current checkout has 911 V3 entries awaiting verification and no
eligible graded V3 prop/combo questions; those entries cannot establish a loss
pattern. This will update as verified finals arrive. The first run does not
rewrite their frozen forecasts.

Read-only local review (PowerShell or shell):

```text
go run ./cmd/v3 -review -out run_evidence/v3-review.json
```

This does not settle, capture, call an external API, or alter production state.
After merging, the normal daily workflow captures new revisions and writes the
report. An already frozen question retains its original forecast.
