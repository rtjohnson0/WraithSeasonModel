package v3
import("testing";"time")
func TestPlayerErrorEmptyAndBands(t *testing.T){
 r,e:=PlayerErrorAudit(t.TempDir(),time.Now());if e!=nil||len(r)!=0{t.Fatal(r,e)}
 for _,v:=range []struct{m float64;w string}{{19.9,"under20"},{20,"20-26"},{26,"26-32"},{32,"32+"}}{if playerBand(v.m)!=v.w{t.Fatal(v)}}
}
