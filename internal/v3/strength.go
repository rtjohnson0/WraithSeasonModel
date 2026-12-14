package v3

import (
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/gameboard"
	"propsmodel/internal/gamepace"
	"sort"
	"time"
)

type ratingRow struct {
	g gamepace.Game
	w float64
}

func eligibleRatingGames(actual map[int]gamepace.Game, date string, at time.Time) []ratingRow {
	out := []ratingRow{}
	for _, g := range actual {
		age := data.DayNumber(date) - data.DayNumber(g.Date)
		if g.Date >= date || age <= 0 || age > 180 || !actualGameAvailable(g, at) || g.Pace <= 0 || !finite(g.HomeEff) || !finite(g.AwayEff) {
			continue
		}
		out = append(out, ratingRow{g, math.Exp(-math.Ln2 * float64(age) / 35)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].g.Date != out[j].g.Date {
			return out[i].g.Date < out[j].g.Date
		}
		return out[i].g.ID < out[j].g.ID
	})
	return out
}

// Opponent-adjusted offensive/defensive PPP ratings are fitted together with
// league-neutral ridge priors. Raw efficiencies are retained to show schedule
// differences; current absences remain in the inherited lineup adjustment.
func strengthFor(actual map[int]gamepace.Game, date string, at time.Time, home, away int, pace float64) gameboard.StrengthEvidence {
	out := gameboard.StrengthEvidence{Reason: "Need earlier possession-complete team games and a known pace"}
	rows := eligibleRatingGames(actual, date, at)
	out.Games = len(rows)
	if len(rows) < 80 || pace <= 0 {
		return out
	}
	league, weight, homeDiff := 0., 0., 0.
	rawOff, rawDef, cnt := map[int]float64{}, map[int]float64{}, map[int]int{}
	ids := map[int]bool{}
	for _, r := range rows {
		g, w := r.g, r.w
		league += (g.HomeEff + g.AwayEff) * w / 2
		weight += w
		homeDiff += (g.HomeEff - g.AwayEff) * w / 2
		ids[g.Home] = true
		ids[g.Away] = true
		rawOff[g.Home] += g.HomeEff
		rawOff[g.Away] += g.AwayEff
		rawDef[g.Home] += g.AwayEff
		rawDef[g.Away] += g.HomeEff
		cnt[g.Home]++
		cnt[g.Away]++
		if g.Date > out.Through {
			out.Through = g.Date
		}
	}
	if cnt[home] < 8 || cnt[away] < 8 || weight <= 0 {
		return out
	}
	league /= weight
	ha := homeDiff / (weight + 100)
	off, def := map[int]float64{}, map[int]float64{}
	for it := 0; it < 40; it++ {
		so, sd, weights := map[int]float64{}, map[int]float64{}, map[int]float64{}
		for _, r := range rows {
			g, w := r.g, r.w
			so[g.Home] += w * (g.HomeEff - league - ha - def[g.Away])
			so[g.Away] += w * (g.AwayEff - league + ha - def[g.Home])
			sd[g.Home] += w * (g.AwayEff - league + ha - off[g.Away])
			sd[g.Away] += w * (g.HomeEff - league - ha - off[g.Home])
			weights[g.Home] += w
			weights[g.Away] += w
		}
		for id := range ids {
			off[id] = clamp(so[id]/(weights[id]+12), -.15, .15)
			def[id] = clamp(sd[id]/(weights[id]+12), -.15, .15)
		}
	}
	profile := func(id int) gameboard.TeamRating {
		schedule, total := 0., 0.
		for _, r := range rows {
			if r.g.Home == id {
				schedule += r.w * def[r.g.Away]
				total += r.w
			} else if r.g.Away == id {
				schedule += r.w * def[r.g.Home]
				total += r.w
			}
		}
		if total > 0 {
			schedule /= total
		}
		return gameboard.TeamRating{Team: id, Games: cnt[id], AdjustedOffense: 100 * (league + off[id]), AdjustedDefense: 100 * (league + def[id]), RawOffense: 100 * rawOff[id] / float64(cnt[id]), RawDefense: 100 * rawDef[id] / float64(cnt[id]), ScheduleDefense: 100 * schedule}
	}
	out.Available = true
	out.Home = profile(home)
	out.Away = profile(away)
	out.Pace = pace
	out.RatingMargin = pace * (2*ha + off[home] - off[away] + def[away] - def[home])
	out.Reason = "Recency-weighted, opponent-adjusted offense/defense with league priors; lineup effects remain separate. Rating contribution is bounded and requires earlier exact-spread validation."
	return out
}
func marginBandNext(margin, pace float64) string {
	b := "close"
	if math.Abs(margin) > 3.5 {
		b = "medium"
	}
	if math.Abs(margin) > 7.5 {
		b = "large"
	}
	if pace >= 102 {
		b += " / fast"
	} else {
		b += " / standard"
	}
	return b
}
func conditionalMargin(rows []gameboard.Result, date string, at time.Time, margin, pace, pooled float64) gameboard.MarginEvidence {
	out := gameboard.MarginEvidence{Band: marginBandNext(margin, pace), PooledSigma: pooled, CandidateSigma: pooled, Reason: "Pooled earlier forecast-error scale retained; conditional coverage limited"}
	seen := map[int]bool{}
	days := map[string]bool{}
	ss := 100 * pooled * pooled
	for _, r := range rows {
		c := r.Context
		if c == nil || r.Date >= date || seen[r.GameID] || !verifiedGameResult(r, at) || marginBandNext(c.Forecast.Margin, c.Forecast.Pace) != out.Band {
			continue
		}
		seen[r.GameID] = true
		err := float64(r.HomeScore-r.AwayScore) - c.Forecast.Margin
		ss += err * err
		out.Games++
		days[r.Date] = true
	}
	out.Dates = len(days)
	if out.Games >= 40 && out.Dates >= 10 {
		out.Active = true
		out.CandidateSigma = clamp(math.Sqrt(ss/float64(100+out.Games)), 11, 22)
		out.Reason = "Earlier out-of-sample margin errors for this margin-size/pace band, shrunk toward the pooled error scale"
	}
	return out
}
func nextGameProposal(m GameFit, g gameboard.Game, rows []gameboard.Result, actual map[int]gamepace.Game, date string, at time.Time) *gameboard.ForecastEvidence {
	f := m.Evidence(g)
	pace := 0.
	if g.PaceContext != nil {
		pace = g.PaceContext.Forecast.Pace
	}
	strength := strengthFor(actual, date, at, g.HomeID, g.AwayID, pace)
	strength.ProposedMargin = f.Margin
	if strength.Available {
		strength.ProposedMargin = f.Margin + clamp(.25*(strength.RatingMargin-f.Margin), -2, 2)
	}
	f.Strength = &strength
	spread := conditionalMargin(rows, date, at, f.Margin, pace, f.MarginSigma)
	f.MarginModel = &spread
	f.Margin = strength.ProposedMargin
	f.MarginSigma = spread.CandidateSigma
	return f
}
func studyNextSpreads(rows []gameboard.Result, actual map[int]gamepace.Game, at time.Time) gameboard.CoverEvidence {
	out := gameboard.CoverEvidence{Reason: "Collecting exact-line, later-date spread comparisons; no MAE-only promotion"}
	ordered := append([]gameboard.Result(nil), rows...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].At < ordered[j].At })
	seen := map[string]bool{}
	dates := map[string]bool{}
	fits := map[string]GameFit{}
	for _, r := range ordered {
		if r.Market != "spread" || r.Context == nil || !verifiedGameResult(r, at) || (r.Result != "WIN" && r.Result != "LOSS") {
			continue
		}
		key := r.Date + "/" + time.Unix(int64(r.GameID), 0).UTC().Format(time.RFC3339)
		if seen[key] {
			continue
		}
		seen[key] = true
		capt, err := time.Parse(time.RFC3339Nano, r.At)
		if err != nil {
			continue
		}
		m, ok := fits[r.Date]
		if !ok {
			m = FitScoreModels(rows, actual, r.Date, capt)
			fits[r.Date] = m
		}
		if m.Margin == nil {
			continue
		}
		g := gameboard.Game{ID: r.GameID, HomeID: r.HomeID, AwayID: r.AwayID, Margin: r.Context.Forecast.Margin, Total: r.Context.Forecast.Total, PaceContext: r.Context}
		f := nextGameProposal(m, g, rows, actual, r.Date, capt)
		p, _ := f.FirstSideProbability("spread", r.Line)
		if r.Side == r.Away {
			p = 1 - p
		}
		if !finite(p) || p <= 0 || p >= 1 {
			continue
		}
		y := 0.
		if r.Result == "WIN" {
			y = 1
		}
		loss := func(p float64) float64 {
			return -y*math.Log(clamp(p, .001, .999)) - (1-y)*math.Log1p(-clamp(p, .001, .999))
		}
		out.N++
		dates[r.Date] = true
		out.BaselineLoss += loss(r.Prob)
		out.CandidateLoss += loss(p)
		out.BaselineBrier += (r.Prob - y) * (r.Prob - y)
		out.CandidateBrier += (p - y) * (p - y)
		if r.Date > out.Through {
			out.Through = r.Date
		}
	}
	out.Dates = len(dates)
	if out.N > 0 {
		n := float64(out.N)
		out.BaselineLoss /= n
		out.CandidateLoss /= n
		out.BaselineBrier /= n
		out.CandidateBrier /= n
	}
	out.Ready = out.N >= 30 && out.Dates >= 7 && out.CandidateLoss < out.BaselineLoss && out.CandidateBrier < out.BaselineBrier
	if out.Ready {
		out.Reason = "Candidate improved conditional cover log loss and Brier on at least 30 later-date exact-spread questions across seven dates"
	}
	return out
}
