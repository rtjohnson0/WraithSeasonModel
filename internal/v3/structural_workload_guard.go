package v3

import (
 "math"
 "sort"
 "propsmodel/internal/data"
 "propsmodel/internal/rotation"
)

// A positive-workload median is conditional on playing, not on appearing in
// every team game. Do not treat DNPs, old teams, or future games as minutes.
func activeWorkloadSample(hist []data.PlayerGame, team int, date string, maxAge int) []float64 {
 rows := currentRoleHistory(hist, team, date)
 seen := map[int]bool{}
 vals := []float64{}
 for i:=len(rows)-1;i>=0 && len(vals)<5;i-- {
  g:=rows[i]
  age:=data.DayNumber(date)-data.DayNumber(g.Date)
  if age<1 || age>maxAge || g.GameID<=0 || seen[g.GameID] || !finite(g.Minutes) || g.Minutes>60 {continue}
  seen[g.GameID]=true
  vals=append(vals,g.Minutes)
 }
 return vals
}

func recentActiveMinutes(hist []data.PlayerGame, team int, date string) (float64, bool) {
 vals:=activeWorkloadSample(hist,team,date,45)
 if len(vals)<5{return 0,false}
 sort.Float64s(vals)
 return vals[2],true
}

// New arrivals and players returning to a rotation may have fewer than five
// appearances. A tightly clustered, recent active sample can support only
// a wider reconciliation bound, never independently approve a large shift.
func reconciliationWorkload(hist []data.PlayerGame, team int, date string) (float64,float64,bool){
 if median,ok:=recentActiveMinutes(hist,team,date);ok{
  // A stable pair can signal a new role before it controls the median.
  // Require consecutive appearances on different dates in the last week.
  rows:=currentRoleHistory(hist,team,date)
  if len(rows)>=2{
   a,b:=rows[len(rows)-1],rows[len(rows)-2]
   age:=data.DayNumber(date)-data.DayNumber(b.Date)
   if a.Date>b.Date && a.Date<date && age>=1 && age<=7 && a.GameID>0 && b.GameID>0 && a.GameID!=b.GameID &&
    a.Minutes>=8 && b.Minutes>=8 && a.Minutes<=48 && b.Minutes<=48 && math.Abs(a.Minutes-b.Minutes)<=4 {
    center:=(a.Minutes+b.Minutes)/2
    if math.Abs(center-median)>=8{return (median+center)/2,5,true}
   }
  }
  return median,5,true
 }
 vals:=activeWorkloadSample(hist,team,date,21)
 if len(vals)<3{return 0,0,false}
 sort.Float64s(vals)
 if vals[len(vals)-1]-vals[0]>4{return 0,0,false}
 return vals[len(vals)/2],6,true
}

// A three-game stable role can reveal a stale inherited target. Move at
// most four minutes per reconciliation and keep the same team constraints.
func roleAnchor(current float64, recent []float64) float64 {
 if current<=0 || len(recent)<3{return current}
 low,high:=48.,0.
 for _,m:=range recent[:3]{
  if !finite(m)||m<8||m>48{return current}
  low=math.Min(low,m);high=math.Max(high,m)
 }
 if high-low>5{return current}
 if low-current>=6{return current+math.Min(4,(low-current)/2)}
 if current-high>=6{return current-math.Min(4,(current-high)/2)}
 return current
}

// Reconcile structural allocations against two independent signals: the
// inherited per-player target and the median of five verified active games.
// Both must disagree before a structural target is changed. The five-minute
// tolerance is provisional, not a fitted estimate. All active bounds apply
// simultaneously, so redistribution cannot undo another player's protection.
func guardStructuralRoster(roster []rotation.Replacement, wants map[int]float64, hist map[int][]data.PlayerGame, team int, date string) ([]rotation.Replacement,bool,bool) {
 out:=append([]rotation.Replacement(nil),roster...)
 lo,hi:=make([]float64,len(out)),make([]float64,len(out))
 sum:=0.
 changed:=false
 for i,p:=range out{
  if !finite(p.Projected)||p.Projected<0||p.Projected>48{return roster,false,false}
  lo[i]=math.Max(0,p.Projected-5)
  hi[i]=math.Min(48,p.Projected+5)
  if p.Projected==0{hi[i]=0} // confirmed outs/zero workload stay zero
  if w,ok:=wants[p.PlayerID];ok && w>0 && w<=48 && finite(w) && p.Projected>0{
   recent:=activeWorkloadSample(hist[p.PlayerID],team,date,14)
   w=roleAnchor(w,recent)
   if adjusted:=roleAnchor(p.Projected,recent);adjusted!=p.Projected && math.Abs(adjusted-w)<math.Abs(p.Projected-w){out[i].Projected=adjusted}
   if m,tolerance,ok:=reconciliationWorkload(hist[p.PlayerID],team,date);ok{
    lo[i]=clamp(math.Min(w,m)-tolerance,0,48)
    hi[i]=clamp(math.Max(w,m)+tolerance,lo[i],48)
   }
  }
  out[i].Projected=clamp(out[i].Projected,lo[i],hi[i])
  changed=changed||math.Abs(out[i].Projected-p.Projected)>1e-8
  sum+=out[i].Projected
 }
 if !changed{return roster,false,true}
 delta:=240-sum
 if math.Abs(delta)>1e-8{
  room:=0.
  for i,p:=range out{if delta>0{room+=hi[i]-p.Projected}else{room+=p.Projected-lo[i]}}
  if room+1e-8<math.Abs(delta)||room<=0{return roster,false,false}
  for i:=range out{
   p:=&out[i]
   capacity:=p.Projected-lo[i]
   if delta>0{capacity=hi[i]-p.Projected}
   p.Projected=clamp(p.Projected+delta*capacity/room,lo[i],hi[i])
  }
 }
 sum=0
 for _,p:=range out{sum+=p.Projected}
 if math.Abs(sum-240)>1e-7{return roster,false,false}
 return out,true,true
}

// Do not promote a major joint workload change when independent recent
// playing time cannot corroborate it. Keep the forecast for research.
func guardUnverifiedWorkload(f Forecast, before float64, hist []data.PlayerGame, team int, unresolved bool) {
 if f.Next==nil||f.Next.SelectionEvidence==nil{return}
 // Baseline and final may both lag a role change. Only guard the
 // vulnerable direction, and require two corroborating recent games.
 if !unresolved && team>0 && finite(f.ProjMin) && f.ProjMin>0 {
  vals:=activeWorkloadSample(hist,team,f.Date,10)
  if len(vals)>=2 && math.Abs(vals[0]-vals[1])<=6 &&
   ((f.Side=="UNDER" && math.Min(vals[0],vals[1])>=f.ProjMin+8) ||
    (f.Side=="OVER" && math.Max(vals[0],vals[1])<=f.ProjMin-8)) {
   s:=f.Next.SelectionEvidence
   if !s.MainBlocked{s.GuardReason="Two recent same-team workloads contradict the selected direction by at least eight minutes"}
   s.MainBlocked=true
   s.Eligible=false
   return
  }
 }
 if !unresolved{
  if !finite(before)||before<=0||math.Abs(f.ProjMin-before)<=8{return}
  if median,ok:=recentActiveMinutes(hist,team,f.Date);ok&&math.Abs(f.ProjMin-median)<=5{return}
 }
 s:=f.Next.SelectionEvidence
 s.MainBlocked=true
 s.Eligible=false
 if unresolved{s.GuardReason="Structural rotation could not reconcile independent workload bounds"}else{s.GuardReason="Large workload change lacks corroborating recent active-game minutes"}
}
