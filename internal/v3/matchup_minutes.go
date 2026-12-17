package v3

import (
 "math"
 "sort"
 "strings"
 "time"
 "propsmodel/internal/data"
)

// MatchupMinutes compares earlier appearances for the same team, using
// comparable workload, recency and a strong prior toward the usual rotation.
type MatchupMinutesGate struct {
 N, Days int
 BaseMAE, TestMAE, BaseMSE, TestMSE float64
 Active bool
}
func matchupMinuteDelta(hist []data.PlayerGame,pid,team,opp int,date string,at time.Time,base float64)float64{
 if team<=0||opp<=0||team==opp||!finite(base)||base<8||base>48{return 0}
 ordered:=append([]data.PlayerGame(nil),hist...)
 sort.SliceStable(ordered,func(i,j int)bool{if ordered[i].Date!=ordered[j].Date{return ordered[i].Date>ordered[j].Date};return ordered[i].GameID>ordered[j].GameID})
 var match,other,mw,ow float64
 nm,no:=0,0;seen:=map[int]bool{}
 for _,g:=range ordered{
  age:=data.DayNumber(date)-data.DayNumber(g.Date)
  stamp,err:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
  if age<1||age>365||err!=nil||!stamp.Before(at)||g.PlayerID!=pid||g.TeamID!=team||g.GameID<=0||seen[g.GameID]||!g.SourceFinal||!g.BoxScoreComplete||!g.AnalyticsReady||!finite(g.Minutes)||g.Minutes<8||g.Minutes>48||math.Abs(g.Minutes-base)>10||opponentID(g)==0{continue}
  seen[g.GameID]=true;w:=math.Exp(-float64(age)/120)
  if opponentID(g)==opp{if nm>=8{continue};nm++;match+=w*g.Minutes;mw+=w}else{if no>=25{continue};no++;other+=w*g.Minutes;ow+=w}
 }
 if nm<3||no<10||mw<1||ow<4{return 0}
 return clamp((match/mw-other/ow)*mw/(mw+6),-2,2)
}
// Fund both upward and downward changes without inventing minutes. Unknown
// or inactive players do not receive minutes; unrequested players absorb
// a bounded balancing transfer. Reject rather than violate the team budget.
func matchupMinutesBudget(b TeamBudget,deltas map[int]float64)(TeamBudget,bool){
 if !b.Available||len(b.Players)<8{return b,false}
 out:=b;out.Players=append([]BudgetPlayer(nil),b.Players...)
 total,change:=0.,0.;seen:=map[int]bool{}
 for i,p:=range out.Players{
  if p.PlayerID<=0||seen[p.PlayerID]||!finite(p.Minutes)||p.Minutes<0||p.Minutes>48{return b,false}
  seen[p.PlayerID]=true;total+=p.Minutes
  d:=deltas[p.PlayerID];if !finite(d)||math.Abs(d)>2{return b,false}
  if p.Minutes>0{out.Players[i].Minutes=clamp(p.Minutes+d,1,48)}
  change+=out.Players[i].Minutes-p.Minutes
 }
 if math.Abs(total-240)>1e-7{return b,false}
 cap:=0.
 room:=func(p BudgetPlayer)float64{if p.Minutes<=0||math.Abs(deltas[p.PlayerID])>1e-8{return 0};if change>0{return math.Min(2,math.Max(0,p.Minutes-1))};return math.Min(2,48-p.Minutes)}
 for _,p:=range out.Players{cap+=room(p)}
 if math.Abs(change)>1e-8{if cap<math.Abs(change){return b,false};for i,p:=range out.Players{out.Players[i].Minutes-=change*room(p)/cap}}
 sum,moved:=0.,0.;out.FGATarget=0;out.ThreeTarget=0;out.FGACoverage=0;out.ThreeCoverage=0
 for i:=range out.Players{p:=&out.Players[i];old:=b.Players[i].Minutes;sum+=p.Minutes;moved+=math.Abs(old-p.Minutes);if old>0{p.FGA*=p.Minutes/old;p.ThreeAttempts*=p.Minutes/old};out.FGATarget+=p.FGA;out.ThreeTarget+=p.ThreeAttempts;if p.FgaKnown{out.FGACoverage+=p.Minutes/240};if p.ThreesKnown{out.ThreeCoverage+=p.Minutes/240}}
 if math.Abs(sum-240)>1e-7||moved<1e-8{return b,false}
 out.Reason+="; opponent workload transfer";return out,true
}
func matchupDeltas(b TeamBudget,hist map[int][]data.PlayerGame,opp int,date string,at time.Time)map[int]float64{
 d:=map[int]float64{};for _,p:=range b.Players{d[p.PlayerID]=matchupMinuteDelta(hist[p.PlayerID],p.PlayerID,b.Team,opp,date,at,p.Minutes)};return d
}
func fitMatchupMinutes(rows []Result,hist map[int][]data.PlayerGame,date string,at time.Time,rev string)MatchupMinutesGate{
 g:=MatchupMinutesGate{};seen:=map[[2]int]bool{};days:=map[string]float64{}
 ordered:=append([]Result(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{if ordered[i].LoggedAt!=ordered[j].LoggedAt{return ordered[i].LoggedAt<ordered[j].LoggedAt};return key(ordered[i].Forecast)<key(ordered[j].Forecast)})
 type cached struct{b TeamBudget;ok bool};cache:=map[[2]int]cached{}
 for _,r:=range ordered{
  f:=r.Forecast;age:=data.DayNumber(date)-data.DayNumber(f.Date)
  if age<1||age>60||f.Next==nil||minutesRevision(f)!=rev||!Valid(f)||!benchmarkGrade(f,r.Grade)||r.ActualMinutes==nil||!finite(*r.ActualMinutes)||*r.ActualMinutes<=0||*r.ActualMinutes>48||strings.Contains(f.Next.Team.Reason,"workload transfer"){continue}
  capture,ce:=time.Parse(time.RFC3339Nano,f.LoggedAt);final,fe:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if ce!=nil||fe!=nil||!capture.Before(final)||!final.Before(at){continue}
  pk:=[2]int{f.GameID,f.PlayerID};if seen[pk]{continue}
  team,opp:=f.Next.Team.Team,0
  for _,h:=range hist[f.PlayerID]{if h.GameID==f.GameID&&h.Date==f.Date&&h.TeamID==team&&h.SourceFetchedAt==r.Grade.SourceFetchedAt{opp=opponentID(h);break}}
  if opp<=0{continue}
  tk:=[2]int{f.GameID,team};c,ok:=cache[tk];if !ok{c.b,c.ok=matchupMinutesBudget(f.Next.Team,matchupDeltas(f.Next.Team,hist,opp,f.Date,capture));cache[tk]=c}
  if !c.ok{continue}
  target:=-1.;for _,p:=range c.b.Players{if p.PlayerID==f.PlayerID{target=p.Minutes}}
  base:=-1.;for _,p:=range f.Next.Team.Players{if p.PlayerID==f.PlayerID{base=p.Minutes}}
  if target<0||math.Abs(base-f.ProjMin)>1e-7||math.Abs(target-base)<1e-8{continue}
  seen[pk]=true;a,b:=base-*r.ActualMinutes,target-*r.ActualMinutes;g.N++;g.BaseMAE+=math.Abs(a);g.TestMAE+=math.Abs(b);g.BaseMSE+=a*a;g.TestMSE+=b*b;days[f.Date]+=math.Abs(a)-math.Abs(b)
 }
 g.Days=len(days);if g.N>0{n:=float64(g.N);g.BaseMAE/=n;g.TestMAE/=n;g.BaseMSE/=n;g.TestMSE/=n}
 wins:=0;for _,v:=range days{if v>0{wins++}}
 g.Active=g.N>=150&&g.Days>=7&&wins*2>g.Days&&g.TestMAE+.1<g.BaseMAE&&g.TestMSE<g.BaseMSE
 return g
}
