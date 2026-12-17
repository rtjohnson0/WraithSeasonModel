package v3
import("testing";"time";"fmt";"math")
func TestRotationProfileSeparatesRegimes(t *testing.T){
 at,_:=time.Parse(time.RFC3339,"2026-12-17T12:00:00Z");var s []teamRotationSample
 for i:=1;i<=12;i++{d:=fmt.Sprintf("2026-12-%02d",i);ts,_:=time.Parse(time.RFC3339,d+"T23:00:00Z");m,c:=5.,175.;if i>6{m,c=20,155};s=append(s,teamRotationSample{d,ts,1,i,m,c,240-c})}
 p,ok:=rotationProfile(s,1,"2026-12-17",at);if !ok||p.CloseCoreMinutes!=175||p.WideCoreMinutes!=155||math.Abs(p.CloseBenchMinutes+ p.CloseCoreMinutes-240)>1e-8{t.Fatal(p)}
 if _,ok:=rotationProfile(s,2,"2026-12-17",at);ok{t.Fatal("unknown team")}
}
