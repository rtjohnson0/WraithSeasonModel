package v3

import (
	"fmt"
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/eval"
	"propsmodel/internal/gameboard"
 "propsmodel/internal/gamecontext"
	"propsmodel/internal/gamepace"
	"propsmodel/internal/minutesaudit"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"testing"
	"time"
)

func TestWorkloadCarriesHistoryAndCompetitiveRiskWithoutFuture(t *testing.T) {
	f := varied(t, data.Points)
	p := f.Distributions["full"]
	hist := []data.PlayerGame{}
	for i := 0; i < 20; i++ {
		g := data.PlayerGame{GameID: i + 1, Date: fmt.Sprintf("2026-11-%02d", i+1), Minutes: 35, SourceFinal: true, BoxScoreComplete: true, FinalHomeScore: 110, FinalAwayScore: 106}
		if i%3 == 0 {
			g.Minutes = 25
			g.FinalAwayScore = 90
		}
		hist = append(hist, g)
	}
	spread := 15.
	r := replay.Record{Date: f.Date, AuditContext: &minutesaudit.Context{Spread: &spread}}
	q, e := workload(p, hist, r)
	if e.Games != 20 || !e.SpreadKnown || e.BlowoutProbability < .4 || e.MeanShift >= 0 || q.Minutes >= p.Minutes || q.Rate != p.Rate {
		t.Fatal(e, q)
	}
	future := append(hist, data.PlayerGame{GameID: 999, Date: f.Date, Minutes: 1, SourceFinal: true, BoxScoreComplete: true})
	qq, ee := workload(p, future, r)
	if qq != q || ee.Games != e.Games {
		t.Fatal("same-day history changed distribution")
	}
	sum := 0.
	for i, m := range q.MinNodes {
		if m < 0 || m > 48 {
			t.Fatal(m)
		}
		sum += q.NodeWeight(i) * m
	}
	if math.Abs(sum-q.Minutes) > 1e-8 {
		t.Fatal("incoherent workload", q)
	}
}

// AuditContext's concrete type is shared with the replay path.
func TestLineupCompositionUsesReplacementProductionNotPositionBonus(t *testing.T) {
	hist := map[int][]data.PlayerGame{}
	for i := 0; i < 10; i++ {
		for pid := 1; pid <= 2; pid++ {
			reb := 10.
			if pid == 2 {
				reb = 4
			}
			hist[pid] = append(hist[pid], data.PlayerGame{Date: "2026-11-01", Minutes: 30, Reb: reb, Blk: float64(3 - pid), ShootingComplete: true})
		}
	}
	r := replay.Record{Date: "2026-12-10", Rotation: &rotation.Context{OpponentReplacements: []rotation.Replacement{{PlayerID: 1, Baseline: 30, Projected: 0}, {PlayerID: 2, Baseline: 10, Projected: 40}}}}
	x, known := lineupFeatures(hist, r)
	if !known || x[5] >= 0 || x[8] >= 0 || x[10] != 1 {
		t.Fatal(x, known)
	}
	r.Rotation = nil
	x, known = lineupFeatures(hist, r)
	if known {
		t.Fatal("unknown lineup treated as neutral observed lineup")
	}
	for _, v := range x {
		if v != 0 {
			t.Fatal(x)
		}
	}
}
func TestRefinedOpportunitiesSeparateAttemptsAndShrinkConversion(t *testing.T) {
	before := "2026-12-10"
	ix := &opportunity.Index{History: map[int][]data.PlayerGame{1: {}}, Rows: map[opportunity.Key]opportunity.Observation{}}
	for i := 0; i < 10; i++ {
		ix.History[1] = append(ix.History[1], data.PlayerGame{PlayerID: 1, GameID: i + 1, Date: fmt.Sprintf("2026-11-%02d", i+1), Minutes: 30, Fg3a: 6, Fg3m: 5, ShootingComplete: true, SourceFinal: true, BoxScoreComplete: true})
	}
	p := predictor.Pred{Minutes: 30, Rate: [4]float64{.6, .2, .2, .1}}
	counts := [4]opportunity.CountModel{}
	counts[3] = opportunity.CountModel{Available: true, Games: 10, ChanceRate: .2, Conversion: 5. / 6, ConversionVariance: .005}
	q, e := refinedOpportunity(ix, 1, before, [4]float64{0, 0, 0, .35}, p, p, p, counts)
	got := e[2]
	if !got.Available || got.ExpectedChances != 6 || got.Conversion >= 5./6 || got.Conversion <= .35 || q.Rate[3] <= p.Rate[3] || q.Rate[3] > 1.15*p.Rate[3]+1e-8 {
		t.Fatal(q, e)
	}
}
func scoreRows() ([]gameboard.Result, map[int]gamepace.Game) {
	rows := []gameboard.Result{}
	actuals := map[int]gamepace.Game{}
	for i := 0; i < 100; i++ {
		d := fmt.Sprintf("2026-11-%02d", 1+i%20)
		margin := float64(4 + i%4)
		total := 220.
		c := &gamepace.Context{AsOf: d + "T17:00:00Z", Date: d, Forecast: gamepace.Forecast{Margin: margin, Total: total, Pace: 100, HomeEff: 1.12, AwayEff: 1.08}}
		r := gameboard.Result{Decision: gameboard.Decision{Policy: gamepace.Policy, Date: d, At: d + "T18:00:00Z", Tip: d + "T23:00:00Z", QuoteAt: d + "T17:59:00Z", UpdatedAt: d + "T17:58:00Z", GameID: i + 1, HomeID: 1, AwayID: 2, Home: "BOS", Away: "NYK", Market: "moneyline", Side: "BOS", Odds: -110, Book: "test", Prob: .6, Tier: "PAPER", Context: c}, Result: "WIN", HomeScore: 115, AwayScore: 109, SourceAt: d + "T23:59:00Z"}
		rows = append(rows, r)
		players := map[int]data.PlayerGame{}
		for pid := 1; pid <= 10; pid++ {
			players[pid] = data.PlayerGame{SourceFetchedAt: d + "T23:59:00Z", SourceFinal: true, AnalyticsReady: true, BoxScoreComplete: true}
		}
		actuals[i+1] = gamepace.Game{Players: players, ID: i + 1, Date: d, Home: 1, Away: 2, HomeScore: 115, AwayScore: 109, Pace: 101, HomeEff: 115. / 101, AwayEff: 109. / 101}
	}
	return rows, actuals
}
func TestGameModelsUseIndependentTargetsAndDedupPriorGames(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, "2026-12-10T18:00:00Z")
	rows, actuals := scoreRows()
	m := FitScoreModels(rows, actuals, "2026-12-10", at)
	if m.N != 100 || m.Days != 20 || m.Margin == nil || m.Pace == nil {
		t.Fatal(m)
	}
	duplicated := append(append([]gameboard.Result{}, rows...), rows...)
	dup := FitScoreModels(duplicated, actuals, "2026-12-10", at)
	if dup.N != m.N || dup.MarginSigma != m.MarginSigma {
		t.Fatal("books inflated evidence")
	}
	future := rows[0]
	future.GameID = 900
	future.SourceAt = "2026-12-11T03:00:00Z"
	rows = append(rows, future)
	if FitScoreModels(rows, actuals, "2026-12-10", at).N != 100 {
		t.Fatal("unavailable final used")
	}
	e := m.Evidence(gameboard.Game{Margin: 5, Total: 220, PaceContext: rows[0].Context})
	if !e.Valid("2026-12-10") || !e.Active || !e.PaceActive || e.Total <= 220 || math.Abs(e.Margin-5) > 3 {
		t.Fatal(e)
	}
	home, push := e.FirstSideProbability("spread", 0)
	ml, _ := e.FirstSideProbability("moneyline", 0)
	if home <= .5 || ml <= .5 || push <= 0 {
		t.Fatal(home, ml, push)
	}
	under, _ := e.FirstSideProbability("total", e.Total+.5)
	if under >= .5 {
		t.Fatal("total direction inverted")
	}
}
func TestLossDecompositionAccountsExactlyForMinutesVolumeConversion(t *testing.T) {
	f := varied(t, data.Threes)
	f.Upgrade = &Upgrade{Revision: Revision, Opportunities: []OpportunityEvidence{{Stat: "threes", Available: true, ChanceRate: .2, Conversion: .4}}}
	g := data.PlayerGame{Date: f.Date, PlayerID: f.PlayerID, GameID: f.GameID, Minutes: 35, Fg3a: 10, Fg3m: 2, SourceFinal: true, BoxScoreComplete: true, ShootingComplete: true}
	r := reviewLoss(f, g, nil, "LOSS")
	if r.TrackingComponents != 1 || r.VolumeDelta <= 0 || r.ConversionDelta >= 0 {
		t.Fatal(r)
	}
	got := r.MinutesDelta + r.VolumeDelta + r.ConversionDelta + r.RateDelta
	if math.Abs(got-(r.Actual-r.Projection)) > 1e-8 {
		t.Fatal("error contributions fail to reconcile", r)
	}
}

func TestRevisionIntegrityRetainsOldForecastsAndRejectsMalformedUpgrade(t *testing.T) {
	f := fixture(t, data.Threes, 1.5)
	if !Valid(f) {
		t.Fatal("earlier revision rejected")
	}
	f.Upgrade = &Upgrade{Revision: Revision, LineupFeatures: make([]float64, len(lineupNames)), LegacyDistribution: f.Distributions["full"], LegacyOver: f.Variants["full"], Opportunities: []OpportunityEvidence{{Stat: "rebounds"}, {Stat: "assists"}, {Stat: "threes"}}}
	if !Valid(f) {
		t.Fatal("new revision rejected")
	}
	f.Upgrade.Workload.High = math.NaN()
	if Valid(f) {
		t.Fatal("nonfinite workload accepted")
	}
}
func TestGameEvidenceIntegrityCannotChangeFrozenModelProbability(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, "2026-12-10T18:00:00Z")
	rows, _ := scoreRows()
	d := rows[0].Decision
	d.Policy = GamePolicy
	d.ForecastModel = (GameFit{MarginSigma: 13, TotalSigma: 18}).Evidence(gameboard.Game{Margin: 5, Total: 220})
	d.RawProb = .6
	d.BookCount = 3
	d.Calibration = &gamepace.MarketFit{Cal: eval.Cal{Slope: 1}}
	d.ModelProb, _ = d.ForecastModel.FirstSideProbability(d.Market, d.Line)
	d.Prob = d.ModelProb
	if !gameboard.ValidDecision(d) {
		t.Fatal("valid revision rejected", d)
	}
	d.ForecastModel.Margin += 5
	if gameboard.ValidDecision(d) {
		t.Fatal("changed score forecast accepted")
	}
	_ = at
}

func TestGameScoreGuardDoesNotPromoteWorseOrThinCandidates(t *testing.T) {
	m := GameFit{}
	thin := GuardScoreModels(m, GameStudy{Games: 15, Dates: 3, BaseMarginMAE: 11, V3MarginMAE: 10, BaseTotalMAE: 16, V3TotalMAE: 15})
	if thin.MarginAllowed || thin.TotalAllowed {
		t.Fatal("thin study promoted")
	}
	enough := GuardScoreModels(m, GameStudy{Games: 40, Dates: 8, BaseMarginMAE: 11, V3MarginMAE: 10, BaseTotalMAE: 15, V3TotalMAE: 16})
	if !enough.MarginAllowed || enough.TotalAllowed {
		t.Fatal("separate market guard ignored", enough)
	}
}

func TestLossCauseDoesNotBlameAnOffsetThatHelpedThePick(t *testing.T) {
	f := varied(t, data.Threes)
	f.Side = "UNDER"
	f.Upgrade = &Upgrade{Revision: Revision, Opportunities: []OpportunityEvidence{{Stat: "threes", Available: true, ChanceRate: .2, Conversion: .4}}}
	g := data.PlayerGame{Date: f.Date, PlayerID: f.PlayerID, GameID: f.GameID, Minutes: 35, Fg3a: 20, Fg3m: 3, SourceFinal: true, BoxScoreComplete: true, ShootingComplete: true}
	r := reviewLoss(f, g, nil, "LOSS")
	if r.ConversionDelta >= 0 || r.VolumeDelta <= 0 || r.Cause == "conversion" {
		t.Fatal("conversion helped this under; volume caused positive residual", r)
	}
}

func TestWorkloadDoesNotUsePreviousTeamMinutes(t *testing.T){
 f:=varied(t,data.Points);p:=f.Distributions["full"];hist:=[]data.PlayerGame{}
 for i:=0;i<12;i++{hist=append(hist,data.PlayerGame{GameID:i+1,TeamID:2,Date:fmt.Sprintf("2026-11-%02d",i+1),Minutes:36,SourceFinal:true,BoxScoreComplete:true})}
 for i:=0;i<3;i++{hist=append(hist,data.PlayerGame{GameID:20+i,TeamID:1,Date:fmt.Sprintf("2026-11-%02d",20+i),Minutes:12,SourceFinal:true,BoxScoreComplete:true})}
 r:=replay.Record{Date:f.Date,Row:replay.Row{G:data.PlayerGame{TeamID:1}}}
 q,e:=workload(p,hist,r)
 if e.Games!=3||q!=p{t.Fatal("previous team affected workload",e,q)}
}

func TestWorkloadDoesNotTreatUnknownScoresAndSpreadAsCloseGames(t *testing.T){
 f:=varied(t,data.Points)
 p:=f.Distributions["full"]
 hist:=[]data.PlayerGame{}
 for i:=1;i<=12;i++{
  g:=data.PlayerGame{GameID:i,Date:fmt.Sprintf("2026-11-%02d",i),Minutes:32,SourceFinal:true,BoxScoreComplete:true}
  if i<=5{g.FinalHomeScore=110;g.FinalAwayScore=106}
  if i>=6&&i<=8{g.FinalHomeScore=110;g.FinalAwayScore=90;g.Minutes=20}
  hist=append(hist,g)
 }
 spread:=15.
 r:=replay.Record{Date:f.Date,AuditContext:&minutesaudit.Context{Spread:&spread}}
 _,e:=workload(p,hist,r)
 if e.CompetitiveGames!=5||e.BlowoutGames!=3||e.MeanShift!=0{t.Fatal(e)}
 r.AuditContext=nil;r.Rotation=&rotation.Context{GameContext:&gamecontext.Estimate{}}
 _,e=workload(p,hist,r)
 if e.SpreadKnown||e.ScenarioMix||e.MeanShift!=0{t.Fatal("missing spread interpreted as pick'em",e)}
 r.Rotation.GameContext=&gamecontext.Estimate{Typical:32,Spread:0}
 _,e=workload(p,hist,r)
 if !e.SpreadKnown{t.Fatal("genuine pick'em rejected",e)}
}
