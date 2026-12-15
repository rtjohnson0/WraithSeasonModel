package v3
import("testing";"time";"fmt";"propsmodel/internal/data";"propsmodel/internal/minutesfit")
func TestLearnedMinutesShadowRepricesWithoutChangingPublishedForecast(t *testing.T){
 f:=fixture(t,data.Points,17.5)
 at,_:=time.Parse(time.RFC3339Nano,f.LoggedAt)
 f.Next=&NextEvidence{Policy:NextPolicy,AsOf:f.LoggedAt,Calibration:PropCalibration{Stat:f.Stat}}
 f.Next.RawOver,_=forecastRaw(f,f.Distributions["full"])
 var train []minutesfit.Sample
 for d:=1;d<=7;d++{for p:=1;p<=35;p++{
  s,ok:=MinutesFeatures(f,"joint");if !ok{t.Fatal("features")}
  s.Date=fmt.Sprintf("2026-11-%02d",d);s.Key=fmt.Sprintf("%s/%d",s.Date,p);s.Player=p
  s.Captured,_=time.Parse(time.RFC3339,s.Date+"T18:00:00Z");s.Final=s.Captured.Add(4*time.Hour);s.Actual=s.Baseline+3
  train=append(train,s)
 }}
 m:=minutesfit.Fit(train,f.Date,at,"joint")
 prior:=f.ProjMin
 f.Next.LearnedMinutes=learnedMinutesShadow(f,m)
 if f.Next.LearnedMinutes==nil||f.Next.LearnedMinutes.Target<=prior||!validLearnedMinutes(f){t.Fatal(f.Next.LearnedMinutes)}
 if f.ProjMin!=prior{t.Fatal("published minutes changed")}
 f.Next.LearnedMinutes.Over=.01
 if validLearnedMinutes(f){t.Fatal("tampered probability accepted")}
}
