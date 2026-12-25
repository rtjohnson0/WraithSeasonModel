package v3

import (
	"sort"
	"time"

	"propsmodel/internal/data"
)

// OpponentHistory is descriptive box-score history, not a predictive adjustment.
// A present empty Games slice means no verified meetings in the available history.
type OpponentHistory struct {
	Opponent string       `json:"opponent"`
	Games    []RecentGame `json:"games"`
	Frozen   bool         `json:"frozen"`
}

// OpponentHistoryFor searches the full available player history, including
// previous teams and seasons. A zero capture time permits refreshed display
// history; otherwise only evidence available before forecast capture qualifies.
func OpponentHistoryFor(hist []data.PlayerGame, pid, opp int, name string, stat data.Stat, date string, gameID int, at time.Time) *OpponentHistory {
	if pid <= 0 || opp <= 0 || name == "" || data.DayNumber(date) == 0 {
		return nil
	}
	out := &OpponentHistory{Opponent: name, Games: []RecentGame{}, Frozen: !at.IsZero()}
	candidates := make([]data.PlayerGame, 0)
	for _, g := range hist {
		if g.PlayerID != pid || g.GameID <= 0 || g.GameID == gameID || data.DayNumber(g.Date) == 0 || g.Date >= date || opponentID(g) != opp || !g.SourceFinal || !g.BoxScoreComplete || !g.AnalyticsReady || !finite(g.Minutes) || g.Minutes <= 0 {
			continue
		}
		valid := true
		for _, s := range parts(stat) {
			v := g.Value(s)
			if !finite(v) || v < 0 {
				valid = false
			}
		}
		if !valid {
			continue
		}
		if !at.IsZero() {
			stamp, err := time.Parse(time.RFC3339Nano, g.SourceFetchedAt)
			if err != nil || !stamp.Before(at) {
				continue
			}
		}
		candidates = append(candidates, g)
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].Date != candidates[j].Date {
			return candidates[i].Date > candidates[j].Date
		}
		if candidates[i].GameID != candidates[j].GameID {
			return candidates[i].GameID > candidates[j].GameID
		}
		return candidates[i].SourceFetchedAt > candidates[j].SourceFetchedAt
	})
	seen := map[int]bool{}
	for _, g := range candidates {
		if seen[g.GameID] {
			continue
		}
		seen[g.GameID] = true
		out.Games = append(out.Games, RecentGame{Date: g.Date, GameID: g.GameID, Opp: name, Home: g.TeamID == g.HomeTeamID, Value: g.Value(stat), Minutes: g.Minutes, Prior: g.Season != data.SeasonOf(date)})
		if len(out.Games) == 5 {
			break
		}
	}
	// Match the existing recent-form chronological display.
	for i, j := 0, len(out.Games)-1; i < j; i, j = i+1, j-1 {
		out.Games[i], out.Games[j] = out.Games[j], out.Games[i]
	}
	return out
}
