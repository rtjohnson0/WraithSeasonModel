package v3

import(
 "math"
 "path/filepath"
 "sort"
 "time"
 "propsmodel/internal/combo"
 "propsmodel/internal/data"
 "propsmodel/internal/model"
 "propsmodel/internal/predictor"
 "propsmodel/internal/picklog"
)

const ComboContextPolicy="v3-conditional-combo-copula-lab-v1"
type comboObservation struct{
 F Forecast
 Grade picklog.Settled
 At,Final time.Time
 Z [3]float64
}
type comboMoment struct{
 N int
 Sum [3]float64
 Sq [3]float64
 Cross [3]float64
}
func (m *comboMoment)add(z [3]float64){
 m.N++;for i,v:=range z{m.Sum[i]+=v;m.Sq[i]+=v*v}
 m.Cross[0]+=z[0]*z[1];m.Cross[1]+=z[0]*z[2];m.Cross[2]+=z[1]*z[2]
}
func (m comboMoment)correlations()([3]float64,bool){
 var out [3]float64
 if m.N<2{return out,false}
 n:=float64(m.N)
 for k,pair:=range [3][2]int{{0,1},{0,2},{1,2}}{
  i,j:=pair[0],pair[1]
  vi,vj:=m.Sq[i]-m.Sum[i]*m.Sum[i]/n,m.Sq[j]-m.Sum[j]*m.Sum[j]/n
  if vi<=1e-8||vj<=1e-8{return out,false}
  out[k]=clamp((m.Cross[k]-m.Sum[i]*m.Sum[j]/n)/math.Sqrt(vi*vj),-.45,.45)
 }
 return out,true
}
// Conditional mid-PIT residuals remove the common realized workload before
// estimating latent dependence. Discrete mid-PIT is an approximation, not an
// exact identification of a Gaussian copula.
func comboResiduals(p predictor.Pred,b data.PlayerGame)([3]float64,bool){
 var z [3]float64
 if !finite(b.Minutes)||b.Minutes<=0||b.Minutes>70{return z,false}
 for i,s:=range []data.Stat{data.Points,data.Rebounds,data.Assists}{
  k:=data.StatIndex(s);mu:=b.Minutes*p.Rate[k];a:=p.Alpha[k];actual:=b.Value(s)
  if !finite(mu)||mu<=0||!finite(a)||a<0||!finite(actual)||actual<0||actual>160||actual!=math.Trunc(actual){return z,false}
  pm:=model.PMF(mu,mu*(1+a*mu),int(actual))
  if len(pm)!=int(actual)+1{return z,false}
  cdf:=0.;for j,v:=range pm{if !finite(v)||v<0{return z,false};if j==int(actual){cdf+=.5*v}else{cdf+=v}}
  z[i]=math.Sqrt2*math.Erfinv(2*clamp(cdf,.005,.995)-1)
  if !finite(z[i]){return z,false}
 }
 return z,true
}
func comboContextBand(f Forecast)string{
 if f.ProjMin<20{return "under20"}
 if f.ProjMin<30{return "20-30"}
 return "30+"
}
type contextCopulaFit struct{
 All comboMoment
 Groups map[string]comboMoment
 Dates int
}
func fitContextCopula(rows []comboObservation,date string,at time.Time)contextCopulaFit{
 m:=contextCopulaFit{Groups:map[string]comboMoment{}}
 seen:=map[[2]int]bool{};days:=map[string]bool{}
 ordered:=append([]comboObservation(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{a,b:=ordered[i],ordered[j];if !a.At.Equal(b.At){return a.At.Before(b.At)};return key(a.F)<key(b.F)})
 for _,r:=range ordered{
  f:=r.F;k:=[2]int{f.GameID,f.PlayerID};age:=data.DayNumber(date)-data.DayNumber(f.Date)
  if age<=0||age>90||!r.At.Before(r.Final)||!r.Final.Before(at)||seen[k]{continue}
  good:=true;for _,v:=range r.Z{good=good&&finite(v)};if !good{continue}
  seen[k]=true;days[f.Date]=true
  m.All.add(r.Z);band:=comboContextBand(f);g:=m.Groups[band];g.add(r.Z);m.Groups[band]=g
 }
 m.Dates=len(days);return m
}
func shrinkCopula(prior combo.Corr,m comboMoment,mass float64)(combo.Corr,bool){
 r,ok:=m.correlations();if !ok{return prior,false}
 a:=[3]float64{prior.PR,prior.PA,prior.RA};for _,v:=range a{if !finite(v)||math.Abs(v)>1{return prior,false}}
 for i:=range a{a[i]=clamp((mass*a[i]+float64(m.N)*r[i])/(mass+float64(m.N)),-.45,.45)}
 // Diagonal dominance ensures positive definite correlation matrix.
 return combo.Corr{PR:a[0],PA:a[1],RA:a[2],Samples:m.N},true
}
func comboContextPrices(f Forecast,m contextCopulaFit)(float64,float64,bool){
 g:=m.Groups[comboContextBand(f)]
 if m.All.N<200||m.Dates<7||g.N<80{return 0,0,false}
 prior:=combo.Default;if f.Next!=nil&&f.Next.Correlation!=nil{prior=*f.Next.Correlation}
 pooled,ok:=shrinkCopula(prior,m.All,200);if !ok{return 0,0,false}
 local,ok:=shrinkCopula(pooled,g,200);if !ok{return 0,0,false}
 priceWith:=func(c combo.Corr)(float64,error){
  copy:=f;next:=*f.Next;next.Correlation=&c;copy.Next=&next
  return forecastPrice(copy,f.Distributions["full"])
 }
 a,e:=priceWith(pooled);b,z:=priceWith(local)
 return a,b,e==nil&&z==nil&&finite(a)&&finite(b)
}
type ComboContextScore struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 Dates int `json:"dates"`
 BaseLoss float64 `json:"baseLoss"`
 PooledLoss float64 `json:"pooledLoss"`
 ContextLoss float64 `json:"contextLoss"`
 MarketLoss float64 `json:"marketLoss"`
 BaseBrier float64 `json:"baseBrier"`
 ContextBrier float64 `json:"contextBrier"`
 days map[string]bool
}
type ComboContextReport struct{
 Policy string `json:"policy"`
 Covered int `json:"covered"`
 Compared int `json:"compared"`
 Scores []ComboContextScore `json:"scores"`
}
func ComboContextStudy(dir string,at time.Time)(ComboContextReport,error){
 out:=ComboContextReport{Policy:ComboContextPolicy,Scores:[]ComboContextScore{}}
 boxes,e:=data.LoadStatsResearchDir(dir);if e!=nil{return out,e}
 box:=map[[2]int]data.PlayerGame{};conflict:=map[[2]int]bool{}
 for _,b:=range boxes{
  if !b.SourceFinal||!b.AnalyticsReady||!b.BoxScoreComplete{continue}
  k:=[2]int{b.GameID,b.PlayerID};if old,ok:=box[k];ok&&old!=b{conflict[k]=true};box[k]=b
 }
 for _,spec:=range [][2]string{{JointSettledFile,"joint"},{ProductionSettledFile,"production"}}{
  rows,e:=Read[Result](filepath.Join(dir,spec[0]));if e!=nil{return out,e}
  sort.SliceStable(rows,func(i,j int)bool{a,b:=rows[i].Forecast,rows[j].Forecast;if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  eligible:=[]comboObservation{};seen:=map[string]bool{}
  for _,r:=range rows{
   f:=r.Forecast
   if f.Next==nil||minutesRevision(f)!=spec[1]||!data.Stat(f.Stat).IsCombo()||!Valid(f)||seen[key(f)]{continue};seen[key(f)]=true
   if !benchmarkGrade(f,r.Grade)||r.ActualMinutes==nil{continue}
   k:=[2]int{f.GameID,f.PlayerID};b,ok:=box[k]
   final,z:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt);stamp,s:=time.Parse(time.RFC3339Nano,b.SourceFetchedAt);captured,c:=time.Parse(time.RFC3339Nano,f.LoggedAt)
   if !ok||conflict[k]||z!=nil||s!=nil||c!=nil||!captured.Before(final)||!final.Before(at)||!stamp.Equal(final)||b.Date!=f.Date||b.TeamID!=r.Grade.SourceTeamID||b.TeamID!=f.Next.Team.Team||!finite(*r.ActualMinutes)||math.Abs(*r.ActualMinutes-b.Minutes)>1e-8||b.Value(data.Stat(f.Stat))!=r.Grade.Actual{continue}
   v,ok:=comboResiduals(f.Distributions["full"],b);if !ok{continue}
   eligible=append(eligible,comboObservation{f,r.Grade,captured,final,v})
  }
  out.Covered+=len(eligible)
  fits:=map[string]contextCopulaFit{};scores:=map[string]*ComboContextScore{}
  for _,r:=range eligible{
   f:=r.F;m,ok:=fits[f.Date];if !ok{m=fitContextCopula(eligible,f.Date,r.At);fits[f.Date]=m}
   pooled,local,ok:=comboContextPrices(f,m);if !ok||r.Grade.Result=="PUSH"{continue}
   out.Compared++;y:=0.;if r.Grade.Actual>f.Line{y=1}
   loss:=func(p float64)float64{p=clamp(p,.001,.999);return -y*math.Log(p)-(1-y)*math.Log1p(-p)}
   for _,scope:=range []string{spec[1]+"/all",spec[1]+"/"+f.Stat,spec[1]+"/"+comboContextBand(f),spec[1]+"/day/"+f.Date}{
    v:=scores[scope];if v==nil{v=&ComboContextScore{Scope:scope,days:map[string]bool{}};scores[scope]=v}
    base:=f.Variants["full"];v.N++;v.days[f.Date]=true;v.Dates=len(v.days)
    v.BaseLoss+=loss(base);v.PooledLoss+=loss(pooled);v.ContextLoss+=loss(local);v.MarketLoss+=loss(f.MarketOver)
    v.BaseBrier+=(base-y)*(base-y);v.ContextBrier+=(local-y)*(local-y)
   }
  }
  names:=[]string{};for name:=range scores{names=append(names,name)};sort.Strings(names)
  for _,name:=range names{v:=scores[name];n:=float64(v.N);v.BaseLoss/=n;v.PooledLoss/=n;v.ContextLoss/=n;v.MarketLoss/=n;v.BaseBrier/=n;v.ContextBrier/=n;out.Scores=append(out.Scores,*v)}
 }
 return out,nil
}
