package v3

import (
	"math"
	"propsmodel/internal/picklog"
	"sort"
	"time"
)

// RepairScore is a paired, observational forward comparison. It is never
// used to rewrite earlier selections or automatically promote a model.
type RepairScore struct {
	Name string `json:"name"`
	N int `json:"n"`
	Days int `json:"days"`
	Pending int `json:"pending"`
	Pushes int `json:"pushes"`
	PriorHits int `json:"priorHits"`
	RefreshHits int `json:"refreshHits"`
	MarketHits int `json:"marketHits"`
	V2Hits int `json:"v2Hits"`
	PriorLoss float64 `json:"priorLoss"`
	RefreshLoss float64 `json:"refreshLoss"`
	MarketLoss float64 `json:"marketLoss"`
	V2Loss float64 `json:"v2Loss"`
	PriorBrier float64 `json:"priorBrier"`
	RefreshBrier float64 `json:"refreshBrier"`
	days map[string]bool
}

func addRepairScores(groups map[string]*RepairScore, f Forecast, g picklog.Settled, category string) {
	if f.Next == nil || f.Next.Production == nil || f.Next.Production.BeforeRepair == nil {
		return
	}
	prior := f.Next.Production.BeforeRepair.Over
	current := f.Variants["full"]
	names := []string{category+"/all", category+"/"+f.Stat, category+"/day/"+f.Date, category+"/direction/"+f.Side}
	if f.Tier == "PAPER" {
		// PAPER is the captured backend tier, not the dynamic UI shortlist.
		names = append(names, category+"/captured-paper")
	}
	stamp, err := time.Parse(time.RFC3339Nano, g.SourceFetchedAt)
	tip, te := time.Parse(time.RFC3339Nano, f.Tip)
	verified := err == nil && te == nil && !stamp.Before(tip) && g.Verified() &&
		g.GameID == f.GameID && g.PlayerID == f.PlayerID && g.Stat == f.Stat &&
		g.LoggedAt == f.LoggedAt && g.Line == f.Line && g.Side == f.Side && finite(g.Actual)
	for _, name := range names {
		s := groups[name]
		if s == nil {
			s = &RepairScore{Name:name, days:map[string]bool{}}
			groups[name] = s
		}
		if verified && g.Actual == f.Line && g.Result == "PUSH" {
			s.Pushes++
			continue
		}
		win := (f.Side == "OVER" && g.Actual > f.Line) || (f.Side == "UNDER" && g.Actual < f.Line)
		if !verified || (g.Result != "WIN" && g.Result != "LOSS") || g.Actual == f.Line || win != (g.Result == "WIN") {
			s.Pending++
			continue
		}
		y := 0.
		if g.Actual > f.Line { y = 1 }
		s.N++
		s.days[f.Date] = true
		s.Days = len(s.days)
		add := func(p float64, hits *int, loss *float64) {
			if (p >= .5 && y == 1) || (p < .5 && y == 0) { *hits++ }
			p = clamp(p,.001,.999)
			*loss += -y*math.Log(p)-(1-y)*math.Log1p(-p)
		}
		add(prior,&s.PriorHits,&s.PriorLoss)
		add(current,&s.RefreshHits,&s.RefreshLoss)
		add(f.MarketOver,&s.MarketHits,&s.MarketLoss)
		add(f.BaselineOver,&s.V2Hits,&s.V2Loss)
		s.PriorBrier += (prior-y)*(prior-y)
		s.RefreshBrier += (current-y)*(current-y)
	}
}
func finishRepairScores(groups map[string]*RepairScore) []RepairScore {
	keys := []string{}
	for k := range groups { keys = append(keys,k) }
	sort.Strings(keys)
	out := []RepairScore{}
	for _, k := range keys {
		s := *groups[k]
		if s.N > 0 {
			n := float64(s.N)
			s.PriorLoss /= n
			s.RefreshLoss /= n
			s.MarketLoss /= n
			s.V2Loss /= n
			s.PriorBrier /= n
			s.RefreshBrier /= n
		}
		out = append(out,s)
	}
	return out
}
