package v3
import("math";"propsmodel/internal/data";"propsmodel/internal/predictor")
// A team-safe moment match of six margin/pace regimes. Preserve the allocated
// team minutes while incorporating the implied opportunities and dispersion
// from the scenario-specific minute distributions. Unlike script v1, workload
// and pace variation both contribute to the second moment. Distinct trial key
// means older rate-only evidence cannot activate this model.
func scriptMixtureTrial(f Forecast,p predictor.Pred)(ContextTrial,bool){
 if f.Next==nil||f.Next.GameScript==nil||data.Stat(f.Stat).IsCombo(){return ContextTrial{},false}
 s:=f.Next.GameScript;k:=data.StatIndex(data.Stat(f.Stat))
 if k<0||k>=data.NStats||!finite(p.Minutes)||p.Minutes<=0||p.Rate[k]<=0||s.Games<40||s.Dates<7{return ContextTrial{},false}
 w,mean,second:=0.,0.,0.
 for _,n:=range s.Nodes{
  if !finite(n.Weight)||n.Weight<0||!finite(n.Minutes)||n.Minutes<=0||n.Minutes>48||!finite(n.Factor)||n.Factor<.9-1e-8||n.Factor>1.1+1e-8{return ContextTrial{},false}
  q:=p.WithTargetMinutes(n.Minutes)
  for i,m:=range q.MinNodes{z:=n.Weight*q.NodeWeight(i);mu:=m*p.Rate[k]*n.Factor;w+=z;mean+=z*mu;second+=z*(mu+(1+p.Alpha[k])*mu*mu)}
 }
 if math.Abs(w-1)>1e-7||!finite(mean)||mean<=0||!finite(second){return ContextTrial{},false}
 // Preserve the scenario variance-to-mean relationship while bounding mean
 // movement. Existing minute nodes preserve the jointly balanced minutes.
 variance:=second-mean*mean;if !finite(variance)||variance<0{return ContextTrial{},false}
 rate:=p.Rate[k]*clamp(mean/(p.Minutes*p.Rate[k]),.90,1.10)
 mu:=p.Minutes*rate;scaledVar:=mu+math.Max(0,variance-mean)*math.Pow(mu/mean,2)
 nodeSecond:=0.;for i,m:=range p.MinNodes{v:=m*rate;nodeSecond+=p.NodeWeight(i)*v*v}
 if nodeSecond<=0{return ContextTrial{},false}
 alpha:=clamp((scaledVar-mu+mu*mu)/nodeSecond-1,0,3)
 return contextTrial(f,p,rate,alpha)
}
