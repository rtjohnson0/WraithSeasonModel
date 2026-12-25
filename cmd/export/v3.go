package main

import (
	"strings"

	"propsmodel/internal/picklog"
	"propsmodel/internal/v3"
)

// Resolve the opponent only if the captured team is actually in the matchup.
func opponentFromMatchup(team, matchup string) string {
	teams := strings.Split(matchup, "@")
	if len(teams) != 2 {
		return ""
	}
	team = strings.ToUpper(strings.TrimSpace(team))
	away, home := strings.ToUpper(strings.TrimSpace(teams[0])), strings.ToUpper(strings.TrimSpace(teams[1]))
	if away == "" || home == "" || away == home {
		return ""
	}
	if team == away {
		return home
	}
	if team == home {
		return away
	}
	return ""
}

func attachV3(site *Site, dir, date string, form Form, opponentForm OpponentForm) error {
	r, e := v3.ReportFor(dir, date)
	if e != nil {
		return e
	}
	for report := &r; report != nil; report = report.Archive {
		type gameKey struct {
			date string
			id   int
		}
		matchups := map[gameKey]string{}
		for _, g := range site.Board.Games {
			matchups[gameKey{site.Board.Date, g.ID}] = g.Matchup
		}
		for _, g := range report.Games {
			matchups[gameKey{g.Date, g.GameID}] = g.Away + " @ " + g.Home
		}
		if b := report.GameBoard; b != nil {
			for _, g := range b.Games {
				matchups[gameKey{b.Date, g.ID}] = g.Away + " @ " + g.Home
			}
		}
		opponent := func(p picklog.Entry) string {
			if v := opponentFromMatchup(p.Team, p.Matchup); v != "" {
				return v
			}
			return opponentFromMatchup(p.Team, matchups[gameKey{p.Date, p.GameID}])
		}
		enrich := func(rows []v3.PublicPick) {
			for i := range rows {
				p := rows[i].Entry
				a := rows[i].Analysis
				if a == nil {
					a = &v3.CardAnalysis{}
					rows[i].Analysis = a
				}
				if !a.HistoryFrozen && len(a.Recent) == 0 && form != nil {
					games, _, _ := form(p.PlayerID, p.Stat, p.Date)
					for _, g := range games {
						if g.Date < p.Date {
							a.Recent = append(a.Recent, v3.RecentGame{Date: g.Date, Opp: g.Opp, Home: g.Home, Value: g.Value, Minutes: g.Minutes, Prior: g.Prior})
						}
					}
				}
				if a.OpponentHistory == nil && opponentForm != nil {
					if opp := opponent(p); opp != "" {
						a.OpponentHistory = opponentForm(p.PlayerID, p.Stat, p.Date, p.GameID, opp)
					}
				}
			}
		}
		enrich(report.Props)
		enrich(report.Combos)
		enrich(report.SavedProps)
		enrich(report.SavedCombos)
		if report.LiveProps != nil {
			enrich(*report.LiveProps)
		}
		if report.LiveCombos != nil {
			enrich(*report.LiveCombos)
		}
	}
	site.V3 = &r
	return nil
}
