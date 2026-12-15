package v3
import("testing";"time")
func TestPregameFreshnessLeadBoundaries(t *testing.T){
 a,b:=leadBucket(30*time.Minute);if !a||!b{t.Fatal(a,b)}
 a,b=leadBucket(31*time.Minute);if a||!b{t.Fatal(a,b)}
 a,b=leadBucket(0);if a||b{t.Fatal(a,b)}
 rows,e:=PregameFreshnessAudit(t.TempDir(),time.Now());if e!=nil||len(rows)!=0{t.Fatal(rows,e)}
}
