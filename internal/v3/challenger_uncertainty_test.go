package v3
import("testing";"fmt";"math")
func TestChallengerDateClusterUncertainty(t *testing.T){
 s:=ChallengerGateScore{}
 for i:=0;i<14;i++{y:=0.;if i<7{y=1};for j:=0;j<30;j++{s.add(fmt.Sprintf("2026-12-%02d",i+1),.5,.6,.5,y)}}
 s.finish()
 if s.IncumbentGainSE==nil||*s.IncumbentGainSE<.04||s.MarketGainLower==nil||math.IsNaN(*s.MarketGainLower){t.Fatal(s)}
 if *s.MarketGainLower>=s.MarketLoss-s.TestLoss{t.Fatal("lower bound not conservative")}
}
