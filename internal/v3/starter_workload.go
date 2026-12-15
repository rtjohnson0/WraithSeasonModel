package v3

import(
 "math"
 "propsmodel/internal/data"
 "propsmodel/internal/opportunity"
 "propsmodel/internal/rotation"
 "strings"
 "time"
)
const StarterWorkloadPolicy="v3-starter-absence-minutes-shadow-v1"
type StarterWorkload struct{
 WorkloadShadow
 Lineup opportunity.Projected `json:"lineup"`
 OwnStatus string `json:"ownStatus"`
 Absent rotation.Status `json:"absent"`
 AbsentBaseline float64 `json:"absentBaseline"`
 AbsentPosition string `json:"absentPosition"`
 PlayerPosition string `json:"playerPosition"`
}
// Research scenario conditional on playing. Not a confirmed start or a new
// team budget. Require a fresh pregame starting lineup and a same-role out.
func starterPosition(s string)string{
 switch strings.ToUpper(s){case "PG","SG","G":return "G";case "SF","PF","F","W":return "F";case "C","B":return "C"}
 return ""
}
func exactStarterSlot(s string)bool{switch s{case "PG","SG","SF","PF","C":return true};return false}
func starterInputs(f Forecast,s *StarterWorkload,at time.Time)bool{
 l:=s.Lineup
 captured,e:=time.Parse(time.RFC3339Nano,l.Captured)
 updated,u:=time.Parse(time.RFC3339Nano,l.Updated)
 out,o:=time.Parse(time.RFC3339Nano,s.Absent.At)
 if e!=nil||u!=nil||o!=nil||captured.After(at)||updated.After(captured)||out.After(at)||at.Sub(captured)>30*time.Minute||at.Sub(out)>30*time.Minute||l.Game!=f.GameID||l.Team<=0||len(l.Lineup)!=5||(l.Status!="expected"&&l.Status!="confirmed")||!strings.EqualFold(s.Absent.Status,"out")||s.Absent.PlayerID<=0||s.Absent.PlayerID==f.PlayerID||!finite(s.AbsentBaseline)||s.AbsentBaseline<15||s.AbsentBaseline>48{return false}
 status:=strings.ToLower(strings.TrimSpace(s.OwnStatus))
 switch status {case "", "available", "active", "probable", "questionable", "gtd", "game time decision", "day-to-day", "day to day": default:return false}
 if starterPosition(s.AbsentPosition)==""||starterPosition(s.AbsentPosition)!=starterPosition(s.PlayerPosition){return false}
 ids,slots:=map[int]bool{},map[string]bool{}
 found:=false
 for _,p:=range l.Lineup{
  if p.Player.ID<=0||ids[p.Player.ID]||slots[p.Position]||!exactStarterSlot(p.Position)||p.Player.ID==s.Absent.PlayerID{return false}
  ids[p.Player.ID]=true;slots[p.Position]=true
  if p.Player.ID==f.PlayerID&&p.Position==s.PlayerPosition{found=true}
 }
 return found
}
func starterTarget(samples []WorkloadSample,baseline float64)(float64,float64,bool){
 if len(samples)!=5||!finite(baseline)||baseline<=0||baseline>48{return 0,0,false}
 for _,v:=range samples{if !finite(v.Minutes)||v.Minutes<=0||v.Minutes>70{return 0,0,false}}
 median:=medianMinutes(samples)
 // Robust median of recent appearances instead of assuming one short game
 // proves a reduced role. Cap and shrink; never hardcode a 30-minute floor.
 gap:=median-baseline
 if gap<2{return 0,0,false}
 return median,clamp(baseline+clamp(.6*gap,0,4),1,48),true
}
func buildStarterWorkload(f Forecast,hist []data.PlayerGame,team int,r *rotation.Context,at time.Time)*StarterWorkload{
 if r==nil||f.Next==nil{return nil}
 s:=&StarterWorkload{OwnStatus:r.OwnStatus}
 for _,l:=range r.PregameLineups{
  if l.Team!=team||l.Game!=f.GameID{continue}
  for _,p:=range l.Lineup{if p.Player.ID==f.PlayerID{s.Lineup=l;s.PlayerPosition=p.Position}}
 }
 if s.PlayerPosition==""{return nil}
 for _,out:=range r.ConfirmedOut{
  for _,p:=range r.TeamRotation{
   if p.PlayerID==out.PlayerID&&starterPosition(p.Position)==starterPosition(s.PlayerPosition)&&p.Projected==0&&p.Baseline>s.AbsentBaseline{
    s.Absent=out;s.AbsentBaseline=p.Baseline;s.AbsentPosition=p.Position
   }
  }
 }
 if !starterInputs(f,s,at){return nil}
 seen:=map[int]bool{}
 for i:=len(hist)-1;i>=0&&len(s.Samples)<5;i--{
  g:=hist[i];stamp,e:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
  age:=data.DayNumber(f.Date)-data.DayNumber(g.Date)
  if age<1||age>35||e!=nil||!stamp.Before(at)||!g.SourceFinal||!g.BoxScoreComplete||!g.AnalyticsReady||g.PlayerID!=f.PlayerID||g.GameID<=0||g.GameID==f.GameID||seen[g.GameID]||!finite(g.Minutes)||g.Minutes<=0||g.Minutes>70{continue}
  if g.TeamID!=team{return nil}
  seen[g.GameID]=true;s.Samples=append(s.Samples,WorkloadSample{g.GameID,g.Date,g.SourceFetchedAt,g.Minutes})
 }
 median,target,ok:=starterTarget(s.Samples,f.ProjMin);if !ok{return nil}
 p:=f.Distributions["full"].WithTargetMinutes(target)
 over,e:=forecastPrice(f,p)
 if e!=nil||!finite(over)||math.Abs(p.Minutes-target)>1e-8{return nil}
 s.Policy=StarterWorkloadPolicy;s.AsOf=at.UTC().Format(time.RFC3339Nano);s.RecentMedian=median;s.TargetMinutes=target;s.Over=over
 return s
}
func validStarterWorkload(f Forecast)bool{
 if f.Next==nil||f.Next.StarterWorkload==nil{return true}
 s:=f.Next.StarterWorkload
 at,e:=time.Parse(time.RFC3339Nano,s.AsOf)
 logged,l:=time.Parse(time.RFC3339Nano,f.LoggedAt)
 if e!=nil||l!=nil||at.After(logged)||s.AsOf!=f.Next.AsOf||s.Policy!=StarterWorkloadPolicy||!starterInputs(f,s,at){return false}
 seen:=map[int]bool{}
 lastDate,lastID:=f.Date,0
 for _,r:=range s.Samples{
  stamp,e:=time.Parse(time.RFC3339Nano,r.FinalAt);age:=data.DayNumber(f.Date)-data.DayNumber(r.Date)
  if e!=nil||!stamp.Before(at)||age<1||age>35||r.GameID<=0||r.GameID==f.GameID||seen[r.GameID]||r.Date>lastDate||(r.Date==lastDate&&r.GameID>=lastID)||!finite(r.Minutes)||r.Minutes<=0||r.Minutes>70{return false}
  seen[r.GameID]=true;lastDate,lastID=r.Date,r.GameID
 }
 median,target,ok:=starterTarget(s.Samples,f.ProjMin)
 if !ok||!finite(s.RecentMedian)||!finite(s.TargetMinutes)||!finite(s.Over)||math.Abs(median-s.RecentMedian)>1e-8||math.Abs(target-s.TargetMinutes)>1e-8{return false}
 p:=f.Distributions["full"].WithTargetMinutes(target);q,e:=forecastPrice(f,p)
 return e==nil&&finite(q)&&math.Abs(p.Minutes-target)<1e-8&&math.Abs(q-s.Over)<1e-8
}
