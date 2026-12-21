package v3

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/picklog"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"propsmodel/internal/v22shadow"
	"testing"
	"time"
)

func jointHistory() map[int][]data.PlayerGame {
	hist := map[int][]data.PlayerGame{}
	for game := 1; game <= 10; game++ {
		for player := 1; player <= 10; player++ {
			hist[player] = append(hist[player], data.PlayerGame{GameID: game, PlayerID: player, TeamID: 1, Date: fmt.Sprintf("2026-11-%02d", game), Minutes: 24, Fga: 9, Fgm: 4, Fg3a: 3, Pts: 12, SourceFinal: true, BoxScoreComplete: true, ShootingComplete: true})
		}
	}
	return hist
}
func TestJointRotationConservesMinutesAndCoveredShots(t *testing.T) {
	roster := []rotation.Replacement{}
	for i := 1; i <= 10; i++ {
		roster = append(roster, rotation.Replacement{PlayerID: i, Projected: 24})
	}
	b := makeBudget(1, "2026-12-10", roster, jointHistory(), map[int]float64{1: 35, 2: 32})
	if !b.Available || math.Abs(b.Minutes-240) > 1e-8 || b.FGACoverage < .99 {
		t.Fatal(b)
	}
	sum, shots, threes := 0., 0., 0.
	for _, p := range b.Players {
		sum += p.Minutes
		shots += p.FGA
		threes += p.ThreeAttempts
	}
	if math.Abs(sum-240) > 1e-8 || math.Abs(shots-b.FGATarget) > 1e-8 || math.Abs(threes-b.ThreeTarget) > 1e-8 {
		t.Fatal("team budgets failed to reconcile", b)
	}
	short := makeBudget(1, "2026-12-10", roster[:5], jointHistory(), nil)
	if short.Available {
		t.Fatal("partial rotation treated as complete")
	}
}
func TestJointStageRepricesExactLineWithoutMutatingEarlierStage(t *testing.T) {
	f := fixture(t, data.Points, 17.5)
	r := replay.Record{Stat: data.Stat(f.Stat), Line: f.Line, Book: f.Book, ModelID: f.ModelID, QuoteAt: f.QuoteAt, UpdatedAt: f.SourceUpdatedAt, Date: f.Date, At: f.LoggedAt, Tip: f.Tip, Row: replay.Row{G: data.PlayerGame{GameID: f.GameID, PlayerID: f.PlayerID, TeamID: 1, HomeTeamID: 1, VisitorTeamID: 2}}, Rotation: &rotation.Context{Policy: rotation.GuardedPolicy}, OverOdds: -110, UnderOdds: -115}
	for i := 1; i <= 10; i++ {
		r.Rotation.OwnReplacements = append(r.Rotation.OwnReplacements, rotation.Replacement{PlayerID: i, Projected: 24})
	}
	f.SourceID = v22shadow.SourceID(r)
	before, _ := json.Marshal(f)
	at, _ := time.Parse(time.RFC3339Nano, f.LoggedAt)
	e := &Engine{Earlier: jointHistory(), PropCal: map[string]PropCalibration{}, at: at, Learned: Learned{Before: f.Date}}
	out, err := e.Enhance([]Forecast{f}, []replay.Record{r}, at)
	if err != nil || len(out) != 1 {
		t.Fatal(err, out)
	}
	if !Valid(out[0]) || out[0].Next == nil || !out[0].Next.Team.Available {
		t.Fatal(out)
	}

	e.PropCal["points"] = PropCalibration{Stat: "points", N: 300, Days: 20, ValidationN: 60, ValidationDays: 5, Gain: .001, Active: true, Through: "2026-11-10", Model: .3, Market: .7, Reason: "Validated fixture"}
	calibrated, er := e.Enhance([]Forecast{f}, []replay.Record{r}, at)
	if er != nil || len(calibrated) != 1 || !Valid(calibrated[0]) || !calibrated[0].Next.Calibration.Active {
		t.Fatal("active independent calibration failed", er)
	}
	cf := calibrated[0]
	want := cf.Next.Calibration.probability(cf.Next.RawOver, cf.MarketOver)
	if math.Abs(cf.Variants["full"]-want) > 1e-8 {
		t.Fatal("active calibration not applied to exact line")
	}
	for _, scenario := range AnalysisFor(cf).Scenarios {
		if scenario.Name == "V3 forecast" && math.Abs(scenario.Probability-cf.Prob) > 1e-8 {
			t.Fatal("calibrated scenario mismatches ticket")
		}
	}
	after, _ := json.Marshal(f)
	if string(before) != string(after) {
		t.Fatal("prior forecast mutated")
	}
	a := AnalysisFor(out[0])
	for _, s := range a.Scenarios {
		if s.Name == "V3 forecast" && math.Abs(s.Probability-out[0].Prob) > 1e-8 {
			t.Fatal("card scenario disagrees with frozen ticket")
		}
	}
}
func TestRoleComparisonRejectsSameDayAndRequiresComparableWorkloadEvidence(t *testing.T) {
	hist := jointHistory()[1]
	for i := len(hist) - 3; i < len(hist); i++ {
		hist[i].Minutes = 34
	}
	r, matching := roleEvidence(hist, "2026-12-10", 34)
	if !r.Changed || r.MatchingGames != 3 || len(matching) != 3 {
		t.Fatal(r)
	}
	hist = append(hist, data.PlayerGame{GameID: 99, Date: "2026-12-10", Minutes: 1})
	same, _ := roleEvidence(hist, "2026-12-10", 34)
	if same.RecentMinutes != r.RecentMinutes {
		t.Fatal("same-day role leakage")
	}
}
func TestPropCalibrationIsIndependentAndMissingDataUsesInheritedBlend(t *testing.T) {
	c := fitPropCalibrations(nil, "2026-12-10", time.Now())
	if len(c) != 0 {
		t.Fatal(c)
	}
	rows := []calObservation{}
	for i := 0; i < 400; i++ {
		x := .25
		if i%2 == 0 {
			x = .75
		}
		y := 0.
		if i%4 != 0 {
			y = 1
		}
		rows = append(rows, calObservation{raw: x, market: .5, y: y})
	}
	f := calibrationFit(rows)
	if !finite(f.Intercept) || !finite(f.Model) || f.Model < .1 || f.Model > 1.5 {
		t.Fatal(f)
	}
}

func TestJointRevisionHasItsOwnLedgerAndLeavesEarlierForecastUntouched(t *testing.T) {
	dir := t.TempDir()
	f := fixture(t, data.Points, 17.5)
	if _, err := Append(dir, []Forecast{f}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(dir, LogFile))
	if err != nil {
		t.Fatal(err)
	}
	r := replay.Record{Stat: data.Stat(f.Stat), Line: f.Line, Book: f.Book, ModelID: f.ModelID, QuoteAt: f.QuoteAt, UpdatedAt: f.SourceUpdatedAt, Date: f.Date, At: f.LoggedAt, Tip: f.Tip, Row: replay.Row{G: data.PlayerGame{GameID: f.GameID, PlayerID: f.PlayerID, TeamID: 1, HomeTeamID: 1, VisitorTeamID: 2}}, Rotation: &rotation.Context{Policy: rotation.GuardedPolicy}, OverOdds: -110, UnderOdds: -115}
	f.SourceID = v22shadow.SourceID(r)
	at, _ := time.Parse(time.RFC3339Nano, f.LoggedAt)
	e := &Engine{Earlier: jointHistory(), at: at, Learned: Learned{Before: f.Date}}
	rows, err := e.Enhance([]Forecast{f}, []replay.Record{r}, at)
	if err != nil || len(rows) != 1 {
		t.Fatal(err, rows)
	}
	Rank(rows)
	if n, err := Append(dir, rows); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, LogFile))
	if string(after) != string(before) {
		t.Fatal("earlier ledger changed")
	}
	report, err := ReportFor(dir, f.Date)
	if err != nil || report.Revision != NextPolicy || report.Archive == nil || len(report.Archive.Props) != 1 || len(report.Props) != 1 {
		t.Fatal(report, err)
	}
	if n, err := Append(dir, rows); err != nil || n != 0 {
		t.Fatal("same-revision first capture replaced", n, err)
	}
}

func TestPropCalibrationRejectsSameDayFutureFinalsAndOtherStats(t *testing.T) {
	f := fixture(t, data.Points, 17.5)
	raw, _ := unblendedPrice(f.Distributions["full"], data.Points, f.Line, f.GameID, f.PlayerID)
	f.Next = &NextEvidence{Policy: NextPolicy, AsOf: f.LoggedAt, Calibration: PropCalibration{Stat: f.Stat}, RawOver: raw, PreviousOver: f.Variants["full"], Before: f.Distributions["full"]}
	if !Valid(f) {
		t.Fatal("invalid calibration source fixture")
	}
	grade := picklog.Settled{Entry: f.Entry, Result: "WIN", Actual: 24, SettlementVersion: 1, SourceHash: "matching-final", SourceFetchedAt: "2026-12-11T04:00:00Z", SourceGameID: f.GameID, SourcePlayerID: f.PlayerID, SourceDate: f.Date}
	if f.Side == "UNDER" {
		grade.Result = "LOSS"
	}
	r := Result{Forecast: f, Grade: grade}
	at, _ := time.Parse(time.RFC3339, "2026-12-12T18:00:00Z")
	got := fitPropCalibrations([]Result{r, r}, "2026-12-12", at)
	if got["points"].N != 1 || got["points"].Active {
		t.Fatal(got)
	}
	if len(fitPropCalibrations([]Result{r}, f.Date, at)) != 0 {
		t.Fatal("same-day result used")
	}
	r.Grade.SourceFetchedAt = "2026-12-13T04:00:00Z"
	if len(fitPropCalibrations([]Result{r}, "2026-12-12", at)) != 0 {
		t.Fatal("future final used")
	}
}

func TestReboundEnvironmentRequiresExplicitCoveredMakes(t *testing.T) {
	hist := jointHistory()
	for id, rows := range hist {
		for i := range rows {
			rows[i].ShootingMakesComplete = true
			rows[i].VisitorTeamID = 2
		}
		hist[id] = rows
	}
	for id := 11; id <= 20; id++ {
		for _, g := range hist[1] {
			g.PlayerID = id
			g.TeamID = 2
			g.HomeTeamID = 1
			g.VisitorTeamID = 2
			hist[id] = append(hist[id], g)
		}
	}
	budget := TeamBudget{Available: true, FGACoverage: 1, FGATarget: 100}
	got := reboundEnvironment(hist, 1, 2, "2026-12-10", budget)
	if !got.Available || got.Games != 10 || got.Factor <= 1 || got.Factor > 1.05 {
		t.Fatal(got)
	}
	for id, rows := range hist {
		for i := range rows {
			rows[i].ShootingMakesComplete = false
		}
		hist[id] = rows
	}
	missing := reboundEnvironment(hist, 1, 2, "2026-12-10", budget)
	if missing.Available || missing.Factor != 1 {
		t.Fatal("missing makes treated as zero", missing)
	}
}

func TestJointStageIsolatesInvalidPriceWithoutLosingValidRows(t *testing.T) {
	f := fixture(t, data.Points, 17.5)
	r := replay.Record{Stat: data.Stat(f.Stat), Line: f.Line, Book: f.Book, ModelID: f.ModelID, QuoteAt: f.QuoteAt, UpdatedAt: f.SourceUpdatedAt, Date: f.Date, At: f.LoggedAt, Tip: f.Tip, Row: replay.Row{G: data.PlayerGame{GameID: f.GameID, PlayerID: f.PlayerID, TeamID: 1, HomeTeamID: 1, VisitorTeamID: 2}}, Rotation: &rotation.Context{Policy: rotation.GuardedPolicy}, OverOdds: -110, UnderOdds: -115}
	f.SourceID = v22shadow.SourceID(r)
	bad := clone(f)
	p := bad.Distributions["minutes"]
	p.Rate[data.StatIndex(data.Points)] = 0
	bad.Distributions["minutes"] = p
	at, _ := time.Parse(time.RFC3339Nano, f.LoggedAt)
	e := &Engine{Earlier: jointHistory(), PropCal: map[string]PropCalibration{}, at: at, Learned: Learned{Before: f.Date}}
	out, err := e.Enhance([]Forecast{bad, f}, []replay.Record{r}, at)
	if err != nil || len(out) != 1 || !Valid(out[0]) {
		t.Fatalf("one invalid prop lost valid rows: %d %v", len(out), err)
	}
	if _, err := e.Enhance([]Forecast{bad}, []replay.Record{r}, at); err == nil {
		t.Fatal("an entirely invalid priced slate must report an error")
	}
}

func TestCurrentRoleHistoryDoesNotImportPreTradeRotation(t *testing.T){
 hist:=[]data.PlayerGame{
  {GameID:1,TeamID:1,Date:"2026-12-01",Minutes:35,SourceFinal:true,BoxScoreComplete:true},
  {GameID:2,TeamID:2,Date:"2026-12-05",Minutes:32,SourceFinal:true,BoxScoreComplete:true},
  {GameID:3,TeamID:1,Date:"2026-12-07",Minutes:12,SourceFinal:true,BoxScoreComplete:true},
  {GameID:4,TeamID:1,Date:"2026-12-09",Minutes:14,SourceFinal:true,BoxScoreComplete:true},
  {GameID:5,TeamID:2,Date:"2026-12-10",Minutes:40,SourceFinal:true,BoxScoreComplete:true},
 }
 got:=currentRoleHistory(hist,1,"2026-12-10")
 if len(got)!=2||got[0].GameID!=3||got[1].GameID!=4{t.Fatal(got)}
 if len(currentRoleHistory(hist,3,"2026-12-10"))!=0{t.Fatal("new team borrowed old workload")}
}
func TestConfirmedAbsenceAllocationSurvivesJointBudget(t *testing.T){
 f:=fixture(t,data.Points,17.5)
 f.PlayerID=1;f.ProjMin=40
 at,_:=time.Parse(time.RFC3339Nano,f.LoggedAt)
 rot:=&rotation.Context{Policy:rotation.GuardedPolicy,AllocationApplied:true,RelevantOut:[]int{99}}
 for i:=1;i<=10;i++{rot.TeamRotation=append(rot.TeamRotation,rotation.Replacement{PlayerID:i,Projected:24})}
 r:=replay.Record{At:f.LoggedAt,Rotation:rot,Row:replay.Row{G:data.PlayerGame{GameID:f.GameID,PlayerID:1,TeamID:1,HomeTeamID:1,VisitorTeamID:2}}}
 e:=&Engine{Earlier:jointHistory(),at:at,Learned:Learned{Before:f.Date},Competitive:CompetitiveMinutes{Active:true,Through:"2026-12-01"}}
 budget:=e.jointBudgets([]Forecast{f},[]replay.Record{r})[[2]int{f.GameID,1}]
 if !budget.Available||math.Abs(budget.Minutes-240)>1e-8{t.Fatal(budget)}
 for _,p:=range budget.Players{if p.Minutes!=24{t.Fatal("confirmed rotation was overwritten",p)}}
}

func TestShortAppearanceDoesNotTriggerSpuriousRateRoleChange(t *testing.T){
 hist:=jointHistory()[1]
 for i:=range hist{hist[i].Minutes=30}
 hist[len(hist)-1].Minutes=5
 role,_:=roleEvidence(hist,"2026-12-10",30)
 if role.Changed||role.RecentMinutes!=30{t.Fatal(role)}
 hist[len(hist)-2].Minutes=14;hist[len(hist)-1].Minutes=14
 role,_=roleEvidence(hist,"2026-12-10",14)
 if !role.Changed||role.Label!="Reduced recent role"{t.Fatal(role)}
}
func TestCurrentRoleHistorySortsBeforeTradeBoundary(t *testing.T){
 rows:=[]data.PlayerGame{
  {GameID:4,TeamID:1,Date:"2026-12-08",Minutes:20,SourceFinal:true,BoxScoreComplete:true},
  {GameID:1,TeamID:1,Date:"2026-12-01",Minutes:33,SourceFinal:true,BoxScoreComplete:true},
  {GameID:2,TeamID:2,Date:"2026-12-03",Minutes:33,SourceFinal:true,BoxScoreComplete:true},
  {GameID:3,TeamID:1,Date:"2026-12-05",Minutes:20,SourceFinal:true,BoxScoreComplete:true},
  {GameID:4,TeamID:1,Date:"2026-12-08",Minutes:20,SourceFinal:true,BoxScoreComplete:true},
 }
 got:=currentRoleHistory(rows,1,"2026-12-10")
 if len(got)!=2||got[0].GameID!=3||got[1].GameID!=4||rows[0].GameID!=4{t.Fatal(got)}
}
