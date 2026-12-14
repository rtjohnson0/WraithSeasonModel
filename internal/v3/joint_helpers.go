package v3

import (
	"propsmodel/internal/opportunity"
	"propsmodel/internal/predictor"
	"propsmodel/internal/rotation"
	"sort"
)

func copyPredictions(in map[string]predictor.Pred) map[string]predictor.Pred {
	out := map[string]predictor.Pred{}
	for k, v := range in {
		out[k] = v
	}
	return out
}
func weightedDefenderStyles(styles func(int, string) []opportunity.Metric, players []rotation.Replacement, date string) []opportunity.Metric {
	type avg struct {
		sum, minutes float64
		games        int
	}
	m := map[string]*avg{}
	for _, p := range players {
		if p.Projected <= 0 {
			continue
		}
		for _, v := range styles(p.PlayerID, date) {
			if v.Label != "FG allowed inside 6 ft" && v.Label != "3PT FG allowed" {
				continue
			}
			a := m[v.Label]
			if a == nil {
				a = &avg{}
				m[v.Label] = a
			}
			a.sum += v.Value * p.Projected
			a.minutes += p.Projected
			a.games += v.Games
		}
	}
	labels := []string{}
	for s := range m {
		labels = append(labels, s)
	}
	sort.Strings(labels)
	out := []opportunity.Metric{}
	for _, s := range labels {
		a := m[s]
		if a.minutes >= 180 {
			out = append(out, opportunity.Metric{Label: "Projected opponent " + s, Value: a.sum / a.minutes, Unit: "%", Games: a.games})
		}
	}
	return out
}

func (e *Engine) playerStyles(pid int, date string) []opportunity.Metric {
	if e.Opportunity == nil {
		return nil
	}
	if e.styleCache == nil {
		e.styleCache = map[int][]opportunity.Metric{}
	}
	if v, ok := e.styleCache[pid]; ok {
		return v
	}
	v := e.Opportunity.Styles(pid, date)
	e.styleCache[pid] = v
	return v
}
