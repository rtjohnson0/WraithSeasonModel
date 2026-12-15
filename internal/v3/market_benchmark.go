package v3

import (
 "math"
 "propsmodel/internal/data"
 "propsmodel/internal/picklog"
 "sort"
 "time"
)

// Separate matched comparisons on verified outcomes. Equal-weight hypothetical
// results at the frozen original price, never actual customer returns.
type MarketBenchmark struct {
 Name string `json:"name"`
 N int `json:"n"`
 Days int `json:"days"`
 Wins int `json:"wins"`
 Losses int `json:"losses"`
 Pushes int `json:"pushes"`
 Pending int `json:"pending"`
 PaperUnits float64 `json:"paperUnits"`
 PaperROI float64 `json:"paperROI"`
 ModelLoss float64 `json:"modelLoss"`
 BookLoss float64 `json:"bookLoss"`
 ModelBrier float64 `json:"modelBrier"`
 BookBrier float64 `json:"bookBrier"`
 days map[string]bool
}

func benchmarkGrade(f Forecast,g picklog.Settled)bool{
 stamp,err:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
 tip,te:=time.Parse(time.RFC3339Nano,f.Tip)
 if err!=nil||te!=nil||stamp.Before(tip)||!g.Verified()||g.GameID!=f.GameID||g.PlayerID!=f.PlayerID||g.Stat!=f.Stat||g.LoggedAt!=f.LoggedAt||g.Line!=f.Line||g.Side!=f.Side||g.Book!=f.Book||g.Odds!=f.Odds||!finite(g.Actual){return false}
 if g.Actual==f.Line{return g.Result=="PUSH"}
 win:=(f.Side=="OVER"&&g.Actual>f.Line)||(f.Side=="UNDER"&&g.Actual<f.Line)
 return (win&&g.Result=="WIN")||(!win&&g.Result=="LOSS")
}
func marketBenchmark(rows []Forecast,grades map[string]picklog.Settled,date string)[]MarketBenchmark{
 groups:=map[string]*MarketBenchmark{}
 seen:=map[string]bool{}
 ordered:=append([]Forecast(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{return ordered[i].LoggedAt<ordered[j].LoggedAt})
 for _,f:=range ordered{
  if f.Date>date||seen[key(f)]||!Valid(f){continue}
  seen[key(f)]=true
  category:="props";if data.Stat(f.Stat).IsCombo(){category="combos"}
  names:=[]string{category+"/all",category+"/"+f.Stat}
  if f.ShortlistRank>0{names=append(names,category+"/first-shortlist")}
  if f.Tier=="PAPER"{names=append(names,category+"/captured-paper")}
  age:=data.DayNumber(date)-data.DayNumber(f.Date)
  if age>=0&&age<30{names=append(names,category+"/30d")}
  g:=grades[key(f)]
  for _,name:=range names{
   s:=groups[name];if s==nil{s=&MarketBenchmark{Name:name,days:map[string]bool{}};groups[name]=s}
   if !benchmarkGrade(f,g){s.Pending++;continue}
   if g.Result=="PUSH"{s.Pushes++;continue}
   s.N++;s.days[f.Date]=true;s.Days=len(s.days)
   if g.Result=="WIN"{s.Wins++;s.PaperUnits+=picklog.Payout(f.Odds)}else{s.Losses++;s.PaperUnits--}
   y:=0.;if g.Actual>f.Line{y=1}
   p,q:=clamp(f.Variants["full"],.001,.999),clamp(f.MarketOver,.001,.999)
   loss:=func(p float64)float64{return -y*math.Log(p)-(1-y)*math.Log1p(-p)}
   s.ModelLoss+=loss(p);s.BookLoss+=loss(q)
   s.ModelBrier+=(p-y)*(p-y);s.BookBrier+=(q-y)*(q-y)
  }
 }
 keys:=[]string{};for k:=range groups{keys=append(keys,k)};sort.Strings(keys)
 out:=[]MarketBenchmark{}
 for _,k:=range keys{
  s:=*groups[k]
  if s.N>0{n:=float64(s.N);s.ModelLoss/=n;s.BookLoss/=n;s.ModelBrier/=n;s.BookBrier/=n}
  if s.N+s.Pushes>0{s.PaperROI=s.PaperUnits/float64(s.N+s.Pushes)}
  out=append(out,s)
 }
 return out
}
