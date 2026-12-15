package v3
import(
 "math"
 "testing"
 "propsmodel/internal/opportunity"
)
func TestTeamWorkloadConservesMinutesAndProtectsStarters(t *testing.T){
 b:=TeamBudget{Team:1,Available:true}
 l:=opportunity.Projected{Game:1,Team:1,ID:1,Status:"expected"}
 for i,pos:=range []string{"PG","SG","SF","PF","C"}{p:=opportunity.Starter{Position:pos};p.Player.ID=i+1;l.Lineup=append(l.Lineup,p)}
 for i:=1;i<=10;i++{m:=18.;if i<=5{m=30};b.Players=append(b.Players,BudgetPlayer{PlayerID:i,Minutes:m})}
 b.Players=append(b.Players,BudgetPlayer{PlayerID:11,Minutes:0})
 s:=StarterWorkload{Lineup:l};s.TargetMinutes=34
 rows,ok:=allocateTeamWorkload(b,l,[]TeamWorkloadRequest{{1,s},{2,s}})
 if !ok{t.Fatal("valid budget rejected")}
 sum:=0.
 for _,p:=range rows{
  sum+=p.After
  switch {case p.PlayerID<=2:if math.Abs(p.After-34)>1e-8{t.Fatal(p)}
  case p.PlayerID<=5||p.PlayerID==11:if p.Before!=p.After{t.Fatal("protected player changed",p)}
  default:if p.After>p.Before||p.Before-p.After>2.5+1e-8{t.Fatal("invalid donor",p)}}
 }
 if math.Abs(sum-240)>1e-8{t.Fatal(sum)}
 if b.Players[0].Minutes!=30{t.Fatal("incumbent mutated")}
 if _,ok:=allocateTeamWorkload(b,l,[]TeamWorkloadRequest{{6,s}});ok{t.Fatal("bench promoted without starter evidence")}
}
func TestTeamWorkloadShrinksRequestsWhenBenchCapacityLimited(t *testing.T){
 b:=TeamBudget{Team:1,Available:true};l:=opportunity.Projected{Game:1,Team:1,ID:1,Status:"expected"}
 for i,pos:=range []string{"PG","SG","SF","PF","C"}{p:=opportunity.Starter{Position:pos};p.Player.ID=i+1;l.Lineup=append(l.Lineup,p);b.Players=append(b.Players,BudgetPlayer{PlayerID:i+1,Minutes:44})}
 for i:=6;i<=9;i++{b.Players=append(b.Players,BudgetPlayer{PlayerID:i,Minutes:5})}
 s:=StarterWorkload{Lineup:l};s.TargetMinutes=48
 rows,ok:=allocateTeamWorkload(b,l,[]TeamWorkloadRequest{{1,s},{2,s}})
 if !ok||math.Abs(rows[0].After-45.5)>1e-8||math.Abs(rows[1].After-45.5)>1e-8{t.Fatal(rows,ok)}
}
