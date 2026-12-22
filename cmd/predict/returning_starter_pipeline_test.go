package main
import (
 "testing"
 "time"
 "strings"
 "propsmodel/internal/data"
 "propsmodel/internal/opportunity"
 "propsmodel/internal/rotation"
)
func TestConfirmedReturnAfterLineupLoad(t *testing.T) {
 at:=time.Date(2026,12,18,23,0,0,0,time.UTC)
 a:=rotation.Allocation{Valid:true,Team:1,Date:"2026-12-18",Minutes:map[int]float64{}}
 f:=rotationForecast{guarded:true,pregame:map[int]opportunity.Projected{},teams:map[int]rotation.Allocation{1:a},roster:map[int]int{},positions:map[int]string{}}
 for i:=1;i<=10;i++{a.Minutes[i]=24; f.roster[i]=1; f.positions[i]="G"}
 f.roster[11]=1;f.positions[11]="G"
 h:=[]data.PlayerGame{}
 for i:=1;i<=5;i++{h=append(h,data.PlayerGame{PlayerID:11,GameID:i,Date:"2026-12-01",Minutes:32,SourceFinal:true,BoxScoreComplete:true,SourceFetchedAt:"2026-12-02T04:00:00Z"})}
 lineup:=opportunity.Projected{Status:"expected",Captured:at.Format(time.RFC3339),Updated:at.Format(time.RFC3339)}
 for _,id:=range []int{1,2,3,4,11}{s:=opportunity.Starter{};s.Player.ID=id;lineup.Lineup=append(lineup.Lineup,s)}
 f.pregame[1]=lineup;f.applyConfirmedStarterReturns(h,at)
 if f.teams[1].Minutes[11]!=0{t.Fatal("expected lineup triggered return")}
 lineup.Status="confirmed";lineup.Updated=at.Add(-time.Hour).Format(time.RFC3339);f.pregame[1]=lineup;f.applyConfirmedStarterReturns(h,at)
 if f.teams[1].Minutes[11]!=0{t.Fatal("stale confirmed lineup triggered return")}
 lineup.Updated=at.Format(time.RFC3339);f.pregame[1]=lineup;f.applyConfirmedStarterReturns(h,at)
 got:=f.teams[1]
 if _,ok:=f.target(got,11);!ok{t.Fatal("confirmed return never reached projection target")}
 if _,ok:=f.target(got,5);!ok{t.Fatal("affected donor never reached projection target")}
 if got.Minutes[11]<25 || got.Minutes[5]>=24 || !strings.Contains(got.Reason,"confirmed returning starter redistribution"){t.Fatal(got)}
}
