package v3
import("math";"sort";"time";"propsmodel/internal/data")
type StrengthGame struct{ ID,Home,Away int; Date string; Margin float64; Available time.Time }
type TeamStrengthContext struct{ HomeRating,AwayRating,ExpectedMargin,CloseProbability float64; HomeGames,AwayGames int }
func strengthGames(rows []data.PlayerGame)[]StrengthGame{
 by:=map[int]StrengthGame{};bad:=map[int]bool{};teams:=map[int]map[int]bool{}
 for _,r:=range rows{
  t,e:=time.Parse(time.RFC3339Nano,r.SourceFetchedAt)
  if e!=nil||!r.SourceFinal||!r.BoxScoreComplete||!r.AnalyticsReady||r.GameID<=0||opponentID(r)==0||!finite(r.FinalHomeScore)||!finite(r.FinalAwayScore)||r.FinalHomeScore<=0||r.FinalAwayScore<=0||r.FinalHomeScore==r.FinalAwayScore{continue}
  g:=StrengthGame{r.GameID,r.HomeTeamID,r.VisitorTeamID,r.Date,r.FinalHomeScore-r.FinalAwayScore,t}
  if old,ok:=by[g.ID];ok{if old.Home!=g.Home||old.Away!=g.Away||old.Date!=g.Date||old.Margin!=g.Margin{bad[g.ID]=true};if old.Available.After(t){g.Available=old.Available}}
  by[g.ID]=g;if teams[g.ID]==nil{teams[g.ID]=map[int]bool{}};teams[g.ID][r.TeamID]=true
 }
 out:=[]StrengthGame{};for id,g:=range by{if !bad[id]&&len(teams[id])==2{out=append(out,g)}}
 sort.Slice(out,func(i,j int)bool{if out[i].Date!=out[j].Date{return out[i].Date<out[j].Date};return out[i].ID<out[j].ID});return out
}
// Earlier-only margin ratings with shrinkage. Not standings, playoff odds,
// national-TV flags, or a claim that strong teams necessarily play close games.
func teamStrengthContext(games []StrengthGame,home,away int,date string,at time.Time)(TeamStrengthContext,bool){
 ratings:=map[int]float64{};counts:=map[int]int{}
 for _,g:=range games{age:=data.DayNumber(date)-data.DayNumber(g.Date);if age<1||age>180||!g.Available.Before(at){continue}
  expected:=ratings[g.Home]-ratings[g.Away]+2
  err:=clamp(g.Margin-expected,-25,25);ratings[g.Home]+=.06*err;ratings[g.Away]-=.06*err;counts[g.Home]++;counts[g.Away]++
 }
 if home<=0||away<=0||home==away||counts[home]<10||counts[away]<10{return TeamStrengthContext{},false}
 margin:=ratings[home]-ratings[away]+2
 cdf:=func(x float64)float64{return .5*(1+math.Erf((x-margin)/(12*math.Sqrt2)))}
 return TeamStrengthContext{ratings[home],ratings[away],margin,cdf(8)-cdf(-8),counts[home],counts[away]},true
}
