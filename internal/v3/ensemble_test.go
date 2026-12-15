package v3
import("fmt";"math";"testing";"time";"propsmodel/internal/data")
func TestEnsembleWeightsAndCutoff(t *testing.T){
 f:=fixture(t,data.Points,17.5)
 f.Next=&NextEvidence{AsOf:f.LoggedAt}
 at,_:=time.Parse(time.RFC3339Nano,f.LoggedAt)
 var rows []ensembleObservation
 for d:=1;d<=7;d++{for i:=0;i<35;i++{
  date:=fmt.Sprintf("2026-12-%02d",d);ts,_:=time.Parse(time.RFC3339,date+"T18:00:00Z")
  y:=float64(i%2);p:=.2;if y==1{p=.8}
  rows=append(rows,ensembleObservation{date,fmt.Sprintf("%s/%d",date,i),ts,ts.Add(time.Hour),[6]float64{.5,.5,p,.5,.5,.5},y})
 }}
 m:=fitEnsemble(rows,f.Stat,f.Date,at,"joint")
 if m.N!=245||m.Days!=7||m.Weights[2]<=0||m.Weights[0]<.25{t.Fatal(m)}
 sum:=0.;for _,w:=range m.Weights{if w<0||w>1{t.Fatal(w)};sum+=w};if math.Abs(sum-1)>1e-8{t.Fatal(sum)}
 bad:=rows[0];bad.Key="late";bad.Final=at.Add(time.Hour)
 if m2:=fitEnsemble(append(rows,bad),f.Stat,f.Date,at,"joint");m2.FitID!=m.FitID{t.Fatal("future outcome leakage")}
 s:=m.Forecast(f);f.Next.Ensemble=s
 if s==nil||!validEnsemble(f){t.Fatal("missing valid shadow")}
 s.Over+=.1;if validEnsemble(f){t.Fatal("tampered probability accepted")}
 m.Weights[0]=0;if m.Forecast(f)!=nil{t.Fatal("invalid weights")}
 if m:=fitEnsemble(rows[:50],f.Stat,f.Date,at,"joint");m.Forecast(f)!=nil{t.Fatal("thin sample")}
}
