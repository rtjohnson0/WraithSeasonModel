package v3

import("math";"sort";"time";"strings";"propsmodel/internal/data")

// TeamRotationGate tests the same conservative team-history filter used at
// prediction time. It never treats historical high-minute players as
// confirmed starters and does not fit a coach identity from team membership.
type TeamRotationGate struct {
 N, Days int
 BaseMAE, TestMAE, BaseMSE, TestMSE float64
 Active bool
}
func teamRotationBudget(b TeamBudget,p RotationProfile,close bool)(TeamBudget,bool){
 if !b.Available||!close||p.CloseGames<5||p.WideGames<5{return b,false}
 delta:=p.CloseCoreMinutes-p.WideCoreMinutes
 if !finite(delta)||delta<=0{return b,false}
 // Maximum two minutes per recipient. Shrink small historical cohorts.
 scale:=clamp(delta/15,0,1)*float64(p.CloseGames+p.WideGames)/float64(p.CloseGames+p.WideGames+10)
 trial,ok:=competitiveBudget(b);if !ok||scale<=0{return b,false}
 out:=b;out.Players=append([]BudgetPlayer(nil),b.Players...)
 out.FGATarget=0;out.ThreeTarget=0;out.FGACoverage=0;out.ThreeCoverage=0
 sum:=0.
 for i:=range out.Players{
  p:=&out.Players[i];old:=p.Minutes
  p.Minutes=old+scale*(trial.Players[i].Minutes-old);sum+=p.Minutes
  if old>0{p.FGA*=p.Minutes/old;p.ThreeAttempts*=p.Minutes/old}
  out.FGATarget+=p.FGA;out.ThreeTarget+=p.ThreeAttempts
  if p.FgaKnown{out.FGACoverage+=p.Minutes/240}
  if p.ThreesKnown{out.ThreeCoverage+=p.Minutes/240}
 }
 if math.Abs(sum-240)>1e-7{return b,false}
 out.Reason+="; team-specific competitive workload transfer";return out,true
}
func fitTeamRotationGate(rows []Result,samples []teamRotationSample,date string,at time.Time,rev string)TeamRotationGate{
 g:=TeamRotationGate{};seen:=map[[2]int]bool{};days:=map[string]float64{}
 ordered:=append([]Result(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{if ordered[i].LoggedAt!=ordered[j].LoggedAt{return ordered[i].LoggedAt<ordered[j].LoggedAt};return key(ordered[i].Forecast)<key(ordered[j].Forecast)})
 for _,r:=range ordered{
  f:=r.Forecast;age:=data.DayNumber(date)-data.DayNumber(f.Date)
  if age<1||age>60||f.Next==nil||minutesRevision(f)!=rev||!competitiveClose(f)||!Valid(f)||!benchmarkGrade(f,r.Grade)||r.ActualMinutes==nil||!finite(*r.ActualMinutes)||*r.ActualMinutes<=0||*r.ActualMinutes>48{continue}
  if f.Next.Team.Reason!="" && strings.Contains(f.Next.Team.Reason,"workload transfer"){continue}
  capture,ce:=time.Parse(time.RFC3339Nano,f.LoggedAt);final,fe:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if ce!=nil||fe!=nil||!capture.Before(final)||!final.Before(at){continue}
  k:=[2]int{f.GameID,f.PlayerID};if seen[k]{continue}
  p,ok:=rotationProfile(samples,f.Next.Team.Team,f.Date,capture);if !ok{continue}
  b,ok:=teamRotationBudget(f.Next.Team,p,true);if !ok{continue}
  target,base:=-1.,-1.
  for _,p:=range b.Players{if p.PlayerID==f.PlayerID{target=p.Minutes}}
  for _,p:=range f.Next.Team.Players{if p.PlayerID==f.PlayerID{base=p.Minutes}}
  if target<0||math.Abs(base-f.ProjMin)>1e-7||math.Abs(target-base)<1e-8{continue}
  seen[k]=true;a,c:=base-*r.ActualMinutes,target-*r.ActualMinutes
  g.N++;g.BaseMAE+=math.Abs(a);g.TestMAE+=math.Abs(c);g.BaseMSE+=a*a;g.TestMSE+=c*c;days[f.Date]+=math.Abs(a)-math.Abs(c)
 }
 g.Days=len(days);if g.N>0{n:=float64(g.N);g.BaseMAE/=n;g.TestMAE/=n;g.BaseMSE/=n;g.TestMSE/=n}
 wins:=0;for _,v:=range days{if v>0{wins++}}
 g.Active=g.N>=150&&g.Days>=7&&wins*2>g.Days&&g.TestMAE+.1<g.BaseMAE&&g.TestMSE<g.BaseMSE
 return g
}
