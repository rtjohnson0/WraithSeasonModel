package v3
import("testing";"time")
func TestModelFreshnessEmpty(t *testing.T){r,e:=ModelFreshness(t.TempDir(),time.Now());if e!=nil||len(r)!=0{t.Fatal(r,e)}}
