package v3

import (
 "math"
 "sort"
 "time"
)

// The candidate only measures a bounded chosen-side residual correction.
// It cannot change any frozen or published prediction. Each validation
// observation can learn only from earlier dates graded before its own capture.
type calibrationShadowObservation struct{
 Date,Stat,Side string
 Captured,Settled time.Time
 Probability,Outcome float64
}
type CalibrationShadowSlice struct{
 Revision,Stat,Side string
 Evaluated,Days,WinningDays int
 MeanIncumbent,MeanCandidate,HitRate,LogLossGain,BrierGain float64
 ReadyForReview bool
}
func shadowCorrection(rows []calibrationShadowObservation,current calibrationShadowObservation)(float64,bool){
 n:=0;sum:=0.;days:=map[string]bool{}
 for _,r:=range rows{
  if r.Date>=current.Date||!r.Settled.Before(current.Captured)||r.Stat!=current.Stat||r.Side!=current.Side||!finite(r.Probability)||r.Probability<0||r.Probability>1||(r.Outcome!=0&&r.Outcome!=1){continue}
  sum+=r.Outcome-r.Probability;n++;days[r.Date]=true
 }
 if n<100||len(days)<4{return 0,false}
 return clamp(sum/float64(n+100),-.05,.05),true
}
func walkForwardCalibrationShadow(rows []calibrationShadowObservation,revision string)[]CalibrationShadowSlice{
 type accum struct{ s CalibrationShadowSlice; daily map[string]float64 }
 groups:=map[string]*accum{}
 for _,r:=range rows{
  if !finite(r.Probability)||r.Probability<=0||r.Probability>=1||(r.Outcome!=0&&r.Outcome!=1){continue}
  correction,ok:=shadowCorrection(rows,r);if !ok{continue}
  p:=clamp(r.Probability+correction,.01,.99)
  gain:=ensembleLoss(r.Probability,r.Outcome)-ensembleLoss(p,r.Outcome)
  brier:=math.Pow(r.Probability-r.Outcome,2)-math.Pow(p-r.Outcome,2)
  key:=r.Stat+"/"+r.Side
  a:=groups[key];if a==nil{a=&accum{s:CalibrationShadowSlice{Revision:revision,Stat:r.Stat,Side:r.Side},daily:map[string]float64{}};groups[key]=a}
  a.s.Evaluated++;a.s.MeanIncumbent+=r.Probability;a.s.MeanCandidate+=p;a.s.HitRate+=r.Outcome;a.s.LogLossGain+=gain;a.s.BrierGain+=brier;a.daily[r.Date]+=gain
 }
 keys:=[]string{};for k:=range groups{keys=append(keys,k)};sort.Strings(keys)
 out:=[]CalibrationShadowSlice{}
 for _,k:=range keys{
  a:=groups[k];s:=a.s;n:=float64(s.Evaluated)
  s.Days=len(a.daily);for _,g:=range a.daily{if g>0{s.WinningDays++}}
  s.MeanIncumbent/=n;s.MeanCandidate/=n;s.HitRate/=n;s.LogLossGain/=n;s.BrierGain/=n
  // Research approval, not automatic promotion; a separate independent
  // forward deployment test must validate any change to the probabilities.
  s.ReadyForReview=s.Evaluated>=200&&s.Days>=5&&s.WinningDays*2>s.Days&&s.LogLossGain>0&&s.BrierGain>0
  out=append(out,s)
 }
 return out
}
