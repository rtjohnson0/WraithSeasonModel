package v3
import("testing";"propsmodel/internal/predictor";"propsmodel/internal/data")
func TestContextHistoryRequiresEvidence(t *testing.T){f:=Forecast{Next:&NextEvidence{}};f.Stat="points";if _,ok:=lineupContextTrial(f,predictor.Pred{});ok{t.Fatal("unsupported lineup")};if _,ok:=opponentContextTrial(f,predictor.Pred{});ok{t.Fatal("unsupported opponent")}}

func TestRelativeOpponentRequiresOwnComparison(t *testing.T){ f:=Forecast{Next:&NextEvidence{SimilarOpponents:&SimilarOpponentHistory{Games:6,Minutes:180}}};f.Stat="points";if _,ok:=opponentRelativeTrial(f,predictor.Pred{});ok{t.Fatal("thin role comparison accepted")}}

func TestRelativeOpponentUsesOwnBaselineAndBoundsAdjustment(t *testing.T){
 f:=fixture(t,data.Points,18.5)
 p:=f.Distributions["full"]
 h:=&SimilarOpponentHistory{Games:6,Minutes:180,BaselineGames:10,BaselineMinutes:300}
 k:=data.StatIndex(data.Points)
 h.BaselineRates[k]=.5
 h.Rates[k]=.9
 f.Next=&NextEvidence{SimilarOpponents:h}
 trial,ok:=opponentRelativeTrial(f,p)
 if !ok||trial.Rate<=p.Rate[k]||trial.Rate>p.Rate[k]*1.030001{t.Fatal(trial,ok)}
 h.Rates[k]=.4
 trial,ok=opponentRelativeTrial(f,p)
 if !ok||trial.Rate>=p.Rate[k]||trial.Rate<p.Rate[k]*.969999{t.Fatal(trial,ok)}
}
