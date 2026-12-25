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
	rows += `{"_stats_endpoint":"/nba/v1/stats","_stats_fetched_at":"2026-12-15T04:00:00Z","player":{"id":2,"first_name":"Other","last_name":"Player"},"team":{"id":2,"abbreviation":"NYK"},"game":{"id":1,"date":"2026-12-11","status":"Final","home_team_id":1,"visitor_team_id":2,"home_team_score":110,"visitor_team_score":100},"min":"32","pts":3,"reb":8,"ast":7,"fg3m":0,"blk":1,"fg3a":6,"fga":17,"fta":4}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "stats_2026.jsonl"), []byte(rows), 0600); err != nil {
		t.Fatal(err)
	}
	_, _, form, opponent := loadFormWithOpponentHistory(dir)
	if form == nil {
		t.Fatal("missing form")
	}
	games, _, _ := form(1, "pr", "2026-12-14")
	if len(games) != 2 || games[0].Date != "2026-12-11" || games[1].Date != "2026-12-13" {
		t.Fatal(games)
	}
	h := opponent(1, "pr", "2026-12-14", 4, "NYK")
	if h == nil || h.Frozen || len(h.Games) != 2 || h.Games[0].Value != 8 {
		t.Fatalf("wrong opponent history: %+v", h)
	}
	for _, g := range games {
		if g.Value != 8 || g.Minutes != 32 {
			t.Fatal("combo or zero-valued component lost", g)
		}
	}
}

func TestOpponentFromMatchup(t *testing.T) {
	for _, tc := range []struct{ team, matchup, want string }{
		{"BOS", "NYK @ BOS", "NYK"},
		{"NYK", "NYK @ BOS", "BOS"},
		{"GSW", "NYK @ BOS", ""},
		{"BOS", "BOS @ BOS", ""},
		{"BOS", "", ""},
	} {
		if got := opponentFromMatchup(tc.team, tc.matchup); got != tc.want {
			t.Errorf("%q / %q: got %q want %q", tc.team, tc.matchup, got, tc.want)
		}
	}
}
