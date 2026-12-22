package v3

import (
 "math"
 "sort"
 "time"
 "propsmodel/internal/data"
 "propsmodel/internal/predictor"
)

const ResidualContextPolicy="v3-player-usage-residual-v1"
type ResidualContextEvidence struct {
 Policy string `json:"policy"`
 Through string `json:"through"`
 MinuteGames int `json:"minuteGames"`
 MinuteBias float64 `json:"minuteBias"`
 SuggestedMinutes float64 `json:"suggestedMinutes,omitempty"`
 PlayerGames int `json:"playerGames"`
 PlayerFactor float64 `json:"playerFactor"`
 UsagePairs int `json:"usagePairs"`
 UsageFactor float64 `json:"usageFactor"`
}
type residualKey struct { Team,Player int; Stat,Band string }
type usageKey struct { Role residualKey; Teammate int; Out bool }
type residualMoment struct { N int; Sum float64; Dates map[string]bool }
func (m residualMoment)add(date string,value float64)residualMoment{
 if m.Dates==nil{m.Dates=map[string]bool{}}
 if m.Dates[date]{return m};m.Dates[date]=true;m.N++;m.Sum+=clamp(value,-.6,.6);return m
}
func (m residualMoment)mean()float64{return m.Sum/float64(m.N+12)}
type residualMinuteKey struct{Team,Player int;Band string}
type residualMinuteMoment struct{ N int;Sum float64;Dates map[string]bool }
func(m residualMinuteMoment)add(date string,delta float64)residualMinuteMoment{if m.Dates==nil{m.Dates=map[string]bool{}};if m.Dates[date]{return m};m.Dates[date]=true;m.N++;m.Sum+=clamp(delta,-12,12);return m}
type residualContextFit struct { Minutes map[residualMinuteKey]residualMinuteMoment; Player map[residualKey]residualMoment; Usage map[usageKey]residualMoment; Through string }
func residualRole(f Forecast,p predictor.Pred)(residualKey,bool){
 if f.Next==nil||f.Next.Team.Team<=0||f.PlayerID<=0||data.Stat(f.Stat).IsCombo()||!finite(p.Minutes)||p.Minutes<10||p.Minutes>48{return residualKey{},false}
 k:=data.StatIndex(data.Stat(f.Stat));if k<0||k>=data.NStats||!finite(p.Rate[k])||p.Rate[k]<=0{return residualKey{},false}
 return residualKey{f.Next.Team.Team,f.PlayerID,f.Stat,playerBand(p.Minutes)},true
}
// Explicit saved own-team absence or projected rotation presence only.
// Never interpret an omitted injury row as an active player.
func usageStates(f Forecast)map[int]bool{
 team,out:=absenceRateInputs(f);if team<=0||f.Next==nil||!f.Next.Team.Available{return nil}
 states:=map[int]bool{}
 for _,p:=range f.Next.Team.Players{if p.PlayerID>0&&p.PlayerID!=f.PlayerID&&finite(p.Minutes)&&p.Minutes>=15{states[p.PlayerID]=false}}
 for _,id:=range out{states[id]=true}
 return states
}
func fitResidualContext(rows []Result,date string,at time.Time,rev string)residualContextFit{
 m:=residualContextFit{Minutes:map[residualMinuteKey]residualMinuteMoment{},Player:map[residualKey]residualMoment{},Usage:map[usageKey]residualMoment{}}
 seen:=map[string]bool{};ordered:=append([]Result(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{return ordered[i].LoggedAt<ordered[j].LoggedAt})
 for _,r:=range ordered{
  f:=r.Forecast;age:=data.DayNumber(date)-data.DayNumber(f.Date);stamp,e:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if age<1||age>60||e!=nil||!stamp.Before(at)||f.Next==nil||minutesRevision(f)!=rev||seen[key(f)]||!Valid(f)||!benchmarkGrade(f,r.Grade)||r.ActualMinutes==nil||!finite(*r.ActualMinutes)||*r.ActualMinutes<8||*r.ActualMinutes>60||!finite(r.Grade.Actual)||r.Grade.Actual<0{continue}
  p:=f.Distributions["full"];if a:=f.Next.ContextActivation;a!=nil{p=a.Before}
  role,ok:=residualRole(f,p);if !ok||r.Grade.SourceTeamID!=role.Team{continue}
  k:=data.StatIndex(data.Stat(f.Stat));expected:=p.Rate[k]*(*r.ActualMinutes)
  if !finite(expected)||expected<=0{continue}
  v:=math.Log((r.Grade.Actual+.5)/(expected+.5));if !finite(v){continue}
  seen[key(f)]=true
  baseMin:=p.Minutes;for _,trial:=range f.Next.Team.ResidualMinuteTrials{if trial.PlayerID==f.PlayerID{baseMin=trial.Before;break}}
  mk:=residualMinuteKey{role.Team,role.Player,playerBand(baseMin)};m.Minutes[mk]=m.Minutes[mk].add(f.Date,*r.ActualMinutes-baseMin)
  m.Player[role]=m.Player[role].add(f.Date,v)
  for id,out:=range usageStates(f){key:=usageKey{role,id,out};m.Usage[key]=m.Usage[key].add(f.Date,v)}
  if f.Date>m.Through{m.Through=f.Date}
 }
 return m
}
func (m residualContextFit)evidence(f Forecast,p predictor.Pred)*ResidualContextEvidence{
 role,ok:=residualRole(f,p);if !ok||m.Through==""||m.Through>=f.Date{return nil}
 e:=&ResidualContextEvidence{Policy:ResidualContextPolicy,Through:m.Through,PlayerFactor:1,UsageFactor:1}
 mm:=m.Minutes[residualMinuteKey{role.Team,role.Player,role.Band}];if mm.N>=8{e.MinuteGames=mm.N;e.MinuteBias=mm.Sum/float64(mm.N);e.SuggestedMinutes=clamp(p.Minutes+clamp(mm.Sum/float64(mm.N+12),-3,3),1,48)}
 a:=m.Player[role];if a.N>=8{e.PlayerGames=a.N;e.PlayerFactor=clamp(math.Exp(a.mean()),.90,1.10)}
 // Learn absence-versus-presence differences instead of equating missing
 // minutes with missing touches. Subtract the pooled residual to avoid
 // re-applying the player's general error; overlapping effects are averaged.
 sum:=0.;states:=usageStates(f);ids:=[]int{};for id:=range states{ids=append(ids,id)};sort.Ints(ids)
 for _,id:=range ids{out:=states[id];here,other:=m.Usage[usageKey{role,id,out}],m.Usage[usageKey{role,id,!out}]
  if here.N<5||other.N<5{continue}
  pooled:=(here.Sum+other.Sum)/float64(here.N+other.N+12)
  sum+=here.mean()-pooled;e.UsagePairs++
 }
 if e.UsagePairs>0{e.UsageFactor=clamp(math.Exp(sum/float64(e.UsagePairs)),.90,1.10)}
 if e.PlayerGames==0&&e.UsagePairs==0&&e.MinuteGames==0{return nil};return e
}
func residualContextTrial(f Forecast,p predictor.Pred,usage bool)(ContextTrial,bool){
 if f.Next==nil||f.Next.ResidualContext==nil||data.Stat(f.Stat).IsCombo(){return ContextTrial{},false}
 e:=f.Next.ResidualContext;k:=data.StatIndex(data.Stat(f.Stat));if k<0||k>=data.NStats||e.Policy!=ResidualContextPolicy||e.Through==""||e.Through>=f.Date{return ContextTrial{},false}
 factor:=e.PlayerFactor;if usage{if e.UsagePairs<1{return ContextTrial{},false};factor=e.UsageFactor}else if e.PlayerGames<8{return ContextTrial{},false}
 if !finite(factor)||factor<.90||factor>1.10||math.Abs(factor-1)<1e-6{return ContextTrial{},false}
 return contextTrial(f,p,p.Rate[k]*factor,p.Alpha[k])
}
