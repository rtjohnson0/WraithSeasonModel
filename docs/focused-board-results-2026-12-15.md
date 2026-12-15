# Focused V3 board and readable results

## Requested behavior

The main V3 prop and combo views shortlist up to 15 eligible questions per view/date, ranked by the existing frozen Wraith Model Score. Six are visible initially; one button expands the shortlist. The chosen questions remain grouped by game time. Risk ideas stay available in their separate view. Search, direction and market filters narrow the shortlist rather than selecting a new historical winner.

The complete research pool and complete frozen results remain available with six-at-a-time expansion and filters. This is a presentation change. It does not rewrite backend captured tiers, delete losses, change grades, or claim that the new shortlist was historically posted.

V3 results now have the direct `#/v3-record` route and a global navigation link. Record mode has a compact header and defaults to the latest completed date instead of today's pending slate. V2 combo and game pages now have dedicated Results & record views. Combo records use the same searchable/date-filtered result cards as props. Game cards show exact selection, final scores, actual total or chosen-team margin, quoted threshold and distance beyond it.

## Actual stat and workload

V3 already saved verified actual minutes in settlement files but did not expose them in PublicPick. The export now preserves those values only with verified matching results. V2 singles and combos now export the saved projected minutes and independently check final minutes using the exact player/game/stat identity. If the refreshed final disagrees with the saved outcome or actual, minutes are withheld rather than silently attached to a stale result.

Result cards display Hit/Miss/Push/Pending/Review, final stat total, quoted line, model projection, minutes played and projected minutes. A real zero-valued stat stays zero; unavailable or unverified actuals and minutes stay unknown. Pending games never display zero scores as finals.

## December 14 review

The published export generated December 15 at 11:52:55 UTC reported the following completed December 14 questions. These scopes differ, so they must not be combined into one headline.

| Exported scope | Wins | Losses | Hit rate |
| --- | ---: | ---: | ---: |
| V2 recent singles | 68 | 72 | 48.6% |
| V2 recent combos | 49 | 47 | 51.0% |
| V3 current revision, all props | 269 | 246 | 52.2% |
| V3 current revision, all combos | 223 | 272 | 45.1% |
| V2 moneyline | 8 | 3 | 72.7% |
| V2 spread | 8 | 3 | 72.7% |
| V2 total | 7 | 4 | 63.6% |

V3 game-market counts matched those V2 game counts in this export. V3 props included four additional review rows and combos four review rows; these are excluded above. Earlier V3 revision results remain separate.

The losses do not establish minutes overestimation as the main cause: actual-minus-projected minutes averaged +0.58 for 246 losing V3 prop questions versus -0.43 for 269 winning questions. A five-minute-or-greater overprojection occurred in 36 losses and 43 wins. These are question-level descriptive counts, with correlated questions about the same player; they are not independent causal observations.

In the full V3 pools, assists were 68–50, threes 66–55, points 67–73 and rebounds 68–68. Combo PRA was 51–72, PA 51–70, PR 61–73 and RA 60–57. This points to investigating the joint production distribution and probability ranking, rather than automatically increasing or reducing every player's minutes.

A retrospective check of the existing Wraith Score's highest 15 eligible questions returned 5–10 for props and 6–9 for combos. The prop subset averaged 69.1% estimated probability and the combo subset 66.0%. These one-day diagnostic selections were not the historically posted shortlist and are not added to its record. Reducing visible volume does not demonstrate better accuracy. No probabilities or thresholds are tuned to make that day look better in this PR.

## Validation

- Full Go test suite, including actual-minutes export, exact identity mismatch rejection and review withholding.
- Frontend unit and interactive tests: 400 eligible questions become a 15-question shortlist with six visible; expansion, Last 10, direct records, separate revisions, latest completed defaults, combos and game results.
- Public and private builds.
- Real-data export to a temporary path: actual minutes present on all 600 exported V2 singles, 120 V2 combo results, 515 completed current V3 props and 495 completed current V3 combos.
- Responsive browser review against that export at 320, 390, 768, 1024 and 1440 pixels.

No production data files are changed. Merge and run the normal export/daily workflow to publish the added actual-minutes fields. Existing hit/miss labels and final totals display immediately from already-exported results; older payloads explicitly show missing minutes as unavailable.
