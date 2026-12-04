# Opportunity counts and empirical spread challenger

These are independent numerical forecasting implementations, not a relabeling of V5 probabilities. They do not overwrite V5 predictions or records. PR30 selection/fast-mode fixes are separate.

## Assists and made threes

`internal/opportunity/count_model.go` separates recent potential-assist/3PA volume per minute from long-run conversion. Latest ten covered games inform volume, with a 60-minute long-run opportunity prior; up to forty earlier games inform a beta/Jeffreys conversion posterior. An overdispersion estimate for opportunity counts and posterior conversion uncertainty propagate into count mean and variance. A negative-binomial moment match produces experimental raw probabilities. This approximation is conditional on provided projected minutes, not a calibrated full minutes mixture or market probability.

Only earlier dates enter the fit; tracking must have been captured by the caller's cutoff. Insufficient, stale or missing coverage remains unavailable. This candidate does not yet learn changing teammate conversion from projected lineups; V5's existing contextual model remains separate. No generic injury bonus is invented.

`cmd/opportunitystudy` compares the candidate's projection error against frozen, verified V5 posted forecasts at the same projected minutes and identity-checked final outcomes. Tracking uses the original forecast cutoff; reconstructed box scores may contain later revisions, so this is exploratory research, not a certified forward backtest. The command also writes timestamped snapshots of genuinely fresh future quotes, with zero units, into `run_evidence/opportunity-count`. It never changes a selected pick.

Actual local comparison: threes **54 matched questions**, V5 MAE **1.298**, candidate **1.311**. Two threes questions lack adequate history. Historical assist tracking is unavailable for all **175** assist questions in this checkout. The candidate has **not** earned live promotion. The existing board file is stale at execution time, so no forward quotes were fabricated; fresh snapshots will be captured after normal pre-tip prediction.

## Spreads

`EmpiricalMargin` uses asymmetric residuals from strictly earlier monthly out-of-fold game forecasts, with a 365-day history window. It requires 200 pooled games/20 dates; it uses a matching projected-margin band only with 100 examples/20 dates, otherwise retaining the pooled distribution. Integer scoring and pushes are respected. Separate experimental cover estimates are attached to fresh cleaned spread quotes in the game challenger context and frozen with its existing decisions. The primary spread percentages and choice are unchanged. Each distinct handicap is computed once per game across books.

No sportsbook-edge or improved spread-accuracy claim is established by implementing a distribution. It needs separate future evaluation at the same odds before promotion.

## Pipeline and validation

Daily/pre-tip Bash and PowerShell call the opportunity study after live V2 prediction, with failure isolated from the board. It uses existing cached inputs, not a new API backfill or training job. The normal game challenger writes empirical alternatives with its fresh quotes.

Full Go suite, Python regression suite, affected-package reruns, Bash syntax and diff checks passed. Tests cover same-day exclusion, unavailable/future assist tracking, real covered assist inputs, propagated conversion uncertainty, spread direction, minimum evidence and pushes.
