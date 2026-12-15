package v3

import (
 "fmt"
 "math"
 "reflect"
 "sort"
 "time"
 "propsmodel/internal/minutesfit"
)

const LearnedTeamPolicy="v3-learned-conserved-minutes-v1"

type LearnedTeamRequest struct {
 PlayerID int `json:"playerId"`
 Features []float64 `json:"features"`
 Out []int `json:"out,omitempty"`
 Fit minutesfit.Receipt `json:"fit"`
 Target float64 `json:"target"`
}
type LearnedTeamPlan struct {
 Policy string `json:"policy"`
 Date string `json:"date"`
 AsOf string `json:"asOf"`
 GameID int `json:"gameId"`
 Team int `json:"team"`
 Revision string `json:"revision"`
 Requests []LearnedTeamRequest `json:"requests"`
 Players []TeamWorkloadPlayer `json:"players"`
}
type LearnedTeamShadow struct{
 Plan LearnedTeamPlan `json:"plan"`
 Target float64 `json:"target"`
 Over float64 `json:"over"`
}

// Bounded least-squares projection onto the regulation minutes budget.
// Only supported players can move; zero/uncovered minutes stay fixed.
// x_i = clamp(target_i-lambda,lower_i,upper_i). Bisection solves sum(x)=240.
func balanceLearnedMinutes(b TeamBudget,targets map[int]float64)([]TeamWorkloadPlayer,bool){
 if !b.Available||len(b.Players)<8||len(targets)<2||b.Team<=0{return nil,false}
 type bound struct{lo,hi,target float64; movable bool}
 players:=[]TeamWorkloadPlayer{};bounds:=map[int]bound{};sum:=0.;covered:=0
 for _,p:=range b.Players{
  if p.PlayerID<=0||!finite(p.Minutes)||p.Minutes<0||p.Minutes>48{return nil,false}
  if _,ok:=bounds[p.PlayerID];ok{return nil,false}
  v:=bound{lo:p.Minutes,hi:p.Minutes,target:p.Minutes}
  if t,ok:=targets[p.PlayerID];ok{
   if p.Minutes<=0||!finite(t)||t<1||t>48||math.Abs(t-p.Minutes)>4+1e-8{return nil,false}
   v=bound{lo:math.Max(math.Min(1,p.Minutes),p.Minutes-4),hi:math.Min(48,p.Minutes+4),target:t,movable:true};covered++
  }
  bounds[p.PlayerID]=v;players=append(players,TeamWorkloadPlayer{p.PlayerID,p.Minutes,p.Minutes});sum+=p.Minutes
 }
 if covered!=len(targets)||math.Abs(sum-240)>1e-7{return nil,false}
 sort.Slice(players,func(i,j int)bool{return players[i].PlayerID<players[j].PlayerID})
 lo,hi:=-48.,48.
 for i:=0;i<80;i++{
  mid:=(lo+hi)/2;total:=0.
  for _,p:=range players{v:=bounds[p.PlayerID];if v.movable{total+=clamp(v.target-mid,v.lo,v.hi)}else{total+=v.target}}
  if total>240{lo=mid}else{hi=mid}
 }
 sum=0.;changed:=false
 for i:=range players{
  p:=&players[i];v:=bounds[p.PlayerID]
  if v.movable{p.After=clamp(v.target-(lo+hi)/2,v.lo,v.hi)}
  if math.Abs(p.After-p.Before)>1e-6{changed=true};sum+=p.After
 }
 return players,changed&&math.Abs(sum-240)<1e-7
}

func sameLearnedRequest(a,b LearnedTeamRequest)bool{
 return a.PlayerID==b.PlayerID&&math.Abs(a.Target-b.Target)<1e-8&&reflect.DeepEqual(a.Features,b.Features)&&reflect.DeepEqual(a.Out,b.Out)&&reflect.DeepEqual(a.Fit,b.Fit)
}
func requestFor(f Forecast)(LearnedTeamRequest,bool){
 if f.Next==nil||f.Next.LearnedMinutes==nil||!validLearnedMinutes(f){return LearnedTeamRequest{},false}
 s,ok:=MinutesFeatures(f,minutesRevision(f));if !ok{return LearnedTeamRequest{},false}
 e:=f.Next.LearnedMinutes
 return LearnedTeamRequest{f.PlayerID,s.X,s.Out,e.Fit,e.Target},true
}
func validLearnedPlan(f Forecast,p LearnedTeamPlan)bool{
 if f.Next==nil||!f.Next.Team.Available||p.Policy!=LearnedTeamPolicy||p.Date!=f.Date||p.AsOf!=f.Next.AsOf||p.GameID!=f.GameID||p.Team!=f.Next.Team.Team||p.Revision!=minutesRevision(f)||len(p.Requests)<2{return false}
 at,e:=time.Parse(time.RFC3339Nano,p.AsOf);if e!=nil{return false}
 before:=map[int]float64{};for _,v:=range f.Next.Team.Players{before[v.PlayerID]=v.Minutes}
 targets:=map[int]float64{};last:=0
 first:=p.Requests[0].Fit
 for _,r:=range p.Requests{
  if r.PlayerID<=last||len(r.Features)!=18||r.Fit.FitID!=first.FitID||r.Fit.AsOf!=first.AsOf||r.Fit.Through!=first.Through||r.Fit.N!=first.N||r.Fit.Days!=first.Days||!reflect.DeepEqual(r.Fit.Coef,first.Coef){return false};last=r.PlayerID
  s:=minutesfit.Sample{Date:p.Date,Key:fmt.Sprintf("%s/%d/%d",p.Date,p.GameID,r.PlayerID),Revision:p.Revision,Player:r.PlayerID,Team:p.Team,Captured:at,Baseline:before[r.PlayerID],X:r.Features,Out:r.Out}
  target,ok:=r.Fit.Predict(s);if !ok||!finite(r.Target)||math.Abs(target-r.Target)>1e-8{return false}
  targets[r.PlayerID]=target
  if r.PlayerID==f.PlayerID{own,ok:=requestFor(f);if !ok||!sameLearnedRequest(own,r){return false}}
 }
 // A covered forecast cannot be left out of its team's shared plan.
 if f.Next.LearnedMinutes!=nil{if _,ok:=targets[f.PlayerID];!ok{return false}}
 want,ok:=balanceLearnedMinutes(f.Next.Team,targets)
 if !ok||len(want)!=len(p.Players){return false}
 for i,w:=range want{g:=p.Players[i];if g.PlayerID!=w.PlayerID||!finite(g.Before)||!finite(g.After)||math.Abs(g.Before-w.Before)>1e-8||math.Abs(g.After-w.After)>1e-8{return false}}
 return true
}
func validLearnedTeam(f Forecast)bool{
 if f.Next==nil||f.Next.LearnedTeam==nil{return true}
 s:=f.Next.LearnedTeam
 if !validLearnedPlan(f,s.Plan)||!finite(s.Target)||!finite(s.Over){return false}
 for _,p:=range s.Plan.Players{
  if p.PlayerID!=f.PlayerID{continue}
  if math.Abs(p.Before-f.ProjMin)>1e-7||math.Abs(p.After-s.Target)>1e-8{return false}
  pred:=f.Distributions["full"].WithTargetMinutes(s.Target);q,e:=forecastPrice(f,pred)
  return e==nil&&finite(q)&&math.Abs(pred.Minutes-s.Target)<1e-8&&math.Abs(q-s.Over)<1e-8
 }
 return false
}
func attachLearnedTeam(rows []Forecast){
 groups:=map[string][]int{}
 for i,f:=range rows{if f.Next!=nil&&f.Next.Team.Available{k:=fmt.Sprintf("%s/%d/%d/%s",f.Date,f.GameID,f.Next.Team.Team,minutesRevision(f));groups[k]=append(groups[k],i)}}
 for _,indices:=range groups{
  first:=rows[indices[0]];p:=LearnedTeamPlan{Policy:LearnedTeamPolicy,Date:first.Date,AsOf:first.Next.AsOf,GameID:first.GameID,Team:first.Next.Team.Team,Revision:minutesRevision(first)}
  requests:=map[int]LearnedTeamRequest{};targets:=map[int]float64{};uncovered:=map[int]bool{};bad:=false
  for _,i:=range indices{
   f:=rows[i]
   if f.Next.AsOf!=p.AsOf{bad=true;break}
   r,ok:=requestFor(f)
   if !ok{if _,exists:=requests[f.PlayerID];exists{bad=true;break};uncovered[f.PlayerID]=true;continue}
   if uncovered[f.PlayerID]{bad=true;break}
   if prior,exists:=requests[f.PlayerID];exists&&!sameLearnedRequest(prior,r){bad=true;break}
   requests[f.PlayerID]=r;targets[f.PlayerID]=r.Target
  }
  if bad{continue}
  for _,r:=range requests{p.Requests=append(p.Requests,r)}
  sort.Slice(p.Requests,func(i,j int)bool{return p.Requests[i].PlayerID<p.Requests[j].PlayerID})
  players,ok:=balanceLearnedMinutes(first.Next.Team,targets);if !ok{continue};p.Players=players
  final:=map[int]float64{};for _,v:=range players{final[v.PlayerID]=v.After}
  staged:=map[int]*LearnedTeamShadow{}
  for _,i:=range indices{
   f:=rows[i];target,ok:=final[f.PlayerID];if !ok||target<=0{bad=true;break}
   pred:=f.Distributions["full"].WithTargetMinutes(target);q,e:=forecastPrice(f,pred);if e!=nil||!finite(q){bad=true;break}
   s:=&LearnedTeamShadow{p,target,q}
   next:=*f.Next;next.LearnedTeam=s;f.Next=&next
   if !validLearnedTeam(f){bad=true;break}
   staged[i]=s
  }
  if !bad{for i,s:=range staged{rows[i].Next.LearnedTeam=s}}
 }
}
