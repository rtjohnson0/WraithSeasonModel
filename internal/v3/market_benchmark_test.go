package v3
import(
 "testing"
 "math"
 "propsmodel/internal/data"
 "propsmodel/internal/picklog"
)
func TestMarketBenchmarkUsesOriginalPriceAndExcludesReview(t *testing.T){
 f:=fixture(t,data.Points,17.5)
 dir:=t.TempDir()
 if _,e:=Append(dir,[]Forecast{f});e!=nil{t.Fatal(e)}
 final(t,dir,false)
 if e:=Grade(dir);e!=nil{t.Fatal(e)}
 r,e:=ReportFor(dir,"2026-12-11")
 if e!=nil{t.Fatal(e)}
 if len(r.MarketBenchmark)==0{t.Fatal("missing benchmark")}
 for _,s:=range r.MarketBenchmark{
  if s.N!=1||s.Wins!=1||math.Abs(s.PaperUnits-picklog.Payout(f.Odds))>1e-8{t.Fatal(s)}
 }
 g:=picklog.Settled{Entry:f.Entry,Result:"WIN"}
 s:=marketBenchmark([]Forecast{f,f},map[string]picklog.Settled{key(f):g},"2026-12-11")
 for _,x:=range s{if x.N!=0||x.Pending!=1||x.PaperUnits!=0{t.Fatal(x)}}
}
