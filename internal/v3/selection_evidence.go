package v3
import("math";"sort";"time";"propsmodel/internal/data";"propsmodel/internal/bets")
type SelectionEvidence struct{
 Overlap *SelectionOverlap `json:"overlap,omitempty"`
 Adaptive *AdaptiveSelectionEvidence `json:"adaptive,omitempty"`
 Eligible bool `json:"eligible"`
 Reason string `json:"reason"`
 Support int `json:"support"`
 Dates int `json:"dates"`
 ConservativeProbability float64 `json:"conservativeProbability"`
 BreakEven float64 `json:"breakEven"`
 Edge float64 `json:"edge"`
 GuardVersion string `json:"guardVersion,omitempty"`
 MainBlocked bool `json:"mainBlocked,omitempty"`
 GuardReason string `json:"guardReason,omitempty"`
 DirectionalSupport int `json:"directionalSupport,omitempty"`
 DirectionalDates int `json:"directionalDates,omitempty"`
 DirectionalPenalty float64 `json:"directionalPenalty,omitempty"`
 StressMinutes float64 `json:"stressMinutes,omitempty"`
 StressMean float64 `json:"stressMean,omitempty"`
 StressProbability *float64 `json:"stressProbability,omitempty"`
}
// Current forecast remains unchanged. This recommendation gate uses earlier
// same-revision, same-market, same-confidence-band results only.
// selectionHistory is immutable for an identical date, revision, market,
// side, probability band and capture cutoff. Only the final price decision is row-specific.
type selectionHistory struct {
 Support, Dates int
 Gap, SE float64
}

func collectSelectionHistory(f Forecast, results []Result, at time.Time) selectionHistory {
 return collectMatchedSelectionHistory(f,results,at,true)
}
func collectMatchedSelectionHistory(f Forecast, results []Result, at time.Time, sameBand bool) selectionHistory {
 return collectOrderedHistory(f,orderSelectionResults(results),at,sameBand)
}
func orderSelectionResults(results []Result) []*Result {
 ordered:=make([]*Result,len(results))
 for i:=range results{ordered[i]=&results[i]}
 sort.SliceStable(ordered,func(i,j int)bool{return ordered[i].LoggedAt<ordered[j].LoggedAt})
 return ordered
}
func collectOrderedHistory(f Forecast, ordered []*Result, at time.Time,sameBand bool) selectionHistory {
 out:=selectionHistory{}
 seen:=map[string]bool{};daily:=map[string]dayGap{}

 sum:=0.
 for _,r:=range ordered{
  if r.Stat!=f.Stat||r.Side!=f.Side{continue};g:=r.Forecast;age:=data.DayNumber(f.Date)-data.DayNumber(g.Date);ts,e:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if age<1||age>60||e!=nil||!ts.Before(at)||minutesRevision(g)!=minutesRevision(f)||g.Stat!=f.Stat||g.Side!=f.Side||(sameBand&&reliabilityBand(g.Prob)!=reliabilityBand(f.Prob))||seen[key(g)]||!Valid(g)||!benchmarkGrade(g,r.Grade)||r.Grade.Result=="PUSH"{continue}
  seen[key(g)]=true;y:=0.;if r.Grade.Result=="WIN"{y=1}else if r.Grade.Result!="LOSS"{continue}
  d:=daily[g.Date];d.N++;d.Sum+=y-g.Prob;daily[g.Date]=d;sum+=y-g.Prob;out.Support++
 }
 out.Dates=len(daily)
 if out.Support==0||out.Dates<2{return out}
 n:=float64(out.Support);gap:=sum/n;ss:=0.;for _,d:=range daily{v:=d.Sum-float64(d.N)*gap;ss+=v*v}
 k:=float64(out.Dates);out.Gap=gap;out.SE=math.Sqrt(k/(k-1)*ss)/n
 return out
}

func selectionEvidence(f Forecast,results []Result,at time.Time)*SelectionEvidence{
 return selectionEvidenceFromHistory(f,collectSelectionHistory(f,results,at))
}

func selectionEvidenceFromHistory(f Forecast,h selectionHistory)*SelectionEvidence{
 if f.Next==nil||!finite(f.Prob)||f.Prob<.5||f.Prob>=1||f.Odds==0{return nil}
 be:=bets.Implied(f.Odds);if !finite(be)||be<=0||be>=1{return nil}
 out:=&SelectionEvidence{Reason:"Insufficient matched forward evidence",BreakEven:be,ConservativeProbability:f.Prob,Edge:f.Prob-be}
 out.Support=h.Support;out.Dates=h.Dates
 if out.Support<100||out.Dates<7{return out}
 // No upside correction from noisy historical results. Conservative lower
 // estimate subtracts model disagreement and observed overconfidence.
 p:=clamp(f.Prob+math.Min(0,h.Gap)-1.28*h.SE,0,1)
 disagreement:=0.;lo,hi:=1.,0.;for _,name:=range []string{"minutes","context","opportunity","full"}{v,ok:=f.Variants[name];if !ok||!finite(v)||v<0||v>1{return out};lo=math.Min(lo,v);hi=math.Max(hi,v)};disagreement=hi-lo
 p=clamp(p-.25*disagreement,0,1);out.ConservativeProbability=p;out.Edge=p-be
 out.Reason="Conservative probability does not clear quoted price"
 if f.Tier!="CHECK"&&ModelScore(f)>=MainScoreFloor&&out.Edge>=.02{out.Eligible=true;out.Reason="Matched earlier evidence, model agreement and conservative price margin"}
 return out
}

// MainGuardVersion is a forward-only recommendation guard, not a new fitted
// probability model. Weak evidence can demote but cannot promote a forecast.
// The price threshold and workload stress are explicit provisional safety
// rules; their effectiveness must be measured on future frozen forecasts.
const MainGuardVersion = "v3-main-risk-v2"

func applyMainGuard(f Forecast, out *SelectionEvidence, directional selectionHistory) {
 if out==nil{return}
 out.GuardVersion=MainGuardVersion
 out.DirectionalSupport=directional.Support
 out.DirectionalDates=directional.Dates
 // Do not double-count the same results when the finer, supported confidence
 // band has already been used. Pool same-stat/side results only when sparse.
 p:=out.ConservativeProbability
 if out.Support<100||out.Dates<7 {
  if directional.Support>=30&&directional.Dates>=3&&finite(directional.Gap){
   out.DirectionalPenalty=clamp(-math.Min(0,directional.Gap-directional.SE)*float64(directional.Support)/float64(directional.Support+100),0,.06)
   p=clamp(p-out.DirectionalPenalty,0,1)
  }
 }
 out.ConservativeProbability=p
 out.Edge=p-out.BreakEven
 // Workload sensitivity is a scenario, not a claim that the player will play
 // fewer/more minutes. Check the mean at an adverse four-minute change; use
 // empirical quartiles if available and farther from the point projection.
 fragile:=false
 priceFragile:=false
 if finite(f.ProjMin)&&f.ProjMin>0&&finite(f.ProjMean)&&f.ProjMean>=0&&finite(f.Line){
  target:=math.Max(0,f.ProjMin-4)
  if f.Side=="UNDER"{target=math.Min(60,f.ProjMin+4)}
  if f.Next!=nil&&f.Next.MinuteRisk!=nil{
   nodes:=f.Next.MinuteRisk.Nodes
   if f.Side=="OVER"{target=math.Min(target,nodes[5])}else if f.Side=="UNDER"{target=math.Max(target,nodes[15])}
  }
  // A single minutes miss moves all combo components together. Use the
  // outer empirical workload scenario only with sufficient prior evidence.
  if data.Stat(f.Stat).IsCombo() && f.Next!=nil {
   if risk:=f.Next.MinuteRisk;risk!=nil && risk.Before==f.Date && risk.AsOf==f.Next.AsOf && risk.N>=80 && risk.Days>=7 {
    if f.Side=="UNDER"{target=math.Max(target,risk.Nodes[18])}else if f.Side=="OVER"{target=math.Min(target,risk.Nodes[2])}
   }
  }
  target=clamp(target,0,48)
  out.StressMinutes=target
  out.StressMean=f.ProjMean*target/f.ProjMin
  fragile=(f.Side=="OVER"&&out.StressMean<=f.Line)||(f.Side=="UNDER"&&out.StressMean>=f.Line)
  // Stress candidates that could reach main. forecastPrice retains the
  // saved calibration and shared combo simulation for the exact line.
  combo:=data.Stat(f.Stat).IsCombo()
  // A large estimated edge is not evidence of workload stability.
  // Include every promotable single, even at the five-point boundary.
  if out.Edge>=.015 && (out.Edge<.05 || ModelScore(f)+1e-9>=MainScoreFloor) {
   if stress,ok:=stressedSideProbability(f,target);ok{
    out.StressProbability=&stress
    priceFragile=stress<out.BreakEven-.04&&f.Prob-stress>=.08
    if combo && stress<out.BreakEven && (fragile || f.Prob-stress>=.08) {priceFragile=true}
   }
  }
 }
 switch {
 case out.Support>=100&&out.Dates>=7&&!out.Eligible:
  out.MainBlocked=true;out.GuardReason="Matched forward evidence did not clear the conservative price gate"
 case !data.Stat(f.Stat).IsCombo() && out.Edge>=.05 && ModelScore(f)+1e-9>=MainScoreFloor && out.StressProbability==nil:
  out.MainBlocked=true;out.GuardReason="High-margin single workload repricing unavailable"
 case data.Stat(f.Stat).IsCombo() && out.Edge>=.015 && ModelScore(f)+1e-9>=MainScoreFloor && out.StressProbability==nil:
  out.MainBlocked=true;out.GuardReason="Combo workload repricing unavailable"
 case out.Edge<.015:
  out.MainBlocked=true;out.GuardReason="Conservative probability does not clear the quoted price by 1.5 percentage points"
 case priceFragile:
  out.MainBlocked=true;out.GuardReason="Adverse workload repricing materially reduces the quoted price advantage"
 case fragile&&out.Edge<.05:
  out.MainBlocked=true;out.GuardReason="Pick is sensitive to adverse workload and conservative price margin is below five points"
 default:
  out.GuardReason="Price and workload guard passed; forward validation still required"
 }
 if out.MainBlocked{out.Eligible=false}
}

func stressedSideProbability(f Forecast,target float64)(float64,bool){
 p,ok:=f.Distributions["full"]
 if !ok||!finite(target)||!finite(p.Minutes)||p.Minutes<=0||math.Abs(p.Minutes-f.ProjMin)>1e-6{return 0,false}
 if f.Side!="OVER"&&f.Side!="UNDER"{return 0,false}
 target=clamp(target,0,48)
 q:=p.WithTargetMinutes(target)
 v,err:=forecastPrice(f,q)
 if err!=nil||!finite(v)||v<0||v>1{return 0,false}
 if f.Side=="UNDER"{v=1-v}
 return v,true
}
