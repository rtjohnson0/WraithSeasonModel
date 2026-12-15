package main
import("testing";"propsmodel/internal/picklog")
func TestFirstCaptureCannotSelectLaterOutcome(t *testing.T){
 a:=row{Question:picklog.Entry{Date:"2026-12-15",GameID:1,PlayerID:2,Stat:"points"},CapturedAt:"2026-12-15T23:00:00Z",AdaptiveMean:20}
 b:=a;b.CapturedAt="2026-12-15T23:05:00Z";b.AdaptiveMean=22
 r,n,e:=first([]row{b,a});if e!=nil||n!=1||len(r)!=1||r[0].AdaptiveMean!=20{t.Fatal(r,n,e)}
 b.CapturedAt=a.CapturedAt;if _,_,e:=first([]row{a,b});e==nil{t.Fatal("conflict accepted")}
}
