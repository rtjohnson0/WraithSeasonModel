package v3

import(
 "fmt"
 "math"
 "sort"
 "strings"
 "time"
 "propsmodel/internal/data"
)
const ArchivedShootingPolicy="archived-points-volume-conversion-v1"

type ShootingMean struct{
 RecentGames int `json:"recentGames"`
 ConversionGames int `json:"conversionGames"`
 Through string `json:"through"`
 LatestCapture string `json:"latestCapture"`
 RecentRate float64 `json:"recentRate"`
 VolumeRate float64 `json:"volumeRate"`
 Conversion float64 `json:"conversion"`
 RecentMean float64 `json:"recentMean"`
 VolumeMean float64 `json:"volumeMean"`
}
// Use the recorded pregame team, minutes and earlier capture cutoff. Nothing
// about the evaluated game's result or realized minutes enters this function.
func archivedShootingMean(q FrozenQuestion,history []data.PlayerGame)(ShootingMean,bool){
 var out ShootingMean
 cutoff,e:=time.Parse(time.RFC3339Nano,q.FitCutoff)
 logged,z:=time.Parse(time.RFC3339Nano,q.Entry.LoggedAt)
 if e!=nil||z!=nil||cutoff.After(logged)||q.Entry.Stat!="points"||q.Entry.Team==""||!finite(q.Minutes)||q.Minutes<=0||q.Minutes>48||!finite(q.BaselineMean)||q.BaselineMean<=0{return out,false}
 var rows []data.PlayerGame
 seen:=map[int]bool{}
 for _,g:=range history{
  stamp,e:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
  day,d:=time.Parse("2006-01-02",g.Date)
  age:=data.DayNumber(q.Entry.Date)-data.DayNumber(g.Date)
  if g.PlayerID!=q.Entry.PlayerID||!strings.EqualFold(g.TeamAbbr,q.Entry.Team)||g.GameID<=0||g.GameID==q.Entry.GameID||age<=0||age>120||e!=nil||d!=nil||stamp.Before(day)||!stamp.Before(cutoff)||!g.SourceFinal||!g.BoxScoreComplete||!g.AnalyticsReady||!g.ShootingComplete||!finite(g.Minutes)||g.Minutes<=0||g.Minutes>70||!finite(g.Pts)||g.Pts<0||!finite(g.Fga)||g.Fga<0||!finite(g.Fta)||g.Fta<0{continue}
  if seen[g.GameID]{return out,false};seen[g.GameID]=true
  rows=append(rows,g)
 }
 sort.Slice(rows,func(i,j int)bool{if rows[i].Date!=rows[j].Date{return rows[i].Date<rows[j].Date};return rows[i].GameID<rows[j].GameID})
 if len(rows)>40{rows=rows[len(rows)-40:]}
 if len(rows)<5{return out,false}
 n:=len(rows);start:=n-10;if start<0{start=0}
 totalPts,totalVolume,recentPts,recentVolume,recentMinutes:=0.,0.,0.,0.,0.
 latest:=time.Time{}
 for i,g:=range rows{
  volume:=g.Fga+.44*g.Fta
  if volume==0&&g.Pts>0{return out,false}
  totalPts+=g.Pts;totalVolume+=volume
  stamp,_:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
  if stamp.After(latest){latest=stamp}
  if i>=start{recentPts+=g.Pts;recentVolume+=volume;recentMinutes+=g.Minutes}
 }
 if totalVolume<=0||recentMinutes<60||recentVolume<=0{return out,false}
 out.RecentGames=n-start;out.ConversionGames=n;out.Through=rows[n-1].Date;out.LatestCapture=latest.UTC().Format(time.RFC3339Nano)
 out.RecentRate=recentPts/recentMinutes;out.VolumeRate=recentVolume/recentMinutes;out.Conversion=totalPts/totalVolume
 baseRate:=q.BaselineMean/q.Minutes
 // Equal fixed shrink/cap for both arms isolates incremental opportunity
 // decomposition from a simpler recent production-per-minute control.
 adj:=func(rate float64)float64{return q.BaselineMean*clamp(.5+.5*rate/baseRate,.8,1.2)}
 out.RecentMean=adj(out.RecentRate);out.VolumeMean=adj(out.VolumeRate*out.Conversion)
 return out,finite(out.RecentMean)&&finite(out.VolumeMean)
}
type ArchivedShootingScore struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 Dates int `json:"dates"`
 BaseMAE float64 `json:"baseMAE"`
 RecentMAE float64 `json:"recentMAE"`
 VolumeMAE float64 `json:"volumeMAE"`
 BaseRMSE float64 `json:"baseRMSE"`
 RecentRMSE float64 `json:"recentRMSE"`
 VolumeRMSE float64 `json:"volumeRMSE"`
 days map[string]bool
}
type ArchivedShootingPrediction struct{
 Date string `json:"date"`
 GameID int `json:"gameId"`
 PlayerID int `json:"playerId"`
 Baseline float64 `json:"baseline"`
 Actual float64 `json:"actual"`
 Evidence ShootingMean `json:"evidence"`
}
type ArchivedShootingReport struct{
 Policy string `json:"policy"`
 FrozenSHA string `json:"frozenSHA"`
 Eligible int `json:"eligible"`
 Covered int `json:"covered"`
 Scores []ArchivedShootingScore `json:"scores"`
 Predictions []ArchivedShootingPrediction `json:"predictions"`
}
func ArchivedShootingStudy(dir string,grade FrozenGradeReport)(ArchivedShootingReport,error){
 out:=ArchivedShootingReport{Policy:ArchivedShootingPolicy,FrozenSHA:grade.FrozenSHA,Scores:[]ArchivedShootingScore{},Predictions:[]ArchivedShootingPrediction{}}
 if grade.Rules!=FrozenReplayRules||len(grade.FrozenSHA)!=64{return out,fmt.Errorf("unexpected archived replay identity")}
 boxes,e:=data.LoadStatsResearchDir(dir);if e!=nil{return out,e}
 history:=map[int][]data.PlayerGame{}
 for _,b:=range boxes{history[b.PlayerID]=append(history[b.PlayerID],b)}
 scores:=map[string]*ArchivedShootingScore{};seen:=map[string]bool{}
 for _,r:=range grade.Rows{
  q,g:=r.Question,r.Grade;f:=q.Entry
  if f.Stat!="points"||!f.Verified()||!g.Verified()||g.GameID!=f.GameID||g.PlayerID!=f.PlayerID||g.Stat!=f.Stat||g.Date!=f.Date||g.Line!=f.Line||g.Side!=f.Side||g.Odds!=f.Odds||g.Book!=f.Book||g.LoggedAt!=f.LoggedAt||!finite(g.Actual)||g.Actual<0{continue}
  tip,t:=time.Parse(time.RFC3339Nano,f.Tip);final,z:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
  if t!=nil||z!=nil||final.Before(tip){continue}
  if g.Actual==f.Line{if g.Result!="PUSH"{continue}}else{win:=(f.Side=="OVER"&&g.Actual>f.Line)||(f.Side=="UNDER"&&g.Actual<f.Line);if (win&&g.Result!="WIN")||(!win&&g.Result!="LOSS"){continue}}
  k:=fmt.Sprintf("%s/%d/%d",f.Date,f.GameID,f.PlayerID);if seen[k]{return out,fmt.Errorf("duplicate archived points question %s",k)};seen[k]=true
  out.Eligible++
  v,ok:=archivedShootingMean(q,history[f.PlayerID]);if !ok{continue}
  out.Covered++
  out.Predictions=append(out.Predictions,ArchivedShootingPrediction{f.Date,f.GameID,f.PlayerID,q.BaselineMean,g.Actual,v})
  for _,scope:=range []string{"all","day/"+f.Date}{
   s:=scores[scope];if s==nil{s=&ArchivedShootingScore{Scope:scope,days:map[string]bool{}};scores[scope]=s}
   a,b,c:=g.Actual-q.BaselineMean,g.Actual-v.RecentMean,g.Actual-v.VolumeMean
   s.N++;s.days[f.Date]=true;s.Dates=len(s.days);s.BaseMAE+=math.Abs(a);s.RecentMAE+=math.Abs(b);s.VolumeMAE+=math.Abs(c);s.BaseRMSE+=a*a;s.RecentRMSE+=b*b;s.VolumeRMSE+=c*c
  }
 }
 names:=[]string{};for k:=range scores{names=append(names,k)};sort.Strings(names)
 for _,name:=range names{s:=scores[name];n:=float64(s.N);s.BaseMAE/=n;s.RecentMAE/=n;s.VolumeMAE/=n;s.BaseRMSE=math.Sqrt(s.BaseRMSE/n);s.RecentRMSE=math.Sqrt(s.RecentRMSE/n);s.VolumeRMSE=math.Sqrt(s.VolumeRMSE/n);out.Scores=append(out.Scores,*s)}
 return out,nil
}
