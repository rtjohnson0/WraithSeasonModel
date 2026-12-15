# ModelWraith research evidence — 2026-12-15

These are retrospective development studies, not current V3 results, prospective validation, or customer returns. Do not use the tables as the live pick record. The archive artifacts have limited retention; this summary retains aggregate findings but does not replace the raw inputs needed to reproduce them.

## Archived component replay
- [Run 49613481631](https://github.com/rtjohnson0/WraithSeasonModel/actions/runs/49613481631), graded artifact 16915062755.
- Frozen manifest SHA256: `20edd64e7341477b3981dde06d13b6c68c8def0aea9bcd33eadc49eb9e9cf50d`.
- 4,262 resolved questions; 275 review/pending; 0 pushes. Original V2: 2,348 hits, log loss .6851109214. Repaired: 2,363 hits, .6841522916. Market: 2,368 hits, .6841245192.

| Stat | N | Original hits | Repaired hits | Original loss | Repaired loss |
| --- | ---: | ---: | ---: | ---: | ---: |
| Points | 1182 | 636 | 636 | .690798 | .690798 |
| Assists | 961 | 519 | 520 | .688474 | .683225 |
| Rebounds | 1145 | 637 | 647 | .682108 | .681641 |
| Threes | 974 | 556 | 560 | .678421 | .679955 |

## Points rate experiment
[Run 49614702555](https://github.com/rtjohnson0/WraithSeasonModel/actions/runs/49614702555), artifact 16916076616. Matched 564 questions on eight dates: baseline MAE 5.202930, pooled 5.278909, contextual 5.259120; baseline RMSE 6.682409 vs contextual 6.830827. Do not promote the experimental correction. The points opportunity feature was excluded from all rows by the strict timestamp requirement: the old box-derived signal did not record a latest capture time. This is a provenance gap, not evidence that there were no historical shooting opportunities. Do not invent timestamps for old forecasts.

## Calibration experiment
[Run 49615623959](https://github.com/rtjohnson0/WraithSeasonModel/actions/runs/49615623959), artifact 16916840070. Same 2,024 resolved questions, eight evaluation dates.

| Arm | Hits | Log loss | Brier |
| --- | ---: | ---: | ---: |
| Original | 1118 | .6846669523 | .2458345278 |
| Repaired | 1119 | .6831334567 | .2450413277 |
| Market | 1123 | .6825274537 | .2447308310 |
| Fixed half market | 1124 | .6821323509 | .2445403517 |
| Learned | 1115 | .6829868912 | .2449659093 |

The fixed blend has the lowest pooled loss here, but the original threes model has lower threes loss than all alternative arms on its 463-question subset. Results do not justify a blanket calibration or production switch. Keep the evidence separate by stat and revision, collect prospective comparisons and investigate source coverage.

## Provenance repair
For box-derived points and threes opportunity signals, record the latest known final-box capture only when every contributing row has a valid source timestamp and complete final box and the index has a defined cutoff. Reject box-based inputs known to have been fetched after the cutoff. Legacy missing timestamps are not certified. This does not backfill archived forecasts, prove source authenticity, or establish prediction gains.