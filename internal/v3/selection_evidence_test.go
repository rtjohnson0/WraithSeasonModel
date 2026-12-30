package v3
import("testing";"time";"propsmodel/internal/data";"math")
func TestSelectionEvidenceDoesNotQualifyWithoutSupport(t *testing.T){f:=Forecast{Next:&NextEvidence{}};f.Prob=.65;f.Odds=-110;p:=selectionEvidence(f,nil,time.Now());if p==nil||p.Eligible||p.Support!=0{t.Fatal(p)}}

func TestCachedSelectionHistoryKeepsRowSpecificPrice(t *testing.T) {
 f:=Forecast{Next:&NextEvidence{},Variants:map[string]float64{"minutes":.64,"context":.64,"opportunity":.64,"full":.64}}
 f.Prob=.64; f.Odds=-110
 h:=selectionHistory{Support:200,Dates:10,Gap:-.02,SE:.01}
 a:=selectionEvidenceFromHistory(f,h)
 f.Odds=-200
 b:=selectionEvidenceFromHistory(f,h)
 if a==nil||b==nil||a.Support!=200||b.Support!=200||a.ConservativeProbability!=b.ConservativeProbability||a.Edge<=b.Edge||a.BreakEven>=b.BreakEven{t.Fatalf("row pricing was not independent: %+v %+v",a,b)}
}

func TestMainGuardDemotesWeakPriceAndWorkloadSensitiveForecasts(t *testing.T){
 f:=Forecast{Next:&NextEvidence{},Variants:map[string]float64{"minutes":.6,"context":.6,"opportunity":.6,"full":.6}}
 f.Prob=.6;f.Odds=-110;f.Side="OVER";f.ProjMin=30;f.ProjMean=12;f.Line=11.5
 h:=selectionHistory{Support:100,Dates:5,Gap:-.06}
 a:=selectionEvidenceFromHistory(f,selectionHistory{})
 applyMainGuard(f,a,h)
 if !a.MainBlocked||a.DirectionalPenalty<=0||a.StressMean>=f.Line{t.Fatalf("fragile over passed: %+v",a)}
 b:=selectionEvidenceFromHistory(f,selectionHistory{})
 f.Line=8.5
 applyMainGuard(f,b,h)
 if b.MainBlocked{t.Fatalf("stable enough forecast was blocked: %+v",b)}
 c:=selectionEvidenceFromHistory(f,selectionHistory{})
 f.Side="UNDER";f.ProjMean=10;f.Line=10.5;f.Prob=.57
 c=selectionEvidenceFromHistory(f,selectionHistory{})
 applyMainGuard(f,c,h)
 if !c.MainBlocked||c.StressMean<=f.Line{t.Fatalf("fragile under passed: %+v",c)}
}
func TestMainGuardRejectsBadPriceWithoutHistoryAndPreservesProbability(t *testing.T){
 f:=Forecast{Next:&NextEvidence{}}
 f.Prob=.6;f.Odds=-155;f.Side="OVER";f.ProjMin=30;f.ProjMean=20;f.Line=10.5
 a:=selectionEvidenceFromHistory(f,selectionHistory{})
 applyMainGuard(f,a,selectionHistory{})
 if !a.MainBlocked||f.Prob!=.6{t.Fatal(a)}
 f.Next.SelectionEvidence=a
 f.Variants=map[string]float64{"minutes":.6,"context":.6,"opportunity":.6,"full":.6}
 rows:=[]Forecast{f};Rank(rows)
 if rows[0].Tier=="PAPER"{t.Fatal("blocked forecast was promoted")}
}

func TestAdverseWorkloadRepricingUsesSavedDistributionAndDirection(t *testing.T){
 f:=fixture(t,data.Points,17.5)
 before:=f.Distributions["full"]
 f.Next=&NextEvidence{}
 f.Side="OVER"
 base,ok:=stressedSideProbability(f,f.ProjMin)
 lower,valid:=stressedSideProbability(f,math.Max(0,f.ProjMin-10))
 if !ok||!valid||lower>=base{t.Fatal(base,lower)}
 f.Side="UNDER"
 under,valid:=stressedSideProbability(f,f.ProjMin)
 higher,ok:=stressedSideProbability(f,math.Min(48,f.ProjMin+10))
 if !ok||!valid||higher>=under||math.Abs(under+base-1)>1e-8||f.Distributions["full"]!=before{t.Fatal(base,under,higher)}
 f.Distributions=nil
 if _,ok:=stressedSideProbability(f,20);ok{t.Fatal("missing distribution treated as evidence")}
}

func TestHighMarginComboStress(t *testing.T){
 f:=fixture(t,data.PRA,27.5)
 f.Next=&NextEvidence{}
 f.Side="OVER";f.Prob=.70
 ev:=selectionEvidenceFromHistory(f,selectionHistory{})
 applyMainGuard(f,ev,selectionHistory{})
 if ev.StressProbability==nil||!ev.MainBlocked||ev.StressMinutes!=26{t.Fatal(ev)}
 f.Distributions=nil
 ev=selectionEvidenceFromHistory(f,selectionHistory{})
 applyMainGuard(f,ev,selectionHistory{})
 if !ev.MainBlocked||ev.StressProbability!=nil{t.Fatal(ev)}
}

func TestSelectionIndexStableAndReadOnly(t *testing.T) {
 rows:=make([]Result,3)
 rows[0].LoggedAt="b";rows[1].LoggedAt="a";rows[2].LoggedAt="a"
 ordered:=orderSelectionResults(rows)
 if ordered[0]!=&rows[1]||ordered[1]!=&rows[2]||ordered[2]!=&rows[0]||rows[0].LoggedAt!="b"{t.Fatal("unstable capture index")}
}

func TestHighMarginSingleRequiresAdverseRepricing(t *testing.T) {
 for _,side:=range []string{"OVER","UNDER"} {
  f:=fixture(t,data.Points,17.5)
  f.Next=&NextEvidence{}
  f.Side=side
  f.Prob=.70
  f.Odds=-110
  f.Variants=map[string]float64{"minutes":.70,"context":.70,"opportunity":.70,"full":.70}
  target:=f.ProjMin-4
  if side=="UNDER"{target=f.ProjMin+4}
  want,ok:=stressedSideProbability(f,target)
  ev:=selectionEvidenceFromHistory(f,selectionHistory{})
  applyMainGuard(f,ev,selectionHistory{})
  if !ok||ev.StressProbability==nil||*ev.StressProbability!=want||ev.StressMinutes!=target{
   t.Fatalf("%s missing adverse price: %+v",side,ev)
  }
  if want<ev.BreakEven-.04 && f.Prob-want>=.08 && !ev.MainBlocked{t.Fatal("fragile single passed")}
  f.Distributions=nil
  ev=selectionEvidenceFromHistory(f,selectionHistory{})
  applyMainGuard(f,ev,selectionHistory{})
  if !ev.MainBlocked||ev.Eligible||ev.StressProbability!=nil{t.Fatal(ev)}
  f.Next.SelectionEvidence=ev
  rows:=[]Forecast{f}
  Rank(rows)
  if rows[0].Tier=="PAPER"||rows[0].Prob!=.70{t.Fatal("missing stress promoted or probability changed")}
 }
}
