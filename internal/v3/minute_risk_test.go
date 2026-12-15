package v3
import("testing";"math";"fmt";"propsmodel/internal/data")
func TestMinuteRiskQuantilesAndSupport(t *testing.T){
 f:=fixture(t,data.Points,17.5)
 f.Next=&NextEvidence{AsOf:f.LoggedAt}
 m:=MinuteRiskModel{Before:f.Date,AsOf:f.LoggedAt,Groups:map[string][]riskResidual{}}
 for i:=0;i<210;i++{m.Groups["all"]=append(m.Groups["all"],riskResidual{fmt.Sprintf("2026-12-%02d",1+i%7),float64(i%11-5)})}
 f.Next.MinuteRisk=m.Forecast(f)
 if f.Next.MinuteRisk==nil||!validMinuteRisk(f){t.Fatal("valid distribution missing")}
 bad:=*f.Next.MinuteRisk;bad.Nodes[1]=99;f.Next.MinuteRisk=&bad;if validMinuteRisk(f){t.Fatal("tampered distribution accepted")}
 m.Groups["all"]=m.Groups["all"][:20];if m.Forecast(f)!=nil{t.Fatal("thin history accepted")}
}
func TestMinuteCRPS(t *testing.T){
 a:=[]weightedMinute{{10,1}}
 if math.Abs(minuteCRPS(a,14)-4)>1e-8{t.Fatal("point mass CRPS")}
 b:=[]weightedMinute{{10,.5},{20,.5}}
 if math.Abs(minuteCRPS(b,15)-2.5)>1e-8{t.Fatal("mixture CRPS")}
}
