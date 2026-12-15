package v3
import(
 "testing"
 "math"
 "propsmodel/internal/data"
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
