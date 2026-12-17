package v3
import("math";"sort";"time";"propsmodel/internal/data")
type RotationProfile struct {
 CloseGames,WideGames int
 CloseCoreMinutes,WideCoreMinutes float64
 CloseBenchMinutes,WideBenchMinutes float64
}
type teamRotationSample struct{date string;at time.Time;team,game int; margin float64; core,bench float64}
func rotationSamples(rows []data.PlayerGame)[]teamRotationSample{
 type acc struct{date string;at time.Time;score float64;minutes map[int]float64;bad bool}
 by:=map[[2]int]*acc{}
 for _,r:=range rows{
  stamp,err:=time.Parse(time.RFC3339Nano,r.SourceFetchedAt)
  if err!=nil||!r.SourceFinal||!r.BoxScoreComplete||!r.AnalyticsReady||r.GameID<=0||r.PlayerID<=0||opponentID(r)==0||!finite(r.Minutes)||r.Minutes<=0||r.Minutes>70||!finite(r.FinalHomeScore)||!finite(r.FinalAwayScore)||r.FinalHomeScore<=0||r.FinalAwayScore<=0{continue}
  k:=[2]int{r.GameID,r.TeamID};a:=by[k];margin:=math.Abs(r.FinalHomeScore-r.FinalAwayScore)
  if a==nil{a=&acc{date:r.Date,at:stamp,score:margin,minutes:map[int]float64{}};by[k]=a}
  if a.date!=r.Date||a.score!=margin{a.bad=true}
  if old,ok:=a.minutes[r.PlayerID];ok&&old!=r.Minutes{a.bad=true}
  a.minutes[r.PlayerID]=r.Minutes;if stamp.After(a.at){a.at=stamp}
 }
 var out []teamRotationSample
 for k,a:=range by{
  if a.bad||len(a.minutes)<8{continue}
  var m []float64;sum:=0.;for _,v:=range a.minutes{m=append(m,v);sum+=v}
  // Regulation only; rank by actual workload rather than falsely identifying starters.
  if math.Abs(sum-240)>1{continue}
  sort.Sort(sort.Reverse(sort.Float64Slice(m)));core:=0.;for _,v:=range m[:5]{core+=v}
  out=append(out,teamRotationSample{a.date,a.at,k[1],k[0],a.score,core*240/sum,(sum-core)*240/sum})
 }
 sort.Slice(out,func(i,j int)bool{if out[i].date!=out[j].date{return out[i].date<out[j].date};if out[i].game!=out[j].game{return out[i].game<out[j].game};return out[i].team<out[j].team})
 return out
}
func rotationProfile(samples []teamRotationSample,team int,date string,at time.Time)(RotationProfile,bool){
 p:=RotationProfile{}
 for _,s:=range samples{
  age:=data.DayNumber(date)-data.DayNumber(s.date);if s.team!=team||age<1||age>120||!s.at.Before(at){continue}
  if s.margin<8{p.CloseGames++;p.CloseCoreMinutes+=s.core;p.CloseBenchMinutes+=s.bench}else if s.margin>=15{p.WideGames++;p.WideCoreMinutes+=s.core;p.WideBenchMinutes+=s.bench}
 }
 if p.CloseGames<5||p.WideGames<5{return p,false}
 p.CloseCoreMinutes/=float64(p.CloseGames);p.CloseBenchMinutes/=float64(p.CloseGames);p.WideCoreMinutes/=float64(p.WideGames);p.WideBenchMinutes/=float64(p.WideGames)
 return p,true
}
