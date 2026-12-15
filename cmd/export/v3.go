package main

import "propsmodel/internal/v3"

func attachV3(site *Site, dir, date string, form Form) error {
	r, e := v3.ReportFor(dir, date)
	if e != nil {
		return e
	}
	enrich := func(rows []v3.PublicPick) {
		for i := range rows {
			a := rows[i].Analysis
			if a == nil || a.HistoryFrozen || form == nil {
				continue
			}
			p := rows[i].Entry
			games, _, _ := form(p.PlayerID, p.Stat, p.Date)
			for _, g := range games {
				if g.Date < p.Date {
					a.Recent = append(a.Recent, v3.RecentGame{Date: g.Date, Opp: g.Opp, Home: g.Home, Value: g.Value, Minutes: g.Minutes, Prior: g.Prior})
				}
			}
		}
	}
	enrich(r.Props)
	enrich(r.Combos)
	for archive := r.Archive; archive != nil; archive = archive.Archive {
		enrich(archive.Props)
		enrich(archive.Combos)
	}
	site.V3 = &r
	return nil
}
