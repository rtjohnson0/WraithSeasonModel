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

func TestShortCurrentRoleSampleRequiresRecentConsistentMinutes(t *testing.T){
 h:=[]data.PlayerGame{
  {GameID:1,TeamID:9,Date:"2026-12-01",Minutes:36,SourceFinal:true,BoxScoreComplete:true},
  {GameID:2,TeamID:1,Date:"2026-12-04",Minutes:28,SourceFinal:true,BoxScoreComplete:true},
  {GameID:3,TeamID:1,Date:"2026-12-05",Minutes:30,SourceFinal:true,BoxScoreComplete:true},
  {GameID:4,TeamID:1,Date:"2026-12-07",Minutes:29,SourceFinal:true,BoxScoreComplete:true},
 }
 if m,tol,ok:=reconciliationWorkload(h,1,"2026-12-10");!ok||m!=29||tol!=6{t.Fatal(m,tol,ok)}
 if _,ok:=recentActiveMinutes(h,1,"2026-12-10");ok{t.Fatal("thin sample promoted to full evidence")}
 r:=[]rotation.Replacement{{PlayerID:1,Projected:12}}
 for i:=2;i<=10;i++{r=append(r,rotation.Replacement{PlayerID:i,Projected:228./9})}
 out,changed,ok:=guardStructuralRoster(r,map[int]float64{1:30},map[int][]data.PlayerGame{1:h},1,"2026-12-10")
 if !ok||!changed||out[0].Projected<23{t.Fatal(out,changed,ok)}
 h[3].Minutes=6
 if _,_,ok:=reconciliationWorkload(h,1,"2026-12-10");ok{t.Fatal("inconsistent sample accepted")}
 if _,_,ok:=reconciliationWorkload(h[:3],1,"2026-12-10");ok{t.Fatal("two samples accepted")}
}

func TestRecentRolePairVersusOneOff(t *testing.T) {
 var h []data.PlayerGame
 for i,d:=range []string{"2026-12-01","2026-12-03","2026-12-05","2026-12-07","2026-12-09"}{
  h=append(h,data.PlayerGame{TeamID:1,GameID:i+1,Date:d,SourceFinal:true,BoxScoreComplete:true,Minutes:12})
 }
 h[4].Minutes=30
 if m,_,ok:=reconciliationWorkload(h,1,"2026-12-10");!ok||m!=12{t.Fatal(m)}
 h[3].Minutes=28
 if m,_,ok:=reconciliationWorkload(h,1,"2026-12-10");!ok||m!=20.5{t.Fatal(m)}
}

func TestAlignedBaselineCanStillLagRole(t *testing.T){
 f:=fixture(t,data.Assists,4.5)
 f.ProjMin=15;f.Side="UNDER"
 f.Next=&NextEvidence{SelectionEvidence:&SelectionEvidence{Eligible:true}}
 h:=[]data.PlayerGame{}
 for i,d:=range []string{"2026-12-05","2026-12-08"}{
  h=append(h,data.PlayerGame{GameID:i+1,TeamID:1,Date:d,Minutes:26,SourceFinal:true,BoxScoreComplete:true})
 }
 guardUnverifiedWorkload(f,15,h[:1],1,false)
 if f.Next.SelectionEvidence.MainBlocked{t.Fatal("one game")}
 guardUnverifiedWorkload(f,15,h,1,false)
 if !f.Next.SelectionEvidence.MainBlocked||f.Next.SelectionEvidence.Eligible{t.Fatal("stale baseline")}
 f.Side="OVER";f.Next.SelectionEvidence=&SelectionEvidence{}
 guardUnverifiedWorkload(f,15,h,1,false)
 if f.Next.SelectionEvidence.MainBlocked{t.Fatal("wrong direction")}
}

func TestRoleAnchorLimits(t *testing.T){
 for _,c:=range []struct{start,want float64; recent []float64}{
  {15,19,[]float64{26,25,27}}, {36,32,[]float64{23,25,26}},
  {0,0,[]float64{25,25,25}}, {15,15,[]float64{28,25}},
  {15,15,[]float64{30,15,30}}, {15,15,[]float64{52,51,53}},
 }{if got:=roleAnchor(c.start,c.recent);got!=c.want{t.Fatalf("%v => %v",c,got)}}
}
