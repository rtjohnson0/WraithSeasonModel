package main
import("math";"time";"propsmodel/internal/livequote")
// Conditional on continued participation; fixed Poisson control, not calibrated.
type HalftimeProbability struct {
 Policy string `json:"policy"`
 Offer Offer `json:"offer"`
 RemainingMean float64 `json:"remainingMean"`
 Over float64 `json:"over"`
 Under float64 `json:"under"`
 Push float64 `json:"push"`
}
func remainingMass(current,mean,line float64)(over,under,push float64,ok bool){
 if !validLiveCounts(current)||!researchFinite(mean)||mean<0||mean>200||!researchFinite(line)||line<0{return}
 if current>line{return 1,0,0,true}
 // Summation over a bounded count range; reject if numerical mass is lost.
 p:=math.Exp(-mean);sum:=0.
 for k:=0;k<=1000;k++{v:=current+float64(k);sum+=p;if v>line{over+=p}else if v<line{under+=p}else{push+=p};p*=mean/float64(k+1)}
 if math.Abs(sum-1)>1e-9{return 0,0,0,false}
 return over/sum,under/sum,push/sum,true
}
func halftimeProbability(s HalftimeResearch,q Offer)*HalftimeProbability{
 at,e:=time.Parse(time.RFC3339Nano,s.CapturedAt);stamp,z:=time.Parse(time.RFC3339Nano,q.UpdatedAt);tip,t:=time.Parse(time.RFC3339Nano,s.Question.Tip)
 if e!=nil||z!=nil||t!=nil||!stamp.After(tip)||stamp.After(at)||at.Sub(stamp)>3*time.Minute||q.Book==""||!researchFinite(q.OverMarketProb)||q.OverMarketProb<=0||q.OverMarketProb>=1||!researchFinite(q.UnderMarketProb)||math.Abs(q.OverMarketProb+q.UnderMarketProb-1)>1e-8{return nil}
 if !livequote.Matches(q.OverOdds,q.UnderOdds,q.OverMarketProb,q.UnderMarketProb){return nil}
 mean:=s.AdaptiveMean-s.FirstHalfTotal
 o,u,p,ok:=remainingMass(s.FirstHalfTotal,mean,q.Line);if !ok{return nil}
 return &HalftimeProbability{"halftime-poisson-control-v1",q,mean,o,u,p}
}
