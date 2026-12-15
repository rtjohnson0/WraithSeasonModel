package v3
import("testing";"time")
func TestDirectionalDriftEmpty(t *testing.T){r,e:=DirectionalDrift(t.TempDir(),time.Now());if e!=nil||len(r)!=0{t.Fatal(r,e)}}
