package main

import (
	"fmt"
	"propsmodel/internal/combo"
	"propsmodel/internal/data"
	"propsmodel/internal/feat"
	"propsmodel/internal/picklog"
	"propsmodel/internal/predictor"
	"propsmodel/internal/rotation"
	"testing"
 "time"
)

func TestPostedEvidenceIsChronologicalDedupedAndNeverPromotes(t *testing.T) {
	var rows []picklog.Settled
	for d := 1; d <= 10; d++ {
		for i := 0; i < 10; i++ {
			date := fmt.Sprintf("2026-11-%02d", d)
			r := picklog.Settled{Entry: picklog.Entry{Date: date, PlayerID: i + 1, GameID: d, Player: "Test", Stat: "assists", Side: "OVER", Line: 5.5, Prob: .65, AuditVersion: 2, LoggedAt: date + "T18:00:00Z", QuoteAt: date + "T17:59:00Z", Tip: date + "T23:00:00Z"}, Actual: 3, Result: "LOSS", SettlementVersion: 1, SourceHash: "fixture", SourceFetchedAt: date + "T23:59:00Z", SourcePlayerID: i + 1, SourcePlayer: "Test", SourceGameID: d, SourceTeamID: 1, SourceDate: date}
			if i < 4 {
				r.Result = "WIN"
				r.Actual = 7
			}
			rows = append(rows, r, r)
		}
	}
	g := rotationConfidence(rows, "2026-11-11")[gateKey("assists", "OVER")]
	if g.MeanProbability<.649||g.CalibrationGap<.249{t.Fatal(g)}
 at,_:=time.Parse(time.RFC3339,"2026-11-04T00:00:00Z")
 if got:=rotationConfidence(rows,"2026-11-11",at)[gateKey("assists","OVER")];got.N!=30{t.Fatal("future final leaked",got)}
 if g.N != 100 || g.Days != 10 || !g.Caution || g.State != gateUnproven {
		t.Fatal(g)
	}
	g = rotationConfidence(rows, "2026-11-03")[gateKey("assists", "OVER")]
	if g.N != 20 || g.Caution {
		t.Fatal("future/small sample leaked", g)
	}
	s := play(1, data.Assists, "OVER", .65)
	picks, _ := v2Select([]scored{s}, v2Rules{Hi: .55, MinEdge: .01, MaxGame: 4, MaxPlayer: 2, Gates: rotationConfidence(rows, "2026-11-11")})
	if len(picks) != 1 || picks[0].Tier != tierLean || picks[0].Prob != s.Prob {
		t.Fatal("caution hidden or changed estimate", picks)
	}
}

func TestFastModeRetainsPrimaryMinutesSensitivity(t *testing.T) {
	f := &rotationForecast{contextual: true, fastDetails: true, teams: map[int]rotation.Allocation{1: {Valid: true, Minutes: map[int]float64{7: 18}}}}
	base := predictor.Pred{Minutes: 30}
	base.Rate[0] = .7
	for i := range base.MinNodes {
		base.MinNodes[i] = 30
	}
	scenarios := f.workloadScenarios(scored{PlayerID: 7, Stat: data.Points, Side: "UNDER", Line: 15.5}, base, &feat.Row{G: data.PlayerGame{PlayerID: 7, TeamID: 1}}, .5, .5, combo.Corr{})
	if len(scenarios) != 1 || scenarios[0].Player != "Primary minutes forecast" || *scenarios[0].Probability >= .5 {
		t.Fatal(scenarios)
	}
}

func TestSlateAdjustmentCacheReturnsIndependentTargetsAndResets(t *testing.T) {
	f := &rotationForecast{teams: map[int]rotation.Allocation{1: {Valid: true, Minutes: map[int]float64{7: 18}}}, adjustmentCache: map[*feat.Row]predictor.Adjustments{}}
	row := &feat.Row{G: data.PlayerGame{PlayerID: 7, TeamID: 1}}
	a := f.adjustments(row)
	*a.TargetMinutes = 1
	if *f.adjustments(row).TargetMinutes != 18 {
		t.Fatal("caller mutated cached target")
	}
	f.teams[1].Minutes[7] = 20
	if *f.adjustments(row).TargetMinutes != 18 {
		t.Fatal("immutable-slate cache not reused")
	}
	f.configureProduction(&predictor.Model{})
	if *f.adjustments(row).TargetMinutes != 20 {
		t.Fatal("model setup retained stale cache")
	}
}

func TestFastDetailsRetainsNumericForecastAndPrimarySensitivity(t *testing.T) {
	f := &rotationForecast{contextual: true, teams: map[int]rotation.Allocation{1: {Valid: true, Minutes: map[int]float64{7: 18}}}}
	base := predictor.Pred{Minutes: 30, Rate: [data.NStats]float64{.7, .2, .1, .08}}
	for i := range base.MinNodes {
		base.MinNodes[i] = 30
	}
	row := &feat.Row{G: data.PlayerGame{PlayerID: 7, TeamID: 1}}
	s := scored{PlayerID: 7, Stat: data.Points, Side: "UNDER", Line: 15.5}
	before := f.adjust(base, row)
	full := f.workloadScenarios(s, base, row, .5, .5, combo.Corr{})
	f.fastDetails = true
	after := f.adjust(base, row)
	fast := f.workloadScenarios(s, base, row, .5, .5, combo.Corr{})
	if before != after || len(full) < 2 || len(fast) != 1 {
		t.Fatal("fast detail changed numeric forecast", before, after, full, fast)
	}
	var primary *rotation.Scenario
	for i := range full {
		if full[i].Player == "Primary minutes forecast" {
			primary = &full[i]
		}
	}
	if primary == nil || *primary.Probability != *fast[0].Probability || primary.Minutes != fast[0].Minutes {
		t.Fatal("primary risk check changed", full, fast)
	}
}

func TestStableRotationIsNotIncomplete(t *testing.T){
 s:=play(1,data.Points,"OVER",.58)
 s.Rotation=&rotation.Context{TeamGames:10,TeamMinutes:240}
 if v2RotationUncertain(s){t.Fatal("stable baseline classified as missing")}
 s.Rotation.RelevantOut=[]int{42}
 if !v2RotationUncertain(s){t.Fatal("disrupted rotation passed")}
}
