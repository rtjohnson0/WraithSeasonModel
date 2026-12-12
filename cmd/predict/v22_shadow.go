package main

import (
	"propsmodel/internal/data"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/predictor"
	"propsmodel/internal/rateupgrade"
	"propsmodel/internal/replay"
	"propsmodel/internal/v22shadow"
	"time"
)

func captureV22Shadow(dir string, m *predictor.Model, records []replay.Record, at time.Time) (int, int, error) {
	var research []v22shadow.Forecast
	history, fetches, historyErr := rateupgrade.LoadHistory(dir)
	rows, statsErr := data.LoadStatsResearchDir(dir)
	var opportunities *opportunity.Index
	if historyErr == nil && statsErr == nil {
		opportunities, _ = opportunity.Load(dir, rows)
	}
	fits := map[string]rateupgrade.Model{}
	counts := map[[2]int]opportunity.CountModel{}
	skipped := 0
	// All markets for a player-game share the predictor's memoized feature row.
	// Cache the base prediction once; no API call or extra model fit is needed.
	baseCache := map[[2]int]predictor.Pred{}
	for _, r := range records {
		if m.TrainedBefore == "" || m.TrainedBefore >= r.Date {
			skipped++
			continue
		}
		key := [2]int{r.Row.G.GameID, r.Row.G.PlayerID}
		base, ok := baseCache[key]
		if !ok {
			base = m.Forecast(r.Row.Features(), predictor.Adjustments{})
			baseCache[key] = base
		}
		live := r.Policy.Apply(base)
		q, err := v22shadow.Build(r, base, live, at)
		if err != nil {
			skipped++
			continue
		}
		if historyErr == nil && statsErr == nil {
			fit, ok := fits[r.Date]
			if !ok {
				fit = rateupgrade.Fit(history, r.Date, at)
				fits[r.Date] = fit
			}
			count, ok := counts[key]
			if !ok {
				count = rateupgrade.CountAsOf(opportunities, fetches, r, at)
				if r.Stat == data.Assists {
					counts[key] = count
				}
			}
			if result, err := rateupgrade.Compute(r, live, fit, count); err == nil {
				q.RateUpgrade = &result
			}
		}
		// Stamp after the numeric work, and recheck freshness/tip so a slow
		// fit cannot turn an after-tip calculation into pre-tip evidence.
		completed, err := v22shadow.Build(r, base, live, time.Now().UTC())
		if err != nil {
			skipped++
			continue
		}
		completed.RateUpgrade = q.RateUpgrade
		research = append(research, completed)
	}
	return len(research), skipped, v22shadow.Save(dir, at, research)
}
