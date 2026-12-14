package v3

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/feat"
	"propsmodel/internal/gameboard"
	"propsmodel/internal/gamepace"
	"propsmodel/internal/glm"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/picklog"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, s data.Stat, line float64) Forecast {
	t.Helper()
	p := predictor.Pred{Minutes: 30, Rate: [4]float64{.6, .2, .15, .08}, Alpha: [4]float64{.05, .03, .03, .08}}
	for i := range p.MinNodes {
		p.MinNodes[i] = 30
	}
	f := Forecast{Entry: picklog.Entry{Date: "2026-12-10", LoggedAt: "2026-12-10T18:00:00Z", Tip: "2026-12-10T23:00:00Z", QuoteAt: "2026-12-10T17:59:00Z", SourceUpdatedAt: "2026-12-10T17:58:00Z", AuditVersion: 2, BookCount: 3, Period: "game", GameID: 7, PlayerID: 1, Player: "Test Player", Team: "BOS", Stat: string(s), Line: line, Book: "test", Odds: -110, Tier: "LEAN", ProjMin: 30}, Policy: Policy, SourceID: strings.Repeat("a", 64), ModelID: strings.Repeat("b", 64), FitBefore: "2026-12-10", MarketOver: .5, Blend: .5, LiveRate: p.Rate, LocationMinutes: 30, Context: Context{Features: make([]float64, len(FeatureNames))}, Variants: map[string]float64{}, Distributions: map[string]predictor.Pred{}}
	f.ProjMean = p.Mean(s)
	if s.IsCombo() {
		f.ProjMean = 0
		for _, part := range s.Parts() {
			f.ProjMean += p.Mean(part)
		}
	}
	for _, v := range []string{"minutes", "context", "opportunity", "full"} {
		f.Distributions[v] = p
		f.Variants[v], _ = price(p, s, line, .5, .5, 7, 1)
	}
	f.BaselineOver = f.Variants["full"]
	f.Prob = f.BaselineOver
	f.Side = "OVER"
	if f.Prob < .5 {
		f.Side = "UNDER"
		f.Prob = 1 - f.Prob
	}
	if !Valid(f) {
		t.Fatal("invalid fixture")
	}
	return f
}
func clone(f Forecast) Forecast {
	b, _ := json.Marshal(f)
	var out Forecast
	json.Unmarshal(b, &out)
	return out
}
func final(t *testing.T, dir string, wrongName bool) {
	t.Helper()
	name := "Test"
	if wrongName {
		name = "Different"
	}
	raw := fmt.Sprintf(`{"_stats_endpoint":"/nba/v1/stats","_stats_fetched_at":"2026-12-11T04:00:00Z","player":{"id":1,"first_name":%q,"last_name":"Player"},"team":{"id":1,"abbreviation":"BOS"},"game":{"id":7,"date":"2026-12-10","status":"Final","home_team_id":1,"visitor_team_id":2,"home_team_score":110,"visitor_team_score":100},"min":"32","pts":24,"reb":8,"ast":7,"fg3m":3,"blk":1,"fg3a":6,"fga":17,"fta":4}`, name)
	if e := os.WriteFile(filepath.Join(dir, "stats_2026.jsonl"), []byte(raw+"\n"), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestFrozenIntegrityAndTimeGuards(t *testing.T) {
	good := fixture(t, data.Points, 17.5)
	cases := map[string]func(*Forecast){"late": func(f *Forecast) { f.LoggedAt = f.Tip }, "stale": func(f *Forecast) { f.QuoteAt = "2026-12-10T16:00:00Z" }, "future price": func(f *Forecast) { f.SourceUpdatedAt = "2026-12-10T18:01:00Z" }, "probability": func(f *Forecast) { f.Variants["full"] += .01 }, "minutes": func(f *Forecast) { f.ProjMin++ }, "mean": func(f *Forecast) { f.ProjMean++ }, "checkpoint": func(f *Forecast) { f.ModelID = "fake" }, "policy": func(f *Forecast) { f.Policy = "rotation-v5" }, "thin": func(f *Forecast) { f.BookCount = 2 }, "nan": func(f *Forecast) { p := f.Distributions["full"]; p.Rate[0] = math.NaN(); f.Distributions["full"] = p }}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			f := clone(good)
			mutate(&f)
			if Valid(f) {
				t.Fatal("invalid capture accepted")
			}
		})
	}
}
func TestFirstDirectionFrozenAndVerifiedSinglesCombosGraded(t *testing.T) {
	dir := t.TempDir()
	a, b := fixture(t, data.Points, 17.5), fixture(t, data.PR, 22.5)
	Rank([]Forecast{a, b})
	n, e := Append(dir, []Forecast{a, b})
	if e != nil || n != 2 {
		t.Fatal(n, e)
	}
	changed := fixture(t, data.Points, 30.5)
	changed.LoggedAt = "2026-12-10T18:01:00Z"
	n, e = Append(dir, []Forecast{changed})
	if e != nil || n != 0 {
		t.Fatal("replaced first line", n, e)
	}
	final(t, dir, false)
	if e = Grade(dir); e != nil {
		t.Fatal(e)
	}
	if e = Grade(dir); e != nil {
		t.Fatal(e)
	}
	rows, e := Read[Result](filepath.Join(dir, SettledFile))
	if e != nil || len(rows) != 2 {
		t.Fatal(rows, e)
	}
	for _, r := range rows {
		if !r.Grade.Verified() || r.Grade.Result != "WIN" || r.ActualMinutes == nil || *r.ActualMinutes != 32 {
			t.Fatal(r)
		}
	}
	report, e := ReportFor(dir, "2026-12-11")
	if e != nil || len(report.Props) != 1 || len(report.Combos) != 1 {
		t.Fatal(report, e)
	}
	for _, s := range report.Ablations {
		if s.N != 1 || s.Days != 1 {
			t.Fatal("unpaired ablations", s)
		}
	}
	final(t, dir, true)
	if e = Grade(dir); e != nil {
		t.Fatal(e)
	}
	rows, _ = Read[Result](filepath.Join(dir, SettledFile))
	for _, r := range rows {
		if r.Grade.Result != "REVIEW" || r.Grade.Verified() {
			t.Fatal("wrong player counted", r)
		}
	}
}
func TestPendingNeverCountsAndNoOldPolicyImported(t *testing.T) {
	dir := t.TempDir()
	f := fixture(t, data.Assists, 4.5)
	Append(dir, []Forecast{f})
	report, e := ReportFor(dir, "2026-12-10")
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range report.Scores {
		if s.N != 0 || s.Wins != 0 || s.Pending != 1 {
			t.Fatal(s)
		}
	}
	if len(report.Games) != 0 {
		t.Fatal("borrowed V2 games")
	}
}
func TestContextLearningIsChronologicalDedupedAndBounded(t *testing.T) {
	var rows []Training
	for d := 1; d <= 12; d++ {
		for p := 1; p <= 10; p++ {
			x := make([]float64, len(FeatureNames))
			x[2] = float64(p) / 10
			row := Training{Key: fmt.Sprintf("%d/%d", d, p), Date: fmt.Sprintf("2026-11-%02d", d), X: x, LocationMinutes: 30, ActualMinutes: 34, Rate: [4]float64{.5, .2, .1, .07}, Actual: [4]float64{20, 8, 5, 3}, Known: [4]bool{true, true, true, true}}
			rows = append(rows, row, row)
		}
	}
	future := rows[0]
	future.Key = "future"
	future.Date = "2026-12-10"
	rows = append(rows, future)
	fit := Fit(rows, "2026-12-10")
	if fit.N != 120 || fit.Days != 12 || fit.Minutes == nil || fit.Rates[2] == nil {
		t.Fatal(fit)
	}
	p := fixture(t, data.Points, 17.5).Distributions["full"]
	out := fit.Apply(p, make([]float64, len(FeatureNames)))
	if out.Minutes <= 30 || out.Minutes > 31.50001 || out.Rate[0] > p.Rate[0]*math.Exp(.14)+1e-9 {
		t.Fatal(out)
	}
	if Fit(rows, "2026-11-01").N != 0 {
		t.Fatal("future training")
	}
}
func TestMissingOpportunitiesNeutralAndContextPreserved(t *testing.T) {
	live := fixture(t, data.Threes, 2.5).Distributions["full"]
	if p := opportunityPrediction(live, live, live, [4]opportunity.CountModel{}); p != live {
		t.Fatal("unknown tracking changed forecast")
	}
	base := live
	base.Rate[2] /= 1.2
	counts := [4]opportunity.CountModel{}
	counts[2] = opportunity.CountModel{Available: true, ChanceRate: base.Rate[2] * 2, Conversion: .5}
	p := opportunityPrediction(live, base, live, counts)
	if math.Abs(p.Rate[2]-live.Rate[2]) > 1e-9 {
		t.Fatal("counted existing context twice", p.Rate, live.Rate)
	}
}
func TestRoleMatchupUsesDistinctGamesAndEarlierPlayerBaseline(t *testing.T) {
	hist := map[int][]data.PlayerGame{}
	for p := 1; p <= 2; p++ {
		for d := 1; d <= 20; d++ {
			h := data.PlayerGame{GameID: d, PlayerID: p, Date: fmt.Sprintf("2026-11-%02d", d), Minutes: 30, TeamID: 3, HomeTeamID: 3, VisitorTeamID: 4, Pos: "F", Pts: 20, Reb: 6, Ast: 3, Fg3m: 2}
			if d > 10 {
				h.VisitorTeamID = 2
				h.Reb = 12
			}
			hist[p] = append(hist[p], h)
		}
	}
	r := replay.Record{Date: "2026-12-01", Row: replay.Row{G: data.PlayerGame{TeamID: 1, HomeTeamID: 1, VisitorTeamID: 2, Pos: "F"}}}
	v, n := matchup(hist, r)
	if n != 10 || v[1] <= 0 {
		t.Fatal(v, n)
	}
	r.Row.G.Pos = ""
	v, n = matchup(hist, r)
	if n != 0 || v != [4]float64{} {
		t.Fatal("guessed position")
	}
}
func TestRankPostsEveryScoreQualifiedPlayWithoutGameQuota(t *testing.T) {
	var fs []Forecast
	for i := 0; i < 6; i++ {
		f := fixture(t, data.Points, 17.5)
		f.PlayerID = i + 1
		f.Prob = .6
		fs = append(fs, f)
	}
	Rank(fs)
	main, lean := 0, 0
	for _, f := range fs {
		if f.Tier == "PAPER" {
			main++
		} else {
			lean++
		}
	}
	if main != 6 || lean != 0 {
		t.Fatal(main, lean)
	}
}
func TestGameCalibrationRejectsSameDayAndKeepsMarketsSeparate(t *testing.T) {
	var rows []gameboard.Result
	for d := 1; d <= 20; d++ {
		for i := 0; i < 5; i++ {
			rows = append(rows, gameboard.Result{Decision: gameboard.Decision{Policy: gamepace.Policy, Date: fmt.Sprintf("2026-11-%02d", d), At: fmt.Sprintf("2026-11-%02dT18:00:00Z", d), Tip: fmt.Sprintf("2026-11-%02dT23:00:00Z", d), GameID: d*10 + i, Market: "spread", Side: "BOS", Home: "BOS", Away: "NYK", Prob: .6}, SourceAt: fmt.Sprintf("2026-11-%02dT23:59:00Z", d), Result: "LOSS"})
		}
	}
	at, _ := time.Parse(time.RFC3339, "2026-12-10T18:00:00Z")
	c := FitGames(rows, "spread", "2026-12-10", at)
	if !c.Active || c.N != 100 || c.Intercept >= 0 {
		t.Fatal(c)
	}
	if FitGames(rows, "total", "2026-12-10", at).Active || FitGames(rows, "spread", "2026-11-01", at).Active {
		t.Fatal("wrong market or future calibration")
	}
}
func TestBuildUsesExistingRotationAndRefusesAfterTip(t *testing.T) {
	m := &predictor.Model{TrainedBefore: "2026-12-01", Minutes: &glm.Linear{Intercept: 30}, Quant: make([][]float64, 5)}
	for i := range m.Quant {
		m.Quant[i] = make([]float64, predictor.Nodes)
	}
	for i := range m.Stat {
		m.Stat[i] = &glm.Model{Intercept: math.Log(.2), Alpha: .03}
	}
	at, _ := time.Parse(time.RFC3339, "2026-12-10T18:00:00Z")
	e := &Engine{m: m, at: at, Earlier: map[int][]data.PlayerGame{}, Opportunity: &opportunity.Index{History: map[int][]data.PlayerGame{}}, Learned: Learned{Before: "2026-12-10"}}
	r := replay.Record{Date: "2026-12-10", At: at.Format(time.RFC3339), Tip: "2026-12-10T23:00:00Z", QuoteAt: "2026-12-10T17:59:00Z", UpdatedAt: "2026-12-10T17:58:00Z", ModelID: strings.Repeat("a", 64), SelectionPolicy: rotation.GuardedPolicy, Rotation: &rotation.Context{Policy: rotation.GuardedPolicy}, Period: "game", BookCount: 3, Stat: data.Rebounds, Line: 5.5, Market: .5, BlendWeight: .5, Book: "test", OverOdds: -110, UnderOdds: -110, Row: replay.Row{G: data.PlayerGame{GameID: 7, PlayerID: 1, Name: "Test Player", TeamAbbr: "BOS"}}}
	r.Row.G.Date = r.Date
	r.Row.X = make([]*float64, len(feat.CommonSpecs))
	for k := range r.Row.S {
		r.Row.S[k] = make([]*float64, len(feat.StatSpecs[k]))
	}
	live := m.Forecast(r.Row.Features(), r.Policy)
	r.P1, _ = price(live, r.Stat, r.Line, r.Market, r.BlendWeight, 7, 1)
	f, err := e.Build(r, at)
	if err != nil || !Valid(f) {
		t.Fatal(err)
	}
	late, _ := time.Parse(time.RFC3339, r.Tip)
	if _, err = e.Build(r, late); err == nil {
		t.Fatal("captured after tip")
	}
	r.P1 += .03
	if _, err = e.Build(r, at); err == nil {
		t.Fatal("mismatched V2 checkpoint")
	}
}

func TestEngineTrainingExcludesUnavailableFinalDownloads(t *testing.T) {
	dir := t.TempDir()
	f := fixture(t, data.Points, 17.5)
	Append(dir, []Forecast{f})
	final(t, dir, false)
	if e := Grade(dir); e != nil {
		t.Fatal(e)
	}
	early, _ := time.Parse(time.RFC3339, "2026-12-11T03:00:00Z")
	late, _ := time.Parse(time.RFC3339, "2026-12-11T05:00:00Z")
	for _, tc := range []struct {
		at time.Time
		n  int
	}{{early, 0}, {late, 1}} {
		engine, e := New(dir, "2026-12-11", nil, tc.at)
		if e != nil {
			t.Fatal(e)
		}
		if engine.Learned.N != tc.n {
			t.Fatal("as-of final availability", engine.Learned.N, tc.n)
		}
	}
}
func TestV3GameCaptureAndRecordNeverChangeV2(t *testing.T) {
	dir := t.TempDir()
	now, _ := time.Parse(time.RFC3339, "2026-12-10T18:00:00Z")
	quotes := []gameboard.Quote{}
	for _, market := range []string{"moneyline", "spread", "total"} {
		labels := [2]string{"BOS", "NYK"}
		line := 0.
		if market == "spread" {
			line = -5.5
		}
		if market == "total" {
			labels = [2]string{"Over", "Under"}
			line = 205.5
		}
		quotes = append(quotes, gameboard.Quote{Market: market, Book: "test", Line: line, QuoteAt: "2026-12-10T17:59:00Z", SourceUpdatedAt: "2026-12-10T17:58:00Z", Tip: "2026-12-10T23:00:00Z", BookCount: 3, Sides: gameboard.Pair(labels, [2]int{-110, -110}, [2]float64{.6, .4}, 0)})
	}
	source := gameboard.Snapshot{Policy: gamepace.Policy, Date: "2026-12-10", At: now.Format(time.RFC3339), Games: []gameboard.Game{{ID: 7, HomeID: 1, AwayID: 2, Home: "BOS", Away: "NYK", Tip: "2026-12-10T23:00:00Z", Margin: 10, Total: 210, HomeScore: 110, AwayScore: 100, Quotes: quotes}}}
	source.SaveNamed(dir, "gamechallenger.json")
	before, _ := os.ReadFile(filepath.Join(dir, "gamechallenger.json"))
	if e := CaptureGames(dir, source.Date, func() time.Time { return now }); e != nil {
		t.Fatal(e)
	}
	pending, err := ReportFor(dir, source.Date)
	if err != nil || len(pending.Games) != 3 {
		t.Fatal("new game decisions missing before first settlement", pending.Games, err)
	}
	for _, r := range pending.Games {
		if r.Result != "PENDING" || r.Units != 0 {
			t.Fatal("ungraded game counted as a result", r)
		}
	}
	after, _ := os.ReadFile(filepath.Join(dir, "gamechallenger.json"))
	if string(before) != string(after) {
		t.Fatal("changed V2 source")
	}
	final(t, dir, false)
	if e := gameboard.SettlePolicy(dir, GamePolicy); e != nil {
		t.Fatal(e)
	}
	rows, e := gameboard.LoadPolicyResults(dir, GamePolicy)
	if e != nil || len(rows) != 3 {
		t.Fatal(rows, e)
	}
	for _, r := range rows {
		if r.Policy != GamePolicy || r.Result != "WIN" || r.Tier == "PICK" {
			t.Fatal(r)
		}
	}
	graded, err := ReportFor(dir, source.Date)
	if err != nil || len(graded.Games) != 3 {
		t.Fatal("duplicated pending and settled game questions", graded.Games, err)
	}
	for _, r := range graded.Games {
		if r.Result != "WIN" {
			t.Fatal("settled result lost", r)
		}
	}
	v2, _ := gameboard.LoadPolicyResults(dir, gamepace.Policy)
	if len(v2) != 0 {
		t.Fatal("V3 results mixed with V2")
	}
}

func TestRateCorrectionFitsCountsWithoutSystematicUnderBias(t *testing.T) {
	var rows []Training
	for i := 0; i < 120; i++ {
		y := 0.
		if i%2 == 0 {
			y = 6
		}
		r := Training{Key: fmt.Sprint(i), Date: fmt.Sprintf("2026-11-%02d", i%12+1), X: make([]float64, len(FeatureNames)), LocationMinutes: 30, ActualMinutes: 30, Rate: [4]float64{.5, .2, .1, .08}}
		r.Known[2] = true
		r.Actual[2] = y
		rows = append(rows, r)
	}
	fit := Fit(rows, "2026-12-10")
	if fit.Rates[2] == nil || math.Abs(fit.Rates[2].LogRate(make([]float64, len(FeatureNames)))) > 1e-7 {
		t.Fatal("neutral count sample incorrectly shifts toward Unders", fit.Rates[2])
	}
}
func TestGameCaptureRechecksTipAfterCalculation(t *testing.T) {
	dir := t.TempDir()
	start, _ := time.Parse(time.RFC3339, "2026-12-10T22:59:59Z")
	q := gameboard.Quote{Market: "total", Book: "test", Line: 205.5, QuoteAt: "2026-12-10T22:59:00Z", SourceUpdatedAt: "2026-12-10T22:58:00Z", BookCount: 3, Sides: gameboard.Pair([2]string{"Over", "Under"}, [2]int{-110, -110}, [2]float64{.6, .4}, 0)}
	source := gameboard.Snapshot{Policy: gamepace.Policy, Date: "2026-12-10", At: start.Format(time.RFC3339), Games: []gameboard.Game{{ID: 7, HomeID: 1, AwayID: 2, Home: "BOS", Away: "NYK", Tip: "2026-12-10T23:00:00Z", Quotes: []gameboard.Quote{q}}}}
	source.SaveNamed(dir, "gamechallenger.json")
	calls := 0
	clock := func() time.Time {
		calls++
		if calls == 1 {
			return start
		}
		return start.Add(2 * time.Second)
	}
	if e := CaptureGames(dir, source.Date, clock); e != nil {
		t.Fatal(e)
	}
	rows, e := gameboard.LoadPolicyResults(dir, GamePolicy)
	if e != nil || len(rows) != 0 {
		t.Fatal("after-tip game counted", rows, e)
	}
	snapshot, e := gameboard.LoadNamed(dir, source.Date, "v3_gameboard.json")
	if e != nil || snapshot == nil || len(snapshot.Games) != 0 {
		t.Fatal("after-tip game published", snapshot, e)
	}
}
