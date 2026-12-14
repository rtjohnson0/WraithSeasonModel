package opportunity

import (
	"fmt"
	"math"
	"propsmodel/internal/data"
	"testing"
	"time"
)

func countFixture() *Index {
	ix := &Index{History: map[int][]data.PlayerGame{}, Rows: map[Key]Observation{}, AsOf: time.Date(2026, 12, 4, 18, 0, 0, 0, time.UTC)}
	for d := 1; d <= 10; d++ {
		ix.History[1] = append(ix.History[1], data.PlayerGame{PlayerID: 1, GameID: d, Date: fmt.Sprintf("2026-11-%02d", d), Minutes: 30, Fg3a: 6, Fg3m: 2, Ast: 4, ShootingComplete: true})
	}
	return ix
}
func TestCountModelsUseEarlierVolumeAndConversion(t *testing.T) {
	ix := countFixture()
	m := ix.FitCount(1, data.Threes, "2026-11-11")
	if !m.Available || m.Games != 10 || math.Abs(m.ChanceRate-.2) > 1e-9 {
		t.Fatal(m)
	}
	mu, v := m.Moments(30)
	if mu <= 0 || v <= mu {
		t.Fatal("conversion uncertainty omitted", mu, v)
	}
	future := ix.History[1][0]
	future.Date = "2026-11-11"
	future.GameID = 99
	future.Fg3a = 99
	future.Fg3m = 99
	ix.History[1] = append(ix.History[1], future)
	if ix.FitCount(1, data.Threes, "2026-11-11") != m {
		t.Fatal("same-day leakage")
	}
	if ix.FitCount(1, data.Assists, "2026-11-11").Available {
		t.Fatal("missing potential assists invented")
	}
	for _, g := range ix.History[1][:10] {
		v := 8.
		ix.Rows[Key{Player: 1, Game: g.GameID, Type: "passing"}] = Observation{Captured: "2026-12-04T12:00:00Z", Date: g.Date, Stats: map[string]*float64{"potential_ast": &v}}
	}
	if !ix.FitCount(1, data.Assists, "2026-12-04").Available {
		t.Fatal("covered assists missing")
	}
	ix.AsOf = time.Date(2026, 11, 11, 18, 0, 0, 0, time.UTC)
	if ix.FitCount(1, data.Assists, "2026-11-11").Available {
		t.Fatal("future tracking used")
	}
}

func TestReboundCountModelRequiresRealEarlierChanceCounts(t *testing.T) {
	ix := countFixture()
	if ix.FitCount(1, data.Rebounds, "2026-12-04").Available {
		t.Fatal("invented rebound chances")
	}
	for i, g := range ix.History[1] {
		g.Reb = 6
		ix.History[1][i] = g
		v := 12.
		ix.Rows[Key{Player: 1, Game: g.GameID, Type: "rebounding"}] = Observation{Date: g.Date, Captured: "2026-12-04T12:00:00Z", Stats: map[string]*float64{"reb_chances": &v}}
	}
	m := ix.FitCount(1, data.Rebounds, "2026-12-04")
	if !m.Available || m.Games != 10 || m.ChanceRate <= 0 {
		t.Fatal(m)
	}
	ix.AsOf = time.Date(2026, 11, 11, 18, 0, 0, 0, time.UTC)
	if ix.FitCount(1, data.Rebounds, "2026-11-11").Available {
		t.Fatal("future chance coverage leaked")
	}
}
