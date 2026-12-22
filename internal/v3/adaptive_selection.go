package v3

import (
 "math"
 "sort"
 "path/filepath"
 "time"
 "propsmodel/internal/bets"
 "propsmodel/internal/data"
)

// AdaptiveSelectionPolicy learns a price-adjusted cohort from earlier verified
// outcomes. It does not label the ranking score a probability or change a frozen tier.
const AdaptiveSelectionPolicy = "v3-role-price-selection-v1"

type AdaptiveSelectionEvidence struct {
 Policy string `json:"policy"`
 Cohort string `json:"cohort"`
 Support int `json:"support"`
 Dates int `json:"dates"`
 Through string `json:"through"`
 Edge float64 `json:"edge"`
 LowerEdge float64 `json:"lowerEdge"`
 Qualified bool `json:"qualified"`
}
// Forward audit of the already-frozen adaptive receipts, compared to other
// secondary candidates in the same captured score range. No retroactive labels.
type AdaptiveSelectionRow struct {
 Date string `json:"date"`
 Revision string `json:"revision"`
 Stat string `json:"stat"`
 Cohort string `json:"cohort"`
 Captured int `json:"captured"`
 Graded int `json:"graded"`
 Wins int `json:"wins"`
 Games int `json:"games"`
 NetUnits float64 `json:"netUnits"`
}
func AdaptiveSelectionAudit(dir string,at time.Time)([]AdaptiveSelectionRow,error){
 out:=[]AdaptiveSelectionRow{}
 for _,file:=range []string{JointSettledFile,ProductionSettledFile}{
  rows,err:=Read[Result](filepath.Join(dir,file));if err!=nil{return nil,err}
  sort.SliceStable(rows,func(i,j int)bool{return rows[i].LoggedAt<rows[j].LoggedAt})
  groups:=map[string]*AdaptiveSelectionRow{};games:=map[string]map[int]bool{};seen:=map[string]bool{}
  for _,r:=range rows{
   f:=r.Forecast;if seen[key(f)]||!Valid(f)||f.Next==nil||f.Next.SelectionEvidence==nil||f.Tier=="CHECK"||ModelScore(f)<52{continue}
   ev:=f.Next.SelectionEvidence;if ev.Adaptive==nil||ev.Adaptive.Policy!=AdaptiveSelectionPolicy||ev.Edge<0{continue}
   stamp,err:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt);if err!=nil||!stamp.Before(at)||!benchmarkGrade(f,r.Grade){continue}
   seen[key(f)]=true;kind:="unqualified";if ev.Adaptive.Qualified{kind="qualified"}
   id:=f.Date+"/"+minutesRevision(f)+"/"+f.Stat+"/"+kind
   g:=groups[id];if g==nil{g=&AdaptiveSelectionRow{Date:f.Date,Revision:minutesRevision(f),Stat:f.Stat,Cohort:kind};groups[id]=g;games[id]=map[int]bool{}}
   g.Captured++;games[id][f.GameID]=true;g.Games=len(games[id])
   if r.Grade.Result=="WIN"{g.Graded++;g.Wins++;o:=float64(f.Odds);if o>0{g.NetUnits+=o/100}else if o<0{g.NetUnits+=100/-o}}else if r.Grade.Result=="LOSS"{g.Graded++;g.NetUnits--}
  }
  ids:=[]string{};for id:=range groups{ids=append(ids,id)};sort.Strings(ids);for _,id:=range ids{out=append(out,*groups[id])}
 }
 return out,nil
}
type adaptiveDaily struct { N int; Edge float64 }
type adaptiveBucket struct { Days map[string]adaptiveDaily; N int; Edge float64; Through string }
type adaptiveIndex map[string]*adaptiveBucket
func adaptiveCohort(f Forecast) string {
 s:=ModelScore(f); if !finite(s)||s<52||!finite(f.ProjMin)||f.ProjMin<=0||f.ProjMin>48{return ""}
 if f.Side!="OVER"&&f.Side!="UNDER"{return ""}
 band:="52-55";if s>=60{band="60+"}else if s>=55{band="55-60"}
 return minutesRevision(f)+"/"+f.Stat+"/"+f.Side+"/"+playerBand(f.ProjMin)+"/"+band
}
func fitAdaptiveSelection(rows []Result,date string,at time.Time) adaptiveIndex {
 out:=adaptiveIndex{};seen:=map[string]bool{}
 ordered:=append([]Result(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{return ordered[i].LoggedAt<ordered[j].LoggedAt})
 for _,r:=range ordered {
  f:=r.Forecast;age:=data.DayNumber(date)-data.DayNumber(f.Date)
  ts,err:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if age<1||age>60||err!=nil||!ts.Before(at)||seen[key(f)]||!Valid(f)||!benchmarkGrade(f,r.Grade)||r.Grade.Result=="PUSH"||f.Tier=="CHECK"{continue}
  cohort:=adaptiveCohort(f);if cohort==""||!finite(f.Prob)||f.Odds==0{continue}
  price:=bets.Implied(f.Odds);if !finite(price)||price<=0||price>=1{continue}
  y:=0.;if r.Grade.Result=="WIN"{y=1}else if r.Grade.Result!="LOSS"{continue}
  seen[key(f)]=true
  b:=out[cohort];if b==nil{b=&adaptiveBucket{Days:map[string]adaptiveDaily{}};out[cohort]=b}
  d:=b.Days[f.Date];d.N++;d.Edge+=y-price;b.Days[f.Date]=d
  b.N++;b.Edge+=y-price;if f.Date>b.Through{b.Through=f.Date}
 }
 return out
}
func (idx adaptiveIndex)evidence(f Forecast)*AdaptiveSelectionEvidence{
 cohort:=adaptiveCohort(f);b:=idx[cohort];if b==nil||b.N==0{return nil}
 n:=float64(b.N);edge:=b.Edge/n;k:=len(b.Days)
 e:=&AdaptiveSelectionEvidence{Policy:AdaptiveSelectionPolicy,Cohort:cohort,Support:b.N,Dates:k,Through:b.Through,Edge:edge,LowerEdge:edge}
 if k<2{return e}
 // Date-clustered uncertainty avoids treating correlated props as independent.
 ss:=0.;for _,d:=range b.Days{v:=d.Edge-float64(d.N)*edge;ss+=v*v}
 se:=math.Sqrt(float64(k)/float64(k-1)*ss)/n
 e.LowerEdge=edge-1.645*se
 // Qualification is intentionally demanding; no unconditional score reduction.
 e.Qualified=b.N>=80&&k>=8&&b.Through<f.Date&&e.LowerEdge>0
 return e
}
