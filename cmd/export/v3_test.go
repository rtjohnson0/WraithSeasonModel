package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestV3DisplayHistoryRequiresEarlierCompleteFinals(t *testing.T) {
	dir := t.TempDir()
	var rows string
	for i := 1; i <= 4; i++ {
		status := "Final"
		if i == 2 {
			status = "In Progress"
		}
		rows += fmt.Sprintf(`{"_stats_endpoint":"/nba/v1/stats","_stats_fetched_at":"2026-12-15T04:00:00Z","player":{"id":1,"first_name":"Test","last_name":"Player"},"team":{"id":1,"abbreviation":"BOS"},"game":{"id":%d,"date":"2026-12-%02d","status":%q,"home_team_id":1,"visitor_team_id":2,"home_team_score":110,"visitor_team_score":100},"min":"32","pts":0,"reb":8,"ast":7,"fg3m":0,"blk":1,"fg3a":6,"fga":17,"fta":4}`+"\n", i, 10+i, status)
	}
	if err := os.WriteFile(filepath.Join(dir, "stats_2026.jsonl"), []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	_, _, form := loadForm(dir)
	if form == nil {
		t.Fatal("missing form")
	}
	games, _, _ := form(1, "pr", "2026-12-14")
	if len(games) != 2 || games[0].Date != "2026-12-11" || games[1].Date != "2026-12-13" {
		t.Fatal(games)
	}
	for _, g := range games {
		if g.Value != 8 || g.Minutes != 32 {
			t.Fatal("combo or zero-valued component lost", g)
		}
	}
}
