package v3
import("math";"time";"propsmodel/internal/data";"propsmodel/internal/predictor")
func shotContextTrial(f Forecast,p predictor.Pred)(ContextTrial,bool){
 if f.Next==nil||f.Next.ShotProfile==nil{return ContextTrial{},false}
 h:=f.Next.ShotProfile
 if h.Games<8||h.Minutes<100{return ContextTrial{},false}
 k:=data.StatIndex(data.Stat(f.Stat));target:=0.
 switch data.Stat(f.Stat){
 case data.Points:
  // Two points per field goal plus the extra point for made threes.
  // Retain the incumbent free-throw contribution rather than inventing FT%.
  if !h.ThreeConversionKnown||!finite(h.FGPercent)||h.FGPercent<0||h.FGPercent>1{return ContextTrial{},false}
  field:=2*h.FGAPerMinute*h.FGPercent+h.ThreeAPerMinute*h.ThreePercent
  if !finite(field)||field<0||p.Rate[k]<=0{return ContextTrial{},false}
  target=field+clamp(h.FTAPerMinute*.75,0,p.Rate[k]*.4)
 case data.Threes:
  if !h.ThreeConversionKnown{return ContextTrial{},false};target=h.ThreeAPerMinute*h.ThreePercent
 default:return ContextTrial{},false
 }
 if !finite(target)||target<0||p.Rate[k]<=0{return ContextTrial{},false}
 return contextTrial(f,p,p.Rate[k]*clamp(.8+.2*target/p.Rate[k],.94,1.06),p.Alpha[k])
}
func countContextTrial(f Forecast,p predictor.Pred)(ContextTrial,bool){
 if f.Next==nil||(f.Stat!="rebounds"&&f.Stat!="assists"){return ContextTrial{},false}
 k:=data.StatIndex(data.Stat(f.Stat));c:=f.Context.Counts[k]
 if !c.Available||c.Games<5||c.Through==""||c.Through>=f.Date||p.Minutes<=0||p.Rate[k]<=0{return ContextTrial{},false}
 mu,v:=c.Moments(p.Minutes)
 if !finite(mu)||!finite(v)||mu<=0||v<mu{return ContextTrial{},false}
 alpha:=clamp((v-mu)/(mu*mu),.0001,3)
 rate:=p.Rate[k]*clamp(.75+.25*mu/p.Minutes/p.Rate[k],.9,1.1)
 return contextTrial(f,p,rate,clamp(.75*p.Alpha[k]+.25*alpha,.0001,3))
}
func volatilityContextTrial(f Forecast,p predictor.Pred)(ContextTrial,bool){
 if f.Next==nil||f.Next.PlayerVolatility==nil||data.Stat(f.Stat).IsCombo(){return ContextTrial{},false}
 k:=data.StatIndex(data.Stat(f.Stat));if k<0||k>=data.NStats{return ContextTrial{},false}
 h:=f.Next.PlayerVolatility
 if h.Games<12||h.Through==""||h.Through>=f.Date||!finite(h.Alpha)||math.Abs(h.BaseAlpha-p.Alpha[k])>1e-8||h.Alpha<0{return ContextTrial{},false}
 return contextTrial(f,p,p.Rate[k],h.Alpha)
}
func prepareVolatility(f Forecast,p predictor.Pred,hist []data.PlayerGame,team int,at time.Time){
 f.Distributions=copyPredictions(f.Distributions);f.Distributions["full"]=p
 f.Next.PlayerVolatility=playerVolatility(f,hist,team,at)
}
