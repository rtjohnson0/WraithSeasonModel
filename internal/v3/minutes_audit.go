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
   if a>=3{s.Under3++};if a<=-3{s.Over3++}
  }
 }
 keys:=[]string{};for k:=range groups{keys=append(keys,k)};sort.Strings(keys)
 out:=[]MinutesAuditGroup{}
 for _,k:=range keys{
  s:=*groups[k]
  if s.N>0{n:=float64(s.N);s.MAE/=n;s.RMSE=math.Sqrt(s.RMSE/n);s.Bias/=n;s.LocationMAE/=n;s.LocationRMSE=math.Sqrt(s.LocationRMSE/n)}
  out=append(out,s)
 }
 return out
}
