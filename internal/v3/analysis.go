package v3

import (
	"math"
	"propsmodel/internal/data"
	matchupctx "propsmodel/internal/matchup"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"sort"
	"time"
)

// SourceDetails is display evidence frozen with a new forecast. No retrospective
// injury reconstruction or new probability fit is needed to render a card.
type RecentGame struct {
	Date    string  `json:"date"`
	GameID  int     `json:"gameId,omitempty"`
	Opp     string  `json:"opp,omitempty"`
	Home    bool    `json:"home"`
	Value   float64 `json:"value"`
	Minutes float64 `json:"minutes"`
	Prior   bool    `json:"prior,omitempty"`
}
type LineupDetails struct {
	OwnStatus            string                 `json:"ownStatus,omitempty"`
	ConfirmedOut         []rotation.Status      `json:"confirmedOut,omitempty"`
	OwnReplacements      []rotation.Replacement `json:"ownReplacements,omitempty"`
	OpponentReplacements []rotation.Replacement `json:"opponentReplacements,omitempty"`
	Reason               string                 `json:"reason,omitempty"`
	AllocationApplied    bool                   `json:"allocationApplied"`
}
type SourceDetails struct {
	Strength        *TeamStrengthContext `json:"strength,omitempty"`
	CapturedAt      string               `json:"capturedAt"`
	OpponentHistory *OpponentHistory     `json:"opponentHistory,omitempty"`
	Recent          []RecentGame         `json:"recent,omitempty"`
	Matchup         *matchupctx.Prop     `json:"matchup,omitempty"`
	Lineup          *LineupDetails       `json:"lineup,omitempty"`
	ModelNotes      map[string]string    `json:"modelNotes,omitempty"`
}
type MinuteScenario struct {
	Name        string  `json:"name"`
	Minutes     float64 `json:"minutes"`
	Projection  float64 `json:"projection"`
	Probability float64 `json:"probability"`
}
type Component struct {
	Stat        string  `json:"stat"`
	Projection  float64 `json:"projection"`
	PerMinute   float64 `json:"perMinute"`
	V2PerMinute float64 `json:"v2PerMinute"`
}
type CardAnalysis struct {
	OpponentHistory  *OpponentHistory `json:"opponentHistory,omitempty"`
	Recent           []RecentGame     `json:"recent,omitempty"`
	HistoryFrozen    bool             `json:"historyFrozen"`
	Source           *SourceDetails   `json:"source,omitempty"`
	BaselineMinutes  float64          `json:"baselineMinutes"`
	LocationMinutes  float64          `json:"locationMinutes"`
	ProjectedMinutes float64          `json:"projectedMinutes"`
	MinutesStatDelta float64          `json:"minutesStatDelta"`
	Components       []Component      `json:"components"`
	Scenarios        []MinuteScenario `json:"scenarios"`
}

func parts(s data.Stat) []data.Stat {
	if s.IsCombo() {
		return s.Parts()
	}
	return []data.Stat{s}
}
func statMean(p predictor.Pred, s data.Stat) float64 {
	sum := 0.
	for _, part := range parts(s) {
		sum += p.Mean(part)
	}
	return sum
}
func (e *Engine) sourceDetails(r replay.Record, at time.Time) *SourceDetails {
	out := detailsFromRecord(r, e.m, at.UTC().Format(time.RFC3339Nano))
	if v, ok := teamStrengthContext(e.StrengthGames, r.Row.G.HomeTeamID, r.Row.G.VisitorTeamID, r.Date, at); ok {
		out.Strength = &v
	}
	rows := append([]data.PlayerGame(nil), e.Earlier[r.Row.G.PlayerID]...)
 sort.SliceStable(rows,func(i,j int)bool{
  if rows[i].Date!=rows[j].Date{return rows[i].Date<rows[j].Date}
  if rows[i].GameID!=rows[j].GameID{return rows[i].GameID<rows[j].GameID}
  return rows[i].SourceFetchedAt<rows[j].SourceFetchedAt
 })
	var hist []data.PlayerGame
	seen := map[int]bool{}
	for i := len(rows) - 1; i >= 0; i-- {
		g := rows[i]
		if g.PlayerID!=r.Row.G.PlayerID || g.GameID<=0 || data.DayNumber(g.Date)==0 || !finite(g.Minutes) {continue}
        if !at.IsZero(){
            t,err:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
            if err!=nil || !t.Before(at) || !g.SourceFinal || !g.BoxScoreComplete || !g.AnalyticsReady {continue}
        }
        valid:=true
        for _,stat:=range parts(r.Stat){if v:=g.Value(stat);!finite(v)||v<0{valid=false}}
        if !valid{continue}
        if g.Date < r.Date && g.GameID != r.Row.G.GameID && g.Minutes > 0 && !seen[g.GameID] {
			seen[g.GameID] = true
			hist = append(hist, g)
		}
	}
	if len(hist) > 10 {
		hist = hist[:10]
	}
	sort.Slice(hist, func(i, j int) bool {
		if hist[i].Date != hist[j].Date {
			return hist[i].Date < hist[j].Date
		}
		return hist[i].GameID < hist[j].GameID
	})
	for _, g := range hist {
		opp := g.HomeTeamID
		home := g.TeamID == g.HomeTeamID
		if home {
			opp = g.VisitorTeamID
		}
		out.Recent = append(out.Recent, RecentGame{Date: g.Date, GameID: g.GameID, Opp: e.Names[opp], Home: home, Value: g.Value(r.Stat), Minutes: g.Minutes, Prior: g.Season != data.SeasonOf(r.Date)})
	}
	opp := r.Row.G.HomeTeamID
	if opp == r.Row.G.TeamID {
		opp = r.Row.G.VisitorTeamID
	}
	out.OpponentHistory = OpponentHistoryFor(rows, r.Row.G.PlayerID, opp, e.Names[opp], r.Stat, r.Date, r.Row.G.GameID, at)
	if e.Matchups != nil {
		out.Matchup = e.Matchups.ForPlayer(r.Row.G.PlayerID, e.Names[opp])
	}
	return out
}

// AnalysisFor reprices the saved distribution at alternative workloads on the
// exact frozen quote. It changes neither the forecast nor its result/selection.
func AnalysisFor(f Forecast) *CardAnalysis {
	p, ok := f.Distributions["full"]
	if !ok {
		return nil
	}
	a := &CardAnalysis{Source: f.Source, LocationMinutes: f.LocationMinutes, ProjectedMinutes: p.Minutes, Scenarios: []MinuteScenario{}, Components: []Component{}}
	if len(f.Context.Features) > 0 {
		a.BaselineMinutes = f.Context.Features[0] * 36
	}
	if a.BaselineMinutes <= 0 {
		a.BaselineMinutes = p.Minutes
	}
	if s := f.Source; s != nil {
		stamp, es := time.Parse(time.RFC3339Nano, s.CapturedAt)
		at, ea := time.Parse(time.RFC3339Nano, f.LoggedAt)
		if es == nil && ea == nil && !stamp.After(at) {
			for _, g := range s.Recent {
				if g.Date < f.Date && g.GameID != f.GameID && finite(g.Value) && finite(g.Minutes) && g.Minutes > 0 {
					a.Recent = append(a.Recent, g)
				}
			}
			a.HistoryFrozen = len(a.Recent) > 0
			if h := s.OpponentHistory; h != nil && h.Frozen {
				a.OpponentHistory = &OpponentHistory{Opponent: h.Opponent, Games: []RecentGame{}, Frozen: true}
				for _, g := range h.Games {
					if g.Date < f.Date && g.GameID != f.GameID && finite(g.Value) && g.Value >= 0 && finite(g.Minutes) && g.Minutes > 0 {
						a.OpponentHistory.Games = append(a.OpponentHistory.Games, g)
					}
				}
			}
		} else {
			a.Source = nil
		}
	}
	rate := 0.
	for _, s := range parts(data.Stat(f.Stat)) {
		k := data.StatIndex(s)
		rate += p.Rate[k]
		a.Components = append(a.Components, Component{string(s), p.Mean(s), p.Rate[k], f.LiveRate[k]})
	}
	a.MinutesStatDelta = (p.Minutes - a.BaselineMinutes) * rate
	type node struct{ m, w float64 }
	nodes := []node{}
	for i, m := range p.MinNodes {
		nodes = append(nodes, node{m, p.NodeWeight(i)})
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].m < nodes[j].m })
	quant := func(q float64) float64 {
		sum := 0.
		for _, n := range nodes {
			sum += n.w
			if sum >= q {
				return n.m
			}
		}
		return p.Minutes
	}
	targets := []struct {
		name string
		m    float64
	}{{"Lower workload", quant(.1)}, {"V2 workload", a.BaselineMinutes}, {"V3 forecast", p.Minutes}, {"Higher workload", quant(.9)}}
	seen := map[int]bool{}
	for _, t := range targets {
		if !finite(t.m) || t.m <= 0 || t.m > 48 {
			continue
		}
		key := int(math.Round(t.m * 100))
		if seen[key] && t.name != "V3 forecast" {
			continue
		}
		if t.name != "V3 forecast" && math.Abs(t.m-p.Minutes) < .01 {
			continue
		}
		seen[key] = true
		trial := p.WithTargetMinutes(t.m)
		v, err := forecastPrice(f, trial)
		if err != nil || !finite(v) {
			continue
		}
		if f.Side == "UNDER" {
			v = 1 - v
		}
		a.Scenarios = append(a.Scenarios, MinuteScenario{t.name, trial.Minutes, statMean(trial, data.Stat(f.Stat)), v})
	}
	return a
}

func detailsFromRecord(r replay.Record, m *predictor.Model, at string) *SourceDetails {
	out := &SourceDetails{CapturedAt: at, ModelNotes: map[string]string{}}
	if a := r.Rotation; a != nil {
		out.Lineup = &LineupDetails{OwnStatus: a.OwnStatus, ConfirmedOut: append([]rotation.Status(nil), a.ConfirmedOut...), OwnReplacements: append([]rotation.Replacement(nil), a.OwnReplacements...), OpponentReplacements: append([]rotation.Replacement(nil), a.OpponentReplacements...), Reason: a.Reason, AllocationApplied: a.AllocationApplied}
	}
	if m != nil {
		for _, s := range parts(r.Stat) {
			out.ModelNotes[string(s)] = m.ExplainContext(r.Row.Features(), s)
		}
	}
	return out
}
