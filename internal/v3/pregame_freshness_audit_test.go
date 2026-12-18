package v3
import("testing";"time")
func TestPregameFreshnessLeadBoundaries(t *testing.T){
 a,b:=leadBucket(30*time.Minute);if !a||!b{t.Fatal(a,b)}
 a,b=leadBucket(31*time.Minute);if a||!b{t.Fatal(a,b)}
 a,b=leadBucket(0);if a||b{t.Fatal(a,b)}
 rows,e:=PregameFreshnessAudit(t.TempDir(),time.Now());if e!=nil||len(rows)!=0{t.Fatal(rows,e)}
}

func TestStructuralRotationReceipts(t *testing.T){
 for _,v:=range []struct{reason string;departure,returning bool}{
  {"current roster departure redistribution",true,false},
  {"confirmed returning starter redistribution",false,true},
  {"current roster departure redistribution; confirmed returning starter redistribution",true,true},
  {"recent complete-team workload",false,false},
 }{d,r:=structuralRotationReason(v.reason);if d!=v.departure||r!=v.returning{t.Fatal(v,d,r)}}
}
