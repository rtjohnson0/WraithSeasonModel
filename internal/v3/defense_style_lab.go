package v3

import (
 "fmt"
 "math"
 "path/filepath"
 "sort"
 "time"
 "propsmodel/internal/data"
 "propsmodel/internal/glm"
 "propsmodel/internal/opportunity"
 "propsmodel/internal/picklog"
)

const DefenseStylePolicy="v3-defense-style-residual-lab-v1"
type defenseSample struct{
 F Forecast
 G picklog.Settled
 At,Final time.Time
 ActualMinutes float64
 X []float64
}
func styleValue(metrics []opportunity.Metric,label,unit string,lo,hi float64)(float64,bool){
 found:=false;v:=0.
 for _,m:=range metrics{
  if m.Label!=label{continue}
  if found||m.Unit!=unit||m.Games<3||!finite(m.Value)||m.Value<lo||m.Value>hi{return 0,false}
  found=true;v=m.Value
 }
 return v,found
}
// Use only frozen player shot style and projected opposing defender mix.
// Existing matchup residual and missing opponent workload are controls.
func defenseFeatures(f Forecast)([]float64,bool){
 if f.Next==nil||len(f.Context.Features)!=len(FeatureNames){return nil,false}
 k:=data.StatIndex(data.Stat(f.Stat))
 if f.Stat!=string(data.Points)&&f.Stat!=string(data.Threes){return nil,false}
 x:=[]float64{f.Context.Features[10+k],f.Context.Features[3],f.Context.Features[4]}
 var defend,style,other float64;var a,b,c bool
 if f.Stat==string(data.Points){
  defend,a=styleValue(f.Next.OpponentStyles,"Projected opponent FG allowed inside 6 ft","%",0,100)
  style,b=styleValue(f.Next.Styles,"Drives per covered game","/game",0,60)
  other,c=styleValue(f.Next.Styles,"Touches per minute","/min",0,15)
 }else{
  defend,a=styleValue(f.Next.OpponentStyles,"Projected opponent 3PT FG allowed","%",0,100)
  style,b=styleValue(f.Next.Styles,"Catch-and-shoot 3PA","/game",0,30)
  other,c=styleValue(f.Next.Styles,"Pull-up 3PA","/game",0,30)
 }
 if !a||!b||!c{return nil,false}
 for _,v:=range x{if !finite(v){return nil,false}}
 return append(x,defend/100,style,other,defend/100*style,defend/100*other),true
}
type defenseFit struct{
 Control,Style *glm.Linear
 N,Days int
}
func fitDefense(rows []defenseSample,date string,at time.Time,stat string)defenseFit{
 m:=defenseFit{}
 var control,style [][]float64;var y []float64
 days:=map[string]bool{};seen:=map[string]bool{}
 for _,r:=range rows{
  if r.F.Stat!=stat||r.F.Date>=date||!r.At.Before(r.Final)||!r.Final.Before(at)||at.Sub(r.At)>90*24*time.Hour||seen[key(r.F)]||len(r.X)!=8{continue}
  base:=r.F.Distributions["full"].Rate[data.StatIndex(data.Stat(stat))]
  expected:=base*r.ActualMinutes
  if !finite(expected)||expected<=0||!finite(r.G.Actual)||r.G.Actual<0{continue}
  valid:=true;for _,v:=range r.X{valid=valid&&finite(v)};if !valid{continue}
  // Shrunk log ratio with a half-count offset for zero actuals; fixed bounds.
  target:=clamp(math.Log((r.G.Actual+.5)/(expected+.5)),-.7,.7)
  seen[key(r.F)]=true;days[r.F.Date]=true
  control=append(control,r.X[:3]);style=append(style,r.X);y=append(y,target)
 }
 m.N=len(y);m.Days=len(days)
 if m.N<150||m.Days<7{return m}
 var e error
 names:=[]string{"matchup","opponent_missing","opponent_center","defense_allowed","style_one","style_two","style_interaction_one","style_interaction_two"}
 m.Control,e=glm.FitLinear(control,y,names[:3],200);if e!=nil{return m}
 m.Style,e=glm.FitLinear(style,y,names,200);if e!=nil{m.Style=nil}
 return m
}
type DefenseStyleScore struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 Dates int `json:"dates"`
 Resolved int `json:"resolved"`
 BaseRateMAE float64 `json:"baseRateMAE"`
 ControlRateMAE float64 `json:"controlRateMAE"`
 StyleRateMAE float64 `json:"styleRateMAE"`
 BaseLoss float64 `json:"baseLoss"`
 ControlLoss float64 `json:"controlLoss"`
 StyleLoss float64 `json:"styleLoss"`
 MarketLoss float64 `json:"marketLoss"`
 days map[string]bool
}
type DefenseStyleReport struct{
 Policy string `json:"policy"`
 Covered int `json:"covered"`
 Compared int `json:"compared"`
 Scores []DefenseStyleScore `json:"scores"`
}
func DefenseStyleStudy(dir string,asOf time.Time)(DefenseStyleReport,error){
 out:=DefenseStyleReport{Policy:DefenseStylePolicy,Scores:[]DefenseStyleScore{}}
 for _,spec:=range [][3]string{{JointLogFile,JointSettledFile,"joint"},{ProductionLogFile,ProductionSettledFile,"production"}}{
  fs,e:=Read[Forecast](filepath.Join(dir,spec[0]));if e!=nil{return out,e}
  gs,e:=Read[Result](filepath.Join(dir,spec[1]));if e!=nil{return out,e}
  id:=func(f Forecast)string{return fmt.Sprintf("%s/%s/%g/%s",key(f),f.LoggedAt,f.Line,f.Side)}
  byID:=map[string]Result{};for _,r:=range gs{byID[id(r.Forecast)]=r}
  sort.SliceStable(fs,func(i,j int)bool{a,b:=fs[i],fs[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  rows:=[]defenseSample{};seen:=map[string]bool{}
  for _,f:=range fs{
   if !Valid(f)||seen[key(f)]{continue};seen[key(f)]=true
   x,ok:=defenseFeatures(f);if !ok{continue}
   r,ok:=byID[id(f)];if !ok||!benchmarkGrade(f,r.Grade)||r.ActualMinutes==nil||!finite(*r.ActualMinutes)||*r.ActualMinutes<=0||*r.ActualMinutes>70{continue}
   at,a:=time.Parse(time.RFC3339Nano,f.LoggedAt);final,z:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
   if a!=nil||z!=nil||!at.Before(final)||!final.Before(asOf){continue}
   rows=append(rows,defenseSample{f,r.Grade,at,final,*r.ActualMinutes,x})
  }
  out.Covered+=len(rows)
  fits:=map[string]defenseFit{};groups:=map[string]*DefenseStyleScore{}
  for _,r:=range rows{
   f:=r.F;fk:=f.Date+"/"+f.Stat;m,ok:=fits[fk];if !ok{m=fitDefense(rows,f.Date,r.At,f.Stat);fits[fk]=m}
   if m.Control==nil||m.Style==nil{continue}
   p:=f.Distributions["full"];k:=data.StatIndex(data.Stat(f.Stat));base:=p.Rate[k]
   if base<=0||!finite(base){continue}
   scale:=func(v float64)float64{return math.Exp(clamp(v*float64(m.N)/float64(m.N+150),math.Log(.9),math.Log(1.1)))}
   pc,ps:=p,p;pc.Rate[k]*=scale(m.Control.Predict(r.X[:3]));ps.Rate[k]*=scale(m.Style.Predict(r.X))
   qc,e:=forecastPrice(f,pc);qs,z:=forecastPrice(f,ps);if e!=nil||z!=nil||!finite(qc)||!finite(qs){continue}
   out.Compared++
   actual:=r.G.Actual/r.ActualMinutes
   for _,scope:=range []string{spec[2]+"/"+f.Stat,spec[2]+"/"+f.Stat+"/day/"+f.Date}{
    s:=groups[scope];if s==nil{s=&DefenseStyleScore{Scope:scope,days:map[string]bool{}};groups[scope]=s}
    s.N++;s.days[f.Date]=true;s.Dates=len(s.days)
    s.BaseRateMAE+=math.Abs(actual-base);s.ControlRateMAE+=math.Abs(actual-pc.Rate[k]);s.StyleRateMAE+=math.Abs(actual-ps.Rate[k])
    if r.G.Result=="PUSH"{continue}
    y:=0.;if r.G.Actual>f.Line{y=1}
    loss:=func(v float64)float64{v=clamp(v,.001,.999);return -y*math.Log(v)-(1-y)*math.Log1p(-v)}
    s.Resolved++;s.BaseLoss+=loss(f.Variants["full"]);s.ControlLoss+=loss(qc);s.StyleLoss+=loss(qs);s.MarketLoss+=loss(f.MarketOver)
   }
  }
  names:=[]string{};for k:=range groups{names=append(names,k)};sort.Strings(names)
  for _,name:=range names{s:=groups[name];n:=float64(s.N);s.BaseRateMAE/=n;s.ControlRateMAE/=n;s.StyleRateMAE/=n;if s.Resolved>0{n=float64(s.Resolved);s.BaseLoss/=n;s.ControlLoss/=n;s.StyleLoss/=n;s.MarketLoss/=n};out.Scores=append(out.Scores,*s)}
 }
 return out,nil
}
