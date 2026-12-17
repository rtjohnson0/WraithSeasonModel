package v3

import (
 "math"
 "sort"
 "time"
 "propsmodel/internal/data"
)

// CompetitiveMinutes is an earlier-only, held-out gate for redistributing
// regulation minutes in close projected games. Workload is a role proxy,
// not a claim of confirmed starting status or national-TV importance.
type CompetitiveMinutes struct {
 Active bool
 N, Days int
 BaseMAE, TestMAE, BaseMSE, TestMSE float64
 Through string
}

func competitiveBudget(b TeamBudget) (TeamBudget,bool) {
 if !b.Available || len(b.Players)<8 {return b,false}
 out:=b
 out.Players=append([]BudgetPlayer(nil),b.Players...)
 demand,capacity,total:=0.,0.,0.
 seen:=map[int]bool{}
 for _,p:=range out.Players{
  if p.PlayerID<=0||seen[p.PlayerID]||!finite(p.Minutes)||p.Minutes<0||p.Minutes>48{return b,false}
  seen[p.PlayerID]=true;total+=p.Minutes
  if p.Minutes>=28{demand+=math.Min(2,48-p.Minutes)}
  if p.Minutes>0&&p.Minutes<24{capacity+=math.Min(2,.12*p.Minutes)}
 }
 if math.Abs(total-240)>1e-7||demand<=0||capacity<=0{return b,false}
 moved:=math.Min(demand,capacity)
 for i:=range out.Players{
  p:=&out.Players[i];old:=p.Minutes
  if old>=28{p.Minutes+=moved*math.Min(2,48-old)/demand}
  if old>0&&old<24{p.Minutes-=moved*math.Min(2,.12*old)/capacity}
  if old>0{p.FGA*=p.Minutes/old;p.ThreeAttempts*=p.Minutes/old}
 }
 out.FGATarget,out.ThreeTarget,out.FGACoverage,out.ThreeCoverage=0,0,0,0
 for _,p:=range out.Players{
  out.FGATarget+=p.FGA;out.ThreeTarget+=p.ThreeAttempts
  if p.FgaKnown{out.FGACoverage+=p.Minutes/240}
  if p.ThreesKnown{out.ThreeCoverage+=p.Minutes/240}
 }
 out.Reason+="; competitive workload transfer"
 return out,true
}

// Team history can identify a rotation that does not shorten in close games.
// Used as a conservative eligibility check, never to boost the existing cap.
func competitiveTeamSupported(p RotationProfile,ok bool)bool{return !ok||p.CloseCoreMinutes>=p.WideCoreMinutes}

func competitiveClose(f Forecast) bool {
 b,ok:=scriptSpread(f)
 return ok&&b==0&&len(f.Context.Features)==len(FeatureNames)&&f.Context.Features[7]==0&&f.Context.Features[8]==0&&f.Context.Features[9]==0
}

// Fit uses a fixed candidate, never tunes on the held-out results. Only
// unadjusted, verified earlier player-games are eligible for the comparison.
func fitCompetitiveMinutes(rows []Result,date string,at time.Time,revision string) CompetitiveMinutes {
 m:=CompetitiveMinutes{}
 ordered:=append([]Result(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{if ordered[i].LoggedAt!=ordered[j].LoggedAt{return ordered[i].LoggedAt<ordered[j].LoggedAt};return key(ordered[i].Forecast)<key(ordered[j].Forecast)})
 seen:=map[[2]int]bool{};days:=map[string]bool{};daily:=map[string]float64{}
 for _,r:=range ordered{
  f:=r.Forecast;age:=data.DayNumber(date)-data.DayNumber(f.Date)
  if age<1||age>30||f.Next==nil||minutesRevision(f)!=revision||!competitiveClose(f)||!Valid(f)||!benchmarkGrade(f,r.Grade)||r.ActualMinutes==nil||!finite(*r.ActualMinutes)||*r.ActualMinutes<=0||*r.ActualMinutes>48{continue}
  final,err:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if err!=nil||!final.Before(at){continue}
  k:=[2]int{f.GameID,f.PlayerID};if seen[k]{continue}
  b,ok:=competitiveBudget(f.Next.Team);if !ok{continue}
  // Never evaluate a previously modified rotation as the incumbent.
  if f.Next.Team.Reason!= "" && len(f.Next.Team.Reason)>=len("; competitive workload transfer") && f.Next.Team.Reason[len(f.Next.Team.Reason)-len("; competitive workload transfer"):]=="; competitive workload transfer"{continue}
  target,base:=-1.,-1.
  for _,p:=range b.Players{if p.PlayerID==f.PlayerID{target=p.Minutes}}
  for _,p:=range f.Next.Team.Players{if p.PlayerID==f.PlayerID{base=p.Minutes}}
  if target<0||math.Abs(base-f.ProjMin)>1e-7||math.Abs(target-base)<1e-8{continue}
  seen[k]=true;days[f.Date]=true;if f.Date>m.Through{m.Through=f.Date}
  a,c:=base-*r.ActualMinutes,target-*r.ActualMinutes
  m.N++;m.BaseMAE+=math.Abs(a);m.TestMAE+=math.Abs(c);m.BaseMSE+=a*a;m.TestMSE+=c*c
  daily[f.Date]+=math.Abs(a)-math.Abs(c)
 }
 m.Days=len(days)
 if m.N>0{n:=float64(m.N);m.BaseMAE/=n;m.TestMAE/=n;m.BaseMSE/=n;m.TestMSE/=n}
 wins:=0;for _,d:=range daily{if d>0{wins++}}
 m.Active=m.N>=150&&m.Days>=7&&wins*2>m.Days&&m.TestMAE+.1<m.BaseMAE&&m.TestMSE<m.BaseMSE
 return m
}
