package v3

import (
 "math"
 "sort"
 "time"
 "propsmodel/internal/data"
 "propsmodel/internal/predictor"
)

// HeadToHead compares a player's same-team opponent history against his own
// other-opponent history, conditional on comparable minutes and pregame
// availability. Factors are deliberately small and require a separate
// chronological validation against the existing full prediction.
type HeadToHeadGate struct {
 N, Days int
 BaseLoss, TestLoss, BaseBrier, TestBrier float64
 Active bool
}
type HeadToHeadEvidence struct {
 Opponent int `json:"opponent"`
 Matches [data.NStats]int `json:"matches"`
 Factors [data.NStats]float64 `json:"factors"`
 Gates map[string]HeadToHeadGate `json:"gates"`
}
func opponentID(g data.PlayerGame) int {
 if g.HomeTeamID<=0||g.VisitorTeamID<=0||g.HomeTeamID==g.VisitorTeamID{return 0}
 if g.TeamID==g.HomeTeamID{return g.VisitorTeamID}
 if g.TeamID==g.VisitorTeamID{return g.HomeTeamID}
 return 0
}
func headToHeadFactors(hist []data.PlayerGame,pid,team,opp int,date string,at time.Time,minutes float64)([data.NStats]float64,[data.NStats]int){
 factors:=[data.NStats]float64{1,1,1,1};var counts [data.NStats]int
 if team<=0||opp<=0||team==opp||!finite(minutes)||minutes<=0||minutes>48{return factors,counts}
 var match,other [data.NStats]float64
 mm,om:=0.,0.;nm,no:=0,0
 seen:=map[int]bool{}
 ordered:=append([]data.PlayerGame(nil),hist...)
 sort.SliceStable(ordered,func(i,j int)bool{if ordered[i].Date!=ordered[j].Date{return ordered[i].Date>ordered[j].Date};return ordered[i].GameID>ordered[j].GameID})
 for _,g:=range ordered{
  age:=data.DayNumber(date)-data.DayNumber(g.Date)
  stamp,err:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
  if age<1||age>365||err!=nil||!stamp.Before(at)||g.PlayerID!=pid||g.TeamID!=team||g.GameID<=0||seen[g.GameID]||!g.SourceFinal||!g.BoxScoreComplete||!g.AnalyticsReady||!finite(g.Minutes)||g.Minutes<8||g.Minutes>48||math.Abs(g.Minutes-minutes)>6||opponentID(g)==0{continue}
  valid:=true;for _,s:=range data.Stats{v:=g.Value(s);if !finite(v)||v<0{valid=false}};if !valid{continue}
  seen[g.GameID]=true
  w:=math.Exp(-float64(age)/180)
  if opponentID(g)==opp{
   if nm>=8{continue};nm++;mm+=w*g.Minutes
   for k,s:=range data.Stats{match[k]+=w*g.Value(s)}
  }else{
   if no>=30{continue};no++;om+=w*g.Minutes
   for k,s:=range data.Stats{other[k]+=w*g.Value(s)}
  }
 }
 if nm<3||no<10||mm<40||om<150{return factors,counts}
 for k:=range factors{
  counts[k]=nm
  if other[k]<=0{continue}
  base:=other[k]/om
  // 200 pseudo-minutes at the player's comparable-role baseline.
  adjusted:=(match[k]+200*base)/(mm+200)
  factors[k]=clamp(adjusted/base,.94,1.06)
 }
 return factors,counts
}
func fitHeadToHead(rows []Result,hist map[int][]data.PlayerGame,date string,at time.Time,revision string)map[string]HeadToHeadGate{
 out:=map[string]HeadToHeadGate{};days:=map[string]map[string]float64{};seen:=map[string]bool{}
 ordered:=append([]Result(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{if ordered[i].LoggedAt!=ordered[j].LoggedAt{return ordered[i].LoggedAt<ordered[j].LoggedAt};return key(ordered[i].Forecast)<key(ordered[j].Forecast)})
 for _,r:=range ordered{
  f:=r.Forecast;age:=data.DayNumber(date)-data.DayNumber(f.Date)
  if age<1||age>60||f.Next==nil||f.Next.HeadToHead!=nil||minutesRevision(f)!=revision||data.Stat(f.Stat).IsCombo()||seen[key(f)]||!Valid(f)||!benchmarkGrade(f,r.Grade)||r.Grade.Result=="PUSH"{continue}
  captured,ce:=time.Parse(time.RFC3339Nano,f.LoggedAt);final,fe:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if ce!=nil||fe!=nil||!captured.Before(final)||!final.Before(at){continue}
  opp,team:=0,0
  for _,g:=range hist[f.PlayerID]{if g.GameID==f.GameID&&g.Date==f.Date&&g.TeamID==r.Grade.SourceTeamID&&g.SourceFetchedAt==r.Grade.SourceFetchedAt{opp=opponentID(g);team=g.TeamID;break}}
  factors,_:=headToHeadFactors(hist[f.PlayerID],f.PlayerID,team,opp,f.Date,captured,f.ProjMin)
  k:=data.StatIndex(data.Stat(f.Stat));if math.Abs(factors[k]-1)<1e-8{continue}
  pred:=f.Distributions["full"];pred.Rate[k]*=factors[k]
  q,err:=forecastPrice(f,pred);if err!=nil||!finite(q){continue}
  seen[key(f)]=true
  y:=0.;if r.Grade.Actual>f.Line{y=1}
  p:=f.Variants["full"];g:=out[f.Stat];g.N++;g.BaseLoss+=ensembleLoss(p,y);g.TestLoss+=ensembleLoss(q,y);g.BaseBrier+=(p-y)*(p-y);g.TestBrier+=(q-y)*(q-y);out[f.Stat]=g
  if days[f.Stat]==nil{days[f.Stat]=map[string]float64{}}
  days[f.Stat][f.Date]+=ensembleLoss(p,y)-ensembleLoss(q,y)
 }
 for stat,g:=range out{
  n:=float64(g.N);g.BaseLoss/=n;g.TestLoss/=n;g.BaseBrier/=n;g.TestBrier/=n;g.Days=len(days[stat])
  wins:=0;for _,v:=range days[stat]{if v>0{wins++}}
  g.Active=g.N>=150&&g.Days>=7&&wins*2>g.Days&&g.TestLoss+.0005<g.BaseLoss&&g.TestBrier<g.BaseBrier
  out[stat]=g
 }
 return out
}
func applyHeadToHead(p predictor.Pred,hist []data.PlayerGame,pid,team,opp int,date string,at time.Time,gates map[string]HeadToHeadGate)(predictor.Pred,*HeadToHeadEvidence){
 factors,counts:=headToHeadFactors(hist,pid,team,opp,date,at,p.Minutes)
 proof:=&HeadToHeadEvidence{Opponent:opp,Matches:counts,Factors:[data.NStats]float64{1,1,1,1},Gates:map[string]HeadToHeadGate{}}
 applied:=false
 for k,s:=range data.Stats{g:=gates[string(s)];if g.Active&&counts[k]>=3&&math.Abs(factors[k]-1)>1e-8{p.Rate[k]*=factors[k];proof.Factors[k]=factors[k];proof.Gates[string(s)]=g;applied=true}}
 if !applied{return p,nil};return p,proof
}
