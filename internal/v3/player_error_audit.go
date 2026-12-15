package v3
import("fmt";"math";"path/filepath";"sort";"time")
type PlayerError struct{
 Revision string `json:"revision"`
 Scope string `json:"scope"`
 PlayerID int `json:"playerId,omitempty"`
 Player string `json:"player,omitempty"`
 Stat string `json:"stat"`
 N int `json:"n"`
 Dates int `json:"dates"`
 MeanMAE float64 `json:"meanMAE"`
 MeanBias float64 `json:"meanBias"`
 MinutesMAE float64 `json:"minutesMAE"`
 MinutesN int `json:"minutesN"`
 days map[string]bool
}
func playerBand(m float64)string{if m<20{return "under20"};if m<26{return "20-26"};if m<32{return "26-32"};return "32+"}
func PlayerErrorAudit(dir string,at time.Time)([]PlayerError,error){
 out:=[]PlayerError{}
 for _,spec:=range [][2]string{{SettledFile,"initial"},{JointSettledFile,"joint"},{ProductionSettledFile,"production"}}{
  rows,e:=Read[Result](filepath.Join(dir,spec[0]));if e!=nil{return nil,e}
  sort.SliceStable(rows,func(i,j int)bool{a,b:=rows[i].Forecast,rows[j].Forecast;if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  seen:=map[string]bool{};groups:=map[string]*PlayerError{}
  for _,r:=range rows{f:=r.Forecast
   if minutesRevision(f)!=spec[1]||!Valid(f)||seen[key(f)]{continue};seen[key(f)]=true
   stamp,e:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
   if e!=nil||stamp.After(at)||!benchmarkGrade(f,r.Grade)||!finite(f.ProjMean)||f.ProjMean<0||!finite(f.ProjMin)||f.ProjMin<=0||f.ProjMin>48||r.Grade.Actual<0{continue}
   // Scope includes concrete policy revision rather than pooling future revisions.
   revision:=spec[1];if f.Next!=nil{revision+="/"+f.Next.Policy;if f.Next.Production!=nil{revision+="/"+f.Next.Production.Revision}}
   for _,scope:=range []string{"all","workload/"+playerBand(f.ProjMin),fmt.Sprintf("player/%d",f.PlayerID)}{
    k:=revision+"/"+f.Stat+"/"+scope;s:=groups[k];if s==nil{s=&PlayerError{Revision:revision,Scope:scope,Stat:f.Stat,days:map[string]bool{}};if scope==fmt.Sprintf("player/%d",f.PlayerID){s.PlayerID=f.PlayerID;s.Player=f.Player};groups[k]=s}
    delta:=f.ProjMean-r.Grade.Actual;s.N++;s.days[f.Date]=true;s.MeanMAE+=math.Abs(delta);s.MeanBias+=delta
    if r.ActualMinutes!=nil&&finite(*r.ActualMinutes)&&*r.ActualMinutes>0&&*r.ActualMinutes<=70{s.MinutesN++;s.MinutesMAE+=math.Abs(f.ProjMin-*r.ActualMinutes)}
   }
  }
  names:=[]string{};for k:=range groups{names=append(names,k)};sort.Strings(names)
  for _,k:=range names{s:=groups[k];s.Dates=len(s.days);if s.PlayerID>0&&(s.N<5||s.Dates<5){continue};s.MeanMAE/=float64(s.N);s.MeanBias/=float64(s.N);if s.MinutesN>0{s.MinutesMAE/=float64(s.MinutesN)};out=append(out,*s)}
 }
 return out,nil
}
