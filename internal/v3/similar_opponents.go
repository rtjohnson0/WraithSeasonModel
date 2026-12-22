package v3
import("math";"sort";"time";"propsmodel/internal/data";"propsmodel/internal/gamepace")
type opponentProfile struct{N int; Pace,Off,Def,Margin float64}
type SimilarOpponent struct{Team int; Distance float64; Games int}
func opponentProfiles(games []gamepace.Game,date string,at time.Time)map[int]opponentProfile{
 out:=map[int]opponentProfile{}
 for _,g:=range games{
  age:=data.DayNumber(date)-data.DayNumber(g.Date)
  if age<1||age>90||!actualGameAvailable(g,at)||!finite(g.Pace)||!finite(g.HomeEff)||!finite(g.AwayEff){continue}
  for _,team:=range []int{g.Home,g.Away}{
   p:=out[team];off,def,margin:=g.HomeEff,g.AwayEff,g.HomeScore-g.AwayScore
   if team==g.Away{off,def,margin=def,off,-margin}
   p.N++;p.Pace+=g.Pace;p.Off+=off;p.Def+=def;p.Margin+=margin;out[team]=p
  }
 }
 for id,p:=range out{n:=float64(p.N);p.Pace/=n;p.Off/=n;p.Def/=n;p.Margin/=n;out[id]=p}
 return out
}
func similarOpponents(profiles map[int]opponentProfile,opp,own int)[]SimilarOpponent{
 p,ok:=profiles[opp];if !ok||p.N<8{return nil}
 var out []SimilarOpponent
 for id,q:=range profiles{
  if id==opp||id==own||q.N<8{continue}
  d:=math.Sqrt(math.Pow((p.Pace-q.Pace)/5,2)+math.Pow((p.Off-q.Off)/.08,2)+math.Pow((p.Def-q.Def)/.08,2)+math.Pow((p.Margin-q.Margin)/8,2))
  if finite(d)&&d<=1.75{out=append(out,SimilarOpponent{id,d,q.N})}
 }
 sort.Slice(out,func(i,j int)bool{if out[i].Distance!=out[j].Distance{return out[i].Distance<out[j].Distance};return out[i].Team<out[j].Team})
 if len(out)>4{out=out[:4]};return out
}
type SimilarOpponentHistory struct{Opponents []SimilarOpponent; Games int; Minutes float64; Rates [data.NStats]float64; BaselineGames int; BaselineMinutes float64; BaselineRates [data.NStats]float64}
func similarOpponentHistory(hist []data.PlayerGame,pid,team int,date string,at time.Time,minutes float64,similar []SimilarOpponent)*SimilarOpponentHistory{
 if len(similar)==0||!finite(minutes)||minutes<=0{return nil}
 weights:=map[int]float64{};for _,s:=range similar{weights[s.Team]=math.Exp(-s.Distance)}
 out:=&SimilarOpponentHistory{Opponents:similar};seen:=map[int]bool{};exposure:=0.; baselineExposure:=0.
 for _,g:=range hist{
  age:=data.DayNumber(date)-data.DayNumber(g.Date);stamp,err:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
  w:=weights[opponentID(g)];if age<1||age>180||err!=nil||!stamp.Before(at)||g.PlayerID!=pid||g.TeamID!=team||g.GameID<=0||seen[g.GameID]||!g.SourceFinal||!g.BoxScoreComplete||!g.AnalyticsReady||!finite(g.Minutes)||g.Minutes<8||g.Minutes>48||math.Abs(g.Minutes-minutes)>6{continue}
  valid:=true;for _,s:=range data.Stats{if v:=g.Value(s);!finite(v)||v<0{valid=false}};if !valid{continue}
  seen[g.GameID]=true; if w<=0 { if opponentID(g)<=0 {continue}; bw:=math.Exp(-float64(age)/90);out.BaselineGames++;out.BaselineMinutes+=g.Minutes;baselineExposure+=bw*g.Minutes;for k,s:=range data.Stats{out.BaselineRates[k]+=bw*g.Value(s)};continue };w*=math.Exp(-float64(age)/90);out.Games++;out.Minutes+=g.Minutes;exposure+=w*g.Minutes
  for k,s:=range data.Stats{out.Rates[k]+=w*g.Value(s)}
 }
 if out.Games<5||exposure<40{return nil};for k:=range out.Rates{out.Rates[k]/=exposure;if baselineExposure>0{out.BaselineRates[k]/=baselineExposure}};return out
}
