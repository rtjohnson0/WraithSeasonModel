package opportunity

import (
	"math"
	"propsmodel/internal/data"
	"sort"
)

// CountEvidence is strictly pregame history. OutcomeVolume deliberately remains
// a separate postgame API so same-game tracking cannot enter this path.
type CountEvidence struct {
	Date                      string
	GameID                    int
	Minutes, Chances, Success float64
}

func (ix *Index) CountHistory(player int, stat data.Stat, before string) []CountEvidence {
	if ix == nil {
		return nil
	}
	out := []CountEvidence{}
	seen := map[int]bool{}
	for _, g := range ix.History[player] {
		age := data.DayNumber(before) - data.DayNumber(g.Date)
		if g.Date >= before || age <= 0 || age > 365 || seen[g.GameID] || g.Minutes <= 0 || !g.SourceFinal || !g.BoxScoreComplete {
			continue
		}
		ch := math.NaN()
		switch stat {
		case data.Threes:
			if g.ShootingComplete {
				ch = g.Fg3a
			}
		case data.Assists:
			if r, ok := ix.row(player, g.GameID, "passing", before); ok && r.Player == player && r.Game == g.GameID && r.Team == g.TeamID && r.Date == g.Date {
				ch = r.Value("potential_ast")
			}
		case data.Rebounds:
			if r, ok := ix.row(player, g.GameID, "rebounding", before); ok && r.Player == player && r.Game == g.GameID && r.Team == g.TeamID && r.Date == g.Date {
				ch = r.Value("reb_chances", "rebound_chances_total")
			}
		}
		y := g.Value(stat)
		if !finite(ch) || !finite(y) || ch < 0 || y < 0 || y > ch {
			continue
		}
		seen[g.GameID] = true
		out = append(out, CountEvidence{g.Date, g.GameID, g.Minutes, ch, y})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		return out[i].GameID < out[j].GameID
	})
	if len(out) > 40 {
		out = out[len(out)-40:]
	}
	return out
}

// ConversionPriors uses covered league-wide earlier opportunities, not future
// makes or the current player's final result. No unknown field becomes a zero.
func (ix *Index) ConversionPriors(before string) [data.NStats]float64 {
	var a, b [data.NStats]float64
	if ix == nil {
		return a
	}
	ids := []int{}
	for id := range ix.History {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	for _, id := range ids {
		for _, s := range []data.Stat{data.Rebounds, data.Assists, data.Threes} {
			k := data.StatIndex(s)
			for _, r := range ix.CountHistory(id, s, before) {
				if data.DayNumber(before)-data.DayNumber(r.Date) <= 90 {
					a[k] += r.Success
					b[k] += r.Chances
				}
			}
		}
	}
	for k := range a {
		if b[k] >= 200 {
			a[k] /= b[k]
		} else {
			a[k] = 0
		}
	}
	return a
}
