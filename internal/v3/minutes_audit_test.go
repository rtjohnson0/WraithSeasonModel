package v3
import(
 "testing"
 "math"
 "propsmodel/internal/data"
 "propsmodel/internal/rotation"
)
func TestMinutesAuditCountsPlayerGameNotProps(t *testing.T){
 a:=fixture(t,data.Points,17.5)
 b:=fixture(t,data.PR,22.5)
 dir:=t.TempDir()
 if _,e:=Append(dir,[]Forecast{a,b});e!=nil{t.Fatal(e)}
 final(t,dir,false)
 if e:=Grade(dir);e!=nil{t.Fatal(e)}
 r,e:=ReportFor(dir,"2026-12-11");if e!=nil{t.Fatal(e)}
 found:=false
 for _,s:=range r.MinutesAudit{
  if s.Name!="all"{continue};found=true
  if s.N!=1||s.Dates!=1||math.Abs(s.MAE-2)>1e-8||math.Abs(s.Bias-2)>1e-8||math.Abs(s.RMSE-2)>1e-8{t.Fatal(s)}
 }
 if !found{t.Fatal("missing all-scope audit")}
}

func TestAdjustmentMinutesCohorts(t *testing.T){
 f:=Forecast{}
 f.Rotation=&rotation.Context{Reason:"current roster departure redistribution; confirmed returning starter redistribution"}
 f.Next=&NextEvidence{Team:TeamBudget{Available:true,Reason:"structural roster rotation preserved"}}
 f.Upgrade=&Upgrade{Workload:WorkloadEvidence{ScenarioMix:true}}
 seen:=map[string]bool{};for _,n:=range adjustmentMinutesGroups(f){seen[n]=true}
 for _,name:=range []string{"adjustment/roster-departure","adjustment/returning-starter","adjustment/structural-budget-preserved","adjustment/game-script-mixture"}{if !seen[name]{t.Fatal(name)}}
 f.Rotation=nil; seen=map[string]bool{};for _,n:=range adjustmentMinutesGroups(f){seen[n]=true}
 if !seen["adjustment/rotation-receipt-missing"]||seen["adjustment/roster-departure"]{t.Fatal(seen)}
}
func TestPairedMinutesComparator(t *testing.T){
 var g MinutesAuditGroup
 g.addPairedMinutes(30,28,22);g.addPairedMinutes(30,28,0)
 if g.LegacyN!=1||g.LegacyMAE!=8||g.LegacyRMSE!=64||g.PairedFinalMAE!=2||g.PairedFinalRMSE!=4{t.Fatal(g)}
}

func TestJointMinutesPairUsesSameVerifiedActual(t *testing.T){
 var g MinutesAuditGroup
 g.addJointMinutes(30,29,14)
 g.addJointMinutes(30,29,0)
 g.addJointMinutes(0,29,14)
 if g.JointN!=1||g.JointBeforeMAE!=16||g.JointAfterMAE!=1||g.JointBeforeRMSE!=256||g.JointAfterRMSE!=1{t.Fatal(g)}
}
func TestWorkloadGuardAuditCohorts(t *testing.T){
 f:=fixture(t,data.Points,17.5)
 f.ProjMin=14
 f.Next=&NextEvidence{Team:TeamBudget{Available:true,Reason:"structural roster rotation preserved; independent active-workload bounds reconciled"}}
 f.Next.Before.Minutes=30
 got:=map[string]bool{}
 for _,s:=range adjustmentMinutesGroups(f){got[s]=true}
 if !got["adjustment/workload-bounds-reconciled"]||!got["joint-shift/large-decrease"]{t.Fatal(got)}
}
