package v3
import("testing";"math";"propsmodel/internal/predictor";"propsmodel/internal/data")
func TestProductionRepairRejectsInvalidFreshRate(t *testing.T){
 k:=data.StatIndex(data.Points)
 p:=predictor.Pred{};p.Rate[k]=.5;p.Alpha[k]=.1
 e:=Engine{Fresh:tinyModel(.2),Production:&ProductionPlan{Choices:map[string]ProductionChoice{"points":{Method:"refit"}}}}
 for _,bad:=range []float64{0,-1,math.NaN(),math.Inf(1)}{
  fresh:=p;fresh.Rate[k]=bad
  got,proof:=e.productionRepair(Forecast{},p,p,fresh)
  if got.Rate[k]!=p.Rate[k]||len(proof.Methods)!=0{t.Fatal("invalid fresh rate applied",bad)}
 }
}
