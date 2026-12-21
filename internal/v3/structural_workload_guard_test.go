package v3

import (
 "math"
 "testing"
 "time"
 "propsmodel/internal/data"
 "propsmodel/internal/rotation"
 "propsmodel/internal/replay"
)

func TestStructuralWorkloadReconcilesUnsupportedCut(t *testing.T){
 hist:=jointHistory()
 for i:=range hist[1]{hist[1][i].Minutes=30}
 // One injury-shortened appearance should not reset a stable role.
 hist[1][9].Minutes=5
 r:=[]rotation.Replacement{{PlayerID:1,Projected:14},{PlayerID:99,Projected:0}}
 for i:=2;i<=10;i++{r=append(r,rotation.Replacement{PlayerID:i,Projected:226./9})}
 out,changed,ok:=guardStructuralRoster(r,map[int]float64{1:29},hist,1,"2026-12-10")
 if !ok||!changed||out[0].Projected<24||out[1].Projected!=0||r[0].Projected!=14{t.Fatal(out,changed,ok)}
 sum:=0.
 for _,p:=range out{sum+=p.Projected}
 if math.Abs(sum-240)>1e-7{t.Fatal(sum)}
}
func TestStructuralWorkloadHonorsVerifiedReducedRole(t *testing.T){
 hist:=jointHistory()
 for i:=5;i<10;i++{hist[1][i].Minutes=14}
 r:=[]rotation.Replacement{{PlayerID:1,Projected:14}}
 for i:=2;i<=10;i++{r=append(r,rotation.Replacement{PlayerID:i,Projected:226./9})}
 out,changed,ok:=guardStructuralRoster(r,map[int]float64{1:29},hist,1,"2026-12-10")
 if !ok||changed||out[0].Projected!=14{t.Fatal(out,changed,ok)}
 if _,ok:=recentActiveMinutes(hist[1],2,"2026-12-10");ok{t.Fatal("borrowed prior team")}
}
func TestStructuralGuardActuallyFeedsJointBudget(t *testing.T){
 f:=fixture(t,data.Points,17.5); f.PlayerID=1;f.ProjMin=29
 at,_:=time.Parse(time.RFC3339Nano,f.LoggedAt)
 hist:=jointHistory()
 for i:=range hist[1]{hist[1][i].Minutes=30}
 rot:=&rotation.Context{Policy:rotation.GuardedPolicy,AllocationApplied:true,RelevantOut:[]int{99}}
 rot.TeamRotation=append(rot.TeamRotation,rotation.Replacement{PlayerID:1,Projected:14},rotation.Replacement{PlayerID:99,Projected:0})
 for i:=2;i<=10;i++{rot.TeamRotation=append(rot.TeamRotation,rotation.Replacement{PlayerID:i,Projected:226./9})}
 r:=replay.Record{At:f.LoggedAt,Rotation:rot,Row:replay.Row{G:data.PlayerGame{GameID:f.GameID,PlayerID:1,TeamID:1,HomeTeamID:1,VisitorTeamID:2}}}
 e:=&Engine{Earlier:hist,at:at,Learned:Learned{Before:f.Date}}
 b:=e.jointBudgets([]Forecast{f},[]replay.Record{r})[[2]int{f.GameID,1}]
 if !b.Available||math.Abs(b.Minutes-240)>1e-7||b.Players[0].Minutes<24{t.Fatal(b)}
}
func TestLargeUnverifiedWorkloadCannotEnterMain(t *testing.T){
 f:=fixture(t,data.Points,17.5)
 f.ProjMin=14
 f.Next=&NextEvidence{SelectionEvidence:&SelectionEvidence{Eligible:true}}
 guardUnverifiedWorkload(f,29,nil,1,false)
 if !f.Next.SelectionEvidence.MainBlocked||f.Next.SelectionEvidence.Eligible{t.Fatal(f.Next.SelectionEvidence)}
 hist:=jointHistory()[1];for i:=range hist{hist[i].Minutes=14}
 f.Next.SelectionEvidence=&SelectionEvidence{Eligible:true}
 guardUnverifiedWorkload(f,29,hist,1,false)
 if f.Next.SelectionEvidence.MainBlocked{t.Fatal("verified role incorrectly blocked")}
 guardUnverifiedWorkload(f,14,hist,1,true)
 if !f.Next.SelectionEvidence.MainBlocked{t.Fatal("unresolved allocation accepted")}
}

func TestInfeasibleStructuralBoundsFailClosed(t *testing.T){
 hist:=jointHistory()
 r:=[]rotation.Replacement{}
 wants:=map[int]float64{}
 for i:=1;i<=10;i++{
  r=append(r,rotation.Replacement{PlayerID:i,Projected:24})
  wants[i]=35
  for j:=range hist[i]{hist[i][j].Minutes=35}
 }
 if _,changed,ok:=guardStructuralRoster(r,wants,hist,1,"2026-12-10");ok||changed{t.Fatal("impossible team budget accepted")}
}
