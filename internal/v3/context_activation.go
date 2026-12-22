package v3

import (
 "math"
 "sort"
 "time"
 "propsmodel/internal/data"
 "propsmodel/internal/predictor"
)

const ContextActivationPolicy="v3-production-context-v1"
type ContextTrial struct {
 Rate float64 `json:"rate"`
 Alpha float64 `json:"alpha"`
 Over float64 `json:"over"`
}
type ContextGate struct{
 N,Days,WinningDays int
 Through string
 BaseLoss,TestLoss,BaseBrier,TestBrier float64
}
func (g ContextGate)Active(date string)bool{
 return g.N>=100&&g.Days>=7&&g.Days<=g.N&&g.WinningDays*2>g.Days&&g.WinningDays<=g.Days&&g.Through!=""&&g.Through<date&&finite(g.BaseLoss)&&finite(g.TestLoss)&&finite(g.BaseBrier)&&finite(g.TestBrier)&&g.TestLoss>=0&&g.TestBrier>=0&&g.BaseLoss>g.TestLoss+.0005&&g.BaseBrier>g.TestBrier
}
type ContextActivation struct{
 Policy string `json:"policy"`
 Stat string `json:"stat"`
 Method string `json:"method"`
 Before predictor.Pred `json:"before"`
 Gate ContextGate `json:"gate"`
}
func contextTrial(f Forecast,p predictor.Pred,rate,alpha float64)(ContextTrial,bool){
 k:=data.StatIndex(data.Stat(f.Stat));if data.Stat(f.Stat).IsCombo()||k<0||k>=data.NStats||p.Rate[k]<=0||!finite(rate)||!finite(alpha)||rate<=0||alpha<0||rate<p.Rate[k]*.9-1e-8||rate>p.Rate[k]*1.1+1e-8{return ContextTrial{},false}
 p.Rate[k],p.Alpha[k]=rate,alpha
 q,e:=forecastPrice(f,p);return ContextTrial{rate,alpha,q},e==nil&&finite(q)&&q>0&&q<1
}
// Evaluate only previously frozen, unmodified forecasts. Active rows retain
// the untouched control in the activation receipt for continuing comparison.
func fitContextGates(rows []Result,date string,at time.Time,rev string)map[string]ContextGate{
 out:=map[string]ContextGate{};days:=map[string]map[string]float64{};seen:=map[string]bool{}
 xs:=append([]Result(nil),rows...);sort.SliceStable(xs,func(i,j int)bool{return xs[i].LoggedAt<xs[j].LoggedAt})
 for _,r:=range xs{
  f:=r.Forecast;age:=data.DayNumber(date)-data.DayNumber(f.Date);final,fe:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if age<1||age>60||fe!=nil||!final.Before(at)||f.Next==nil||minutesRevision(f)!=rev||seen[key(f)]||!Valid(f)||!benchmarkGrade(f,r.Grade)||r.Grade.Result=="PUSH"{continue}
  seen[key(f)]=true
  p:=f.Variants["full"];if a:=f.Next.ContextActivation;a!=nil{q,e:=forecastPrice(f,a.Before);if e!=nil{continue};p=q}
  y:=0.;if r.Grade.Actual>f.Line{y=1}
  for name,t:=range f.Next.ContextTrials{
   if !finite(t.Over)||t.Over<=0||t.Over>=1||math.Abs(p-t.Over)<1e-8{continue}
   id:=f.Stat+"/"+name;g:=out[id];g.N++;g.BaseLoss+=ensembleLoss(p,y);g.TestLoss+=ensembleLoss(t.Over,y);g.BaseBrier+=(p-y)*(p-y);g.TestBrier+=(t.Over-y)*(t.Over-y);if f.Date>g.Through{g.Through=f.Date};out[id]=g
   if days[id]==nil{days[id]=map[string]float64{}};days[id][f.Date]+=ensembleLoss(p,y)-ensembleLoss(t.Over,y)
  }
 }
 for id,g:=range out{n:=float64(g.N);g.BaseLoss/=n;g.TestLoss/=n;g.BaseBrier/=n;g.TestBrier/=n;g.Days=len(days[id]);for _,v:=range days[id]{if v>0{g.WinningDays++}};out[id]=g}
 return out
}
func contextTrials(f Forecast,p predictor.Pred)map[string]ContextTrial{
 out:=map[string]ContextTrial{}
 for _,name:=range []string{"lineup","opponent","opponent-relative-role","shots","rebound-assist","volatility","script","player-residual","usage-residual","script-mixture-v2"}{
  if t,ok:=contextMethod(name,f,p);ok{out[name]=t}
 }
 return out
}
func contextMethod(name string,f Forecast,p predictor.Pred)(ContextTrial,bool){
 switch name {
 case "lineup":return lineupContextTrial(f,p)
 case "opponent":return opponentContextTrial(f,p)
 case "opponent-relative-role":return opponentRelativeTrial(f,p)
 case "shots":return shotContextTrial(f,p)
 case "rebound-assist":return countContextTrial(f,p)
 case "volatility":return volatilityContextTrial(f,p)
 case "script":return scriptContextTrial(f,p)
 case "player-residual":return residualContextTrial(f,p,false)
 case "usage-residual":return residualContextTrial(f,p,true)
 case "script-mixture-v2":return scriptMixtureTrial(f,p)
 }
 return ContextTrial{},false
}
func applyContext(f Forecast,p predictor.Pred,gates map[string]ContextGate)predictor.Pred{
 if f.Next==nil||data.Stat(f.Stat).IsCombo(){return p}
 f.Next.ContextTrials=contextTrials(f,p)
 // At most one statistically supported adjustment per stat; deterministic
 // fixed ordering breaks ties, so correlated corrections cannot stack.
 best:="";gain:=0.
 for _,name:=range []string{"lineup","opponent","opponent-relative-role","shots","rebound-assist","volatility","script","player-residual","usage-residual","script-mixture-v2"}{
  g:=gates[f.Stat+"/"+name];if _,ok:=f.Next.ContextTrials[name];ok&&g.Active(f.Date)&&g.BaseLoss-g.TestLoss>gain{best=name;gain=g.BaseLoss-g.TestLoss}
 }
 if best==""{return p};t:=f.Next.ContextTrials[best];k:=data.StatIndex(data.Stat(f.Stat))
 f.Next.ContextActivation=&ContextActivation{ContextActivationPolicy,f.Stat,best,p,gates[f.Stat+"/"+best]}
 p.Rate[k],p.Alpha[k]=t.Rate,t.Alpha
 return p
}
func validContextActivation(f Forecast)bool{
 if f.Next==nil{return true};a:=f.Next.ContextActivation
 base:=f.Distributions["full"];if a!=nil{base=a.Before}
 for name,t:=range f.Next.ContextTrials{
  q,ok:=contextTrial(f,base,t.Rate,t.Alpha)
  if name==""||!ok||math.Abs(t.Over-q.Over)>1e-8{return false}
 }
 if a==nil{return true}
 if a.Policy!=ContextActivationPolicy||a.Stat!=f.Stat||!a.Gate.Active(f.Date)||data.Stat(f.Stat).IsCombo(){return false}
 t,ok:=f.Next.ContextTrials[a.Method];if !ok{return false}
 k:=data.StatIndex(data.Stat(f.Stat));base.Rate[k],base.Alpha[k]=t.Rate,t.Alpha
 return base==f.Distributions["full"]
}
