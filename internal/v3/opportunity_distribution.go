package v3
import("math";"propsmodel/internal/data")
// OpportunityDistribution is an exact-line candidate, using the covered
// chance-count model and preserving the incumbent's context adjustment.
type OpportunityDistribution struct{
 Games int `json:"games"`
 Through string `json:"through"`
 Chances float64 `json:"chances"`
 Conversion float64 `json:"conversion"`
 Mean float64 `json:"mean"`
 Variance float64 `json:"variance"`
 Over float64 `json:"over"`
}
func opportunityDistribution(f Forecast)*OpportunityDistribution{
 if f.Next==nil||(f.Stat!="rebounds"&&f.Stat!="assists"){return nil}
 k:=data.StatIndex(data.Stat(f.Stat));c:=f.Context.Counts[k]
 if !c.Available||c.Games<5||c.Through==""||c.Through>=f.Date||!finite(c.ChanceRate)||c.ChanceRate<=0||!finite(c.Conversion)||c.Conversion<=0||c.Conversion>1||!finite(c.ConversionVariance)||c.ConversionVariance<0||!finite(c.ChanceAlpha)||c.ChanceAlpha<0{return nil}
 p:=f.Distributions["full"];if !finite(p.Minutes)||p.Minutes<=0||!finite(p.Rate[k])||p.Rate[k]<=0{return nil}
 mu,v:=c.Moments(p.Minutes);if !finite(mu)||!finite(v)||mu<=0||v<mu{return nil}
 // Do not apply the entire volume difference twice after opportunity repairs.
 target:=mu/p.Minutes;scale:=clamp(.75+.25*target/p.Rate[k],.9,1.1)
 alpha:=clamp((v-mu)/(mu*mu),.0001,3)
 p.Rate[k]*=scale;p.Alpha[k]=clamp(.75*p.Alpha[k]+.25*alpha,.0001,3)
 over,e:=forecastPrice(f,p);if e!=nil||!finite(over)||over<=0||over>=1{return nil}
 mean:=p.Mean(data.Stat(f.Stat));variance:=0.
 for i,m:=range p.MinNodes{conditional:=m*p.Rate[k];variance+=p.NodeWeight(i)*(conditional+p.Alpha[k]*conditional*conditional+math.Pow(conditional-mean,2))}
 if !finite(variance)||variance<0{return nil}
 return &OpportunityDistribution{c.Games,c.Through,c.ChanceRate*p.Minutes,c.Conversion,mean,variance,over}
}
