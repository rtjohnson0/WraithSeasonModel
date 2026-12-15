package v3
import("testing";"time";"fmt";"propsmodel/internal/data";"propsmodel/internal/opportunity";"propsmodel/internal/picklog")
func TestDefenseStyleRequiresFrozenCoverage(t *testing.T){
 f:=fixture(t,data.Points,17.5)
 f.Next=&NextEvidence{OpponentStyles:[]opportunity.Metric{{Label:"Projected opponent FG allowed inside 6 ft",Value:60,Unit:"%",Games:12}},Styles:[]opportunity.Metric{{Label:"Drives per covered game",Value:10,Unit:"/game",Games:5},{Label:"Touches per minute",Value:2,Unit:"/min",Games:5}}}
 x,ok:=defenseFeatures(f);if !ok||len(x)!=8{t.Fatal(x,ok)}
 f.Next.OpponentStyles=nil;if _,ok:=defenseFeatures(f);ok{t.Fatal("missing defense accepted")}
}
func TestDefenseStyleChronologicalSupport(t *testing.T){
 var rows []defenseSample
 at,_:=time.Parse(time.RFC3339,"2026-12-10T18:00:00Z")
 for d:=1;d<=7;d++{for i:=0;i<25;i++{
  f:=fixture(t,data.Points,17.5);f.Date=fmt.Sprintf("2026-12-%02d",d);f.GameID=d*100+i
  ts,_:=time.Parse(time.RFC3339,f.Date+"T18:00:00Z")
  rows=append(rows,defenseSample{F:f,G:picklog.Settled{Actual:18},At:ts,Final:ts.Add(4*time.Hour),ActualMinutes:30,X:[]float64{0,0,0,.6,float64(i),2,.6*float64(i),1.2}})
 }}
 m:=fitDefense(rows,"2026-12-10",at,string(data.Points));if m.N!=175||m.Days!=7||m.Style==nil||m.Control==nil{t.Fatal(m)}
 b:=rows[0];b.F.GameID=9999;b.Final=at.Add(time.Hour)
 if n:=fitDefense(append(rows,b),"2026-12-10",at,string(data.Points)).N;n!=m.N{t.Fatal("future label leakage",n)}
}
