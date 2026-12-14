package v3

import (
	"fmt"
	"math"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/gameboard"
	"propsmodel/internal/gamepace"
	"propsmodel/internal/glm"
	"sort"
	"time"
)

const GameRevision = "v3-games-scores-v3"

var gameNames = []string{"margin", "total", "pace", "home_efficiency", "away_efficiency", "home_rest", "away_rest", "lineup_delta_margin", "lineup_delta_total"}

func gameX(c *gamepace.Context) []float64 {
	f := c.Forecast
	x := []float64{f.Margin / 15, f.Total / 220, f.Pace / 100, f.HomeEff, f.AwayEff, 0, 0, 0, 0}
	if len(c.Used.X) >= 8 {
		x[5] = c.Used.X[6] / 7
		x[6] = c.Used.X[7] / 7
	}
	if c.Model != nil && len(c.Baseline.X) == len(gamepace.Names) {
		b := c.Model.Predict(c.Baseline.X)
		x[7] = (f.Margin - b.Margin) / 6
		x[8] = (f.Total - b.Total) / 6
	}
	return x
}

type GameFit struct {
	Guarded                               bool
	MarginAllowed, TotalAllowed           bool
	EvaluationGames, EvaluationDates      int
	N, Days                               int
	Through                               string
	Margin, Total, Pace, HomeEff, AwayEff *glm.Linear
	PaceN                                 int
	MarginSigma, TotalSigma               float64
}

// FitScoreModels learns from frozen V2 forecasts and earlier verified finals.
// Duplicate books/markets count once per game. Point-target residuals are kept
// apart from opportunity/possession targets; no current lineup is backfilled.
func FitScoreModels(rows []gameboard.Result, actual map[int]gamepace.Game, date string, at time.Time) GameFit {
	m := GameFit{MarginSigma: 13, TotalSigma: 18}
	ordered := append([]gameboard.Result(nil), rows...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].At != ordered[j].At {
			return ordered[i].At < ordered[j].At
		}
		return ordered[i].Market < ordered[j].Market
	})
	seen := map[int]bool{}
	days := map[string]bool{}
	pdays := map[string]bool{}
	var xs, px [][]float64
	var ym, yt, yp, yh, ya []float64
	ssm, sst := 200*13.*13, 200*18.*18
	for _, r := range ordered {
		stamp, e := time.Parse(time.RFC3339Nano, r.SourceAt)
		c := r.Context
		if r.Policy != gamepace.Policy || r.Date >= date || data.DayNumber(date)-data.DayNumber(r.Date) > 180 || e != nil || !stamp.Before(at) || !verifiedGameResult(r, at) || c == nil || c.Date != r.Date || seen[r.GameID] || (r.Result != "WIN" && r.Result != "LOSS" && r.Result != "PUSH") {
			continue
		}
		ca, ce := time.Parse(time.RFC3339Nano, c.AsOf)
		capt, _ := time.Parse(time.RFC3339Nano, r.At)
		if ce != nil || ca.After(capt) {
			continue
		}
		x := gameX(c)
		valid := c.Forecast.Total > 0
		for _, v := range x {
			valid = valid && finite(v)
		}
		if !valid {
			continue
		}
		seen[r.GameID] = true
		days[r.Date] = true
		if r.Date > m.Through {
			m.Through = r.Date
		}
		dm := float64(r.HomeScore-r.AwayScore) - c.Forecast.Margin
		dt := float64(r.HomeScore+r.AwayScore) - c.Forecast.Total
		xs = append(xs, x)
		ym = append(ym, clamp(dm, -35, 35))
		yt = append(yt, clamp(dt, -45, 45))
		ssm += dm * dm
		sst += dt * dt
		if a, ok := actual[r.GameID]; ok && actualGameAvailable(a, at) && a.Date == r.Date && a.Home == r.HomeID && a.Away == r.AwayID && a.HomeScore == float64(r.HomeScore) && a.AwayScore == float64(r.AwayScore) {
			px = append(px, x)
			yp = append(yp, clamp(a.Pace-c.Forecast.Pace, -12, 12))
			yh = append(yh, clamp(a.HomeEff-c.Forecast.HomeEff, -.25, .25))
			ya = append(ya, clamp(a.AwayEff-c.Forecast.AwayEff, -.25, .25))
			pdays[r.Date] = true
		}
	}
	m.N = len(xs)
	m.Days = len(days)
	m.PaceN = len(px)
	m.MarginSigma = clamp(math.Sqrt(ssm/float64(200+m.N)), 11, 22)
	m.TotalSigma = clamp(math.Sqrt(sst/float64(200+m.N)), 15, 30)
	if m.N >= 80 && m.Days >= 14 {
		m.Margin, _ = glm.FitLinear(xs, ym, gameNames, 300)
		m.Total, _ = glm.FitLinear(xs, yt, gameNames, 300)
	}
	if len(px) >= 80 && len(pdays) >= 14 {
		m.Pace, _ = glm.FitLinear(px, yp, gameNames, 300)
		m.HomeEff, _ = glm.FitLinear(px, yh, gameNames, 300)
		m.AwayEff, _ = glm.FitLinear(px, ya, gameNames, 300)
	}
	return m
}
func (m GameFit) Evidence(g gameboard.Game) *gameboard.ForecastEvidence {
	f := &gameboard.ForecastEvidence{Revision: GameRevision, Through: m.Through, Games: m.N, Dates: m.Days, Margin: g.Margin, Total: g.Total, BaseMargin: g.Margin, BaseTotal: g.Total, MarginSigma: m.MarginSigma, TotalSigma: m.TotalSigma, PaceGames: m.PaceN}
	f.EvaluationGames = m.EvaluationGames
	f.EvaluationDates = m.EvaluationDates
	c := g.PaceContext
	if c == nil {
		return f
	}
	x := gameX(c)
	f.Pace = c.Forecast.Pace
	f.HomeEfficiency = c.Forecast.HomeEff
	f.AwayEfficiency = c.Forecast.AwayEff
	if m.Margin != nil && m.Total != nil {
		w := float64(m.N) / float64(m.N+100)
		if !m.Guarded || m.MarginAllowed {
			f.Margin += clamp(m.Margin.Predict(x)*w, -3, 3)
			f.MarginActive = true
		}
		if !m.Guarded || m.TotalAllowed {
			f.Total += clamp(m.Total.Predict(x)*w, -5, 5)
			f.TotalActive = true
		}
		f.Active = f.MarginActive || f.TotalActive
	}
	if m.Pace != nil && m.HomeEff != nil && m.AwayEff != nil && (!m.Guarded || m.TotalAllowed) {
		w := float64(m.PaceN) / float64(m.PaceN+100)
		f.Pace += clamp(m.Pace.Predict(x)*w, -2, 2)
		f.HomeEfficiency += clamp(m.HomeEff.Predict(x)*w, -.03, .03)
		f.AwayEfficiency += clamp(m.AwayEff.Predict(x)*w, -.03, .03)
		componentTotal := g.Total + f.Pace*(f.HomeEfficiency+f.AwayEfficiency) - c.Forecast.Pace*(c.Forecast.HomeEff+c.Forecast.AwayEff)
		f.Total = g.Total + clamp(.5*(componentTotal-g.Total)+.5*(f.Total-g.Total), -6, 6)
		f.PaceActive = true
	}
	return f
}
func gameActuals(dir, date string, at time.Time) (map[int]gamepace.Game, error) {
	files, _ := filepath.Glob(filepath.Join(dir, "stats_*.jsonl"))
	if len(files) == 0 {
		return map[int]gamepace.Game{}, nil
	}
	rows, e := data.LoadStatsResearchDir(dir)
	if e != nil {
		return nil, e
	}
	keep := rows[:0]
	for _, g := range rows {
		stamp, err := time.Parse(time.RFC3339Nano, g.SourceFetchedAt)
		if err == nil && stamp.Before(at) && g.Date < date && data.DayNumber(date)-data.DayNumber(g.Date) <= 180 && g.AnalyticsReady {
			keep = append(keep, g)
		}
	}
	games, _ := gamepace.Build(keep)
	out := map[int]gamepace.Game{}
	for _, g := range games {
		out[g.ID] = g
	}
	return out, nil
}
func fitNewGameCalibration(rows []gameboard.Result, market, date string, at time.Time) Calibration {
	selected := []gameboard.Result{}
	for _, r := range rows {
		if r.Policy != GamePolicy || r.ForecastModel == nil || r.ForecastModel.Revision != GameRevision || !verifiedGameResult(r, at) {
			continue
		}
		r.Policy = gamepace.Policy
		r.Prob = r.ModelProb
		selected = append(selected, r)
	}
	return FitGames(selected, market, date, at)
}
func gameLossReasons(r gameboard.Result) []string {
	if r.Result != "LOSS" {
		return nil
	}
	out := []string{}
	f := r.ForecastModel
	if f == nil {
		return []string{"legacy_score_forecast"}
	}
	actualM, actualT := float64(r.HomeScore-r.AwayScore), float64(r.HomeScore+r.AwayScore)
	if r.Market == "total" {
		if actualT > f.Total {
			out = append(out, "scoring_environment_underestimated")
		} else {
			out = append(out, "scoring_environment_overestimated")
		}
		if math.Abs(actualT-r.Line) <= 2 {
			out = append(out, "close_to_total")
		}
	} else {
		if math.Abs(actualM-f.Margin) > 10 {
			out = append(out, "large_margin_error")
		}
		if r.Market == "spread" && math.Abs(actualM+r.Line) <= 2 {
			out = append(out, "close_to_spread")
		}
	}
	if !f.Active {
		out = append(out, "score_correction_collecting_data")
	}
	if len(out) == 0 {
		out = append(out, fmt.Sprintf("%s_distribution_miss", r.Market))
	}
	return out
}

type GameStudy struct {
	Games         int     `json:"games"`
	Dates         int     `json:"dates"`
	BaseMarginMAE float64 `json:"baseMarginMAE"`
	V3MarginMAE   float64 `json:"v3MarginMAE"`
	BaseTotalMAE  float64 `json:"baseTotalMAE"`
	V3TotalMAE    float64 `json:"v3TotalMAE"`
	Note          string  `json:"note"`
}

func StudyScoreModels(rows []gameboard.Result, actual map[int]gamepace.Game, asOf time.Time) GameStudy {
	out := GameStudy{Note: "Walk-forward score error on earlier frozen V2 forecasts, only after score corrections have enough prior games/dates. No same-day fitting, probability calibration or betting-edge claim."}
	ordered := append([]gameboard.Result(nil), rows...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].At < ordered[j].At })
	seen := map[int]bool{}
	days := map[string]bool{}
	fits := map[string]GameFit{}
	for _, r := range ordered {
		if seen[r.GameID] || !verifiedGameResult(r, asOf) || r.Context == nil {
			continue
		}
		seen[r.GameID] = true
		at, e := time.Parse(time.RFC3339Nano, r.At)
		if e != nil {
			continue
		}
		m, exists := fits[r.Date]
		if !exists {
			m = FitScoreModels(rows, actual, r.Date, at)
			fits[r.Date] = m
		}
		if m.Margin == nil || m.Total == nil {
			continue
		}
		g := gameboard.Game{Margin: r.Context.Forecast.Margin, Total: r.Context.Forecast.Total, PaceContext: r.Context}
		f := m.Evidence(g)
		if !f.Valid(r.Date) {
			continue
		}
		out.Games++
		days[r.Date] = true
		am, atotal := float64(r.HomeScore-r.AwayScore), float64(r.HomeScore+r.AwayScore)
		out.BaseMarginMAE += math.Abs(am - g.Margin)
		out.V3MarginMAE += math.Abs(am - f.Margin)
		out.BaseTotalMAE += math.Abs(atotal - g.Total)
		out.V3TotalMAE += math.Abs(atotal - f.Total)
	}
	out.Dates = len(days)
	if out.Games > 0 {
		n := float64(out.Games)
		out.BaseMarginMAE /= n
		out.V3MarginMAE /= n
		out.BaseTotalMAE /= n
		out.V3TotalMAE /= n
	}
	return out
}

// GameActualsForReview is read-only and applies the same as-of provenance filter.
func GameActualsForReview(dir, date string, at time.Time) (map[int]gamepace.Game, error) {
	return gameActuals(dir, date, at)
}

func actualGameAvailable(g gamepace.Game, at time.Time) bool {
	if len(g.Players) < 10 {
		return false
	}
	for _, p := range g.Players {
		t, e := time.Parse(time.RFC3339Nano, p.SourceFetchedAt)
		if e != nil || !t.Before(at) || !p.SourceFinal || !p.AnalyticsReady || !p.BoxScoreComplete {
			return false
		}
	}
	return true
}

// GuardScoreModels uses only earlier walk-forward errors. A candidate can be
// built and measured without automatically replacing a better score forecast.
func GuardScoreModels(m GameFit, s GameStudy) GameFit {
	m.Guarded = true
	m.EvaluationGames = s.Games
	m.EvaluationDates = s.Dates
	covered := s.Games >= 30 && s.Dates >= 7
	m.MarginAllowed = covered && s.V3MarginMAE < s.BaseMarginMAE
	m.TotalAllowed = covered && s.V3TotalMAE < s.BaseTotalMAE
	return m
}
