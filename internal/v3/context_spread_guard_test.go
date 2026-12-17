package v3
import("testing";"math")
func TestScriptSpreadRejectsNonfiniteAndUnknown(t *testing.T){
 f:=Forecast{Context:Context{Features:make([]float64,len(FeatureNames))}}
 if _,ok:=scriptSpread(f);ok{t.Fatal("missing spread accepted")}
 f.Context.Features[6]=1
 for _,v:=range []float64{math.NaN(),math.Inf(1),-1,2}{f.Context.Features[5]=v;if _,ok:=scriptSpread(f);ok{t.Fatal(v)}}
 f.Context.Features[5]=.2
 if b,ok:=scriptSpread(f);!ok||b!=0{t.Fatal(b,ok)}
}
