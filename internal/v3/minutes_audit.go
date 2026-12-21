package v3

import (
 "fmt"
 "math"
 "propsmodel/internal/data"
 "propsmodel/internal/picklog"
 "sort"
 "strings"
)

// One earliest valid captured player-game per revision, not one sample per
// prop. Positive bias means the actual workload exceeded the projection.
type MinutesAuditGroup struct {
 Name string `json:"name"`
 N int `json:"n"`
 Dates int `json:"dates"`
 Pending int `json:"pending"`
 MAE float64 `json:"mae"`
 RMSE float64 `json:"rmse"`
 Bias float64 `json:"bias"`
 LocationMAE float64 `json:"locationMAE"`
 LocationRMSE float64 `json:"locationRMSE"`
 LegacyN int `json:"legacyN"`
 LegacyMAE float64 `json:"legacyMAE"`
 LegacyRMSE float64 `json:"legacyRMSE"`
 PairedFinalMAE float64 `json:"pairedFinalMAE"`
 PairedFinalRMSE float64 `json:"pairedFinalRMSE"`
 JointN int `json:"jointN"`
 JointBeforeMAE float64 `json:"jointBeforeMAE"`
 JointAfterMAE float64 `json:"jointAfterMAE"`
 JointBeforeRMSE float64 `json:"jointBeforeRMSE"`
 JointAfterRMSE float64 `json:"jointAfterRMSE"`
 Under3 int `json:"under3"`
 Over3 int `json:"over3"`
 days map[string]bool
}

func auditMinutes(rows []Forecast, grades map[string]picklog.Settled, minutes map[string]*float64, date string)[]MinutesAuditGroup{
 groups:=map[string]*MinutesAuditGroup{}
 seen:=map[string]bool{}
 ordered:=append([]Forecast(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{
  if ordered[i].LoggedAt!=ordered[j].LoggedAt{return ordered[i].LoggedAt<ordered[j].LoggedAt}
  return key(ordered[i])<key(ordered[j])
 })
 for _,f:=range ordered{
  if f.Date>date||!Valid(f){continue}
  k:=fmt.Sprintf("%s/%d/%d",f.Date,f.GameID,f.PlayerID)
  if seen[k]{continue};seen[k]=true
  band:="32+"
  if f.ProjMin<20{band="under20"}else if f.ProjMin<26{band="20-26"}else if f.ProjMin<32{band="26-32"}
  names:=[]string{"all","projected/"+band}
  names=append(names,adjustmentMinutesGroups(f)...)
  age:=data.DayNumber(date)-data.DayNumber(f.Date)
  if age>=0&&age<7{names=append(names,"7d")}
  if age>=0&&age<30{names=append(names,"30d")}
  if f.Next!=nil{
   if f.Next.Role.Changed{names=append(names,"role-change")}
   if f.Next.StarterWorkload!=nil{names=append(names,"starter-absence-scenario")}
  }
  if f.Source!=nil&&f.Source.Lineup!=nil{
   l:=f.Source.Lineup
   if len(l.ConfirmedOut)>0{names=append(names,"teammate-out")}else{names=append(names,"no-recorded-teammate-out")}
   if strings.EqualFold(strings.TrimSpace(l.OwnStatus),"questionable"){names=append(names,"own-questionable")}
  }
  g,m:=grades[key(f)],minutes[key(f)]
  verified:=benchmarkGrade(f,g)&&m!=nil&&finite(*m)&&*m>0&&*m<=70
  // Preserve real results in the all-player cohort. Extreme short outings
  // are a separate diagnostic, not evidence that an injury occurred.
  if verified {
   if unexpectedShortWorkload(f.ProjMin,*m){names=append(names,"unexpected-short-workload")}else{names=append(names,"without-extreme-short-workload")}
  }
  for _,name:=range names{
   s:=groups[name];if s==nil{s=&MinutesAuditGroup{Name:name,days:map[string]bool{}};groups[name]=s}
   if !verified{s.Pending++;continue}
   a,b:=*m-f.ProjMin,*m-f.LocationMinutes
   s.N++;s.days[f.Date]=true;s.Dates=len(s.days)
   s.MAE+=math.Abs(a);s.RMSE+=a*a;s.Bias+=a
   s.LocationMAE+=math.Abs(b);s.LocationRMSE+=b*b
   if f.Upgrade!=nil {s.addPairedMinutes(*m,f.ProjMin,f.Upgrade.LegacyDistribution.Minutes)}
   if f.Next!=nil {s.addJointMinutes(*m,f.ProjMin,f.Next.Before.Minutes)}
   if a>=3{s.Under3++};if a<=-3{s.Over3++}
  }
 }
 keys:=[]string{};for k:=range groups{keys=append(keys,k)};sort.Strings(keys)
 out:=[]MinutesAuditGroup{}
 for _,k:=range keys{
  s:=*groups[k]
  if s.N>0{n:=float64(s.N);s.MAE/=n;s.RMSE=math.Sqrt(s.RMSE/n);s.Bias/=n;s.LocationMAE/=n;s.LocationRMSE=math.Sqrt(s.LocationRMSE/n)}
  if s.LegacyN>0{n:=float64(s.LegacyN);s.LegacyMAE/=n;s.LegacyRMSE=math.Sqrt(s.LegacyRMSE/n);s.PairedFinalMAE/=n;s.PairedFinalRMSE=math.Sqrt(s.PairedFinalRMSE/n)}
  if s.JointN>0{n:=float64(s.JointN);s.JointBeforeMAE/=n;s.JointAfterMAE/=n;s.JointBeforeRMSE=math.Sqrt(s.JointBeforeRMSE/n);s.JointAfterRMSE=math.Sqrt(s.JointAfterRMSE/n)}
  out=append(out,s)
 }
 return out
}

 // These are recorded pregame signals, not causal labels inferred from outcomes.
func adjustmentMinutesGroups(f Forecast) []string {
 names:=[]string{}
 if f.Rotation==nil {names=append(names,"adjustment/rotation-receipt-missing")} else {
  names=append(names,"adjustment/rotation-receipt-present")
  departure,returning:=structuralRotationReason(f.Rotation.Reason)
  if departure {names=append(names,"adjustment/roster-departure")}
  if returning {names=append(names,"adjustment/returning-starter")}
  if departure||returning {
   if f.Next!=nil&&f.Next.Team.Available&&strings.Contains(f.Next.Team.Reason,"structural roster rotation preserved"){
    names=append(names,"adjustment/structural-budget-preserved")
   }else{names=append(names,"adjustment/structural-budget-unverified")}
  }
 }
 if f.Next!=nil {
  if strings.Contains(f.Next.Team.Reason,"independent active-workload bounds reconciled"){names=append(names,"adjustment/workload-bounds-reconciled")}
  if strings.Contains(f.Next.Team.Reason,"could not reconcile independent workload bounds"){names=append(names,"adjustment/workload-bounds-infeasible")}
  if f.Next.Team.Available&&finite(f.Next.Before.Minutes)&&f.Next.Before.Minutes>0 {
   shift:=f.ProjMin-f.Next.Before.Minutes
   if shift>8{names=append(names,"joint-shift/large-increase")}else if shift< -8{names=append(names,"joint-shift/large-decrease")}else if math.Abs(shift)>=3{names=append(names,"joint-shift/moderate")}else{names=append(names,"joint-shift/small")}
  }
 }
 if f.Upgrade!=nil&&f.Upgrade.Workload.ScenarioMix {names=append(names,"adjustment/game-script-mixture")}
 return names
}
func (s *MinutesAuditGroup) addPairedMinutes(actual,projected,legacy float64){
 if !finite(actual)||!finite(projected)||!finite(legacy)||legacy<=0||legacy>48{return}
 a,b:=actual-projected,actual-legacy
 s.LegacyN++
 s.LegacyMAE+=math.Abs(b);s.LegacyRMSE+=b*b
 s.PairedFinalMAE+=math.Abs(a);s.PairedFinalRMSE+=a*a
}

func (s *MinutesAuditGroup) addJointMinutes(actual,projected,before float64){
 if !finite(actual)||actual<=0||actual>70||!finite(projected)||projected<=0||projected>70||!finite(before)||before<=0||before>70{return}
 a,b:=actual-projected,actual-before
 s.JointN++
 s.JointBeforeMAE+=math.Abs(b);s.JointBeforeRMSE+=b*b
 s.JointAfterMAE+=math.Abs(a);s.JointAfterRMSE+=a*a
}
