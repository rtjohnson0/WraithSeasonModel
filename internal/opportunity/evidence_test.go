package opportunity

import (
	"propsmodel/internal/data"
	"testing"
	"time"
)

func TestCountHistoryRetainsZeroAndRejectsFutureOrLateTracking(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, "2026-12-10T18:00:00Z")
	g := data.PlayerGame{PlayerID: 1, GameID: 1, TeamID: 2, Date: "2026-12-09", Minutes: 30, Ast: 0, SourceFinal: true, BoxScoreComplete: true}
	value := 8.
	ix := &Index{AsOf: at, History: map[int][]data.PlayerGame{1: {g, g}}, Rows: map[Key]Observation{{Player: 1, Game: 1, Type: "passing"}: {Player: 1, Game: 1, Team: 2, Date: g.Date, Captured: "2026-12-10T04:00:00Z", Stats: map[string]*float64{"potential_ast": &value}}}}
	rows := ix.CountHistory(1, data.Assists, "2026-12-10")
	if len(rows) != 1 || rows[0].Success != 0 || rows[0].Chances != 8 {
		t.Fatal(rows)
	}
	r := ix.Rows[Key{Player: 1, Game: 1, Type: "passing"}]
	r.Captured = "2026-12-11T04:00:00Z"
	ix.Rows[Key{Player: 1, Game: 1, Type: "passing"}] = r
	if len(ix.CountHistory(1, data.Assists, "2026-12-10")) != 0 {
		t.Fatal("later tracking leaked")
	}
	g.Date = "2026-12-10"
	ix.History[1] = []data.PlayerGame{g}
	if len(ix.CountHistory(1, data.Assists, "2026-12-10")) != 0 {
		t.Fatal("same-day volume leaked")
	}
}
