package v3
import("testing";"propsmodel/internal/predictor")
func TestContextOpportunityRequiresCoveredInputs(t *testing.T){f:=Forecast{Next:&NextEvidence{}};f.Stat="rebounds";if _,ok:=countContextTrial(f,predictor.Pred{});ok{t.Fatal("uncovered opportunities accepted")};if _,ok:=volatilityContextTrial(f,predictor.Pred{});ok{t.Fatal("uncovered volatility accepted")}}
