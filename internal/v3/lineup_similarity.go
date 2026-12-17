package v3

import (
 "math"
 "sort"
 "time"
 "propsmodel/internal/data"
)

type lineupGame struct {
 Date string
 Available time.Time
 Players map[int]float64
}
type lineupKey struct{Game,Team int}
type LineupSimilarity struct {
 Games int `json:"games"`
 EffectiveGames float64 `json:"effectiveGames"`
 MeanMinutes float64 `json:"meanMinutes"`
 Rates [data.NStats]float64 `json:"rates"`
 Similarity float64 `json:"similarity"`
}
// Only completed regulation rotations are comparable. Missing participants
// do not become inferred injured players.
func lineupHistory(rows []data.PlayerGame)map[lineupKey]lineupGame{
 out:=map[lineupKey]lineupGame{};bad:=map[lineupKey]bool{}
 for _,r:=range rows{
  at,err:=time.Parse(time.RFC3339Nano,r.SourceFetchedAt)
  if err!=nil||!r.SourceFinal||!r.AnalyticsReady||!r.BoxScoreComplete||r.GameID<=0||r.TeamID<=0||r.PlayerID<=0||!finite(r.Minutes)||r.Minutes<=0||r.Minutes>48{continue}
  k:=lineupKey{r.GameID,r.TeamID};g,ok:=out[k]
  if !ok{g=lineupGame{r.Date,at,map[int]float64{}}}
  if g.Date!=r.Date{bad[k]=true}
  if old,ok:=g.Players[r.PlayerID];ok&&math.Abs(old-r.Minutes)>1e-8{bad[k]=true}
  g.Players[r.PlayerID]=r.Minutes;if at.After(g.Available){g.Available=at};out[k]=g
 }
 for k,g:=range out{
  total:=0.;for _,m:=range g.Players{total+=m}
  if bad[k]||len(g.Players)<8||math.Abs(total-240)>1{delete(out,k)}
 }
 return out
}
// Compare teammate minute shares, excluding the target player. Weighted
// Jaccard captures changes in workload even when the roster is identical.
func teammateSimilarity(current,old map[int]float64,pid int)float64{
 ids:=map[int]bool{};for id:=range current{ids[id]=true};for id:=range old{ids[id]=true}
 a,b:=0.,0.;for id:=range ids{if id!=pid{a+=current[id];b+=old[id]}}
 if a<=0||b<=0{return 0}
 lo,hi:=0.,0.;for id:=range ids{if id!=pid{x,y:=current[id]/a,old[id]/b;lo+=math.Min(x,y);hi+=math.Max(x,y)}}
 if hi<=0{return 0};return lo/hi
}
func similarLineup(b TeamBudget,pid int,hist []data.PlayerGame,index map[lineupKey]lineupGame,date string,at time.Time)*LineupSimilarity{
 if !b.Available||b.Team<=0{return nil}
 current:=map[int]float64{};sum:=0.;for _,p:=range b.Players{if p.PlayerID<=0||!finite(p.Minutes)||p.Minutes<0||p.Minutes>48{return nil};if _,ok:=current[p.PlayerID];ok{return nil};current[p.PlayerID]=p.Minutes;sum+=p.Minutes}
 if math.Abs(sum-240)>1e-7||current[pid]<8{return nil}
 ordered:=append([]data.PlayerGame(nil),hist...);sort.Slice(ordered,func(i,j int)bool{return ordered[i].Date>ordered[j].Date})
 out:=&LineupSimilarity{};exposure:=0.;seen:=map[int]bool{}
 for _,r:=range ordered{
  age:=data.DayNumber(date)-data.DayNumber(r.Date)
  if age<1||age>180||r.PlayerID!=pid||r.TeamID!=b.Team||seen[r.GameID]||!finite(r.Minutes)||r.Minutes<8||r.Minutes>48||math.Abs(r.Minutes-current[pid])>8{continue}
  g,ok:=index[lineupKey{r.GameID,r.TeamID}];stamp,err:=time.Parse(time.RFC3339Nano,r.SourceFetchedAt)
  if !ok||g.Date!=r.Date||!g.Available.Before(at)||err!=nil||!stamp.Before(at)||!r.SourceFinal||!r.BoxScoreComplete||!r.AnalyticsReady{continue}
  if m,ok:=g.Players[pid];!ok||math.Abs(m-r.Minutes)>1e-8{continue}
  sim:=teammateSimilarity(current,g.Players,pid);if sim<.65{continue}
  valid:=true;for _,s:=range data.Stats{if v:=r.Value(s);!finite(v)||v<0{valid=false}};if !valid{continue}
  seen[r.GameID]=true;w:=sim*sim*math.Exp(-float64(age)/90)
  out.Games++;out.EffectiveGames+=w;out.MeanMinutes+=w*r.Minutes;out.Similarity+=w*sim;exposure+=w*r.Minutes
  for k,s:=range data.Stats{out.Rates[k]+=w*r.Value(s)}
  if out.Games>=25{break}
 }
 if out.Games<5||out.EffectiveGames<2||exposure<60{return nil}
 out.MeanMinutes/=out.EffectiveGames;out.Similarity/=out.EffectiveGames
 for k:=range out.Rates{out.Rates[k]/=exposure};return out
}
