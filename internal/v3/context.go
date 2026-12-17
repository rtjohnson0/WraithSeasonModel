package v3

import (
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/feat"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"sort"
	"strings"
)

type Context struct {
	Features        []float64                           `json:"features"`
	Role            string                              `json:"role"`
	MatchupGames    int                                 `json:"matchupGames"`
	MatchupResidual [data.NStats]float64                `json:"matchupResidual"`
	Counts          [data.NStats]opportunity.CountModel `json:"counts"`
}

func role(pos string) string {
	p := strings.ToUpper(strings.TrimSpace(pos))
	if strings.Contains(p, "C") {
		return "center"
	}
	if strings.Contains(p, "G") {
		return "guard"
	}
	if strings.Contains(p, "F") {
		return "forward"
	}
	return "unknown"
}

// Matchup uses the last ten distinct opponent games, not ten sportsbook lines.
// Each opposing role player's production is compared to his own earlier rate.
// This is a frozen feature for a fitted residual model, never a free bonus.
func matchup(hist map[int][]data.PlayerGame, r replay.Record) ([data.NStats]float64, int) {
	var out [data.NStats]float64
	g := r.Row.G
	opp := g.HomeTeamID
	if opp == g.TeamID {
		opp = g.VisitorTeamID
	}
	wanted := role(g.Pos)
	if wanted == "unknown" || opp <= 0 {
		return out, 0
	}
	type agg struct {
		date string
		sum  [data.NStats]float64
		n    int
	}
	games := map[int]*agg{}
	for _, rows := range hist {
		for i, h := range rows {
			if h.Date >= r.Date || data.DayNumber(r.Date)-data.DayNumber(h.Date) > 60 || h.TeamID == opp || (h.HomeTeamID != opp && h.VisitorTeamID != opp) || role(h.Pos) != wanted || h.Minutes < 12 {
				continue
			}
			var rate [data.NStats]float64
			mins := 0.
			n := 0
			for j := i - 1; j >= 0 && n < 10; j-- {
				p := rows[j]
				if p.Date >= h.Date || p.Minutes <= 0 || data.DayNumber(h.Date)-data.DayNumber(p.Date) > 120 {
					continue
				}
				mins += p.Minutes
				for k, s := range data.Stats {
					rate[k] += p.Value(s)
				}
				n++
			}
			if n < 5 || mins < 60 {
				continue
			}
			a := games[h.GameID]
			if a == nil {
				a = &agg{date: h.Date}
				games[h.GameID] = a
			}
			a.n++
			for k, s := range data.Stats {
				expected := rate[k] / mins * h.Minutes
				a.sum[k] += clamp(math.Log((h.Value(s)+.5)/(expected+.5)), -.7, .7)
			}
		}
	}
	ids := []int{}
	for id := range games {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		if games[ids[i]].date != games[ids[j]].date {
			return games[ids[i]].date > games[ids[j]].date
		}
		return ids[i] < ids[j]
	})
	if len(ids) > 10 {
		ids = ids[:10]
	}
	if len(ids) < 5 {
		return out, len(ids)
	}
	for _, id := range ids {
		a := games[id]
		for k := range out {
			out[k] += a.sum[k] / float64(a.n)
		}
	}
	for k := range out {
		out[k] /= float64(len(ids) + 20)
	}
	return out, len(ids)
}
func features(r replay.Record, p predictor.Pred, c Context) []float64 {
	x := make([]float64, len(FeatureNames))
	x[0] = p.Minutes / 36
	if a := r.Rotation; a != nil {
		x[1] = clamp(a.AllocationMinutes-a.BaselineMinutes, -12, 12) / 12
		for _, v := range a.OwnReplacements {
			d := math.Max(0, v.Baseline-v.Projected) / 120
			x[2] += d
			switch role(v.Position) {
			case "guard":
				x[18] += d
			case "forward":
				x[19] += d
			case "center":
				x[20] += d
			}
		}
		for _, v := range a.OpponentReplacements {
			d := math.Max(0, v.Baseline-v.Projected) / 120
			x[3] += d
			switch role(v.Position) {
			case "guard":
				x[21] += d
			case "forward":
				x[22] += d
			case "center":
				x[23] += d
			}
			if role(v.Position) == "center" {
				x[4] += d
			}
		}
	}
	if r.Rotation != nil && r.Rotation.GameContext != nil && finite(r.Rotation.GameContext.Spread) {
		x[5] = clamp(math.Abs(r.Rotation.GameContext.Spread), 0, 25) / 15
		x[6] = 1
	}
	for name, idx := range map[string]int{"b2b": 7, "returning": 8} {
		j, _ := feat.FeatureIndex(name, data.Points)
		if j >= 0 && j < len(r.Row.X) && r.Row.X[j] != nil && *r.Row.X[j] > 0 {
			x[idx] = 1
		}
	}
	if r.Rotation != nil && strings.Contains(strings.ToLower(r.Rotation.OwnStatus), "questionable") {
		x[9] = 1
	}
	if a := r.AuditContext; a != nil {
		if a.Spread != nil && finite(*a.Spread) {
			x[5] = clamp(math.Abs(*a.Spread), 0, 25) / 15
			x[6] = 1
		}
		if a.B2B {
			x[7] = 1
		}
		if a.Returning {
			x[8] = 1
		}
		if a.Questionable > 0 || a.Doubtful > 0 {
			x[9] = 1
		}
	}
	for k := 0; k < data.NStats; k++ {
		x[10+k] = c.MatchupResidual[k]
		if c.Counts[k].Available && p.Rate[k] > 0 {
			x[14+k] = clamp(math.Log(math.Max(.001, c.Counts[k].ChanceRate*c.Counts[k].Conversion)/p.Rate[k]), -.7, .7)
		}
	}
	return x
}

// Opportunity replaces a bounded share of the underlying rate. It retains V2's
// existing lineup/matchup scale rather than applying its absence effects twice.
func opportunityPrediction(p, base, live predictor.Pred, counts [data.NStats]opportunity.CountModel) predictor.Pred {
	for k, c := range counts {
		if !c.Available || base.Rate[k] <= 0 || p.Rate[k] <= 0 {
			continue
		}
		target := c.ChanceRate * c.Conversion * live.Rate[k] / base.Rate[k]
		p.Rate[k] *= clamp(1+.25*(target/p.Rate[k]-1), .85, 1.15)
		mu, v := c.Moments(30)
		if mu > 0 {
			alpha := math.Max(0, (v-mu)/(mu*mu))
			p.Alpha[k] = .75*p.Alpha[k] + .25*alpha
		}
	}
	return p
}
