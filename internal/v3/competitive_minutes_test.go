package v3
import("testing";"math")
func TestCompetitiveBudgetConservesMinutes(t *testing.T){
 b:=TeamBudget{Available:true,Minutes:240}
 for i,m:=range []float64{34,34,34,32,30,20,20,18,18,0}{b.Players=append(b.Players,BudgetPlayer{PlayerID:i+1,Minutes:m})}
 out,ok:=competitiveBudget(b);if !ok{t.Fatal("eligible budget rejected")}
 sum:=0.;for _,p:=range out.Players{sum+=p.Minutes}
 if math.Abs(sum-240)>1e-7||out.Players[0].Minutes<=34||out.Players[5].Minutes>=20||out.Players[9].Minutes!=0||b.Players[0].Minutes!=34{t.Fatal(out)}
}
func TestCompetitiveBudgetRejectsIncomplete(t *testing.T){if _,ok:=competitiveBudget(TeamBudget{Available:true});ok{t.Fatal("incomplete budget accepted")}}
