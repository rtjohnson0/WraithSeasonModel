package v3
import("testing";"math";"fmt")
func TestReliabilityActualMinusConfidenceAndDayClustering(t *testing.T){
 b:=ReliabilityBin{}
 for i:=0;i<10;i++{date:=fmt.Sprintf("2026-12-%02d",i+1);y:=0.;if i<5{y=1};for j:=0;j<20;j++{b.add(date,.6,.5,y)}}
 b.finish()
 if b.Count!=200||b.Dates!=10||math.Abs(b.Gap+.1)>1e-9||math.Abs(b.ActualRate-.5)>1e-9||b.DailyGapSE==nil||*b.DailyGapSE<.1{t.Fatal(b)}
 if b.ModelBrier<=b.MarketBrier{t.Fatal("overconfidence not penalized")}
 if reliabilityBand(.55)!="55-60"||reliabilityBand(.7)!="70+"{t.Fatal("bin boundary")}
}
