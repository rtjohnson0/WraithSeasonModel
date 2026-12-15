package opportunity

import (
 "fmt"
 "testing"
 "time"
 "propsmodel/internal/data"
)

func TestBoxSignalCaptureCoversAllContributorsAndRejectsLateCorrection(t *testing.T) {
 at,_:=time.Parse(time.RFC3339,"2026-12-10T18:00:00Z")
 games:=[]data.PlayerGame{}
 for i:=1;i<=5;i++{
  games=append(games,data.PlayerGame{PlayerID:1,GameID:i,TeamID:1,Date:fmt.Sprintf("2026-12-%02d",i),Minutes:30,Pts:20,Fga:14,Fta:4,Fg3a:5,Fg3m:2,SourceFinal:true,BoxScoreComplete:true,ShootingComplete:true,SourceFetchedAt:fmt.Sprintf("2026-12-%02dT04:00:00Z",i+1)})
 }
 baseline:=[data.NStats]float64{.6,.2,.2,.06}
 check:=func(rows []data.PlayerGame,expected string,n int){
  t.Helper()
  ix:=&Index{AsOf:at,History:map[int][]data.PlayerGame{1:rows}}
  signals:=ix.Signals(1,"2026-12-10",baseline)
  for _,st:=range []data.Stat{data.Points,data.Threes}{
   s:=signals[data.StatIndex(st)]
   if !s.Available||s.Games!=n||s.LatestCapture!=expected{t.Fatalf("%s: %+v",st,s)}
  }
 }
 check(games,"2026-12-06T04:00:00Z",5)
 late:=append([]data.PlayerGame(nil),games...)
 late[4].SourceFetchedAt="2026-12-11T01:00:00Z"
 late[4].Pts=99
 check(late,"2026-12-05T04:00:00Z",4)
 missing:=append([]data.PlayerGame(nil),games...)
 missing[0].SourceFetchedAt=""
 check(missing,"",5)
}
