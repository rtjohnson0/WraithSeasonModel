package v3
import("testing";"math";"propsmodel/internal/data")
func TestAdaptiveSelectionRolePriceAndClusterGate(t *testing.T){
 f:=fixture(t,data.Points,15.5);for k:=range f.Variants{f.Variants[k]=.57};f.Prob=.57
 cohort:=adaptiveCohort(f);if cohort==""{t.Fatal("no cohort")}
 b:=&adaptiveBucket{N:80,Edge:8,Through:"2026-12-09",Days:map[string]adaptiveDaily{}}
 for _,d:=range []string{"01","02","03","04","05","06","07","08"}{b.Days["2026-12-"+d]=adaptiveDaily{10,1}}
 idx:=adaptiveIndex{cohort:b};e:=idx.evidence(f);if e==nil||!e.Qualified||math.Abs(e.Edge-.1)>1e-9{t.Fatal(e)}
 f.ProjMin=18;if idx.evidence(f)!=nil{t.Fatal("borrowed starter evidence for bench player")};f.ProjMin=30
 b.Days["2026-12-08"]=adaptiveDaily{10,-7};b.Edge=0
 if idx.evidence(f).Qualified{t.Fatal("unstable cohort approved")}
 b.Through=f.Date;if idx.evidence(f).Qualified{t.Fatal("same-day leak")}
}
