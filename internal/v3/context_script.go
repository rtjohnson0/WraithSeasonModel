package v3
import("math";"propsmodel/internal/data";"propsmodel/internal/predictor";"time")
// Compress the learned game-script rate mixture into a bounded single
// distribution; the full scenario mixture remains separate evidence.
func scriptContextTrial(f Forecast,p predictor.Pred)(ContextTrial,bool){
 if f.Next==nil||f.Next.GameScript==nil||data.Stat(f.Stat).IsCombo(){return ContextTrial{},false}
 s:=f.Next.GameScript;k:=data.StatIndex(data.Stat(f.Stat))
 if k<0||k>=data.NStats||p.Rate[k]<=0||p.Minutes<=0||s.Games<40||s.Dates<7{return ContextTrial{},false}
 total,rate,second:=0.,0.,0.
 for _,n:=range s.Nodes{
  if !finite(n.Weight)||!finite(n.Factor)||n.Weight<0||n.Factor<.9-1e-8||n.Factor>1.1+1e-8{return ContextTrial{},false}
  total+=n.Weight;rate+=n.Weight*n.Factor;second+=n.Weight*n.Factor*n.Factor
 }
 if math.Abs(total-1)>1e-8||rate<=0{return ContextTrial{},false}
 // Preserve the jointly allocated minutes; scenario rate uncertainty is
 // incorporated without another independent minute shift.
 alpha:=clamp((1+p.Alpha[k])*second/(rate*rate)-1,0,3)
 return contextTrial(f,p,p.Rate[k]*clamp(rate,.94,1.06),alpha)
}
func prepareContextScript(f Forecast,p predictor.Pred,m ScriptFit,at time.Time){
 f.Distributions=copyPredictions(f.Distributions);f.Distributions["full"]=p
 f.ProjMin=p.Minutes;f.ProjMean=statMean(p,data.Stat(f.Stat))
 if q,e:=forecastPrice(f,p);e==nil{v:=map[string]float64{};for k,x:=range f.Variants{v[k]=x};v["full"]=q;f.Variants=v}
 f.Next.GameScript=m.Forecast(f)
}
