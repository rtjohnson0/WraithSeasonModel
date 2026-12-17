package v3
import("testing";"time";"os";"path/filepath")
func TestScopedLiveRefreshRejectsInvalidScope(t *testing.T){
 d:=t.TempDir();at:=time.Now();if e:=SaveLiveBoard(d,"2026-12-17",nil,at);e!=nil{t.Fatal(e)}
 p:=filepath.Join(d,LiveBoardFile);before,_:=os.ReadFile(p)
 if MergeLiveGames(d,"2026-12-17",[]int{1,1},nil,at)==nil{t.Fatal("duplicate scope")}
 after,_:=os.ReadFile(p);if string(before)!=string(after){t.Fatal("failed update changed board")}
 if e:=MergeLiveGames(d,"2026-12-17",[]int{1},nil,at);e!=nil{t.Fatal(e)}
}
