package v3

import (
 "math"
 "propsmodel/internal/opportunity"
 "sort"
 "time"
)

const TeamWorkloadPolicy="v3-conserved-starter-workload-shadow-v1"

// Requests originate in the independently frozen starter/absence experiment.
// This second experiment funds their increases from available nonstarters,
// rather than pretending each player can gain minutes in isolation.
type TeamWorkloadRequest struct {
 PlayerID int `json:"playerId"`
 Evidence StarterWorkload `json:"evidence"`
}
type TeamWorkloadPlayer struct {
 PlayerID int `json:"playerId"`
 Before float64 `json:"before"`
 After float64 `json:"after"`
}
type TeamWorkloadPlan struct {
 Policy string `json:"policy"`
 AsOf string `json:"asOf"`
 GameID int `json:"gameId"`
 Team int `json:"team"`
 Lineup opportunity.Projected `json:"lineup"`
 Requests []TeamWorkloadRequest `json:"requests"`
 Players []TeamWorkloadPlayer `json:"players"`
}
type TeamWorkloadShadow struct {
 Plan TeamWorkloadPlan `json:"plan"`
 Target float64 `json:"target"`
 Over float64 `json:"over"`
}

func sameStarterLineup(a,b opportunity.Projected)bool{
 if a.Game!=b.Game||a.Team!=b.Team||a.ID!=b.ID||a.Status!=b.Status||a.Updated!=b.Updated||len(a.Lineup)!=5||len(b.Lineup)!=5{return false}
 slots:=map[string]int{}
 for _,s:=range a.Lineup{slots[s.Position]=s.Player.ID}
 for _,s:=range b.Lineup{if slots[s.Position]!=s.Player.ID{return false}}
 return true
}

// Deterministic constrained transfer. No new players, no changes to zero
// workloads, no cuts to other expected starters; bench donors lose at most
// 15% or 2.5 minutes. If capacity is insufficient, proportionally shrink all
// requests. These are research constraints, not fitted optimal thresholds.
func allocateTeamWorkload(b TeamBudget,l opportunity.Projected,requests []TeamWorkloadRequest)([]TeamWorkloadPlayer,bool){
 if !b.Available||b.Team!=l.Team||len(b.Players)<8||len(l.Lineup)!=5||len(requests)==0{return nil,false}
 starters,seenSlots:=map[int]bool{},map[string]bool{}
 for _,s:=range l.Lineup{
  if s.Player.ID<=0||starters[s.Player.ID]||seenSlots[s.Position]||!exactStarterSlot(s.Position){return nil,false}
  starters[s.Player.ID]=true;seenSlots[s.Position]=true
 }
 before:=map[int]float64{}
 players:=[]TeamWorkloadPlayer{}
 sum:=0.
 for _,p:=range b.Players{
  if p.PlayerID<=0||!finite(p.Minutes)||p.Minutes<0||p.Minutes>48{return nil,false}
  if _,ok:=before[p.PlayerID];ok{return nil,false}
  before[p.PlayerID]=p.Minutes;sum+=p.Minutes
  players=append(players,TeamWorkloadPlayer{p.PlayerID,p.Minutes,p.Minutes})
 }
 if math.Abs(sum-240)>1e-7{return nil,false}
 for id:=range starters{if before[id]<=0{return nil,false}}
 demands:=map[int]float64{}
 total:=0.
 for _,r:=range requests{
  id:=r.PlayerID;v:=r.Evidence.TargetMinutes
  if !starters[id]||!finite(v)||v>48||v<=before[id]||v-before[id]>4+1e-8||demands[id]>0||!sameStarterLineup(l,r.Evidence.Lineup){return nil,false}
  demands[id]=v-before[id];total+=demands[id]
 }
 capacity:=0.
 for _,p:=range players{if !starters[p.PlayerID]&&p.Before>0{capacity+=math.Min(2.5,.15*p.Before)}}
 if total<=0||capacity<=0{return nil,false}
 moved:=math.Min(total,capacity)
 for i:=range players{
  p:=&players[i]
  if d:=demands[p.PlayerID];d>0{p.After+=moved*d/total
  }else if !starters[p.PlayerID]&&p.Before>0{p.After-=moved*math.Min(2.5,.15*p.Before)/capacity}
 }
 sort.Slice(players,func(i,j int)bool{return players[i].PlayerID<players[j].PlayerID})
 sum=0.;for _,p:=range players{if p.After<0||p.After>48||!finite(p.After){return nil,false};sum+=p.After}
 return players,math.Abs(sum-240)<1e-7
}

// Revalidate every recipient's frozen input (including teammates' evidence)
// against the common team budget, rather than trusting arbitrary requests.
func validTeamPlan(f Forecast,p TeamWorkloadPlan)bool{
 if f.Next==nil||p.Policy!=TeamWorkloadPolicy||p.AsOf!=f.Next.AsOf||p.GameID!=f.GameID||p.Team!=f.Next.Team.Team||p.Lineup.Game!=f.GameID{return false}
 for _,r:=range p.Requests{
  var before float64
  for _,v:=range f.Next.Team.Players{if v.PlayerID==r.PlayerID{before=v.Minutes}}
  s:=r.Evidence
  // Only reuse the identity/time checks and deterministic target computation;
  // other players' prop probabilities are not part of this team-minute proof.
  other:=f;other.PlayerID=r.PlayerID;other.ProjMin=before
  at,e:=time.Parse(time.RFC3339Nano,p.AsOf)
  if e!=nil||s.Policy!=StarterWorkloadPolicy||s.AsOf!=p.AsOf||!starterInputs(other,&s,at){return false}
  if len(s.Samples)!=5{return false}
  seen:=map[int]bool{};lastDate,lastID:=f.Date,0
  for _,g:=range s.Samples{
   stamp,e:=time.Parse(time.RFC3339Nano,g.FinalAt)
   d,e2:=time.Parse("2006-01-02",g.Date);fd,e3:=time.Parse("2006-01-02",f.Date)
   if e!=nil||e2!=nil||e3!=nil||!stamp.Before(at)||!d.Before(fd)||fd.Sub(d)>35*24*time.Hour||g.GameID<=0||g.GameID==f.GameID||seen[g.GameID]||g.Date>lastDate||(g.Date==lastDate&&g.GameID>=lastID){return false}
   seen[g.GameID]=true;lastDate,lastID=g.Date,g.GameID
  }
  med,target,ok:=starterTarget(s.Samples,before)
  if !ok||!finite(s.RecentMedian)||!finite(s.TargetMinutes)||math.Abs(med-s.RecentMedian)>1e-8||math.Abs(target-s.TargetMinutes)>1e-8{return false}
 }
 want,ok:=allocateTeamWorkload(f.Next.Team,p.Lineup,p.Requests)
 if !ok||len(want)!=len(p.Players){return false}
 for i,v:=range want{got:=p.Players[i];if got.PlayerID!=v.PlayerID||!finite(got.Before)||!finite(got.After)||math.Abs(got.Before-v.Before)>1e-8||math.Abs(got.After-v.After)>1e-8{return false}}
 return true
}
func validTeamWorkload(f Forecast)bool{
 if f.Next==nil||f.Next.TeamWorkload==nil{return true}
 s:=f.Next.TeamWorkload
 if !validTeamPlan(f,s.Plan)||!finite(s.Target)||!finite(s.Over){return false}
 for _,p:=range s.Plan.Players{
  if p.PlayerID!=f.PlayerID{continue}
  if math.Abs(p.Before-f.ProjMin)>1e-7||math.Abs(p.After-s.Target)>1e-8{return false}
  pred:=f.Distributions["full"].WithTargetMinutes(s.Target)
  q,e:=forecastPrice(f,pred)
  return e==nil&&finite(q)&&math.Abs(pred.Minutes-s.Target)<1e-8&&math.Abs(q-s.Over)<1e-8
 }
 return false
}

// Freeze one plan per team/game after the full slate has been built. All
// captured players, including donors and unchanged starters, are measured.
func attachTeamWorkload(rows []Forecast){
 groups:=map[[2]int][]int{}
 for i,f:=range rows{if f.Next!=nil&&f.Next.Team.Available{k:=[2]int{f.GameID,f.Next.Team.Team};groups[k]=append(groups[k],i)}}
 for k,indices:=range groups{
  first:=rows[indices[0]]
  plan:=TeamWorkloadPlan{Policy:TeamWorkloadPolicy,AsOf:first.Next.AsOf,GameID:k[0],Team:k[1]}
  seen:=map[int]bool{}
  bad:=false
  for _,i:=range indices{
   f:=rows[i];s:=f.Next.StarterWorkload
   if f.Next.AsOf!=plan.AsOf{bad=true;break}
   if s==nil||seen[f.PlayerID]{continue}
   if len(plan.Requests)==0{plan.Lineup=s.Lineup}else if !sameStarterLineup(plan.Lineup,s.Lineup){bad=true;break}
   seen[f.PlayerID]=true;plan.Requests=append(plan.Requests,TeamWorkloadRequest{f.PlayerID,*s})
  }
  if bad||len(plan.Requests)==0{continue}
  sort.Slice(plan.Requests,func(i,j int)bool{return plan.Requests[i].PlayerID<plan.Requests[j].PlayerID})
  players,ok:=allocateTeamWorkload(first.Next.Team,plan.Lineup,plan.Requests);if !ok{continue};plan.Players=players
  if !validTeamPlan(first,plan){continue}
  targets:=map[int]float64{};for _,p:=range players{targets[p.PlayerID]=p.After}
  // Atomic per-team capture: if one row cannot be repriced or validated,
  // omit the whole shadow plan, not just the inconvenient forecast.
  proposed:=map[int]*TeamWorkloadShadow{}
  for _,i:=range indices{
   f:=rows[i];target,ok:=targets[f.PlayerID];if !ok||target<=0{bad=true;break}
   pred:=f.Distributions["full"].WithTargetMinutes(target);over,e:=forecastPrice(f,pred)
   if e!=nil||!finite(over){bad=true;break}
   s:=&TeamWorkloadShadow{plan,target,over}
   n:=*f.Next;n.TeamWorkload=s;f.Next=&n
   if !validTeamWorkload(f){bad=true;break}
   proposed[i]=s
  }
  if bad{continue}
  for i,s:=range proposed{rows[i].Next.TeamWorkload=s}
 }
}
