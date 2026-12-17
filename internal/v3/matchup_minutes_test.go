package v3
import("testing";"math";"time";"fmt";"propsmodel/internal/data")
func TestMatchupMinutesBudget(t *testing.T){
 b:=TeamBudget{Available:true,Minutes:240,Team:1}
 for i,m:=range []float64{34,34,34,32,30,20,20,18,18,0}{b.Players=append(b.Players,BudgetPlayer{PlayerID:i+1,Minutes:m})}
 got,ok:=matchupMinutesBudget(b,map[int]float64{1:2,2:-1});if !ok{t.Fatal("budget rejected")}
 sum:=0.;for _,p:=range got.Players{sum+=p.Minutes}
 if math.Abs(sum-240)>1e-7||got.Players[0].Minutes!=36||got.Players[1].Minutes!=33||got.Players[9].Minutes!=0||b.Players[0].Minutes!=34{t.Fatal(got)}
}
func TestMatchupMinutesEarlierSameTeam(t *testing.T){
 at,_:=time.Parse(time.RFC3339,"2026-12-17T12:00:00Z");var hist []data.PlayerGame
 for i:=1;i<=16;i++{opp,m:=3,30.;if i<=4{opp=2;m=36};d:=fmt.Sprintf("2026-12-%02d",i);hist=append(hist,data.PlayerGame{PlayerID:7,TeamID:1,HomeTeamID:1,VisitorTeamID:opp,GameID:i,Date:d,SourceFetchedAt:d+"T23:00:00Z",SourceFinal:true,BoxScoreComplete:true,AnalyticsReady:true,Minutes:m})}
 if d:=matchupMinuteDelta(hist,7,1,2,"2026-12-17",at,30);d<=0||d>2{t.Fatal(d)}
 if d:=matchupMinuteDelta(hist,7,9,2,"2026-12-17",at,30);d!=0{t.Fatal(d)}
}
