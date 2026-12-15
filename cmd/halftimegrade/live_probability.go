package main
import("math";"time";"sort";"propsmodel/internal/settlement";"propsmodel/internal/livequote")
type liveOffer struct{Book,UpdatedAt string;Line,OverMarketProb,UnderMarketProb float64;OverOdds,UnderOdds int}
type liveProbability struct{Policy string;Offer liveOffer;RemainingMean,Over,Under,Push float64}
type probabilityScore struct{Scope string;Captured,Resolved,Pushes,Pending,Hits,Dates int;ModelLoss,MarketLoss,ModelBrier,MarketBrier float64;days map[string]bool}
func validProbability(v row)bool{
 p:=v.LiveProbability;if p==nil||p.Policy!="halftime-poisson-control-v1"{return false};q:=p.Offer
 at,e:=time.Parse(time.RFC3339Nano,v.CapturedAt);stamp,z:=time.Parse(time.RFC3339Nano,q.UpdatedAt);tip,t:=time.Parse(time.RFC3339Nano,v.Question.Tip)
 if e!=nil||z!=nil||t!=nil||!stamp.After(tip)||stamp.After(at)||at.Sub(stamp)>3*time.Minute||q.Book==""||!finite(q.Line)||q.Line<0||!finite(q.OverMarketProb)||q.OverMarketProb<=0||q.OverMarketProb>=1||!finite(q.UnderMarketProb)||math.Abs(q.OverMarketProb+q.UnderMarketProb-1)>1e-8{return false}
 if !livequote.Matches(q.OverOdds,q.UnderOdds,q.OverMarketProb,q.UnderMarketProb){return false}
 m:=v.AdaptiveMean-v.FirstHalfTotal;if !finite(m)||m<0||m>200||!finite(p.RemainingMean)||math.Abs(m-p.RemainingMean)>1e-8{return false}
 o,u,push:=0.,0.,0.;mass:=math.Exp(-m)
 for k:=0;k<=1000;k++{x:=v.FirstHalfTotal+float64(k);if x>q.Line{o+=mass}else if x<q.Line{u+=mass}else{push+=mass};mass*=m/float64(k+1)}
 return finite(p.Over)&&finite(p.Under)&&finite(p.Push)&&math.Abs(o-p.Over)<1e-8&&math.Abs(u-p.Under)<1e-8&&math.Abs(push-p.Push)<1e-8
}
func gradeProbabilities(rows []row,ix *settlement.Index,now time.Time)[]probabilityScore{
 groups:=map[string]*probabilityScore{}
 for _,v:=range rows{if !validProbability(v){continue};p:=v.LiveProbability;q:=p.Offer;g:=ix.Grade(v.Question,0);at,_:=time.Parse(time.RFC3339Nano,v.CapturedAt);final,e:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
 for _,scope:=range []string{"all",v.Question.Stat}{s:=groups[scope];if s==nil{s=&probabilityScore{Scope:scope,days:map[string]bool{}};groups[scope]=s};s.Captured++
 if !g.Verified()||e!=nil||!final.After(at)||final.After(now)||!finite(g.Actual)||g.Actual<v.FirstHalfTotal{s.Pending++;continue};if g.Actual==q.Line{s.Pushes++;continue};if p.Over+p.Under<=0{s.Pending++;continue}
 y:=0.;if g.Actual>q.Line{y=1};model:=p.Over/(p.Over+p.Under);market:=q.OverMarketProb
 loss:=func(x float64)float64{x=math.Max(.001,math.Min(.999,x));return -y*math.Log(x)-(1-y)*math.Log1p(-x)}
 s.Resolved++;s.days[v.Question.Date]=true;if (model>=.5)==(y==1){s.Hits++};s.ModelLoss+=loss(model);s.MarketLoss+=loss(market);s.ModelBrier+=(model-y)*(model-y);s.MarketBrier+=(market-y)*(market-y)
 }}
 keys:=[]string{};for k:=range groups{keys=append(keys,k)};sort.Strings(keys);out:=[]probabilityScore{};for _,k:=range keys{s:=groups[k];s.Dates=len(s.days);if s.Resolved>0{n:=float64(s.Resolved);s.ModelLoss/=n;s.MarketLoss/=n;s.ModelBrier/=n;s.MarketBrier/=n};out=append(out,*s)};return out
}
