package v3

import (
 "math"
 "path/filepath"
 "sort"
 "time"
 "propsmodel/internal/data"
)
type ScriptCoverage struct{
 Revision string `json:"revision"`
 Through string `json:"through"`
 Games int `json:"games"`
 SpreadGames [3]int `json:"spreadGames"`
 SpreadDates [3]int `json:"spreadDates"`
 MinutesSamples [4]int `json:"minutesSamples"`
 RateSamples [4][data.NStats]int `json:"rateSamples"`
}
type ScriptStudyScore struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 Dates int `json:"dates"`
 Resolved int `json:"resolved"`
 BaseLoss float64 `json:"baseLoss"`
 ControlLoss float64 `json:"controlLoss"`
 ScriptLoss float64 `json:"scriptLoss"`
 MarketLoss float64 `json:"marketLoss"`
 BaseBrier float64 `json:"baseBrier"`
 ScriptBrier float64 `json:"scriptBrier"`
 MeanMAE float64 `json:"meanMAE"`
 BaseMeanMAE float64 `json:"baseMeanMAE"`
 days map[string]bool
}
type ScriptStudyReport struct{
 Policy string `json:"policy"`
 AsOf string `json:"asOf"`
 Before string `json:"before"`
 Coverage []ScriptCoverage `json:"coverage"`
 Compared int `json:"compared"`
 Scores []ScriptStudyScore `json:"scores"`
 Note string `json:"note"`
}
func coverageFor(m ScriptFit)ScriptCoverage{
 c:=ScriptCoverage{Revision:m.Revision,Through:m.Through,Games:m.Games}
 for i,w:=range m.Weights{for _,n:=range w.Count{c.SpreadGames[i]+=n};c.SpreadDates[i]=len(w.Days)}
 for i,w:=range m.Minutes{c.MinutesSamples[i]=w.All.N;for k,r:=range m.Rates[i]{c.RateSamples[i][k]=r.All.N}}
 return c
}
// Retrospective walk-forward only. Current box versions may omit older
// available versions; never backdate a late fetch to recover coverage.
func GameScriptStudy(dir,date string,at time.Time)(ScriptStudyReport,error){
 out:=ScriptStudyReport{Policy:ScriptPolicy,AsOf:at.UTC().Format(time.RFC3339Nano),Before:date,Coverage:[]ScriptCoverage{},Scores:[]ScriptStudyScore{},Note:"Retrospective earlier-only replay, not prospective promotion evidence. Zero compared means insufficient support."}
 boxes,e:=data.LoadStatsResearchDir(dir);if e!=nil{return out,e}
 for _,spec:=range [][2]string{{JointSettledFile,"joint"},{ProductionSettledFile,"production"}}{
  rows,e:=Read[Result](filepath.Join(dir,spec[0]));if e!=nil{return out,e}
  out.Coverage=append(out.Coverage,coverageFor(fitGameScripts(rows,boxes,date,at,spec[1])))
  ordered:=append([]Result(nil),rows...)
  sort.SliceStable(ordered,func(i,j int)bool{a,b:=ordered[i].Forecast,ordered[j].Forecast;if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  // Earliest eligible stage time per date, independent of which settled
  // question ultimately appears in the replay.
  cuts:=map[string]time.Time{}
  for _,r:=range ordered{
   f:=r.Forecast;if f.Next==nil||f.Date>=date||minutesRevision(f)!=spec[1]||!Valid(f){continue}
   t,e:=time.Parse(time.RFC3339Nano,f.Next.AsOf);if e!=nil||!t.Before(at){continue}
   if old,ok:=cuts[f.Date];!ok||t.Before(old){cuts[f.Date]=t}
  }
  fits:=map[string]ScriptFit{};seen:=map[string]bool{};groups:=map[string]*ScriptStudyScore{}
  for _,r:=range ordered{
   f:=r.Forecast;cut,ok:=cuts[f.Date]
   if !ok||!Valid(f)||seen[key(f)]||minutesRevision(f)!=spec[1]{continue};seen[key(f)]=true
   if data.Stat(f.Stat).IsCombo()||!benchmarkGrade(f,r.Grade){continue}
   final,e:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt);if e!=nil||!final.Before(at){continue}
   m,ok:=fits[f.Date];if !ok{m=fitGameScripts(rows,boxes,f.Date,cut,spec[1]);fits[f.Date]=m}
   s:=m.Forecast(f);if s==nil{continue}
   out.Compared++
   for _,scope:=range []string{spec[1]+"/all",spec[1]+"/"+f.Stat,spec[1]+"/day/"+f.Date}{
    v:=groups[scope];if v==nil{v=&ScriptStudyScore{Scope:scope,days:map[string]bool{}};groups[scope]=v}
    v.N++;v.days[f.Date]=true;v.Dates=len(v.days);v.MeanMAE+=math.Abs(r.Grade.Actual-s.Mean);v.BaseMeanMAE+=math.Abs(r.Grade.Actual-f.ProjMean)
    if r.Grade.Result=="PUSH"{continue}
    y:=0.;if r.Grade.Actual>f.Line{y=1}
    loss:=func(p float64)float64{p=clamp(p,.001,.999);return -y*math.Log(p)-(1-y)*math.Log1p(-p)}
    p:=f.Variants["full"];v.Resolved++;v.BaseLoss+=loss(p);v.ControlLoss+=loss(s.ControlOver);v.ScriptLoss+=loss(s.Over);v.MarketLoss+=loss(f.MarketOver);v.BaseBrier+=(p-y)*(p-y);v.ScriptBrier+=(s.Over-y)*(s.Over-y)
   }
  }
  names:=[]string{};for k:=range groups{names=append(names,k)};sort.Strings(names)
  for _,name:=range names{v:=groups[name];n:=float64(v.N);v.MeanMAE/=n;v.BaseMeanMAE/=n;if v.Resolved>0{n=float64(v.Resolved);v.BaseLoss/=n;v.ControlLoss/=n;v.ScriptLoss/=n;v.MarketLoss/=n;v.BaseBrier/=n;v.ScriptBrier/=n};out.Scores=append(out.Scores,*v)}
 }
 return out,nil
}
