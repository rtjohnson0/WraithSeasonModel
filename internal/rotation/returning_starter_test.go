package rotation

import (
 "math"
 "propsmodel/internal/data"
 "testing"
 "time"
)

func TestConfirmedReturningStarterReclaimsBenchMinutes(t *testing.T){
 a:=Allocation{Valid:true,Team:1,Date:"2026-11-11",Minutes:map[int]float64{}}
 roster:=map[int]int{}
 positions:=map[int]string{}
 for id:=1;id<=10;id++{a.Minutes[id]=24;roster[id]=1;positions[id]="G"}
 roster[11]=1;positions[11]="G"
 h:=[]data.PlayerGame{}
 for i:=1;i<=5;i++{h=append(h,data.PlayerGame{SourceFinal:true,BoxScoreComplete:true,PlayerID:11,GameID:i,Date:"2026-11-01",Minutes:32})}
 got:=RestoreConfirmedStarters(a,[]int{1,2,3,4,11},h,roster,positions)
 if got.Minutes[11]<25||got.Minutes[1]!=24||got.Minutes[5]>=24||a.Minutes[11]!=0{t.Fatal(got)}
 if _,ok:=SupportedTarget(got,11);!ok{t.Fatal("return target rejected")}
 if _,ok:=SupportedTarget(got,5);!ok{t.Fatal("donor target rejected")}
 if _,ok:=SupportedTarget(got,1);ok{t.Fatal("unaffected starter authorized")}
 at,_:=time.Parse(time.RFC3339,"2026-11-11T12:00:00Z")
 if RestoreConfirmedStarters(a,[]int{1,2,3,4,11},h,roster,positions,at).Minutes[11]!=0{t.Fatal("unverified availability leaked")}
 sum:=0.;for _,m:=range got.Minutes{sum+=m};if math.Abs(sum-240)>1e-7{t.Fatal(sum)}
 h[0].Date="2026-11-11"
 if RestoreConfirmedStarters(a,[]int{1,2,3,4,11},h,roster,positions).Minutes[11]!=0{t.Fatal("same-day outcome leaked")}
}
