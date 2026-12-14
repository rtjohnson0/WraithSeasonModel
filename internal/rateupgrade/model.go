// Package rateupgrade separates learned minutes errors, points calibration and
// assist opportunity/conversion uncertainty. It never changes selection rules.
package rateupgrade

import (
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/model"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/predictor"
	"sort"
	"time"
)

const Policy = "v22-rate-minutes-v1"

type Datum struct {
	Key, Date, LoggedAt, FinalAt, Stat string
	Player                             int
	Minutes, ActualMinutes, POver, Y   float64
}
type moment struct {
	N           int
	Sum, Square float64
}
type Model struct {
	Before                      string `json:"before"`
	MinutesN, PointsN, Days     int
	Intercept, Slope            float64
	Buckets                     [3]moment
	Players                     map[int]moment `json:"-"`
	PointsActive, MinutesActive bool
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func bucket(m float64) int {
	if m < 26 {
		return 0
	}
	if m < 32 {
		return 1
	}
	return 2
}
func logit(p float64) float64   { return math.Log(p / (1 - p)) }
func sigmoid(x float64) float64 { return 1 / (1 + math.Exp(-x)) }

// Fit refuses same-day outcomes and finals unavailable at capture time. Repeated
// stat/side/book copies never increase a player's minutes sample size.
func Fit(history []Datum, before string, asOf time.Time) Model {
	out := Model{Before: before, Slope: 1, Players: map[int]moment{}}
	rows := append([]Datum(nil), history...)
	sort.Slice(rows, func(i, j int) bool {
		a, _ := time.Parse(time.RFC3339Nano, rows[i].LoggedAt)
		b, _ := time.Parse(time.RFC3339Nano, rows[j].LoggedAt)
		if !a.Equal(b) {
			return a.Before(b)
		}
		if rows[i].Key != rows[j].Key {
			return rows[i].Key < rows[j].Key
		}
		if rows[i].Stat != rows[j].Stat {
			return rows[i].Stat < rows[j].Stat
		}
		return rows[i].POver < rows[j].POver
	})
	seenM, seenP := map[string]bool{}, map[string]bool{}
	daysM, daysP := map[string]bool{}, map[string]bool{}
	var points []Datum
	for _, r := range rows {
		logged, loggedErr := time.Parse(time.RFC3339Nano, r.LoggedAt)
		_, dateErr := time.Parse("2006-01-02", r.Date)
		at, e := time.Parse(time.RFC3339Nano, r.FinalAt)
		if loggedErr != nil || !logged.Before(at) || dateErr != nil || e != nil || !at.Before(asOf) || r.Date >= before || r.Date == "" || r.Key == "" || !finite(r.Minutes) || !finite(r.ActualMinutes) || r.Minutes <= 0 || r.ActualMinutes <= 0 || r.ActualMinutes > 70 {
			continue
		}
		if !seenM[r.Key] {
			seenM[r.Key] = true
			daysM[r.Date] = true
			residual := math.Max(-12, math.Min(12, r.ActualMinutes-r.Minutes))
			for _, target := range []*moment{&out.Buckets[bucket(r.Minutes)]} {
				target.N++
				target.Sum += residual
				target.Square += residual * residual
			}
			p := out.Players[r.Player]
			p.N++
			p.Sum += residual
			p.Square += residual * residual
			out.Players[r.Player] = p
			out.MinutesN++
		}
		if r.Stat == "points" && !seenP[r.Key] && finite(r.POver) && r.POver > 0 && r.POver < 1 && (r.Y == 0 || r.Y == 1) {
			seenP[r.Key] = true
			daysP[r.Date] = true
			points = append(points, r)
		}
	}
	out.Days = len(daysM)
	out.PointsN = len(points)
	out.MinutesActive = out.MinutesN >= 50 && len(daysM) >= 7
	out.PointsActive = len(points) >= 100 && len(daysP) >= 7
	if !out.PointsActive {
		return out
	}
	// Offset/slope logistic calibration with a strong identity prior. Training is
	// per full points question, not a hard-coded adjustment to unders only.
	a, b := 0., 1.
	for it := 0; it < 30; it++ {
		ga, gb, haa, hab, hbb := 100*a, 100*(b-1), 100., 0., 100.
		for _, r := range points {
			x := logit(r.POver)
			p := sigmoid(a + b*x)
			v := p * (1 - p)
			ga += p - r.Y
			gb += (p - r.Y) * x
			haa += v
			hab += v * x
			hbb += v * x * x
		}
		den := haa*hbb - hab*hab
		da, db := (hbb*ga-hab*gb)/den, (haa*gb-hab*ga)/den
		a -= da
		b -= db
		if math.Abs(da)+math.Abs(db) < 1e-9 {
			break
		}
	}
	out.Intercept = math.Max(-.35, math.Min(.35, a))
	out.Slope = math.Max(.5, math.Min(1.25, b))
	return out
}
func (m Model) CalibratePoints(p float64) float64 {
	if !m.PointsActive || !finite(p) || p <= 0 || p >= 1 {
		return p
	}
	return sigmoid(m.Intercept + m.Slope*logit(p))
}

// Minutes uses pooled projected-workload error and a heavily shrunk player
// residual. The correction is bounded, and rate assumptions are untouched.
func (m Model) MinutesLocation(p predictor.Pred, player int) predictor.Pred {
	if !m.MinutesActive {
		return p
	}
	b := m.Buckets[bucket(p.Minutes)]
	prior := b.Sum / float64(b.N+50)
	personal := m.Players[player]
	shift := (personal.Sum + 20*prior) / float64(personal.N+20)
	shift = math.Max(-1.5, math.Min(1.5, shift))
	target := math.Max(0, math.Min(48, p.Minutes+shift))
	return p.WithTargetMinutes(target)
}
func (m Model) Minutes(p predictor.Pred, player int) predictor.Pred {
	if !m.MinutesActive {
		return p
	}
	out := m.MinutesLocation(p, player)
	target := out.Minutes
	b := m.Buckets[bucket(p.Minutes)]
	prior := b.Sum / float64(b.N+50)
	// Earlier residual dispersion widens a too-narrow distribution, with 100
	// pseudo-observations preserving its existing variance. Never collapse tails.
	variance := 0.
	for i, n := range out.MinNodes {
		variance += out.NodeWeight(i) * (n - out.Minutes) * (n - out.Minutes)
	}
	residualVar := math.Max(0, b.Square/float64(max(1, b.N))-prior*prior)
	wanted := (100*variance + float64(b.N)*residualVar) / float64(100+b.N)
	if variance > 1e-9 && wanted > variance {
		scale := math.Min(1.25, math.Sqrt(wanted/variance))
		for i, n := range out.MinNodes {
			out.MinNodes[i] = math.Max(0, math.Min(48, target+(n-target)*scale))
		}
		out = out.WithTargetMinutes(target)
	}
	return out
}

// AssistProbability integrates chance-count and beta-conversion uncertainty at
// EVERY minutes node. Push mass is removed only after mixing unconditional mass.
func AssistProbability(p predictor.Pred, c opportunity.CountModel, line float64) (model.Probs, error) {
	if !c.Available {
		return p.ProbOver(data.Assists, line)
	}
	o, u, push := 0., 0., 0.
	for i, minutes := range p.MinNodes {
		mu, v := c.Moments(minutes)
		q, e := model.ProbOver(mu, v, line)
		if e != nil {
			return model.Probs{}, e
		}
		w := p.NodeWeight(i)
		o += w * q.Over * (1 - q.Push)
		u += w * q.Under * (1 - q.Push)
		push += w * q.Push
	}
	return model.Probs{Over: o / (o + u), Under: u / (o + u), Push: push}, nil
}
