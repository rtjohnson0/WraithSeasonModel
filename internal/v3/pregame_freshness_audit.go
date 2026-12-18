package v3
import("path/filepath";"sort";"strings";"time";"propsmodel/internal/data")
type PregameFreshness struct{
 Revision string `json:"revision"`
 Date string `json:"date"`
 Category string `json:"category"`
 Questions int `json:"questions"`
 Within30 int `json:"capturedWithin30mOfTip"`
 Within60 int `json:"capturedWithin60mOfTip"`
 MeanLeadMinutes float64 `json:"meanLeadMinutes"`
 MeanQuoteAgeMinutes float64 `json:"meanQuoteAgeMinutes"`
 RotationContext int `json:"rotationContext"`
 RosterDepartureContext int `json:"rosterDepartureContext"`
 ReturningStarterContext int `json:"returningStarterContext"`
 StructuralJointBudgetAvailable int `json:"structuralJointBudgetAvailable"`
 FreshExpectedLineup int `json:"freshExpectedLineup"`
 FreshConfirmedLineup int `json:"freshConfirmedLineup"`
 NoFreshLineup int `json:"noFreshLineup"`
}
func structuralRotationReason(reason string)(departure,returning bool){
 return strings.Contains(reason,"current roster departure redistribution"),strings.Contains(reason,"confirmed returning starter redistribution")
}
func leadBucket(lead time.Duration)(within30,within60 bool){return lead>0&&lead<=30*time.Minute,lead>0&&lead<=60*time.Minute}
func PregameFreshnessAudit(dir string,at time.Time)([]PregameFreshness,error){
 out:=[]PregameFreshness{}
 for _,spec:=range [][2]string{{LogFile,"initial"},{JointLogFile,"joint"},{ProductionLogFile,"production"}}{
  rows,e:=Read[Forecast](filepath.Join(dir,spec[0]));if e!=nil{return nil,e}
  sort.SliceStable(rows,func(i,j int)bool{a,b:=rows[i],rows[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  seen:=map[string]bool{};groups:=map[string]*PregameFreshness{}
  for _,f:=range rows{
   if minutesRevision(f)!=spec[1]||!Valid(f)||seen[key(f)]{continue}
   logged,e:=time.Parse(time.RFC3339Nano,f.LoggedAt);tip,z:=time.Parse(time.RFC3339Nano,f.Tip);quote,q:=time.Parse(time.RFC3339Nano,f.QuoteAt)
   if e!=nil||z!=nil||q!=nil||logged.After(at)||tip.After(at)||!logged.Before(tip)||quote.After(logged){continue};seen[key(f)]=true
   cat:="singles";if data.Stat(f.Stat).IsCombo(){cat="combos"}
   revision:=spec[1];if f.Next!=nil{revision+="/"+f.Next.Policy;if f.Next.Production!=nil{revision+="/"+f.Next.Production.Revision}}
   k:=revision+"/"+f.Date+"/"+cat;s:=groups[k];if s==nil{s=&PregameFreshness{Revision:revision,Date:f.Date,Category:cat};groups[k]=s}
   s.Questions++;lead:=tip.Sub(logged);s.MeanLeadMinutes+=lead.Minutes();s.MeanQuoteAgeMinutes+=logged.Sub(quote).Minutes()
   a,b:=leadBucket(lead);if a{s.Within30++};if b{s.Within60++}
   // Only count explicit, timestamped projected lineup records saved on
   // the original question; no later injury/lineup recovery or inference.
   expected,confirmed:=false,false
   if r:=f.Rotation;r!=nil{
    s.RotationContext++
    departure,returning:=structuralRotationReason(r.Reason)
    if departure{s.RosterDepartureContext++};if returning{s.ReturningStarterContext++}
    if (departure||returning)&&f.Next!=nil&&f.Next.Team.Available{s.StructuralJointBudgetAvailable++}
    for _,l:=range r.PregameLineups{
     capture,ce:=time.Parse(time.RFC3339Nano,l.Captured);updated,ue:=time.Parse(time.RFC3339Nano,l.Updated)
     if ce!=nil||ue!=nil||capture.After(logged)||updated.After(capture)||logged.Sub(capture)>30*time.Minute||logged.Sub(updated)>30*time.Minute||l.Game!=f.GameID||l.Team<=0||len(l.Lineup)!=5{continue}
     ids:=map[int]bool{};own:=false;valid:=true
     for _,p:=range l.Lineup{if p.Player.ID<=0||ids[p.Player.ID]{valid=false;break};ids[p.Player.ID]=true;if p.Player.ID==f.PlayerID{own=true}}
     if !valid||!own{continue}
     if l.Status=="confirmed"{confirmed=true};if l.Status=="expected"{expected=true}
    }
   }
   if confirmed{s.FreshConfirmedLineup++}else if expected{s.FreshExpectedLineup++}else{s.NoFreshLineup++}
  }
  names:=[]string{};for k:=range groups{names=append(names,k)};sort.Strings(names)
  for _,k:=range names{s:=groups[k];s.MeanLeadMinutes/=float64(s.Questions);s.MeanQuoteAgeMinutes/=float64(s.Questions);out=append(out,*s)}
 }
 return out,nil
}
