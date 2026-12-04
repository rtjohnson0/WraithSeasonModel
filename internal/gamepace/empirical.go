package gamepace

import (
	"math"
	"propsmodel/internal/data"
	"sort"
)

type MarginDistribution struct {
	Available   bool    `json:"available"`
	Games       int     `json:"games"`
	Dates       int     `json:"dates"`
	Conditional bool    `json:"conditional"`
	Over        float64 `json:"homeCover"`
	Push        float64 `json:"push"`
}

func marginBand(x float64) int {
	if math.Abs(x) < 4 {
		return 0
	}
	if math.Abs(x) < 10 {
		return 1
	}
	return 2
}

// EmpiricalMargin learns a non-Gaussian, asymmetric margin-error distribution
// only from earlier out-of-fold predictions. No market edge is certified.
func EmpiricalMargin(rows []Replay, before string, projection, homeHandicap float64) MarginDistribution {
	out := MarginDistribution{}
	if !finite(projection) || !finite(homeHandicap) || data.DayNumber(before) == 0 {
		return out
	}
	ordered := append([]Replay(nil), rows...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].Date != ordered[j].Date {
			return ordered[i].Date < ordered[j].Date
		}
		return ordered[i].GameID < ordered[j].GameID
	})
	var pooled, matched []Replay
	seen := map[int]bool{}
	dates := map[string]bool{}
	for _, r := range ordered {
		age := data.DayNumber(before) - data.DayNumber(r.Date)
		if r.Date >= before || age <= 0 || age > 365 || !residualFinite(r) || seen[r.GameID] {
			continue
		}
		seen[r.GameID] = true
		pooled = append(pooled, r)
		if marginBand(r.Margin) == marginBand(projection) {
			matched = append(matched, r)
			dates[r.Date] = true
		}
	}
	selected := pooled
	if len(matched) >= 100 && len(dates) >= 20 {
		selected = matched
		out.Conditional = true
	}
	dates = map[string]bool{}
	wins, losses, pushes := 0., 0., 0.
	for _, r := range selected {
		dates[r.Date] = true
		// A winning margin is integer-valued; integer handicaps can push.
		gap := math.Round(projection+r.ActualMargin-r.Margin) + homeHandicap
		if gap > 0 {
			wins++
		} else if gap < 0 {
			losses++
		} else {
			pushes++
		}
	}
	out.Games = len(selected)
	out.Dates = len(dates)
	if len(pooled) < 200 || out.Dates < 20 || wins+losses == 0 {
		return out
	}
	out.Available = true
	out.Over = (wins + .5) / (wins + losses + 1)
	out.Push = pushes / float64(out.Games)
	return out
}
