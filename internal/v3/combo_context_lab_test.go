package v3
import("testing";"time";"fmt";"math";"propsmodel/internal/combo";"propsmodel/internal/data")
func TestComboContextPriorAndEarlierOnlyFit(t *testing.T){
 at,_:=time.Parse(time.RFC3339,"2026-12-10T18:00:00Z")
 var rows []comboObservation
 for d:=1;d<=7;d++{for i:=0;i<35;i++{
  f:=fixture(t,data.PRA,30.5);f.Date=fmt.Sprintf("2026-12-%02d",d);f.GameID=d*100+i
  ts,_:=time.Parse(time.RFC3339,f.Date+"T18:00:00Z")
  x:=float64(i%9)-4
  rows=append(rows,comboObservation{F:f,At:ts,Final:ts.Add(4*time.Hour),Z:[3]float64{x,x,-x}})
 }}
 m:=fitContextCopula(rows,"2026-12-10",at)
 if m.All.N!=245||m.Dates!=7{t.Fatal(m)}
 c,ok:=shrinkCopula(combo.Default,m.All,200);if !ok||c.PR<=combo.Default.PR||c.PA>=combo.Default.PA||c.RA>=combo.Default.RA{t.Fatal(c)}
 det:=1+2*c.PR*c.PA*c.RA-c.PR*c.PR-c.PA*c.PA-c.RA*c.RA
 if det<=0{t.Fatal("invalid matrix")}
 bad:=rows[0];bad.F.GameID=99999;bad.Final=at.Add(time.Hour)
 if n:=fitContextCopula(append(rows,bad),"2026-12-10",at).All.N;n!=m.All.N{t.Fatal("future label")}
 f:=fixture(t,data.PRA,30.5)
 b:=data.PlayerGame{Minutes:30,Pts:18,Reb:6,Ast:4}
 z,ok:=comboResiduals(f.Distributions["full"],b);if !ok||math.IsNaN(z[0]){t.Fatal(z)}
}
