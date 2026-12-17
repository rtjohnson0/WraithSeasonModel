package v3
import "testing"
func TestContextGateRequiresEarlierImprovement(t *testing.T){
 g:=ContextGate{N:120,Days:8,WinningDays:5,Through:"2026-12-16",BaseLoss:.69,TestLoss:.68,BaseBrier:.25,TestBrier:.24}
 if !g.Active("2026-12-17"){t.Fatal("qualified gate rejected")}
 if g.Active("2026-12-16"){t.Fatal("same day accepted")}
 g.WinningDays=4;if g.Active("2026-12-17"){t.Fatal("nonmajority accepted")}
}
