package v3
import("testing";"propsmodel/internal/predictor")
func TestScriptContextRequiresScenarioEvidence(t *testing.T){f:=Forecast{Next:&NextEvidence{}};f.Stat="points";if _,ok:=scriptContextTrial(f,predictor.Pred{});ok{t.Fatal("unsupported scenario accepted")}}
