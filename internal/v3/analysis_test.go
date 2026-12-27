package v3

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/feat"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"propsmodel/internal/v22shadow"
	"testing"
	"time"
)

func varied(t *testing.T, stat data.Stat) Forecast {
	f := fixture(t, stat, 25.5)
	p := f.Distributions["full"]
	for i := range p.MinNodes {
		p.MinNodes[i] = 20 + float64(i)*20/14
	}
	for name := range f.Variants {
		f.Distributions[name] = p
		f.Variants[name], _ = price(p, stat, f.Line, f.MarketOver, f.Blend, f.GameID, f.PlayerID)
	}
	f.ProjMean = statMean(p, stat)
	f.Side = "UNDER"
	f.Prob = 1 - f.Variants["full"]
	f.Context.Features[0] = 28. / 36
	return f
}
func TestMinutesSensitivityUsesExactFrozenLineAndSharedCombo(t *testing.T) {
	for _, stat := range []data.Stat{data.Points, data.PR, data.PRA} {
		f := varied(t, stat)
		before, _ := json.Marshal(f)
		a := AnalysisFor(f)
		after, _ := json.Marshal(f)
		if string(before) != string(after) {
			t.Fatal("analysis rewrote prediction")
		}
		if len(a.Components) != len(parts(stat)) || len(a.Scenarios) < 3 {
			t.Fatal(a)
		}
		var low, high, current *MinuteScenario
		for i := range a.Scenarios {
			r := &a.Scenarios[i]
			switch r.Name {
			case "Lower workload":
				low = r
			case "Higher workload":
				high = r
			case "V3 forecast":
				current = r
			}
		}
		if low == nil || high == nil || current == nil || low.Projection >= high.Projection || low.Probability < high.Probability || math.Abs(current.Probability-f.Prob) > 1e-8 || math.Abs(current.Projection-f.ProjMean) > 1e-8 {
			t.Fatal(stat, a)
		}
		sum := 0.
		for _, c := range a.Components {
			sum += c.PerMinute
		}
		if math.Abs(a.MinutesStatDelta-2*sum) > 1e-8 {
			t.Fatal("combo minutes delta used wrong stat rate", a)
		}
	}
}
func TestFrozenHistoryRefusesSameDayFutureAndWrongGame(t *testing.T) {
	f := fixture(t, data.Points, 17.5)
	f.Source = &SourceDetails{CapturedAt: f.LoggedAt, Recent: []RecentGame{{Date: "2026-12-09", GameID: 6, Value: 0, Minutes: 30}, {Date: f.Date, GameID: 8, Value: 99, Minutes: 40}, {Date: "2026-12-11", GameID: 9, Value: 99, Minutes: 40}, {Date: "2026-12-09", GameID: f.GameID, Value: 99, Minutes: 40}}}
	a := AnalysisFor(f)
	if !a.HistoryFrozen || len(a.Recent) != 1 || a.Recent[0].Value != 0 {
		t.Fatal(a)
	}
	f.Source.CapturedAt = "2026-12-10T19:00:00Z"
	a = AnalysisFor(f)
	if a.HistoryFrozen || a.Source != nil || len(a.Recent) > 0 {
		t.Fatal("later context attached to an earlier forecast", a)
	}
}
func TestSourceHistoryUsesTenDistinctEarlierComboGames(t *testing.T) {
	e := &Engine{Earlier: map[int][]data.PlayerGame{}, Names: map[int]string{2: "NYK"}, m: &predictor.Model{}}
	for i := 1; i <= 12; i++ {
		g := data.PlayerGame{PlayerID: 1, GameID: i, SourceFinal:true, BoxScoreComplete:true, AnalyticsReady:true, SourceFetchedAt:"2026-11-02T02:00:00Z", Date: "2026-11-01", Minutes: 30, Pts: 10, Reb: 5, Ast: 3, HomeTeamID: 1, VisitorTeamID: 2, TeamID: 1}
		late:=g
        late.SourceFetchedAt="2026-12-11T02:00:00Z"
        late.Pts=99
        e.Earlier[1] = append([]data.PlayerGame{g,g,late},e.Earlier[1]...)
	}
	r := replay.Record{Date: "2026-12-10", Row: replay.Row{G: data.PlayerGame{PlayerID: 1, GameID: 100}}, Stat: data.PR}
	d := e.sourceDetails(r, time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC))
	if len(d.Recent) != 10 || d.Recent[0].GameID != 3 || d.Recent[9].GameID != 12 {
		t.Fatal(d.Recent)
	}
	for _, g := range d.Recent {
		if g.Value != 15 || g.Opp != "NYK" {
			t.Fatal("combo recent value not summed", g)
		}
	}
}
func TestReplayContextRecoveryRequiresExactHashAndCheckpoint(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, rotation.EvidenceDirectory(rotation.GuardedPolicy))
	m := &predictor.Model{TrainedBefore: "2026-12-01"}
	id, e := replay.Checkpoint(base, m)
	if e != nil {
		t.Fatal(e)
	}
	r := replay.Record{ModelID: id, Date: "2026-12-10", At: "2026-12-10T17:59:00Z", Tip: "2026-12-10T23:00:00Z", Line: 17.5, Stat: data.Points, SelectionPolicy: rotation.GuardedPolicy, Rotation: &rotation.Context{Policy: rotation.GuardedPolicy, ConfirmedOut: []rotation.Status{{Player: "Saved teammate"}}}, Row: replay.Row{G: data.PlayerGame{Date: "2026-12-10", GameID: 7, PlayerID: 1}, X: make([]*float64, len(feat.CommonSpecs))}}
	for k := range r.Row.S {
		r.Row.S[k] = make([]*float64, len(feat.StatSpecs[k]))
	}
	f := fixture(t, data.Points, 17.5)
	f.SourceID = v22shadow.SourceID(r)
	f.ModelID = id
	if e = replay.Append(base, r.Date, []replay.Record{r}); e != nil {
		t.Fatal(e)
	}
	got := recoverSources(dir, []Forecast{f})
	if got[f.SourceID] == nil || got[f.SourceID].Lineup.ConfirmedOut[0].Player != "Saved teammate" {
		t.Fatal(got)
	}
	r.Rotation.ConfirmedOut[0].Player = "Later report"
	b, _ := json.Marshal(r)
	os.WriteFile(filepath.Join(base, "replay", "decisions_"+r.Date+".jsonl"), append(b, '\n'), 0600)
	if len(recoverSources(dir, []Forecast{f})) != 0 {
		t.Fatal("used another report for the player")
	}
}
