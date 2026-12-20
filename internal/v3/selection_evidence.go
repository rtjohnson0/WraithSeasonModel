package v3
import("math";"sort";"time";"propsmodel/internal/data";"propsmodel/internal/bets")
type SelectionEvidence struct{
 Eligible bool `json:"eligible"`
 Reason string `json:"reason"`
 Support int `json:"support"`
 Dates int `json:"dates"`
 ConservativeProbability float64 `json:"conservativeProbability"`
 BreakEven float64 `json:"breakEven"`
 Edge float64 `json:"edge"`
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
 out:=selectionHistory{}
 seen:=map[string]bool{};daily:=map[string]dayGap{}
 ordered:=append([]Result(nil),results...);sort.SliceStable(ordered,func(i,j int)bool{return ordered[i].LoggedAt<ordered[j].LoggedAt})
 sum:=0.
 for _,r:=range ordered{
  g:=r.Forecast;age:=data.DayNumber(f.Date)-data.DayNumber(g.Date);ts,e:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
  if age<1||age>60||e!=nil||!ts.Before(at)||minutesRevision(g)!=minutesRevision(f)||g.Stat!=f.Stat||g.Side!=f.Side||reliabilityBand(g.Prob)!=reliabilityBand(f.Prob)||seen[key(g)]||!Valid(g)||!benchmarkGrade(g,r.Grade)||r.Grade.Result=="PUSH"{continue}
  seen[key(g)]=true;y:=0.;if r.Grade.Result=="WIN"{y=1}else if r.Grade.Result!="LOSS"{continue}
  d:=daily[g.Date];d.N++;d.Sum+=y-g.Prob;daily[g.Date]=d;sum+=y-g.Prob;out.Support++
 }
 out.Dates=len(daily)
 if out.Support<100||out.Dates<7{return out}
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
