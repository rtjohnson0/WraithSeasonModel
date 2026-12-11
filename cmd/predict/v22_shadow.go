package main

import (
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/v22shadow"
	"time"
)

func captureV22Shadow(dir string, m *predictor.Model, records []replay.Record, at time.Time) (int, int, error) {
	var research []v22shadow.Forecast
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
		research = append(research, q)
	}
	return len(research), skipped, v22shadow.Save(dir, at, research)
}
