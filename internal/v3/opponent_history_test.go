package v3

import (
	"fmt"
	"testing"
	"time"

	"propsmodel/internal/data"
)

func TestOpponentHistoryUsesFullVerifiedHistory(t *testing.T) {
	at := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	makeGame := func(id int, date string, team, opp int) data.PlayerGame {
		return data.PlayerGame{PlayerID: 7, GameID: id, Date: date, TeamID: team, HomeTeamID: opp, VisitorTeamID: team, Season: 2025, Minutes: 32, Pts: float64(id), Reb: 4, Ast: 3, SourceFinal: true, BoxScoreComplete: true, AnalyticsReady: true, SourceFetchedAt: "2026-12-24T12:00:00Z"}
	}
	hist := []data.PlayerGame{}
	for i := 1; i <= 6; i++ {
		hist = append(hist, makeGame(i, fmt.Sprintf("2025-12-%02d", i), 1, 2))
	}
	// More than ten recent games against other opponents; a prior team still counts.
	for i := 10; i <= 22; i++ {
		hist = append(hist, makeGame(i, fmt.Sprintf("2026-11-%02d", i), 3, 4))
	}
	hist = append(hist, makeGame(66, "2026-10-01", 3, 2), makeGame(66, "2026-10-01", 3, 2), makeGame(77, "2026-12-25", 3, 2))
	late := makeGame(88, "2026-12-23", 3, 2)
	late.SourceFetchedAt = "2026-12-25T13:00:00Z"
	hist = append(hist, late)
	incomplete := makeGame(99, "2026-12-24", 3, 2)
	incomplete.BoxScoreComplete = false
	hist = append(hist, incomplete)
	zero := makeGame(67, "2026-11-01", 3, 2)
	zero.Pts = 0
	hist = append(hist, zero)
	got := OpponentHistoryFor(hist, 7, 2, "BOS", data.Points, "2026-12-25", 77, at)
	if got == nil || !got.Frozen || len(got.Games) != 5 {
		t.Fatalf("bad history: %+v", got)
	}
	if got.Games[0].GameID != 4 || got.Games[3].GameID != 66 || got.Games[4].GameID != 67 || got.Games[4].Value != 0 {
		t.Fatalf("wrong meetings: %+v", got.Games)
	}
	small := OpponentHistoryFor(hist, 7, 4, "NYK", data.PRA, "2026-11-12", 0, time.Time{})
	if small == nil || small.Frozen || len(small.Games) != 2 || small.Games[0].Value != 17 {
		t.Fatalf("bad smaller combo history: %+v", small)
	}
	none := OpponentHistoryFor(hist, 7, 9, "LAL", data.Points, "2026-12-25", 0, time.Time{})
	if none == nil || none.Games == nil || len(none.Games) != 0 {
		t.Fatalf("missing explicit empty history: %+v", none)
	}
	if OpponentHistoryFor(hist, 7, 0, "", data.Points, "2026-12-25", 0, at) != nil {
		t.Fatal("unknown opponent should be unavailable")
	}
}
