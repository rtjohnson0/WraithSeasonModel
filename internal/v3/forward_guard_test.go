package v3

import "testing"

func TestForwardGuardRequiresBroadRegression(t *testing.T){
	daily:=map[string]RegressionDay{}
	for _,d:=range []string{"2026-12-01","2026-12-02","2026-12-03","2026-12-04","2026-12-05","2026-12-06","2026-12-07"}{
		daily[d]=RegressionDay{N:30,LossDelta:.6,BrierDelta:.3,HitDelta:-1}
	}
	g:=summarizeRegression("combined",daily)
	if !g.Suspended||!validRegressionEvidence(g,"2026-12-08"){t.Fatal(g)}
	bad:=g
	bad.Suspended=false
	if validRegressionEvidence(bad,"2026-12-08"){t.Fatal("tampered decision")}
	if validRegressionEvidence(g,"2026-12-07"){t.Fatal("same-day evidence accepted")}
	delete(daily,"2026-12-07")
	if summarizeRegression("combined",daily).Suspended{t.Fatal("thin sample suspended")}
}
func TestEffectiveProductionDoesNotMutateSavedRecipe(t *testing.T){
	p:=&ProductionPlan{Choices:map[string]ProductionChoice{"assists":{Method:"combined"},"rebounds":{Method:"combined"}},ForwardGuard:map[string]RegressionEvidence{"assists":{Suspended:true}}}
	e:=effectiveProduction(p)
	if e==nil||len(e.Choices)!=1||len(p.Choices)!=2{t.Fatal("incorrect guard")}
	p.ForwardGuard["rebounds"]=RegressionEvidence{Suspended:true}
	if effectiveProduction(p)!=nil{t.Fatal("fully suspended recipe applied")}
}
