// Package v3 implements a versioned, zero-stake challenger. V2 stays live.
package v3

import (
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/glm"
	"propsmodel/internal/predictor"
)

const Policy = "v3-opportunity-v1"
const GamePolicy = "v3-game-calibration-v1"

var FeatureNames = []string{"workload", "allocation_delta", "own_missing_minutes", "opponent_missing_minutes", "opponent_center_minutes", "spread", "spread_known", "b2b", "returning", "questionable", "matchup_points", "matchup_rebounds", "matchup_assists", "matchup_threes", "chance_points", "chance_rebounds", "chance_assists", "chance_threes", "own_missing_guard", "own_missing_forward", "own_missing_center", "opponent_missing_guard", "opponent_missing_forward", "opponent_missing_center"}

type Training struct {
	Key, Date                      string
	X                              []float64
	LocationMinutes, ActualMinutes float64
	Rate, Actual                   [data.NStats]float64
	Known                          [data.NStats]bool
}
type Learned struct {
	Minutes *glm.Linear             `json:"minutes,omitempty"`
	Rates   [data.NStats]*glm.Model `json:"rates"`
	N       int                     `json:"n"`
	StatN   [data.NStats]int        `json:"statN"`
	Days    int                     `json:"days"`
	Before  string                  `json:"before"`
}

func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }
func finite(x float64) bool           { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// Fit receives only independently verified earlier finals. Missing-context
// features remain zero with explicit availability indicators where appropriate.
func Fit(rows []Training, before string) Learned {
	out := Learned{Before: before}
	seen := map[string]bool{}
	days := map[string]bool{}
	var xs [][]float64
	var ys []float64
	var sx [data.NStats][][]float64
	var sy [data.NStats][]float64
	var exposure [data.NStats][]float64
	var sd [data.NStats]map[string]bool
	for k := range sd {
		sd[k] = map[string]bool{}
	}
	for _, r := range rows {
		if r.Date >= before || r.Key == "" || seen[r.Key] || len(r.X) != len(FeatureNames) || r.ActualMinutes <= 0 || r.ActualMinutes > 70 || r.LocationMinutes <= 0 {
			continue
		}
		valid := true
		for _, x := range r.X {
			valid = valid && finite(x)
		}
		if !valid {
			continue
		}
		seen[r.Key] = true
		days[r.Date] = true
		xs = append(xs, r.X)
		ys = append(ys, clamp(r.ActualMinutes-r.LocationMinutes, -10, 10))
		for k := range sx {
			if r.Known[k] && r.Rate[k] > 0 && finite(r.Actual[k]) && r.Actual[k] >= 0 {
				sx[k] = append(sx[k], r.X)
				sy[k] = append(sy[k], r.Actual[k])
				exposure[k] = append(exposure[k], math.Log(r.ActualMinutes*r.Rate[k]))
				sd[k][r.Date] = true
			}
		}
	}
	out.N = len(xs)
	out.Days = len(days)
	if out.N >= 80 && out.Days >= 7 {
		out.Minutes, _ = glm.FitLinear(xs, ys, FeatureNames, 200)
	}
	for k := range sx {
		out.StatN[k] = len(sx[k])
		if len(sx[k]) >= 100 && len(sd[k]) >= 10 {
			out.Rates[k], _ = glm.Fit(sx[k], sy[k], exposure[k], FeatureNames, 300)
		}
	}
	return out
}
func (m Learned) Apply(p predictor.Pred, x []float64) predictor.Pred {
	if m.Minutes != nil {
		p = p.WithTargetMinutes(clamp(p.Minutes+clamp(m.Minutes.Predict(x)*float64(m.N)/float64(m.N+100), -1.5, 1.5), 0, 48))
	}
	for k, f := range m.Rates {
		if f != nil {
			p.Rate[k] *= math.Exp(clamp(f.LogRate(x)*float64(m.StatN[k])/float64(m.StatN[k]+150), -.14, .14))
		}
	}
	return p
}
