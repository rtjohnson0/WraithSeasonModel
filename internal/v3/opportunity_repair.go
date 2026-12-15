package v3

import (
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/predictor"
	"sort"
	"time"
)

// OpportunityRepair estimates shot/chance volume and conversion separately.
// The fixed 50% shrink and 20% cap are policy constants, never selected from
// the evaluated day's outcomes. Existing opponent/absence rate effects remain.
func OpportunityRepair(ix *opportunity.Index, p, base predictor.Pred, pid int, date string, stat data.Stat) (predictor.Pred, bool) {
	k := data.StatIndex(stat)
	if ix == nil || base.Rate[k] <= 0 || p.Rate[k] <= 0 {
		return p, false
	}
	target, alpha := 0., p.Alpha[k]
	if stat == data.Points {
		signal := ix.Signals(pid, date, base.Rate)[k]
		if !signal.Available || signal.Games < 5 || signal.Minutes < 60 {
			return p, false
		}
		target = signal.Rate * p.Rate[k] / base.Rate[k]
	} else {
		c := ix.FitCount(pid, stat, date)
		if !c.Available {
			return p, false
		}
		target = c.ChanceRate * c.Conversion * p.Rate[k] / base.Rate[k]
		mu, v := c.Moments(30)
		if mu > 0 {
			alpha = clamp((v-mu)/(mu*mu), .0001, 3)
		}
	}
	factor := clamp(.5+.5*target/p.Rate[k], .8, 1.2)
	if !finite(factor) || !finite(alpha) {
		return p, false
	}
	p.Rate[k] *= factor
	p.Alpha[k] = .5*p.Alpha[k] + .5*alpha
	return p, true
}
func availableBefore(games []data.PlayerGame, date string, atNanos int64) []data.PlayerGame {
	out := []data.PlayerGame{}
	for _, g := range games {
		stamp, err := time.Parse(time.RFC3339Nano, g.SourceFetchedAt)
		if err == nil && stamp.UnixNano() < atNanos && g.Date < date && g.SourceFinal && g.BoxScoreComplete && g.AnalyticsReady {
			out = append(out, g)
		}
	}
	return out
}
func finiteProbability(p float64) bool { return !math.IsNaN(p) && !math.IsInf(p, 0) && p > 0 && p < 1 }

// DispersionRepair learns rate volatility after conditioning on actual minutes,
// using earlier player games only. The original model supplies 50 pseudo-games.
func DispersionRepair(ix *opportunity.Index, p predictor.Pred, pid int, date string, stat data.Stat) (predictor.Pred, bool) {
	if ix == nil {
		return p, false
	}
	hist := append([]data.PlayerGame(nil), ix.History[pid]...)
	sort.Slice(hist, func(i, j int) bool { return hist[i].Date < hist[j].Date })
	earlier := []data.PlayerGame{}
	for _, g := range hist {
		if g.Date < date && data.DayNumber(date)-data.DayNumber(g.Date) <= 180 && g.Minutes >= 8 {
			earlier = append(earlier, g)
		}
	}
	if len(earlier) > 40 {
		earlier = earlier[len(earlier)-40:]
	}
	if len(earlier) < 10 {
		return p, false
	}
	k := data.StatIndex(stat)
	minutes, total := 0., 0.
	for _, g := range earlier {
		minutes += g.Minutes
		total += g.Value(stat)
	}
	if minutes <= 0 || total <= 0 {
		return p, false
	}
	rate := total / minutes
	num, den := 0., 0.
	for _, g := range earlier {
		mu := g.Minutes * rate
		num += (g.Value(stat)-mu)*(g.Value(stat)-mu) - mu
		den += mu * mu
	}
	if den <= 0 {
		return p, false
	}
	empirical := clamp(num/den, .0001, 3)
	n := float64(len(earlier))
	p.Alpha[k] = clamp((n*empirical+50*p.Alpha[k])/(n+50), .0001, 3)
	return p, true
}
