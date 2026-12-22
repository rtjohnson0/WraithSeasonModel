package main

import (
	"propsmodel/internal/data"
	"propsmodel/internal/props"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"testing"
)

func TestV3CombosRequirePlayerFeaturesAndRealPairedQuotes(t *testing.T) {
	rs := []replay.Record{{Stat: data.Points, Row: replay.Row{G: data.PlayerGame{GameID: 7, PlayerID: 1}}}}
	lines := []props.Line{{GameID: 7, PlayerID: 1, Stat: data.PR, Line: 20.5, OverOdds: -110, UnderOdds: -110, Vendor: "a"}, {GameID: 7, PlayerID: 1, Stat: data.PR, Line: 21.5, OverOdds: -110, UnderOdds: -110, Vendor: "b"}, {GameID: 7, PlayerID: 1, Stat: data.PR, Line: 22.5, OverOdds: -110, UnderOdds: -110, Vendor: "c"}, {GameID: 7, PlayerID: 2, Stat: data.PR, Line: 20.5, OverOdds: -110, UnderOdds: -110, Vendor: "a"}, {GameID: 7, PlayerID: 1, Stat: data.PA, Line: 20.5, OverOdds: -110, Vendor: "a"}}
	out := v3Sources(rs, lines)
	if len(out) != 2 || out[1].Stat != data.PR || out[1].Line != 21.5 || out[1].BookCount != 3 {
		t.Fatal(out)
	}
}

func TestFullRotationIncludesUnchangedPlayersAndDoesNotShareCacheSlices(t *testing.T) {
	f := &rotationForecast{teams: map[int]rotation.Allocation{1: {Valid: true, Baseline: map[int]float64{1: 30, 2: 24}, Minutes: map[int]float64{1: 34, 2: 24}}}}
	got := f.fullRotation(1)
	if len(got) != 2 || got[1].PlayerID != 2 || got[1].Baseline != 24 || got[1].Projected != 24 {
		t.Fatal(got)
	}
	got[0].Projected = 99
	if f.fullRotation(1)[0].Projected != 34 {
		t.Fatal("snapshot cache mutated")
	}
}


func TestCanonicalReplayQuotePrefersLowerPairedMarginAndExactLine(t *testing.T){
 old:=replay.Record{Line:20.5,Book:"a",OverOdds:-130,UnderOdds:-110,UpdatedAt:"2026-12-22T17:00:00Z"}
 q:=props.Line{Line:20.5,Vendor:"z",OverOdds:-105,UnderOdds:-105,UpdatedAt:"2026-12-22T16:59:00Z"}
 if !preferReplayQuote(q,old,20.5){t.Fatal("lower paired margin should win")}
 q.Line=21.5
 if preferReplayQuote(q,old,20.5){t.Fatal("off-consensus line replaced canonical question")}
 q.Line=20.5;q.OverOdds=-130;q.UnderOdds=-110
 if preferReplayQuote(q,old,20.5){t.Fatal("older equal-price quote won")}
 q.UpdatedAt="2026-12-22T17:01:00Z"
 if !preferReplayQuote(q,old,20.5){t.Fatal("fresher equal-price quote lost")}
}
