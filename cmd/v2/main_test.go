package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"propsmodel/internal/picklog"
	"testing"
)

func TestV2GradesResearchCombosAndKeepsSinglesSeparate(t *testing.T) {
	dir := t.TempDir()
	raw := `{"_stats_fetched_at":"2026-11-11T04:00:00Z","_stats_endpoint":"/nba/v1/stats","min":"30","pts":20,"reb":7,"ast":5,"fg3m":2,"player":{"id":2,"first_name":"Test","last_name":"Player"},"team":{"id":1,"abbreviation":"BOS"},"game":{"id":7,"date":"2026-11-10","status":"Final","home_team_id":1,"visitor_team_id":2}}` + "\n"
	if e := os.WriteFile(filepath.Join(dir, "stats_2026.jsonl"), []byte(raw), 0600); e != nil {
		t.Fatal(e)
	}
	os.WriteFile(filepath.Join(dir, "v2.json"), []byte(`{"date":"2026-11-11","info":{"policy":"rotation-v5"}}`), 0600)
	entries := []picklog.Entry{}
	for _, c := range []struct {
		stat, side string
		line       float64
	}{{"pra", "OVER", 31.5}, {"pr", "UNDER", 26.5}, {"pa", "OVER", 25}, {"ra", "UNDER", 12.5}, {"points", "OVER", 19.5}} {
		entries = append(entries, picklog.Entry{Date: "2026-11-10", LoggedAt: "2026-11-10T18:00:00Z", Tip: "2026-11-10T23:00:00Z", QuoteAt: "2026-11-10T17:59:00Z", SourceUpdatedAt: "2026-11-10T17:58:00Z", AuditVersion: 2, Period: "game", GameID: 7, PlayerID: 2, Player: "Test Player", Team: "BOS", Stat: c.stat, Side: c.side, Line: c.line, Prob: .6, Odds: -110, Book: "test", Tier: "COMBORESEARCH"})
	}
	pending := entries[0]
	pending.GameID = 8
	pending.Stat = "pra"
	entries = append(entries, pending)
	f, e := os.Create(filepath.Join(dir, "v2_guardedlog.jsonl"))
	if e != nil {
		t.Fatal(e)
	}
	for _, r := range entries {
		if e = json.NewEncoder(f).Encode(r); e != nil {
			t.Fatal(e)
		}
	}
	f.Close()
	settle(dir, false)
	rows, e := picklog.LoadSettled(filepath.Join(dir, "v2_guardedsettled.jsonl"))
	if e != nil {
		t.Fatal(e)
	}
	want := map[string]string{"pra": "WIN", "pr": "LOSS", "pa": "PUSH", "ra": "WIN", "points": "WIN"}
	if len(rows) != 5 {
		t.Fatal("missing finals should remain pending", len(rows))
	}
	for _, r := range rows {
		if !r.Verified() || r.Result != want[r.Stat] || r.Units != 0 {
			t.Fatal(r)
		}
	}
	settle(dir, false)
	again, e := picklog.LoadSettled(filepath.Join(dir, "v2_guardedsettled.jsonl"))
	if e != nil || len(again) != len(rows) {
		t.Fatal("regrading duplicated results", again, e)
	}
}
