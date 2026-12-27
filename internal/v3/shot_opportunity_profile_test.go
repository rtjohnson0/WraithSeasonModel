package v3
import("testing";"time";"fmt";"math";"propsmodel/internal/data")
func TestShotOpportunityProfileSeparatesVolumeAndConversion(t *testing.T){
 at,_:=time.Parse(time.RFC3339,"2026-12-17T12:00:00Z")
 var hist []data.PlayerGame
 for i:=1;i<=12;i++{d:=fmt.Sprintf("2026-12-%02d",i);hist=append(hist,data.PlayerGame{PlayerID:7,TeamID:1,GameID:i,Date:d,SourceFetchedAt:d+"T23:00:00Z",SourceFinal:true,BoxScoreComplete:true,AnalyticsReady:true,ShootingComplete:true,ShootingMakesComplete:true,Minutes:30,Fga:12,Fgm:6,Fg3a:4,Fg3m:2,Fta:3,Pts:17})}
 p:=shotOpportunityProfile(hist,7,1,"2026-12-17",at,30)
 if p==nil||math.Abs(p.ExpectedAttempts-4)>1e-6||p.AttemptSD>1e-5||p.ConversionSE<=0||p.Games!=12||math.Abs(p.FGAPerMinute-.4)>1e-8||math.Abs(p.ThreePercent-.5)>1e-8||!p.ThreeConversionKnown||p.PointsRateVariance>1e-8{t.Fatal(p)}
 if shotOpportunityProfile(hist,7,2,"2026-12-17",at,30)!=nil{t.Fatal("traded history used")}
}
