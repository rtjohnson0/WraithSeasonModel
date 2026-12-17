package v3
import("testing";"math";"propsmodel/internal/data")
func TestMinutesFeaturesRejectsNonfinite(t *testing.T){
 f:=fixture(t,data.Points,17.5)
 f.Context.Features[1]=math.NaN()
 if _,ok:=MinutesFeatures(f,"joint");ok{t.Fatal("invalid features accepted")}
}
