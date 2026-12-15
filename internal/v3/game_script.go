package v3

import (
 "math"
 "sort"
 "time"
 "propsmodel/internal/data"
 "propsmodel/internal/gamepace"
 "propsmodel/internal/predictor"
)

const ScriptPolicy="v3-margin-pace-mixture-shadow-v1"
const scriptStates=6

// Regimes are final margin (<8, 8–14, >=15) crossed with estimated
// regulation-normalized pace (<100, >=100). Neither is a target-game input.
func scriptState(margin,pace float64)int{
 n:=0;if math.Abs(margin)>=15{n=4}else if math.Abs(margin)>=8{n=2}
 if pace>=100{n++};return n
}
func scriptSpread(f Forecast)(int,bool){
 if len(f.Context.Features)!=len(FeatureNames)||f.Context.Features[6]!=1||!finite(f.Context.Features[5])||f.Context.Features[5]<0||f.Context.Features[5]>25./15+1e-8{return 0,false}
 v:=f.Context.Features[5]*15
 if v<5{return 0,true};if v<10{return 1,true};return 2,true
}
func scriptWorkload(m float64)int{if m<20{return 0};if m<26{return 1};if m<32{return 2};return 3}

type ScriptMoment struct{
 N int `json:"n"`
 Sum float64 `json:"sum"`
}
func (m ScriptMoment)add(x float64)ScriptMoment{m.N++;m.Sum+=x;return m}
type scriptGroup struct{
 All ScriptMoment
 By [scriptStates]ScriptMoment
}
type scriptWeight struct{
 Count [scriptStates]int
 Days map[string]bool
}
type ScriptFit struct{
 Before,AsOf,Through,Revision string
 Games int
 Weights [3]scriptWeight
 Minutes [4]scriptGroup
 Rates [4][data.NStats]scriptGroup
}

// Same-revision earlier outcomes, complete box possessions, one game for
// scenario frequency and one player-game for minute residuals. Stats are
// separate rate questions, using realized minutes only as training exposure.
func fitGameScripts(rows []Result,boxes []data.PlayerGame,date string,at time.Time,revision string)ScriptFit{
 m:=ScriptFit{Before:date,AsOf:at.UTC().Format(time.RFC3339Nano),Revision:revision}
 filtered:=[]data.PlayerGame{}
 for _,b:=range boxes{
  stamp,e:=time.Parse(time.RFC3339Nano,b.SourceFetchedAt)
  age:=data.DayNumber(date)-data.DayNumber(b.Date)
  if e==nil&&stamp.Before(at)&&age>0&&age<=90&&b.AnalyticsReady&&b.SourceFinal&&b.BoxScoreComplete{filtered=append(filtered,b)}
 }
 games,_:=gamepace.Build(filtered)
 actual:=map[int]gamepace.Game{}
 for _,g:=range games{if actualGameAvailable(g,at){actual[g.ID]=g}}
 ordered:=append([]Result(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{a,b:=ordered[i].Forecast,ordered[j].Forecast;if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
 seenGames,seenPlayers,seenQuestions:=map[int]bool{},map[[2]int]bool{},map[string]bool{}
 for _,r:=range ordered{
  f:=r.Forecast
  if f.Next==nil||minutesRevision(f)!=revision||f.Date>=date||data.DayNumber(date)-data.DayNumber(f.Date)>90||!Valid(f)||!benchmarkGrade(f,r.Grade)||seenQuestions[key(f)]{continue}
  captured,e:=time.Parse(time.RFC3339Nano,f.LoggedAt);tip,te:=time.Parse(time.RFC3339Nano,f.Tip);final,z:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if e!=nil||te!=nil||z!=nil||!captured.Before(tip)||!final.Before(at)||!captured.Before(final){continue}
  band,ok:=scriptSpread(f);g,found:=actual[f.GameID]
  if !ok||!found||g.Date!=f.Date||!finite(g.Pace)||g.Pace<70||g.Pace>130{continue}
  b,found:=g.Players[f.PlayerID];stamp,be:=time.Parse(time.RFC3339Nano,b.SourceFetchedAt)
  if !found||be!=nil||!stamp.Equal(final)||b.TeamID!=r.Grade.SourceTeamID||b.TeamID!=f.Next.Team.Team||r.ActualMinutes==nil||!finite(*r.ActualMinutes)||math.Abs(*r.ActualMinutes-b.Minutes)>1e-8||b.Minutes<=0||b.Minutes>70||math.Abs(b.Value(data.Stat(f.Stat))-r.Grade.Actual)>1e-8{continue}
  // No game label may have been retrieved before tip.
  complete:=true
  for _,p:=range g.Players{ts,err:=time.Parse(time.RFC3339Nano,p.SourceFetchedAt);if err!=nil||ts.Before(tip){complete=false;break}}
  if !complete{continue}
  seenQuestions[key(f)]=true
  state:=scriptState(g.HomeScore-g.AwayScore,g.Pace)
  if f.Date>m.Through{m.Through=f.Date}
  if !seenGames[g.ID]{
   seenGames[g.ID]=true;m.Games++
   w:=&m.Weights[band];if w.Days==nil{w.Days=map[string]bool{}}
   w.Count[state]++;w.Days[g.Date]=true
  }
  w:=scriptWorkload(f.ProjMin);pid:=[2]int{f.GameID,f.PlayerID}
  if !seenPlayers[pid]{
   seenPlayers[pid]=true;v:=clamp(b.Minutes-f.ProjMin,-12,12)
   a:=&m.Minutes[w];a.All=a.All.add(v);a.By[state]=a.By[state].add(v)
  }
  if data.Stat(f.Stat).IsCombo(){continue}
  k:=data.StatIndex(data.Stat(f.Stat));rate:=f.Distributions["full"].Rate[k];expected:=rate*b.Minutes
  if !finite(expected)||expected<=0||!finite(r.Grade.Actual)||r.Grade.Actual<0{continue}
  // Log actual/expected after controlling for realized minutes. This is
  // residual learning beyond V3, not a second automatic pace multiplier.
  v:=clamp(math.Log((r.Grade.Actual+.5)/(expected+.5)),-.7,.7)
  a:=&m.Rates[w][k];a.All=a.All.add(v);a.By[state]=a.By[state].add(v)
 }
 return m
}

type ScriptNode struct{
 Weight float64 `json:"weight"`
 Minutes float64 `json:"minutes"`
 Factor float64 `json:"factor"`
 Mean float64 `json:"mean"`
}
type ScriptEvidence struct{
 Policy string `json:"policy"`
 Before string `json:"before"`
 Through string `json:"through"`
 AsOf string `json:"asOf"`
 Revision string `json:"revision"`
 SpreadBand int `json:"spreadBand"`
 Games int `json:"games"`
 Dates int `json:"dates"`
 Counts [scriptStates]int `json:"counts"`
 MinuteAll ScriptMoment `json:"minuteAll"`
 MinuteBy [scriptStates]ScriptMoment `json:"minuteBy"`
 RateAll ScriptMoment `json:"rateAll"`
 RateBy [scriptStates]ScriptMoment `json:"rateBy"`
 Nodes [scriptStates]ScriptNode `json:"nodes"`
 Minutes float64 `json:"minutes"`
 Mean float64 `json:"mean"`
 Over float64 `json:"over"`
 ControlMinutes float64 `json:"controlMinutes"`
 ControlOver float64 `json:"controlOver"`
}
func momentValid(all ScriptMoment,by [scriptStates]ScriptMoment,limit float64)bool{
 if all.N<100||!finite(all.Sum)||math.Abs(all.Sum)>limit*float64(all.N)+1e-7{return false}
 n:=0;sum:=0.
 for _,m:=range by{if m.N<0||!finite(m.Sum)||math.Abs(m.Sum)>limit*float64(m.N)+1e-7{return false};n+=m.N;sum+=m.Sum}
 return n==all.N&&math.Abs(sum-all.Sum)<1e-6
}
func scriptPred(base predictor.Pred,k int,delta,logFactor float64)predictor.Pred{
 p:=base.WithTargetMinutes(clamp(base.Minutes+clamp(delta,-4,4),1,48))
 p.Rate[k]*=math.Exp(clamp(logFactor,math.Log(.9),math.Log(1.1)))
 return p
}
func scriptCal(f Forecast,raw float64)float64{
 if f.Next.Calibration.Active{return f.Next.Calibration.probability(raw,f.MarketOver)}
 return clamp(f.Blend*raw+(1-f.Blend)*f.MarketOver,.01,.99)
}

// Mix unconditional over and non-push mass, then calibrate once. Averaging
// already-conditioned over probabilities is wrong for integer lines.
func calculateScript(f Forecast,e *ScriptEvidence)bool{
 if f.Next==nil||data.Stat(f.Stat).IsCombo()||!momentValid(e.MinuteAll,e.MinuteBy,12)||!momentValid(e.RateAll,e.RateBy,.7){return false}
 total:=0;for _,n:=range e.Counts{if n<0{return false};total+=n}
 if total!=e.Games||total<40||e.Dates<7||e.Dates>total{return false}
 k:=data.StatIndex(data.Stat(f.Stat));base:=f.Distributions["full"]
 pooledM:=e.MinuteAll.Sum/float64(e.MinuteAll.N+100)
 pooledR:=e.RateAll.Sum/float64(e.RateAll.N+100)
 ctrl:=scriptPred(base,k,pooledM,pooledR)
 cp,err:=ctrl.ProbOver(data.Stat(f.Stat),f.Line);if err!=nil||!finite(cp.Over){return false}
 e.ControlMinutes=ctrl.Minutes;e.ControlOver=scriptCal(f,cp.Over)
 e.Minutes=0;e.Mean=0
 numerator,denom:=0.,0.
 for i,n:=range e.Counts{
  // Symmetric 2-game prior per state; sparse state effects shrink to pooled.
  weight:=float64(n+2)/float64(total+2*scriptStates)
  a,b:=e.MinuteBy[i],e.RateBy[i]
  dm:=(a.Sum+50*pooledM)/float64(a.N+50)
  dr:=(b.Sum+50*pooledR)/float64(b.N+50)
  p:=scriptPred(base,k,dm,dr)
  q,z:=p.ProbOver(data.Stat(f.Stat),f.Line)
  if z!=nil||!finite(q.Over)||!finite(q.Push)||q.Push<0||q.Push>1{return false}
  e.Nodes[i]=ScriptNode{weight,p.Minutes,p.Rate[k]/base.Rate[k],p.Mean(data.Stat(f.Stat))}
  if !finite(e.Nodes[i].Factor)||!finite(e.Nodes[i].Mean){return false}
  e.Minutes+=weight*p.Minutes;e.Mean+=weight*e.Nodes[i].Mean
  numerator+=weight*(1-q.Push)*q.Over;denom+=weight*(1-q.Push)
 }
 if denom<=0{return false}
 e.Over=scriptCal(f,numerator/denom)
 return finite(e.Over)&&finite(e.Mean)&&finite(e.Minutes)
}
func (m ScriptFit)Forecast(f Forecast)*ScriptEvidence{
 if f.Next==nil||data.Stat(f.Stat).IsCombo()||m.Before!=f.Date||m.Revision!=minutesRevision(f){return nil}
 band,ok:=scriptSpread(f);if !ok{return nil}
 fit,z:=time.Parse(time.RFC3339Nano,m.AsOf);stage,s:=time.Parse(time.RFC3339Nano,f.Next.AsOf);if z!=nil||s!=nil||fit.After(stage)||m.Through==""||m.Through>=f.Date{return nil}
 w:=m.Weights[band];n:=0;for _,v:=range w.Count{n+=v}
 group:=scriptWorkload(f.ProjMin);a,b:=m.Minutes[group],m.Rates[group][data.StatIndex(data.Stat(f.Stat))]
 e:=&ScriptEvidence{Policy:ScriptPolicy,Before:m.Before,Through:m.Through,AsOf:m.AsOf,Revision:m.Revision,SpreadBand:band,Games:n,Dates:len(w.Days),Counts:w.Count,MinuteAll:a.All,MinuteBy:a.By,RateAll:b.All,RateBy:b.By}
 if !calculateScript(f,e){return nil};return e
}
func validGameScript(f Forecast)bool{
 if f.Next==nil||f.Next.GameScript==nil{return true}
 s:=f.Next.GameScript
 b,ok:=scriptSpread(f)
 at,e:=time.Parse(time.RFC3339Nano,s.AsOf);stage,z:=time.Parse(time.RFC3339Nano,f.Next.AsOf)
 through,te:=time.Parse("2006-01-02",s.Through);date,de:=time.Parse("2006-01-02",f.Date)
 if !ok||e!=nil||z!=nil||te!=nil||de!=nil||at.After(stage)||!through.Before(date)||s.Before!=f.Date||s.Policy!=ScriptPolicy||s.Revision!=minutesRevision(f)||s.SpreadBand!=b{return false}
 want:=*s;if !calculateScript(f,&want){return false}
 equal:=func(a,b float64)bool{return finite(a)&&finite(b)&&math.Abs(a-b)<1e-8}
 if !equal(s.Minutes,want.Minutes)||!equal(s.Mean,want.Mean)||!equal(s.Over,want.Over)||!equal(s.ControlMinutes,want.ControlMinutes)||!equal(s.ControlOver,want.ControlOver){return false}
 for i,n:=range want.Nodes{v:=s.Nodes[i];if !equal(v.Weight,n.Weight)||!equal(v.Minutes,n.Minutes)||!equal(v.Factor,n.Factor)||!equal(v.Mean,n.Mean){return false}}
 return true
}
