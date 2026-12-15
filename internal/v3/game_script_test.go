package v3
import("testing";"math";"time";"fmt";"propsmodel/internal/data")
func TestGameScriptMixtureAndIntegrity(t *testing.T){
 f:=fixture(t,data.Points,18)
 f.Next=&NextEvidence{AsOf:f.LoggedAt}
 f.Context.Features[6]=1;f.Context.Features[5]=.2
 m:=ScriptFit{Before:f.Date,Through:"2026-12-09",AsOf:f.LoggedAt,Revision:"joint"}
 w:=&m.Weights[0];w.Days=map[string]bool{}
 for i:=0;i<7;i++{w.Days[fmt.Sprintf("2026-12-%02d",i+1)]=true}
 for i:=0;i<6;i++{
  w.Count[i]=10
  a:=&m.Minutes[scriptWorkload(f.ProjMin)];b:=&m.Rates[scriptWorkload(f.ProjMin)][0]
  for j:=0;j<20;j++{v:=2.;if i>=4{v=-4};a.All=a.All.add(v);a.By[i]=a.By[i].add(v);b.All=b.All.add(.1);b.By[i]=b.By[i].add(.1)}
 }
 f.Next.GameScript=m.Forecast(f);s:=f.Next.GameScript
 if s==nil||!validGameScript(f){t.Fatal("valid scenario missing")}
 total:=0.;for _,n:=range s.Nodes{total+=n.Weight}
 if math.Abs(total-1)>1e-8||s.Nodes[0].Minutes<=s.Nodes[4].Minutes||s.Over<=0||s.Over>=1{t.Fatal(s)}
 if f.ProjMin!=30{t.Fatal("published projection changed")}
 s.Nodes[0].Weight+=.1;if validGameScript(f){t.Fatal("tampered weight")}
 s=m.Forecast(f);f.Next.GameScript=s;s.AsOf=time.Now().Add(1000*time.Hour).UTC().Format(time.RFC3339Nano);if validGameScript(f){t.Fatal("future fit")}
 m.Weights[0].Days=map[string]bool{};if m.Forecast(f)!=nil{t.Fatal("thin coverage accepted")}
}
func TestGameScriptNeutralResidualsReproduceOriginalAtIntegerLine(t *testing.T){
 f:=fixture(t,data.Points,18)
 f.Next=&NextEvidence{}
 e:=ScriptEvidence{Games:60,Dates:7}
 for i:=0;i<6;i++{e.Counts[i]=10;e.MinuteBy[i]=ScriptMoment{N:20};e.RateBy[i]=ScriptMoment{N:20}}
 e.MinuteAll=ScriptMoment{N:120};e.RateAll=ScriptMoment{N:120}
 if !calculateScript(f,&e)||math.Abs(e.Over-f.Variants["full"])>1e-8||math.Abs(e.ControlOver-e.Over)>1e-8{t.Fatal(e)}
}
