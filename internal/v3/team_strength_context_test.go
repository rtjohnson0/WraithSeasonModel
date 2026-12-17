package v3
import("testing";"time";"fmt")
func TestTeamStrengthEarlierOnly(t *testing.T){
 at,_:=time.Parse(time.RFC3339,"2026-12-17T12:00:00Z");var g []StrengthGame
 for i:=1;i<=12;i++{d:=fmt.Sprintf("2026-12-%02d",i);stamp,_:=time.Parse(time.RFC3339,d+"T23:00:00Z");g=append(g,StrengthGame{i,1,2,d,12,stamp})}
 a,ok:=teamStrengthContext(g,1,2,"2026-12-17",at);if !ok||a.ExpectedMargin<=2||a.CloseProbability<=0||a.CloseProbability>=1{t.Fatal(a)}
 g=append(g,StrengthGame{99,1,2,"2026-12-17",-100,at.Add(-time.Hour)})
 b,_:=teamStrengthContext(g,1,2,"2026-12-17",at);if a!=b{t.Fatal("same-day leakage")}
}
