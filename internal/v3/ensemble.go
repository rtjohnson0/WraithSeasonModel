package v3

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "math"
 "sort"
 "time"
 "propsmodel/internal/data"
 "propsmodel/internal/picklog"
)

const EnsemblePolicy="v3-stat-convex-ensemble-v1"
const ensembleExperts=6
const incumbentFloor=.25
var ensembleNames=[4]string{"full","minutes","context","opportunity"}
type ensembleObservation struct{
 Date,Key string
 Captured,Final time.Time
 P [ensembleExperts]float64
 Y float64
}
type EnsembleFit struct{
 Policy string `json:"policy"`
 Stat string `json:"stat"`
 Revision string `json:"revision"`
 Before string `json:"before"`
 Through string `json:"through"`
 AsOf string `json:"asOf"`
 FitID string `json:"fitId"`
 N int `json:"n"`
 Days int `json:"days"`
 Weights [ensembleExperts]float64 `json:"weights"`
}
type EnsembleEvidence struct{
 Fit EnsembleFit `json:"fit"`
 Over float64 `json:"over"`
}
func ensembleInputs(f Forecast)([ensembleExperts]float64,bool){
 var p [ensembleExperts]float64
 for i,name:=range ensembleNames{v,ok:=f.Variants[name];if !ok{return p,false};p[i]=v}
 p[4],p[5]=f.BaselineOver,f.MarketOver
 for _,v:=range p{if !finite(v)||v<=0||v>=1{return p,false}}
 return p,true
}
func ensembleProbability(p,w [ensembleExperts]float64)float64{
 v:=0.;for i,x:=range p{v+=w[i]*x};return v
}
// Projection of an unconstrained vector onto the probability simplex.
func ensembleSimplex(v [ensembleExperts]float64)[ensembleExperts]float64{
 s:=append([]float64(nil),v[:]...);sort.Sort(sort.Reverse(sort.Float64Slice(s)))
 sum,theta:=0.,0.
 for i,x:=range s{sum+=x;t:=(sum-1)/float64(i+1);if x>t{theta=t}}
 for i,x:=range v{v[i]=math.Max(0,x-theta)}
 return v
}
func ensembleActualWeights(v [ensembleExperts]float64)[ensembleExperts]float64{
 for i:=range v{v[i]*=1-incumbentFloor};v[0]+=incumbentFloor;return v
}
func ensembleLoss(p,y float64)float64{p=clamp(p,.001,.999);return -y*math.Log(p)-(1-y)*math.Log1p(-p)}
func ensembleObjective(rows []ensembleObservation,v [ensembleExperts]float64)float64{
 w:=ensembleActualWeights(v);loss:=0.
 for _,r:=range rows{loss+=ensembleLoss(ensembleProbability(r.P,w),r.Y)}
 loss/=float64(len(rows))
 // Prior toward the incumbent, not a free choice among many noisy experts.
 for i,x:=range v{prior:=0.;if i==0{prior=1};loss+=.02*(x-prior)*(x-prior)}
 return loss
}
func fitEnsemble(rows []ensembleObservation,stat,date string,at time.Time,rev string)EnsembleFit{
 m:=EnsembleFit{Policy:EnsemblePolicy,Stat:stat,Revision:rev,Before:date,AsOf:at.UTC().Format(time.RFC3339Nano)}
 ordered:=append([]ensembleObservation(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{if !ordered[i].Captured.Equal(ordered[j].Captured){return ordered[i].Captured.Before(ordered[j].Captured)};return ordered[i].Key<ordered[j].Key})
 train:=[]ensembleObservation{};seen,days:=map[string]bool{},map[string]bool{}
 for _,r:=range ordered{
  age:=data.DayNumber(date)-data.DayNumber(r.Date)
  if age<=0||age>90||r.Key==""||seen[r.Key]||!r.Captured.Before(r.Final)||!r.Final.Before(at)||(r.Y!=0&&r.Y!=1){continue}
  valid:=true;for _,p:=range r.P{valid=valid&&finite(p)&&p>0&&p<1};if !valid{continue}
  seen[r.Key]=true;days[r.Date]=true;train=append(train,r);if r.Date>m.Through{m.Through=r.Date}
 }
 m.N,m.Days=len(train),len(days)
 if m.N<200||m.Days<7{return m}
 raw,e:=json.Marshal(train);if e!=nil{return m};digest:=sha256.Sum256(raw);m.FitID=hex.EncodeToString(digest[:])
 v:=[ensembleExperts]float64{1,0,0,0,0,0}
 for it:=0;it<100;it++{
  w:=ensembleActualWeights(v);var grad [ensembleExperts]float64
  for _,r:=range train{
   p:=clamp(ensembleProbability(r.P,w),.001,.999)
   d:=(p-r.Y)/(p*(1-p))*float64(1-incumbentFloor)/float64(len(train))
   for i,x:=range r.P{grad[i]+=d*x}
  }
  for i,x:=range v{prior:=0.;if i==0{prior=1};grad[i]+=.04*(x-prior)}
  old:=ensembleObjective(train,v);moved:=false
  for step:=1.;step>=1e-7;step*=.5{
   next:=v;for i:=range next{next[i]-=step*grad[i]};next=ensembleSimplex(next)
   if ensembleObjective(train,next)<old-1e-12{v=next;moved=true;break}
  }
  if !moved{break}
 }
 m.Weights=ensembleActualWeights(v)
 return m
}
func fitEnsembles(rows []Result,date string,at time.Time,rev string)map[string]EnsembleFit{
 groups:=map[string][]ensembleObservation{}
 for _,r:=range rows{
  f:=r.Forecast
  if f.Date>=date||minutesRevision(f)!=rev||!Valid(f)||!benchmarkGrade(f,r.Grade)||r.Grade.Result=="PUSH"{continue}
  p,ok:=ensembleInputs(f);if !ok{continue}
  logged,e:=time.Parse(time.RFC3339Nano,f.LoggedAt);final,z:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if e!=nil||z!=nil||!logged.Before(final)||!final.Before(at){continue}
  y:=0.;if r.Grade.Actual>f.Line{y=1}
  groups[f.Stat]=append(groups[f.Stat],ensembleObservation{f.Date,key(f),logged,final,p,y})
 }
 out:=map[string]EnsembleFit{}
 for stat,r:=range groups{out[stat]=fitEnsemble(r,stat,date,at,rev)}
 return out
}
func (m EnsembleFit)Forecast(f Forecast)*EnsembleEvidence{
 if f.Next==nil||m.Policy!=EnsemblePolicy||m.Stat!=f.Stat||m.Revision!=minutesRevision(f)||m.Before!=f.Date||m.N<200||m.Days<7||m.Days>m.N{return nil}
 fit,e:=time.Parse(time.RFC3339Nano,m.AsOf);stage,z:=time.Parse(time.RFC3339Nano,f.Next.AsOf);through,t:=time.Parse("2006-01-02",m.Through);date,d:=time.Parse("2006-01-02",m.Before);hash,h:=hex.DecodeString(m.FitID)
 if e!=nil||z!=nil||t!=nil||d!=nil||h!=nil||len(hash)!=32||fit.After(stage)||!through.Before(date){return nil}
 sum:=0.;for _,w:=range m.Weights{if !finite(w)||w<0||w>1{return nil};sum+=w}
 if math.Abs(sum-1)>1e-8||m.Weights[0]<incumbentFloor-1e-8{return nil}
 p,ok:=ensembleInputs(f);if !ok{return nil}
 q:=ensembleProbability(p,m.Weights)
 if !finite(q)||q<=0||q>=1{return nil}
 return &EnsembleEvidence{m,q}
}
func validEnsemble(f Forecast)bool{
 if f.Next==nil||f.Next.Ensemble==nil{return true}
 s:=f.Next.Ensemble;want:=s.Fit.Forecast(f)
 return want!=nil&&finite(s.Over)&&math.Abs(s.Over-want.Over)<1e-8
}
type EnsembleScore struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 Dates int `json:"dates"`
 Pending int `json:"pending"`
 Pushes int `json:"pushes"`
 BaseLoss float64 `json:"baseLoss"`
 TestLoss float64 `json:"testLoss"`
 MarketLoss float64 `json:"marketLoss"`
 BaseBrier float64 `json:"baseBrier"`
 TestBrier float64 `json:"testBrier"`
 BaseWins int `json:"baseWins"`
 TestWins int `json:"testWins"`
 days map[string]bool
}
func scoreEnsembles(rows []Forecast,grades map[string]picklog.Settled,date string)[]EnsembleScore{
 groups:=map[string]*EnsembleScore{};seen:=map[string]bool{}
 ordered:=append([]Forecast(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{a,b:=ordered[i],ordered[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
 for _,f:=range ordered{
  if f.Date>date||seen[key(f)]||!Valid(f){continue};seen[key(f)]=true
  if f.Next==nil||f.Next.Ensemble==nil{continue}
  category:="props";if data.Stat(f.Stat).IsCombo(){category="combos"}
  scopes:=[]string{category+"/all",category+"/"+f.Stat,category+"/day/"+f.Date}
  if f.ShortlistRank>0{scopes=append(scopes,category+"/first-shortlist")}
  g:=grades[key(f)]
  for _,scope:=range scopes{
   s:=groups[scope];if s==nil{s=&EnsembleScore{Scope:scope,days:map[string]bool{}};groups[scope]=s}
   if !benchmarkGrade(f,g){s.Pending++;continue}
   if g.Result=="PUSH"{s.Pushes++;continue}
   y:=0.;if g.Actual>f.Line{y=1}
   p,q:=f.Variants["full"],f.Next.Ensemble.Over
   s.N++;s.days[f.Date]=true;s.Dates=len(s.days)
   s.BaseLoss+=ensembleLoss(p,y);s.TestLoss+=ensembleLoss(q,y);s.MarketLoss+=ensembleLoss(f.MarketOver,y)
   s.BaseBrier+=(p-y)*(p-y);s.TestBrier+=(q-y)*(q-y)
   if (p>=.5)==(y==1){s.BaseWins++};if (q>=.5)==(y==1){s.TestWins++}
  }
 }
 keys:=[]string{};for k:=range groups{keys=append(keys,k)};sort.Strings(keys)
 out:=[]EnsembleScore{};for _,k:=range keys{s:=groups[k];if s.N>0{n:=float64(s.N);s.BaseLoss/=n;s.TestLoss/=n;s.MarketLoss/=n;s.BaseBrier/=n;s.TestBrier/=n};out=append(out,*s)}
 return out
}
