package v3
import("testing";"time")
func TestSelectionEvidenceDoesNotQualifyWithoutSupport(t *testing.T){f:=Forecast{Next:&NextEvidence{}};f.Prob=.65;f.Odds=-110;p:=selectionEvidence(f,nil,time.Now());if p==nil||p.Eligible||p.Support!=0{t.Fatal(p)}}
