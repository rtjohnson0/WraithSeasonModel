package v3
import("testing";"fmt";"propsmodel/internal/data";"propsmodel/internal/picklog")
func TestArchivedShootingUsesOnlyEarlierSameTeamBoxHistory(t *testing.T){
 q:=FrozenQuestion{Entry:picklog.Entry{Date:"2026-12-10",GameID:99,PlayerID:1,Team:"BOS",Stat:"points",LoggedAt:"2026-12-10T18:00:00Z"},FitCutoff:"2026-12-10T17:00:00Z",Minutes:30,BaselineMean:18}
 var rows []data.PlayerGame
 for d:=1;d<=5;d++{rows=append(rows,data.PlayerGame{PlayerID:1,GameID:d,TeamAbbr:"BOS",Date:fmt.Sprintf("2026-12-%02d",d),SourceFetchedAt:fmt.Sprintf("2026-12-%02dT04:00:00Z",d+1),SourceFinal:true,BoxScoreComplete:true,AnalyticsReady:true,ShootingComplete:true,Minutes:30,Pts:20,Fga:14,Fta:4})}
 base,ok:=archivedShootingMean(q,rows);if !ok||base.RecentGames!=5||base.RecentMean<=18||base.VolumeMean<=18{t.Fatal(base,ok)}
 late:=rows[0];late.GameID=10;late.SourceFetchedAt="2026-12-11T04:00:00Z";late.Pts=80
 traded:=rows[0];traded.GameID=11;traded.TeamAbbr="NYK";traded.Pts=80
 future:=rows[0];future.GameID=12;future.Date=q.Entry.Date
 if got,ok:=archivedShootingMean(q,append(rows,late,traded,future));!ok||got!=base{t.Fatal(got,base)}
 if _,ok:=archivedShootingMean(q,rows[:4]);ok{t.Fatal("thin coverage accepted")}
}
