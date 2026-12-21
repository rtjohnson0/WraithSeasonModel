package v3

import (
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/glm"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"sort"
	"strings"
)

const Revision = "v3-context-opportunities-v2"

type WorkloadEvidence struct {
 ScenarioMix bool `json:"scenarioMix,omitempty"`
 CompetitiveGames int `json:"competitiveGames,omitempty"`
 BlowoutGames int `json:"blowoutGames,omitempty"`
	Games              int     `json:"games"`
	SpreadKnown        bool    `json:"spreadKnown"`
	BlowoutProbability float64 `json:"blowoutProbability"`
	CompetitiveMinutes float64 `json:"competitiveMinutes"`
	BlowoutMinutes     float64 `json:"blowoutMinutes"`
	MeanShift          float64 `json:"meanShift"`
	Low, High          float64
	Risk               []string `json:"risk"`
}
type OpportunityEvidence struct {
	Through         string  `json:"through,omitempty"`
	Stat            string  `json:"stat"`
	Games           int     `json:"games"`
	Available       bool    `json:"available"`
	ChanceRate      float64 `json:"chanceRate"`
	Conversion      float64 `json:"conversion"`
	ExpectedChances float64 `json:"expectedChances"`
	RateFactor      float64 `json:"rateFactor"`
	Reason          string  `json:"reason"`
}
type Upgrade struct {
	LineupBaseRate     [data.NStats]float64  `json:"lineupBaseRate"`
	Revision           string                `json:"revision"`
	Workload           WorkloadEvidence      `json:"workload"`
	Opportunities      []OpportunityEvidence `json:"opportunities"`
	LineupFeatures     []float64             `json:"lineupFeatures"`
	LineupKnown        bool                  `json:"lineupKnown"`
	LineupN            int                   `json:"lineupN"`
	LineupActive       bool                  `json:"lineupActive"`
	LegacyDistribution predictor.Pred        `json:"legacyDistribution"`
	LegacyOver         float64               `json:"legacyOver"`
}

// Workload adapts the shape of the existing minutes distribution, preserving its
// mean except for a bounded player-specific competitive/blowout mix correction.
// The broad lower tail includes role/foul/injury uncertainty; it is not a claim
// to know the cause of a future minutes reduction.
func workload(p predictor.Pred, rows []data.PlayerGame, r replay.Record) (predictor.Pred, WorkloadEvidence) {
	e := WorkloadEvidence{Risk: []string{}}
 rows=currentRoleHistory(rows,r.Row.G.TeamID,r.Date)
	hist := []data.PlayerGame{}
	seen := map[int]bool{}
	for i := len(rows) - 1; i >= 0 && len(hist) < 20; i-- {
		g := rows[i]
		if g.Date >= r.Date || data.DayNumber(r.Date)-data.DayNumber(g.Date) > 90 || g.Minutes <= 0 || seen[g.GameID] || !g.SourceFinal || !g.BoxScoreComplete {
			continue
		}
		seen[g.GameID] = true
		hist = append(hist, g)
	}
	vals := []float64{}
	sum, closeN, blowN, blowShare := 0., 0., 0., 0.
	for _, g := range hist {
		vals = append(vals, g.Minutes)
		sum += g.Minutes
		// Missing final scores are unknown, not competitive games. Exclude OT
        // workloads from regulation game-script means, but retain them in
        // the general active-player history.
        if !finite(g.FinalHomeScore)||!finite(g.FinalAwayScore)||g.FinalHomeScore<=0||g.FinalAwayScore<=0||!finite(g.Minutes)||g.Minutes>48 {continue}
        if math.Abs(g.FinalHomeScore-g.FinalAwayScore) >= 15 {
			e.BlowoutMinutes += g.Minutes
			blowN++
			blowShare++
		} else {
			e.CompetitiveMinutes += g.Minutes
			closeN++
		}
	}
	e.Games = len(hist)
 e.CompetitiveGames=int(closeN);e.BlowoutGames=int(blowN)
	if closeN > 0 {
		e.CompetitiveMinutes /= closeN
	}
	if blowN > 0 {
		e.BlowoutMinutes /= blowN
	}
	spread := 0.
	if r.AuditContext != nil && r.AuditContext.Spread != nil && finite(*r.AuditContext.Spread)&&math.Abs(*r.AuditContext.Spread)<=30 {
		spread = *r.AuditContext.Spread
		e.SpreadKnown = true
	} else if r.Rotation != nil && r.Rotation.GameContext != nil && r.Rotation.GameContext.Typical>0 {
		spread = r.Rotation.GameContext.Spread
		e.SpreadKnown = finite(spread)&&math.Abs(spread)<=30
	}
	if e.SpreadKnown {
		cdf := func(x float64) float64 { return .5 * (1 + math.Erf(x/math.Sqrt2)) }
		e.BlowoutProbability = 1 - cdf((15-spread)/13) + cdf((-15-spread)/13)
	}
	target := p.Minutes
	scriptN:=closeN+blowN
 if scriptN >= 10 && closeN >= 5 && blowN >= 3 && e.SpreadKnown {
		mix := e.BlowoutProbability - blowShare/scriptN
		e.MeanShift = clamp(mix*(e.BlowoutMinutes-e.CompetitiveMinutes)*scriptN/(scriptN+20), -1.5, 1.5)
		target += e.MeanShift
	}
	if len(hist) >= 8 {
		sort.Float64s(vals)
		mean := sum / float64(len(hist))
		order := make([]int, len(p.MinNodes))
		for i := range order {
			order[i] = i
		}
		sort.Slice(order, func(i, j int) bool { return p.MinNodes[order[i]] < p.MinNodes[order[j]] })
		weight := .35 * float64(len(hist)) / float64(len(hist)+10)
        // Use the pregame score-margin probability to weight earlier close
        // and wide-game minutes, rather than pooling both outcomes equally.
        mix, mixOK := scriptMinuteQuantiles(hist,e.BlowoutProbability,len(order))
        e.ScenarioMix=e.SpreadKnown&&mixOK
        if e.ScenarioMix {
            mean=0.
            for rank, i := range order { mean+=mix[rank]*p.NodeWeight(i) }
        }
		for rank, i := range order {
			j := int((float64(rank) + .5) / float64(len(order)) * float64(len(vals)))
			if j >= len(vals) {
				j = len(vals) - 1
			}
			observed:=vals[j]
            if e.ScenarioMix {observed=mix[rank]}
            empirical := clamp(p.Minutes+clamp(observed-mean, -12, 10), 0, 48)
			p.MinNodes[i] = (1-weight)*p.MinNodes[i] + weight*empirical
		}
		p = p.WithTargetMinutes(clamp(target, 1, 48))
	}
	uncertainty := false
	if r.AuditContext != nil {
		uncertainty = r.AuditContext.Returning || r.AuditContext.Questionable > 0 || r.AuditContext.Doubtful > 0
	}
	if r.Rotation != nil {
		uncertainty = uncertainty || strings.Contains(strings.ToLower(r.Rotation.OwnStatus), "questionable")
	}
	if uncertainty {
		for i, m := range p.MinNodes {
			p.MinNodes[i] = clamp(p.Minutes+1.15*(m-p.Minutes), 0, 48)
		}
		p = p.WithTargetMinutes(clamp(target, 1, 48))
		e.Risk = append(e.Risk, "Return/status uncertainty widens the workload range; participation is not assumed certain.")
	}
	if e.SpreadKnown && e.BlowoutProbability > .3 {
		e.Risk = append(e.Risk, "Elevated score-margin risk; competitive and reduced-workload outcomes remain in the distribution.")
	}
	if len(hist) < 8 {
		e.Risk = append(e.Risk, "Too little recent player history to reshape workload; inherited distribution retained.")
	}
	order := make([]int, len(p.MinNodes))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return p.MinNodes[order[i]] < p.MinNodes[order[j]] })
	quant := func(q float64) float64 {
		w := 0.
		for _, i := range order {
			w += p.NodeWeight(i)
			if w >= q {
				return p.MinNodes[i]
			}
		}
		return p.MinNodes[order[len(order)-1]]
	}
	e.Low = quant(.1)
	e.High = quant(.9)
	return p, e
}

// Opportunity evidence keeps volume and conversion separate. A covered league
// prior shrinks conversion and uncertainty is retained in a moment-matched NB.
func refinedOpportunity(ix *opportunity.Index, pid int, before string, priors [data.NStats]float64, p, base, live predictor.Pred, counts [data.NStats]opportunity.CountModel) (predictor.Pred, []OpportunityEvidence) {
	out := []OpportunityEvidence{}
	for _, s := range []data.Stat{data.Rebounds, data.Assists, data.Threes} {
		k := data.StatIndex(s)
		c := counts[k]
		e := OpportunityEvidence{Stat: string(s), Games: c.Games, Reason: c.Reason, RateFactor: 1}
		if !c.Available || p.Rate[k] <= 0 || base.Rate[k] <= 0 {
			out = append(out, e)
			continue
		}
		ch, y := 0., 0.
		for _, r := range ix.CountHistory(pid, s, before) {
			ch += r.Chances
			y += r.Success
		}
		if priors[k] > 0 && priors[k] < 1 {
			strength := 30.
			if s == data.Threes {
				strength = 50
			}
			a, b := y+strength*priors[k], ch-y+strength*(1-priors[k])
			c.Conversion = a / (a + b)
			c.ConversionVariance = a * b / ((a + b) * (a + b) * (a + b + 1))
		}
		target := c.ChanceRate * c.Conversion * live.Rate[k] / base.Rate[k]
		weight := .4 * float64(c.Games) / float64(c.Games+5)
		factor := clamp(1+weight*(target/p.Rate[k]-1), .85, 1.15)
		p.Rate[k] *= factor
		mu, v := c.Moments(30)
		if mu > 0 {
			alpha := math.Max(0, (v-mu)/(mu*mu))
			p.Alpha[k] = (1-weight)*p.Alpha[k] + weight*alpha
		}
		e.Available = true
		e.ChanceRate = c.ChanceRate
		e.Conversion = c.Conversion
		e.ExpectedChances = p.Minutes * c.ChanceRate
		e.RateFactor = factor
		e.Reason = "Earlier volume × shrunk conversion, inherited V2 context retained; count-distribution moment approximation."
		out = append(out, e)
	}
	return p, out
}

var lineupNames = []string{"own_scoring", "own_rebounding", "own_creation", "own_three_volume", "opponent_scoring", "opponent_rebounding", "opponent_creation", "opponent_three_volume", "opponent_blocks", "own_coverage", "opponent_coverage"}

// Lineup features measure changes in projected composition, including the
// incoming players. Blocks/rebounds are proxies, never direct defense bonuses.
func lineupFeatures(hist map[int][]data.PlayerGame, r replay.Record) ([]float64, bool) {
	x := make([]float64, len(lineupNames))
	if r.Rotation == nil {
		return x, false
	}
	known := false
	for side, replacements := range [][]rotation.Replacement{r.Rotation.OwnReplacements, r.Rotation.OpponentReplacements} {
		total, covered := 0., 0.
		for _, v := range replacements {
			delta := v.Projected - v.Baseline
			if math.Abs(delta) < .01 {
				continue
			}
			total += math.Abs(delta)
			sum := [5]float64{}
			mins := 0.
			n := 0
			for i := len(hist[v.PlayerID]) - 1; i >= 0 && n < 20; i-- {
				g := hist[v.PlayerID][i]
				if g.Date >= r.Date || g.Minutes <= 0 || !g.ShootingComplete || data.DayNumber(r.Date)-data.DayNumber(g.Date) > 180 {
					continue
				}
				mins += g.Minutes
				n++
				sum[0] += g.Pts
				sum[1] += g.Reb
				sum[2] += g.Ast
				sum[3] += g.Fg3a
				sum[4] += g.Blk
			}
			if n < 5 || mins < 60 {
				continue
			}
			covered += math.Abs(delta)
			for k := 0; k < 4; k++ {
				scale := 20.
				if k > 0 {
					scale = 10
				}
				x[side*4+k] += delta * sum[k] / mins / scale
			}
			if side == 1 {
				x[8] += delta * sum[4] / mins / 5
			}
		}
		if total > 0 {
			x[9+side] = covered / total
			known = known || covered > 0
		}
	}
	for i := range x {
		x[i] = clamp(x[i], -2, 2)
	}
	return x, known
}

type LineupTraining struct {
	Key, Date    string
	X            []float64
	Minutes      float64
	Rate, Actual [data.NStats]float64
	Known        [data.NStats]bool
}
type LineupFit struct {
	N     int
	Rates [data.NStats]*glm.Model
	StatN [data.NStats]int
}

func fitLineups(rows []LineupTraining, before string) LineupFit {
	out := LineupFit{}
	seen := map[string]bool{}
	var xs [data.NStats][][]float64
	var ys, offset [data.NStats][]float64
	days := [data.NStats]map[string]bool{}
	for k := range days {
		days[k] = map[string]bool{}
	}
	for _, r := range rows {
		if r.Date >= before || seen[r.Key] || r.Key == "" || len(r.X) != len(lineupNames) || r.Minutes <= 0 {
			continue
		}
		valid := true
		for _, v := range r.X {
			valid = valid && finite(v)
		}
		if !valid {
			continue
		}
		seen[r.Key] = true
		out.N++
		for k := range xs {
			if !r.Known[k] || r.Rate[k] <= 0 || !finite(r.Actual[k]) || r.Actual[k] < 0 {
				continue
			}
			xs[k] = append(xs[k], r.X)
			ys[k] = append(ys[k], r.Actual[k])
			offset[k] = append(offset[k], math.Log(r.Minutes*r.Rate[k]))
			days[k][r.Date] = true
		}
	}
	for k := range xs {
		out.StatN[k] = len(xs[k])
		if len(xs[k]) >= 100 && len(days[k]) >= 10 {
			out.Rates[k], _ = glm.Fit(xs[k], ys[k], offset[k], lineupNames, 400)
		}
	}
	return out
}
func (m LineupFit) apply(p predictor.Pred, x []float64) (predictor.Pred, bool) {
	active := false
	for k, f := range m.Rates {
		if f != nil && len(x) == len(lineupNames) {
			p.Rate[k] *= math.Exp(clamp(f.LogRate(x)*float64(m.StatN[k])/float64(m.StatN[k]+200), -.08, .08))
			active = true
		}
	}
	return p, active
}

func validUpgrade(u *Upgrade) bool {
	if u == nil {
		return true
	}
	if u.Revision != Revision || len(u.LineupFeatures) != len(lineupNames) || u.LineupN < 0 {
		return false
	}
	for _, x := range u.LineupFeatures {
		if !finite(x) {
			return false
		}
	}
	for _, x := range u.LineupBaseRate {
		if !finite(x) || x < 0 {
			return false
		}
	}
	w := u.Workload
	for _, x := range []float64{w.BlowoutProbability, w.CompetitiveMinutes, w.BlowoutMinutes, w.MeanShift, w.Low, w.High} {
		if !finite(x) {
			return false
		}
	}
	if w.BlowoutProbability < 0 || w.BlowoutProbability > 1 || math.Abs(w.MeanShift) > 1.50000001 || w.Low < 0 || w.High > 48 || w.Low > w.High {
		return false
	}
	seen := map[string]bool{}
	for _, e := range u.Opportunities {
		if seen[e.Stat] || (e.Stat != "rebounds" && e.Stat != "assists" && e.Stat != "threes") {
			return false
		}
		seen[e.Stat] = true
		if !e.Available {
			continue
		}
		for _, x := range []float64{e.ChanceRate, e.Conversion, e.ExpectedChances, e.RateFactor} {
			if !finite(x) {
				return false
			}
		}
		if e.Games < 5 || e.ChanceRate < 0 || e.Conversion < 0 || e.Conversion > 1 || e.ExpectedChances < 0 || e.RateFactor < .85-1e-8 || e.RateFactor > 1.15+1e-8 {
			return false
		}
	}
	return len(seen) == 3
}
