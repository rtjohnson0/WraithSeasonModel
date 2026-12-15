package v3
import("fmt";"testing";"time";"propsmodel/internal/data";"propsmodel/internal/picklog")
func TestAbsenceRateFitUsesOnlyEarlierFinalsAndSameTeam(t *testing.T){
 var rows []absenceRateRow
 at,_:=time.Parse(time.RFC3339,"2026-12-10T18:00:00Z")
 for d:=1;d<=7;d++{for i:=0;i<20;i++{
  f:=fixture(t,data.Points,17.5);f.Date=fmt.Sprintf("2026-12-%02d",d);f.GameID=d*100+i;f.PlayerID=1
  p:=f.Distributions["full"];stamp,_:=time.Parse(time.RFC3339,f.Date+"T18:00:00Z")
  rows=append(rows,absenceRateRow{F:f,G:picklog.Settled{Actual:p.Rate[0]*30*1.2},Minutes:30,At:stamp,Final:stamp.Add(4*time.Hour),Team:1,Out:[]int{8}})
 }}
 m:=fitAbsenceRates(rows,"2026-12-10",at);if m.N!=140||m.Days!=7{t.Fatal(m.N,m.Days)}
 v,n:=m.factor(1,1,"points",[]int{8});if n!=1||v<=1||v>1.1{t.Fatal(v,n)}
 if v,n:=m.factor(2,1,"points",[]int{8});n!=0||v!=1{t.Fatal("cross-team leak")}
 bad:=rows[0];bad.F.GameID=99999;bad.Final=at.Add(time.Hour);bad.G.Actual=100
 m2:=fitAbsenceRates(append(rows,bad),"2026-12-10",at);if m2.N!=m.N{t.Fatal("future final")}
}
