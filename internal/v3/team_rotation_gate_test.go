package v3
import("testing";"math")
func TestTeamRotationBudgetPreservesMinutes(t *testing.T){
 b:=TeamBudget{Available:true,Team:1,Minutes:240}
 for i,m:=range []float64{34,34,34,32,30,20,20,18,18,0}{b.Players=append(b.Players,BudgetPlayer{PlayerID:i+1,Minutes:m})}
 p:=RotationProfile{CloseGames:10,WideGames:10,CloseCoreMinutes:175,WideCoreMinutes:155}
 got,ok:=teamRotationBudget(b,p,true);if !ok{t.Fatal("candidate rejected")}
 sum:=0.;for _,v:=range got.Players{sum+=v.Minutes}
 if math.Abs(sum-240)>1e-7||got.Players[0].Minutes<=34||got.Players[0].Minutes>36||got.Players[9].Minutes!=0{t.Fatal(got)}
 if _,ok:=teamRotationBudget(b,p,false);ok{t.Fatal("not a close matchup")}
}
