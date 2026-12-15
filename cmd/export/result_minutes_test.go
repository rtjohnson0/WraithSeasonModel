package main

import (
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/picklog"
	"propsmodel/internal/settlement"
	"testing"
)

func TestResultMinutesAreVerifiedForSinglesAndCombos(t *testing.T) {
	dir := t.TempDir()
	row := `{"_stats_endpoint":"/nba/v1/stats","_stats_fetched_at":"2026-12-15T04:00:00Z","player":{"id":1,"first_name":"Test","last_name":"Player"},"team":{"id":1,"abbreviation":"BOS"},"game":{"id":10,"date":"2026-12-14","status":"Final","home_team_id":1,"visitor_team_id":2},"min":"31:30","pts":7,"reb":5,"ast":3,"fg3m":0}`
	if err := os.WriteFile(filepath.Join(dir, "stats_2026.jsonl"), []byte(row+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	ix, err := settlement.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	e := picklog.Entry{AuditVersion: 2, Date: "2026-12-14", GameID: 10, PlayerID: 1, Player: "Test Player", Team: "BOS", Period: "game", Side: "OVER", Stat: "points", Line: 6.5, ProjMean: 8, ProjMin: 34}
	single := ix.Grade(e, 0)
	if !single.Verified() {
		t.Fatal(single)
	}
	e.Stat = "pr"
	e.Line = 10.5
	e.ProjMean = 13
	combo := ix.Grade(e, 0)
	if !combo.Verified() {
		t.Fatal(combo)
	}
	rec := buildRecord([]picklog.Settled{single}, 10)
	combos := buildComboRecord([]picklog.Settled{combo}, 10)
	enrichResultMinutes(rec.Recent, ix)
	enrichResultMinutes(combos.Recent, ix)
	for _, r := range []Result{rec.Recent[0], combos.Recent[0]} {
		if r.ActualMinutes == nil || math.Abs(*r.ActualMinutes-31.5) > 1e-8 || r.ProjectedMinutes != 34 {
			t.Fatal(r)
		}
	}
	mismatched := rec.Recent[0]
	mismatched.Actual = 999
	mismatched.ActualMinutes = nil
	missing := rec.Recent[0]
	missing.entry.PlayerID = 999
	missing.ActualMinutes = nil
	pending := rec.Recent[0]
	pending.Result = "REVIEW"
	pending.ActualMinutes = nil
	rows := []Result{mismatched, missing, pending}
	enrichResultMinutes(rows, ix)
	for _, r := range rows {
		if r.ActualMinutes != nil {
			t.Fatal("unverified workload displayed", r)
		}
	}
}
