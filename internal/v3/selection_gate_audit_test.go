package v3

import (
 "testing"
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
