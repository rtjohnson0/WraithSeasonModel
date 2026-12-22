package v3
import("testing";"propsmodel/internal/predictor")
func TestContextHistoryRequiresEvidence(t *testing.T){f:=Forecast{Next:&NextEvidence{}};f.Stat="points";if _,ok:=lineupContextTrial(f,predictor.Pred{});ok{t.Fatal("unsupported lineup")};if _,ok:=opponentContextTrial(f,predictor.Pred{});ok{t.Fatal("unsupported opponent")}}

func TestRelativeOpponentRequiresOwnComparison(t *testing.T){ f:=Forecast{Stat:"points",Next:&NextEvidence{SimilarOpponents:&SimilarOpponentHistory{Games:6,Minutes:180}}};if _,ok:=opponentRelativeTrial(f,predictor.Pred{});ok{t.Fatal("thin role comparison accepted")}}
