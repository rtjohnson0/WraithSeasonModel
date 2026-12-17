package v3
import("testing";"propsmodel/internal/predictor")
func TestContextHistoryRequiresEvidence(t *testing.T){f:=Forecast{Next:&NextEvidence{}};f.Stat="points";if _,ok:=lineupContextTrial(f,predictor.Pred{});ok{t.Fatal("unsupported lineup")};if _,ok:=opponentContextTrial(f,predictor.Pred{});ok{t.Fatal("unsupported opponent")}}
