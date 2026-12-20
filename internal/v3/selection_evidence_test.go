package v3
import("testing";"time")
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
