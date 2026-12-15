package main
import "math"
const marginResearchPolicy="halftime-score-margin-workload-v1"
type MarginResearch struct{
 Policy string `json:"policy"`
 HomeID int `json:"homeId"`
 AwayID int `json:"awayId"`
 PlayerTeam int `json:"playerTeam"`
 HomeScore float64 `json:"homeScore"`
 AwayScore float64 `json:"awayScore"`
 TeamMargin float64 `json:"teamMargin"`
 RemainingMinutes float64 `json:"remainingMinutes"`
 Mean float64 `json:"mean"`
}
// Deliberately small, untrained stress-test arm. Never use the eventual
// final score to estimate a halftime margin, or infer a score from a partial
// set of player boxes. Without an explicit score this arm stays absent.
func marginResearch(r HalftimeResearch,g Game,team int)*MarginResearch{
 if !halftime(g.Status)||g.ID!=r.Question.GameID||g.HomeID<=0||g.AwayID<=0||g.HomeID==g.AwayID||(team!=g.HomeID&&team!=g.AwayID)||g.HomeScore==nil||g.AwayScore==nil||!validLiveCounts(*g.HomeScore,*g.AwayScore)||*g.HomeScore+*g.AwayScore<=0||*g.HomeScore>150||*g.AwayScore>150{return nil}
 margin:=*g.HomeScore-*g.AwayScore;if team==g.AwayID{margin=-margin}
 shift:=0.
 if math.Abs(margin)>=15{
  magnitude:=math.Min(2,(math.Abs(margin)-12)/8)
  if r.Question.ProjMin>=30{shift=-magnitude}else if r.Question.ProjMin<=20{shift=magnitude*.5}
 }
 m:=math.Max(0,math.Min(24,r.RemainingMinutes+shift))
 rate:=(r.FirstHalfTotal+24*r.Question.ProjMean/r.Question.ProjMin)/(r.FirstHalfMinutes+24)
 return &MarginResearch{marginResearchPolicy,g.HomeID,g.AwayID,team,*g.HomeScore,*g.AwayScore,margin,m,r.FirstHalfTotal+m*rate}
}
