package halfcontext
import("testing";"encoding/json";"fmt";"time")
func TestQuarterIdentityAndFullTeamCoverage(t *testing.T){
 var g Game;json.Unmarshal([]byte(`{"id":1,"date":"2026-12-14","status":"Final","home_team":{"id":2},"visitor_team":{"id":3}}`),&g)
 var q [4][]json.RawMessage
 for i:=range q{for j:=1;j<=10;j++{team:=2;if j>5{team=3};q[i]=append(q[i],json.RawMessage(fmt.Sprintf(`{"period":%d,"game":{"id":1},"player":{"id":%d},"team":{"id":%d},"min":"12:00","pts":2,"reb":1,"ast":0,"fg3m":0}`,i+1,j,team)))}}
 at:=time.Date(2026,12,15,1,0,0,0,time.UTC);r,ok:=Build(g,at,q);if !ok||len(r.Players)!=10||r.Players[0].FirstMinutes!=24||r.Players[0].Second[0]!=4{t.Fatal(r,ok)}
 q[0]=q[0][:9];if _,ok:=Build(g,at,q);ok{t.Fatal("partial quarter accepted")}
}
