package gameboard

import (
	"os"
	"path/filepath"
	"propsmodel/internal/gamepace"
	"testing"
)

func TestV2PaceGradesAllMarketsWithoutDuplicates(t *testing.T) {
	dir := t.TempDir()
	raw := `{"game":{"id":7,"date":"2026-11-10","status":"Final","home_team_id":1,"visitor_team_id":2,"home_team_score":110,"visitor_team_score":100},"player":{"id":1},"team":{"id":1},"pts":20,"reb":5,"ast":4,"fg3m":2,"min":"30","_stats_endpoint":"/nba/v1/stats","_stats_fetched_at":"2026-11-11T04:00:00Z"}` + "\n"
	os.WriteFile(filepath.Join(dir, "stats_2026.jsonl"), []byte(raw), 0600)
	rows := []Decision{}
	for _, m := range []struct {
		market, side string
		line         float64
	}{{"moneyline", "BOS", 0}, {"spread", "BOS", -5.5}, {"total", "Over", 205.5}} {
		rows = append(rows, Decision{Policy: gamepace.Policy, Date: "2026-11-10", At: "2026-11-10T18:00:00Z", Tip: "2026-11-10T23:00:00Z", GameID: 7, HomeID: 1, AwayID: 2, Home: "BOS", Away: "NYK", Market: m.market, Side: m.side, Line: m.line, Odds: -110, Book: "test", Prob: .6, Tier: "PAPER", QuoteAt: "2026-11-10T17:59:00Z", UpdatedAt: "2026-11-10T17:59:00Z"})
	}
	log, _ := recordFiles(gamepace.Policy)
	if e := writeJSONL(filepath.Join(dir, log), rows); e != nil {
		t.Fatal(e)
	}
	if e := Settle(dir); e != nil {
		t.Fatal(e)
	}
	results, e := LoadPolicyResults(dir, gamepace.Policy)
	if e != nil || len(results) != 3 {
		t.Fatal(results, e)
	}
	for _, r := range results {
		if r.Result != "WIN" || r.Policy != gamepace.Policy {
			t.Fatal(r)
		}
	}
	if e := Settle(dir); e != nil {
		t.Fatal(e)
	}
	again, _ := LoadPolicyResults(dir, gamepace.Policy)
	if len(again) != 3 {
		t.Fatal("duplicate results")
	}
}
