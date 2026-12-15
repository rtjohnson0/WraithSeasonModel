package minuteslab
import("fmt";"testing";"time";"math")
func TestWalkForwardRejectsSameDayAndFutureFinals(t *testing.T){
 rows:=[]Sample{}
 for d:=1;d<=12;d++{for p:=1;p<=35;p++{date:=fmt.Sprintf("2026-11-%02d",d);at,_:=time.Parse(time.RFC3339,date+"T18:00:00Z");rows=append(rows,Sample{Date:date,Key:fmt.Sprintf("%s/%d",date,p),Revision:"joint",Player:p,Team:1,Captured:at,Final:at.Add(4*time.Hour),Baseline:25,Actual:29,X:[]float64{1},Group:"other"})}}
 at,_:=time.Parse(time.RFC3339,"2026-11-08T18:00:00Z")
 m:=Fit(rows,"2026-11-08",at,"joint")
 if m.N!=245||m.Days!=7{t.Fatal(m.N,m.Days)}
 bad:=rows[0];bad.Key="future";bad.Final=at.Add(time.Hour);bad.Actual=70
 m2:=Fit(append(rows,bad),"2026-11-08",at,"joint")
 if m2.N!=m.N||math.Abs(m.Coef[0]-m2.Coef[0])>1e-10{t.Fatal("future outcome leakage")}
 r:=WalkForward(rows)
 if len(r.Predictions)!=175||r.Warmup!=245{t.Fatal(len(r.Predictions),r.Warmup)}
 for _,s:=range r.Scores{if s.CandidateMAE>=s.BaseMAE{t.Fatal(s)}}
}
