package rotation

import (
 "math"
 "propsmodel/internal/data"
 "sort"
 "time"
)

// RestoreConfirmedStarters recognizes a confirmed starter who has been given
// little or zero recent team workload but has a verified prior rotation role.
// The target is a conservative prior workload, not known future playing time.
// Donor reductions conserve regulation minutes and never cut other starters.
func RestoreConfirmedStarters(a Allocation, starters []int, history []data.PlayerGame, roster map[int]int, positions map[int]string, asOf ...time.Time) Allocation {
 if !a.Valid || len(starters)!=5{return a}
 start:=map[int]bool{}
 out:=map[int]bool{}
 for _,id:=range a.Out{out[id]=true}
 for _,id:=range starters{
  if id<=0||start[id]||roster[id]!=a.Team||out[id]{return a}
  start[id]=true
 }
 used:=map[int]float64{}
 sum:=0.
 for id,m:=range a.Minutes{
  if roster[id]!=a.Team||m<0||m>48||math.IsNaN(m)||math.IsInf(m,0){return a}
  used[id]=m;sum+=m
 }
 if math.Abs(sum-240)>1e-7{return a}
 changes:=false
 for _,id:=range starters{
  // A starter already carrying a meaningful workload is not a returning
  // player merely because his last game was poor.
  if used[id]>=18{continue}
  prior:=[]data.PlayerGame{}
  seen:=map[int]bool{}
  for _,g:=range history{
   age:=data.DayNumber(a.Date)-data.DayNumber(g.Date)
   if g.PlayerID!=id||age<1||age>120||!g.SourceFinal||g.Minutes<=0||g.Minutes>48||!g.BoxScoreComplete||seen[g.GameID]{continue}
   if len(asOf)>0 {stamp,err:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt);if err!=nil||!stamp.Before(asOf[0]){continue}}
   seen[g.GameID]=true;prior=append(prior,g)
  }
  sort.Slice(prior,func(i,j int)bool{if prior[i].Date!=prior[j].Date{return prior[i].Date>prior[j].Date};return prior[i].GameID>prior[j].GameID})
  if len(prior)<5{continue}
  if len(prior)>8{prior=prior[:8]}
  vals:=[]float64{}
  for _,g:=range prior{vals=append(vals,g.Minutes)}
  sort.Float64s(vals)
  median:=vals[len(vals)/2]
  if median<22||used[id]>=.6*median{continue}
  target:=math.Min(36,.85*median)
  need:=target-used[id]
  if need<=0{continue}
  // Fund position-compatible bench minutes first, then other bench players.
  for _,same:=range []bool{true,false}{
   if need<=1e-8{break}
   capacity:=0.
   caps:=map[int]float64{}
   for donor,m:=range used{
    if start[donor]||out[donor]||m<=0{continue}
    matches:=positions[id]!=""&&positions[id]==positions[donor]
    if matches!=same{continue}
    cap:=math.Min(m,math.Max(0,.5*a.Minutes[donor]-(a.Minutes[donor]-m)))
    caps[donor]=cap;capacity+=cap
   }
   if capacity<=0{continue}
   moved:=math.Min(need,capacity)
   for donor,cap:=range caps{used[donor]-=moved*cap/capacity}
   used[id]+=moved;need-=moved
   changes=changes||moved>0
  }
 }
 if !changes{return a}
 sum=0.
 for _,m:=range used{if m<0||m>48{return a};sum+=m}
 if math.Abs(sum-240)>1e-7{return a}
 a.ReturningDelta=map[int]float64{}
 for id,m:=range used{if math.Abs(m-a.Minutes[id])>1e-7{a.ReturningDelta[id]=m-a.Minutes[id]}}
 a.Minutes=used
 a.Reason+="; confirmed returning starter redistribution"
 return a
}
