package v3
import("testing";"math")
func TestBalanceLearnedMinutes(t *testing.T){
 b:=TeamBudget{Team:1,Available:true}
 for i:=1;i<=10;i++{m:=18.;if i<=5{m=30};b.Players=append(b.Players,BudgetPlayer{PlayerID:i,Minutes:m})}
 b.Players=append(b.Players,BudgetPlayer{PlayerID:11,Minutes:0})
 rows,ok:=balanceLearnedMinutes(b,map[int]float64{1:34,2:28,6:20})
 if !ok{t.Fatal("valid plan rejected")}
 sum:=0.
 for _,p:=range rows{
  sum+=p.After
  if p.PlayerID!=1&&p.PlayerID!=2&&p.PlayerID!=6&&p.Before!=p.After{t.Fatal("uncovered changed",p)}
  if math.Abs(p.After-p.Before)>4+1e-8{t.Fatal("bounds",p)}
 }
 if math.Abs(sum-240)>1e-7||math.Abs(rows[0].After-32.6666666667)>1e-7{t.Fatal(sum,rows)}
 if b.Players[0].Minutes!=30{t.Fatal("input mutated")}
 if _,ok:=balanceLearnedMinutes(b,map[int]float64{1:34,11:2});ok{t.Fatal("zero allocated player modified")}
 if _,ok:=balanceLearnedMinutes(b,map[int]float64{1:34,2:34});ok{t.Fatal("no actual change should be emitted")}
}
