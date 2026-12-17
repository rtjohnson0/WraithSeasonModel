package v3
import("testing";"time";"fmt";"propsmodel/internal/data";"propsmodel/internal/predictor")
func TestHeadToHeadUsesComparableEarlierSameTeamGames(t *testing.T){
 at,_:=time.Parse(time.RFC3339,"2026-12-17T12:00:00Z")
 var hist []data.PlayerGame
 for i:=1;i<=16;i++{
  opp,pts:=3,15.;if i<=4{opp=2;pts=25}
  date:=fmt.Sprintf("2026-12-%02d",i)
  hist=append(hist,data.PlayerGame{PlayerID:7,TeamID:1,HomeTeamID:1,VisitorTeamID:opp,GameID:i,Date:date,SourceFetchedAt:date+"T23:00:00Z",SourceFinal:true,BoxScoreComplete:true,AnalyticsReady:true,Minutes:30,Pts:pts,Reb:5,Ast:4,Fg3m:1})
 }
 f,n:=headToHeadFactors(hist,7,1,2,"2026-12-17",at,30)
 if n[0]!=4||f[0]<=1||f[0]>1.06{t.Fatal(f,n)}
 if x,_:=headToHeadFactors(hist,7,9,2,"2026-12-17",at,30);x[0]!=1{t.Fatal("traded history applied")}
 p:=predictor.Pred{Minutes:30};p.Rate[0]=.5
 if got,proof:=applyHeadToHead(p,hist,7,1,2,"2026-12-17",at,nil);got.Rate[0]!=.5||proof!=nil{t.Fatal("ungated adjustment")}
}
