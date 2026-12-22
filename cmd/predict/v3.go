package main

import (
	"fmt"
	"math"
 "sort"
	"propsmodel/internal/bets"
	"propsmodel/internal/predictor"
	"propsmodel/internal/props"
	"propsmodel/internal/replay"
	"propsmodel/internal/v3"
	"time"
)

// Canonical question stays at the closest consensus line. For competing
// quotes on that line, select the lowest paired implied-probability sum
// (book margin), then freshest source, then deterministic vendor. Never
// combine prices from separate books or select by a future result.
func preferReplayQuote(l props.Line, old replay.Record, median float64) bool {
 a,b:=math.Abs(l.Line-median),math.Abs(old.Line-median)
 if math.Abs(a-b)>1e-9{return a<b}
 // When equally close but different thresholds, keep a deterministic line.
 if l.Line!=old.Line{return l.Line<old.Line}
 valid:=func(o,u int)bool{return (o<=-100||o>=100)&&(u<=-100||u>=100)}
 av,bv:=valid(l.OverOdds,l.UnderOdds),valid(old.OverOdds,old.UnderOdds)
 if av!=bv{return av}
 if av{
  a=bets.Implied(l.OverOdds)+bets.Implied(l.UnderOdds)
  b=bets.Implied(old.OverOdds)+bets.Implied(old.UnderOdds)
  if math.Abs(a-b)>1e-9{return a<b}
 }
 freshness:=func(a,b string)int{
  x,xe:=time.Parse(time.RFC3339Nano,a);y,ye:=time.Parse(time.RFC3339Nano,b)
  if xe==nil&&ye!=nil{return 1};if xe!=nil&&ye==nil{return -1}
  if xe==nil&&ye==nil{if x.After(y){return 1};if x.Before(y){return -1}}
  return 0
 }
 if c:=freshness(l.UpdatedAt,old.UpdatedAt);c!=0{return c>0}
 if c:=freshness(l.CapturedAt,old.QuoteAt);c!=0{return c>0}
 return l.Vendor<old.Book
}

// Combos use only actual paired combo quotes and the same player's frozen V2
// features. A missing combo quote never becomes a sum of single-stat lines.
func v3Sources(records []replay.Record, lines []props.Line) []replay.Record {
	out := append([]replay.Record(nil), records...)
	players := map[[2]int]replay.Record{}
	for _, r := range records {
		players[[2]int{r.Row.G.GameID, r.Row.G.PlayerID}] = r
	}
	views := props.MarketViews(lines)
	best := map[props.MarketKey]replay.Record{}
	for _, l := range lines {
		if !l.Stat.IsCombo() || l.OverOdds == 0 || l.UnderOdds == 0 {
			continue
		}
		r, ok := players[[2]int{l.GameID, l.PlayerID}]
		if !ok {
			continue
		}
		k := props.MarketKey{Game: l.GameID, Player: l.PlayerID, Stat: string(l.Stat)}
		view := views[k]
		r.Stat = l.Stat
		r.Line = l.Line
		r.Book = l.Vendor
		r.QuoteAt = l.CapturedAt
		r.UpdatedAt = l.UpdatedAt
		r.OverOdds = l.OverOdds
		r.UnderOdds = l.UnderOdds
		r.BookCount = view.Books
		r.Market = bets.MarketOver(l.OverOdds, l.UnderOdds)
		old, exists := best[k]
		if !exists || preferReplayQuote(l,old,view.Median) {
			best[k] = r
		}
	}
	keys:=make([]props.MarketKey,0,len(best))
 for k:=range best{keys=append(keys,k)}
 sort.Slice(keys,func(i,j int)bool{a,b:=keys[i],keys[j];if a.Game!=b.Game{return a.Game<b.Game};if a.Player!=b.Player{return a.Player<b.Player};return a.Stat<b.Stat})
 for _,k:=range keys{out=append(out,best[k])}
	return out
}
func captureV3(dir,date string, m *predictor.Model, records []replay.Record, combos []props.Line) (added,excluded int, failure error) {
 games:=map[int]v3.CaptureGame{}
 defer func(){if err:=v3.SaveCaptureHealth(dir,date,games,failure!=nil,time.Now().UTC());err!=nil{fmt.Println("note: V3 capture receipt unavailable:",err)}}()
 sources:=v3Sources(records,combos)
 for _,r:=range sources{id:=r.Row.G.GameID;g:=games[id];g.Sources++;games[id]=g}
	if len(records) == 0 {
		return 0, 0, nil
	}
	start := time.Now().UTC()
	engine, e := v3.New(dir, records[0].Date, m, start)
	if e != nil {
		return 0, 0, e
	}
	fmt.Printf("V3 engine initialized in %s\n", time.Since(start).Round(time.Millisecond))
	stage := time.Now()
	var rows []v3.Forecast
	skipped := 0
	reasons := map[string]int{}

	for _, r := range sources {
		f, e := engine.Build(r, time.Now().UTC())
		if e != nil {
			reasons[e.Error()]++
			skipped++
			continue
		}
		f.LoggedAt = time.Now().UTC().Format(time.RFC3339Nano)
		if !v3.Valid(f) {
			reasons["completion integrity/freshness"]++
			skipped++
			continue
		}
		rows = append(rows, f)
	}
	fmt.Printf("V3 build: %d/%d source forecasts in %s\n", len(rows), len(sources), time.Since(stage).Round(time.Millisecond))
	stage = time.Now()
	beforeJoint := len(rows)
	rows, e = engine.Enhance(rows, sources, time.Now().UTC())
	if e != nil {
		return 0, skipped, e
	}
	if len(rows) < beforeJoint {
		missing := beforeJoint - len(rows)
		skipped += missing
		reasons["joint-stage integrity/freshness"] += missing
	}
	fmt.Printf("V3 enhance: %d/%d forecasts in %s\n", len(rows), beforeJoint, time.Since(stage).Round(time.Millisecond))
	stage = time.Now()
	v3.Rank(rows)
	completed := time.Now().UTC().Format(time.RFC3339Nano)
	ready := rows[:0]
	for _, f := range rows {
		f.LoggedAt = completed
		if v3.Valid(f) {
			ready = append(ready, f)
		} else {
			reasons["expired after slate ranking"]++
			skipped++
		}
	}
	fmt.Printf("V3 rank and verify: %d ready in %s\n", len(ready), time.Since(stage).Round(time.Millisecond))
	stage = time.Now()
	if skipped > 0 {
		fmt.Println("V3 capture exclusions:", reasons)
	}
	if e := v3.FreezeFirstShortlist(dir, ready); e != nil {
		return 0, skipped, fmt.Errorf("V3 shortlist: %w", e)
	}
	n, e := v3.Append(dir, ready)
	if e != nil {
		return n, skipped, fmt.Errorf("V3 capture: %w", e)
	}
	if len(ready)>0 {if e:=v3.SaveLiveBoard(dir,records[0].Date,ready,time.Now().UTC());e!=nil{return n,skipped,e}}
 for _,f:=range ready{g:=games[f.GameID];g.Ready++;games[f.GameID]=g}
	fmt.Printf("V3 persist: %d new frozen forecasts in %s\n", n, time.Since(stage).Round(time.Millisecond))
 return n, skipped, nil
}
