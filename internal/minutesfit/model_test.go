package minutesfit
import("testing";"time";"fmt";"math")
func TestFrozenReceiptAndCutoff(t *testing.T){
 var rows []Sample
 for d:=1;d<=7;d++{for p:=1;p<=35;p++{date:=fmt.Sprintf("2026-12-%02d",d);at,_:=time.Parse(time.RFC3339,date+"T18:00:00Z");rows=append(rows,Sample{Date:date,Key:fmt.Sprintf("%s/%d",date,p),Revision:"joint",Player:p,Team:1,Captured:at,Final:at.Add(4*time.Hour),Baseline:25,Actual:29,X:[]float64{1},Out:[]int{99}})}}
 at,_:=time.Parse(time.RFC3339,"2026-12-08T18:00:00Z")
 m:=Fit(rows,"2026-12-08",at,"joint")
 s:=Sample{Date:"2026-12-08",Revision:"joint",Player:1,Team:1,Captured:at,Baseline:25,X:[]float64{1},Out:[]int{99}}
 r,ok:=m.Receipt(s);if !ok{t.Fatal("missing model")}
 p,ok:=r.Predict(s);q,ok2:=m.Predict(s);if !ok||!ok2||math.Abs(p-q)>1e-10||p<=25||p>29{t.Fatal(p,q)}
 r.AsOf=at.Add(time.Second).Format(time.RFC3339Nano);if _,ok:=r.Predict(s);ok{t.Fatal("future fit")}
 r,_=m.Receipt(s);r.Pairs[0].ID=98;if _,ok:=r.Predict(s);ok{t.Fatal("mismatched absence")}
}
