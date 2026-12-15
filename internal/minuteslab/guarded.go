package minuteslab

import(
 "fmt"
 "path/filepath"
 "sort"
 "strings"
 "time"
 "propsmodel/internal/picklog"
 "propsmodel/internal/rotation"
 "propsmodel/internal/settlement"
)

// Older guarded V2 provides more chronology, but never trains or grades the
// V3 cohort. Use the original logged rotation and quote, not today's roster.
func loadGuardedMinutes(dir string)([]Sample,error){
 forecasts,e:=picklog.Load(filepath.Join(dir,"v2_guardedlog.jsonl"));if e!=nil{return nil,e}
 if len(forecasts)==0{return nil,nil}
 results,e:=picklog.LoadSettled(filepath.Join(dir,"v2_guardedsettled.jsonl"));if e!=nil{return nil,e}
 ix,e:=settlement.Load(dir);if e!=nil{return nil,e}
 grades:=map[string]picklog.Settled{};key:=func(f picklog.Entry)string{return fmt.Sprintf("%s/%d/%d/%s/%s/%g/%s",f.Date,f.GameID,f.PlayerID,f.Stat,f.LoggedAt,f.Line,f.Side)}
 for _,g:=range results{grades[key(g.Entry)]=g}
 sort.SliceStable(forecasts,func(i,j int)bool{a,b:=forecasts[i],forecasts[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return a.Stat<b.Stat})
 seen:=map[string]bool{};out:=[]Sample{}
 for _,f:=range forecasts{
  r:=f.Rotation
  at,e:=time.Parse(time.RFC3339Nano,f.LoggedAt);tip,t:=time.Parse(time.RFC3339Nano,f.Tip)
  q,qe:=time.Parse(time.RFC3339Nano,f.QuoteAt);u,ue:=time.Parse(time.RFC3339Nano,f.SourceUpdatedAt)
  if e!=nil||t!=nil||qe!=nil||ue!=nil||!at.Before(tip)||q.After(at)||u.After(at)||at.Sub(q)>30*time.Minute||at.Sub(u)>6*time.Hour||!f.Verified()||!f.FullGame()||r==nil||r.Policy!=rotation.GuardedPolicy||!finite(f.ProjMin)||f.ProjMin<=0||f.ProjMin>48||f.GameID<=0||f.PlayerID<=0{continue}
  k:=fmt.Sprintf("%s/%d/%d",f.Date,f.GameID,f.PlayerID);if seen[k]{continue};seen[k]=true
  g,ok:=grades[key(f)];if !ok||!g.Verified()||g.GameID!=f.GameID||g.PlayerID!=f.PlayerID||g.Stat!=f.Stat||g.Odds!=f.Odds||g.Book!=f.Book{continue}
  final,z:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt);if z!=nil||final.Before(tip){continue}
  fresh:=ix.Grade(f,0)
  if !fresh.Verified()||fresh.SourceHash!=g.SourceHash||fresh.SourceFetchedAt!=g.SourceFetchedAt||fresh.Result!=g.Result||fresh.Actual!=g.Actual{continue}
  m,ok:=ix.VerifiedMinutes(f);if !ok||!finite(m)||m<=0||m>70{continue}
  s:=Sample{Date:f.Date,Key:k,Revision:"guarded-v2",Player:f.PlayerID,Captured:at,Final:final,Baseline:f.ProjMin,Actual:m,Group:"other"}
  // Independently specified V2 features; do not pretend absent V3 fields
  // were available. The fit is restricted to this revision.
  allocation:=0.;if r.AllocationApplied{allocation=1}
  delta:=0.;if finite(r.AllocationMinutes)&&r.AllocationMinutes>0{delta=clamp((r.AllocationMinutes-f.ProjMin)/10,-2,2)}
  missing:=0.;seenOut:=map[int]bool{}
  for _,o:=range r.ConfirmedOut{
   stamp,er:=time.Parse(time.RFC3339Nano,o.At)
   if er!=nil||stamp.After(at)||at.Sub(stamp)>30*time.Minute||o.PlayerID==f.PlayerID||o.PlayerID<=0||seenOut[o.PlayerID]||!strings.EqualFold(o.Status,"out"){continue}
   seenOut[o.PlayerID]=true;s.Out=append(s.Out,o.PlayerID)
   for _,p:=range r.TeamRotation{if p.PlayerID==o.PlayerID&&finite(p.Baseline){missing+=clamp(p.Baseline,0,48)}}
  }
  if len(s.Out)>0{s.Group="teammate-out"}
  if g.SourceTeamID>0{s.Team=g.SourceTeamID}
  // SourceTeamID is only used after checking pregame team via settlement;
  // team identity is known pregame, but absent a captured ID use no team
  // residual to avoid introducing outcome-derived metadata.
  s.Team=0
  questionable:=0.;if strings.EqualFold(r.OwnStatus,"questionable"){questionable=1}
  spread,has:=0.,0.;if r.GameContext!=nil&&finite(r.GameContext.Spread)&&r.GameContext.Before==f.Date{spread=clamp(r.GameContext.Spread/10,-3,3);has=1}
  s.X=[]float64{1,(f.ProjMin-26)/12,allocation,delta,clamp(missing/40,0,3),float64(len(s.Out))/5,questionable,spread,has,clamp(float64(r.MatchedGames)/10,0,3)}
  out=append(out,s)
 }
 return out,nil
}
