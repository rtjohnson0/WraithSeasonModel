package v3
import("testing";"fmt")
func TestChallengerReadinessThresholds(t *testing.T){
 s:=ChallengerGateScore{Eligible:350,Captured:350}
 for d:=1;d<=14;d++{for i:=0;i<25;i++{s.add(fmt.Sprintf("2027-01-%02d",d),.55,.75,.6,1)}}
 s.finish();if !s.Ready||s.N!=350||s.Days!=14{t.Fatal(s)}
 thin:=ChallengerGateScore{Eligible:1000,Captured:350}
 for d:=1;d<=14;d++{for i:=0;i<25;i++{thin.add(fmt.Sprintf("2027-01-%02d",d),.55,.75,.6,1)}}
 thin.finish();if thin.Ready{t.Fatal("poor coverage promoted")}
 market:=ChallengerGateScore{Eligible:350,Captured:350}
 for d:=1;d<=14;d++{for i:=0;i<25;i++{market.add(fmt.Sprintf("2027-01-%02d",d),.55,.65,.75,1)}}
 market.finish();if market.Ready{t.Fatal("market regression promoted")}
 zero:=ChallengerGateScore{};zero.finish();if zero.Ready{t.Fatal("empty gate promoted")}
}
