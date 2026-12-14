package v3

import (
	"fmt"
	"math"
	"propsmodel/internal/bets"
	"propsmodel/internal/eval"
	"propsmodel/internal/gameboard"
	"propsmodel/internal/gamepace"
	"sort"
	"time"
)

type Calibration struct {
	Through          string
	N, Days          int
	Intercept, Slope float64
	Active           bool
}

func logistic(x float64) float64 { return 1 / (1 + math.Exp(-x)) }
func logit(p float64) float64    { p = clamp(p, .000001, .999999); return math.Log(p / (1 - p)) }

// FitGames pools league-wide earlier verified game outcomes separately by
// market. It never infers old absences or borrows today's results for calibration.
func FitGames(rows []gameboard.Result, market, date string, at time.Time) Calibration {
	c := Calibration{Slope: 1}
	type obs struct{ x, y float64 }
	var obsRows []obs
	seen := map[string]bool{}
	days := map[string]bool{}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].At < rows[j].At })
	for _, r := range rows {
		stamp, e := time.Parse(time.RFC3339Nano, r.SourceAt)
		tip, et := time.Parse(time.RFC3339Nano, r.Tip)
		capt, ec := time.Parse(time.RFC3339Nano, r.At)
		k := fmt.Sprintf("%s/%d/%s", r.Date, r.GameID, r.Market)
		if r.Policy != gamepace.Policy || r.Market != market || r.Date >= date || e != nil || et != nil || ec != nil || !capt.Before(tip) || !stamp.Before(at) || seen[k] || (r.Result != "WIN" && r.Result != "LOSS") || r.Prob <= 0 || r.Prob >= 1 || !finite(r.Prob) {
			continue
		}
		seen[k] = true
		if r.Date > c.Through {
			c.Through = r.Date
		}
		days[r.Date] = true
		p, y := r.Prob, 0.
		if r.Result == "WIN" {
			y = 1
		}
		if r.Side == r.Away || r.Side == "Under" {
			p = 1 - p
			y = 1 - y
		}
		obsRows = append(obsRows, obs{logit(p), y})
	}
	c.N = len(obsRows)
	c.Days = len(days)
	if c.N < 80 || c.Days < 14 {
		return c
	}
	c.Active = true
	a, b := 0., 1.
	for it := 0; it < 30; it++ {
		ga, gb, haa, hab, hbb := 100*a, 100*(b-1), 100., 0., 100.
		for _, r := range obsRows {
			p := logistic(a + b*r.x)
			v := p * (1 - p)
			ga += p - r.y
			gb += (p - r.y) * r.x
			haa += v
			hab += v * r.x
			hbb += v * r.x * r.x
		}
		den := haa*hbb - hab*hab
		da, db := (hbb*ga-hab*gb)/den, (haa*gb-hab*ga)/den
		a -= da
		b -= db
		if math.Abs(da)+math.Abs(db) < 1e-9 {
			break
		}
	}
	c.Intercept = clamp(a, -.25, .25)
	c.Slope = clamp(b, .5, 1.25)
	return c
}
func CaptureGames(dir, date string, clock func() time.Time) error {
	now := clock().UTC()
	source, e := gameboard.LoadNamed(dir, date, "gamechallenger.json")
	if e != nil {
		return e
	}
	if source == nil || source.Policy != gamepace.Policy {
		return nil
	}
	capt, ec := time.Parse(time.RFC3339Nano, source.At)
	if ec != nil || capt.After(now) || now.Sub(capt) > 30*time.Minute {
		return fmt.Errorf("V2 game source stale")
	}
	rows, e := gameboard.LoadPolicyResults(dir, gamepace.Policy)
	if e != nil {
		return e
	}
	actuals, e := gameActuals(dir, date, now)
	if e != nil {
		return e
	}
	scoreFit := GuardScoreModels(FitScoreModels(rows, actuals, date, now), StudyScoreModels(rows, actuals, now))
	cover := studyNextSpreads(rows, actuals, now)
	scoreFit.MarginAllowed = scoreFit.MarginAllowed && cover.Ready
	ownResults, e := gameboard.LoadPolicyResults(dir, GamePolicy)
	if e != nil {
		return e
	}
	fits := map[string]Calibration{}
	for _, market := range []string{"moneyline", "spread", "total"} {
		fits[market] = fitNewGameCalibration(ownResults, market, date, now)
	}
	out := gameboard.Snapshot{Policy: GamePolicy, Date: date, At: now.UTC().Format(time.RFC3339Nano), Note: "V3 score revision v3: opponent-adjusted ratings, conditional margin errors and exact-spread validation; separate margin and total corrections, possession/efficiency residuals where covered, and earlier-error scales. Moneyline and spreads share the margin distribution. Independent probability calibration uses only this revision; identity until 80 verified games and 14 dates. All plays are paper or leans.", Z: map[string]float64{}}
	out.Calibration = map[string]gamepace.MarketFit{}
	for market, c := range fits {
		out.Calibration[market] = gamepace.MarketFit{N: c.N, Dates: c.Days, Through: c.Through, Ready: c.Active, Cal: eval.Cal{Intercept: c.Intercept, Slope: c.Slope}}
	}
	for _, g := range source.Games {
		tip, et := time.Parse(time.RFC3339Nano, g.Tip)
		if et != nil || !now.Before(tip) {
			continue
		}
		evidence := scoreFit.Evidence(g)
		candidateFit := scoreFit
		candidateFit.Guarded = false
		proposal := nextGameProposal(candidateFit, g, rows, actuals, date, now)
		evidence.Strength = proposal.Strength
		evidence.MarginModel = proposal.MarginModel
		evidence.CoverValidation = &cover
		if cover.Ready {
			evidence.Margin = proposal.Margin
			evidence.MarginActive = proposal.MarginActive
			evidence.Active = evidence.MarginActive || evidence.TotalActive
			if evidence.MarginModel != nil {
				evidence.MarginModel.Applied = evidence.MarginModel.Active
			}
			evidence.MarginSigma = proposal.MarginSigma
			if evidence.Strength != nil {
				evidence.Strength.Applied = evidence.Strength.Available
			}
		}
		if !evidence.Valid(date) {
			continue
		}
		g.ForecastModel = evidence
		quotes := []gameboard.Quote{}
		for _, q := range g.Quotes {
			at, ea := time.Parse(time.RFC3339Nano, q.QuoteAt)
			updated, eu := time.Parse(time.RFC3339Nano, q.SourceUpdatedAt)
			if ea != nil || eu != nil || at.After(now) || updated.After(now) || now.Sub(at) > 30*time.Minute || now.Sub(updated) > 6*time.Hour || q.BookCount < 3 || len(q.Sides) != 2 || q.Market == "" {
				continue
			}
			c, ok := fits[q.Market]
			if !ok {
				continue
			}
			if (q.Market == "total" && (q.Sides[0].Label != "Over" || q.Sides[1].Label != "Under")) || (q.Market != "total" && (q.Sides[0].Label != g.Home || q.Sides[1].Label != g.Away)) {
				continue
			}
			p, push := evidence.FirstSideProbability(q.Market, q.Line)
			modelP := p
			baseline := [2]float64{q.Sides[0].Conditional, q.Sides[1].Conditional}
			if !finite(p) || p <= 0 || p >= 1 {
				continue
			}
			if c.Active {
				p = logistic(c.Intercept + c.Slope*logit(p))
			}
			q.Sides = gameboard.Pair([2]string{q.Sides[0].Label, q.Sides[1].Label}, [2]int{q.Sides[0].Odds, q.Sides[1].Odds}, [2]float64{p * (1 - push), (1 - p) * (1 - push)}, push)
			for i := range q.Sides {
				q.Sides[i].Raw = baseline[i]
				q.Sides[i].Model = modelP
				if i == 1 {
					q.Sides[i].Model = 1 - modelP
				}
				q.Sides[i].Edge = q.Sides[i].Conditional - bets.Implied(q.Sides[i].Odds)
			}
			quotes = append(quotes, q)
		}
		g.Margin = evidence.Margin
		g.Total = evidence.Total
		g.HomeScore = (g.Total + g.Margin) / 2
		g.AwayScore = (g.Total - g.Margin) / 2
		g.TotalLow = g.Total - 1.28*evidence.TotalSigma
		g.TotalHigh = g.Total + 1.28*evidence.TotalSigma
		g.Quotes = quotes
		if len(quotes) > 0 {
			out.Games = append(out.Games, g)
		}
	}
	completed := clock().UTC()
	out.At = completed.Format(time.RFC3339Nano)
	ready := out.Games[:0]
	for _, g := range out.Games {
		tip, _ := time.Parse(time.RFC3339Nano, g.Tip)
		if !completed.Before(tip) {
			continue
		}
		qs := g.Quotes[:0]
		for _, q := range g.Quotes {
			at, _ := time.Parse(time.RFC3339Nano, q.QuoteAt)
			u, _ := time.Parse(time.RFC3339Nano, q.SourceUpdatedAt)
			if completed.Sub(at) <= 30*time.Minute && completed.Sub(u) <= 6*time.Hour {
				qs = append(qs, q)
			}
		}
		g.Quotes = qs
		if len(qs) > 0 {
			ready = append(ready, g)
		}
	}
	out.Games = ready
	if e = out.SaveNamed(dir, "v3_gameboard.json"); e != nil {
		return e
	}
	return gameboard.Log(dir, out, .55, .01)
}
