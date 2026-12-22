package v3

import (
 "testing"
 "time"
 "fmt"
 "slices"
 "propsmodel/internal/data"
)
func TestSelectionGateAuditArms(t *testing.T){
 f:=fixture(t,data.Points,17.5);f.Prob=.60;f.Odds=-110;f.Tier="LEAN";f.Variants=map[string]float64{"minutes":.60,"context":.60,"opportunity":.60,"full":.60}
 f.Next=&NextEvidence{SelectionEvidence:&SelectionEvidence{GuardVersion:MainGuardVersion,MainBlocked:true,GuardReason:marginGuardReason,Edge:.011,ConservativeProbability:.535}}
 arms:=gateAuditArms(f)
 if !slices.Contains(arms,"margin-rejected-1pp")||slices.Contains(arms,"incumbent-pass"){t.Fatal(arms)}
 f.Next.SelectionEvidence.GuardReason="Workload-sensitive"
 if slices.Contains(gateAuditArms(f),"margin-rejected-1pp"){t.Fatal("workload rejection treated as margin only")}
 f.Tier="CHECK";if len(gateAuditArms(f))!=0{t.Fatal("CHECK entered audit")}
}
func TestSelectionGateAuditLegacyMarginsStaySeparate(t *testing.T){
 f:=fixture(t,data.Points,17.5);f.Prob=.60;f.Tier="LEAN";f.Variants=map[string]float64{"minutes":.60,"context":.60,"opportunity":.60,"full":.60}
 f.Next=&NextEvidence{SelectionEvidence:&SelectionEvidence{Edge:.011,ConservativeProbability:.535}}
 if a:=legacyGateAuditArms(f);len(a)!=1||a[0]!="legacy-margin-1-to-1.5pp"{t.Fatal(a)}
 f.Next.SelectionEvidence.GuardVersion=MainGuardVersion
 if len(legacyGateAuditArms(f))!=0{t.Fatal("current and legacy cohorts mixed")}
}
func TestSelectionGateAuditCalibrationNeverLearnsFutureOrSameDate(t *testing.T){
 current:=calibrationShadowObservation{Date:"2026-12-22",Stat:"points",Side:"OVER",Captured:time.Date(2026,12,22,18,0,0,0,time.UTC),Probability:.6}
 rows:=[]calibrationShadowObservation{}
 for d:=1;d<=4;d++{for i:=0;i<25;i++{rows=append(rows,calibrationShadowObservation{Date:fmt.Sprintf("2026-12-%02d",d+10),Stat:"points",Side:"OVER",Settled:current.Captured.Add(-time.Hour),Probability:.6,Outcome:0})}}
 got,ok:=shadowCorrection(rows,current)
 if !ok||got!=-.05{t.Fatal(got,ok)}
 for i:=0;i<500;i++{rows=append(rows,calibrationShadowObservation{Date:"2026-12-21",Stat:"points",Side:"OVER",Settled:current.Captured.Add(time.Hour),Probability:.5,Outcome:1},calibrationShadowObservation{Date:current.Date,Stat:"points",Side:"OVER",Settled:current.Captured.Add(-time.Hour),Probability:.5,Outcome:1})}
 after,ok:=shadowCorrection(rows,current);if !ok||after!=got{t.Fatal("future leakage",after)}
}
