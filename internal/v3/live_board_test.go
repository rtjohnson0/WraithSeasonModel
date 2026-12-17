package v3
import("testing";"time";"os";"path/filepath")
func TestEmptyLiveSlateDoesNotRewriteHistory(t *testing.T){
 dir:=t.TempDir();p:=filepath.Join(dir,ProductionLogFile);if e:=os.WriteFile(p,[]byte("original"),0600);e!=nil{t.Fatal(e)}
 at:=time.Date(2026,12,17,12,0,0,0,time.UTC)
 if e:=SaveLiveBoard(dir,"2026-12-17",nil,at);e!=nil{t.Fatal(e)}
 a,b,_,ok:=livePublicRows(dir,"2026-12-17",at);if !ok||a==nil||b==nil||len(a)+len(b)!=0{t.Fatal("empty slate not recognized")}
 raw,_:=os.ReadFile(p);if string(raw)!="original"{t.Fatal("ledger changed")}
 if _,_,_,ok:=livePublicRows(dir,"2026-12-18",at);ok{t.Fatal("old slate reused")}
}
