package main

import (
	"fmt"
	"math"
 "time"
	"propsmodel/internal/data"
	"propsmodel/internal/picklog"
)

// Posted-policy evidence is descriptive and cannot promote a category to
// proven. Clear overconfidence marks it as a lean; no probabilities are fitted
// from selected outcomes, and no risky lean is removed.
func rotationConfidence(history []picklog.Settled, before string, asOf ...time.Time) map[string]V2Gate {
	var prior []picklog.Settled
	for _, r := range history {
 if len(asOf)>0 { stamp,err:=time.Parse(time.RFC3339Nano,r.SourceFetchedAt); if err!=nil||!stamp.Before(asOf[0]) {continue} }
		if !data.Stat(r.Stat).IsCombo() && r.Date < before && r.Verified() && (r.Result == "WIN" || r.Result == "LOSS") && !math.IsNaN(r.Prob) && r.Prob >= .5 && r.Prob <= 1 && picklog.Grade(r.Entry, r.Actual, 0, true).Result == r.Result {
			prior = append(prior, r)
		}
	}
	prior, _ = picklog.DedupeSettled(prior)
	groups := map[string][]picklog.Settled{}
	for _, r := range prior {
		groups[gateKey(r.Stat, r.Side)] = append(groups[gateKey(r.Stat, r.Side)], r)
	}
	out := map[string]V2Gate{}
	for key, rows := range groups {
		g := V2Gate{Stat: rows[0].Stat, Side: rows[0].Side, N: len(rows), State: gateUnproven}
		type daily struct {
			n        int
			residual float64
		}
		days := map[string]daily{}
		residual := 0.
		for _, r := range rows {
			y := 0.
			if r.Result == "WIN" {
				y = 1
			}
			g.Hit += y
 g.MeanProbability += r.Prob
			g.Brier += (y - r.Prob) * (y - r.Prob)
			d := days[r.Date]
			d.n++
			d.residual += r.Prob - y
			days[r.Date] = d
			residual += r.Prob - y
		}
		n := float64(g.N)
		g.Hit /= n
 g.MeanProbability /= n
 g.CalibrationGap = g.MeanProbability-g.Hit
		g.Base = g.Hit * (1 - g.Hit)
		g.Brier /= n
		g.Days = len(days)
		gap := residual / n
		variance := 0.
		for _, d := range days {
			v := d.residual - gap*float64(d.n)
			variance += v * v
		}
		if g.Days > 1 {
			se := math.Sqrt(float64(g.Days)/float64(g.Days-1)*variance) / n
			se = math.Max(se, math.Sqrt(.25/n))
			g.ConfidenceZ = gap / se
		}
		g.Caution = g.N >= 50 && g.Days >= 5 && gap > 0 && g.ConfidenceZ >= 2
		g.Reason = fmt.Sprintf("posted-policy record: %d questions / %d dates, %.1f%% hit; not independent validation", g.N, g.Days, 100*g.Hit)
		if g.Caution {
			g.Reason = fmt.Sprintf("calibration caution: earlier estimates exceeded results by %.1f percentage points (date-clustered z %.2f); retained as a lean", 100*gap, g.ConfidenceZ)
		}
		out[key] = g
	}
	return out
}
