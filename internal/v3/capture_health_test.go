package v3

import ("os";"path/filepath";"testing";"time")

func TestCaptureHealthIndependentFromPriorLiveBoard(t *testing.T){
 dir:=t.TempDir();date:="2026-12-22";now:=time.Now().UTC()
 if err:=SaveLiveBoard(dir,date,nil,now.Add(-time.Minute));err!=nil{t.Fatal(err)}
 path:=filepath.Join(dir,LiveBoardFile);before,_:=os.ReadFile(path)
 for _,tc:=range []struct{games map[int]CaptureGame;failed bool;state string}{
  {nil,true,"failed"},{nil,false,"no-sources"},{map[int]CaptureGame{1:{3,0}},false,"no-eligible"},
  {map[int]CaptureGame{1:{3,2}},false,"partial"},{map[int]CaptureGame{1:{3,3}},false,"ready"},
 }{
  if err:=SaveCaptureHealth(dir,date,tc.games,tc.failed,now);err!=nil{t.Fatal(err)}
  h:=captureHealth(dir,date,now);if h==nil||h.State!=tc.state{t.Fatal(h,tc.state)}
  if captureHealth(dir,"2026-12-21",now)!=nil||captureHealth(dir,date,now.Add(-time.Second))!=nil{t.Fatal("stale or future receipt accepted")}
 }
 after,_:=os.ReadFile(path);if string(before)!=string(after){t.Fatal("health receipt rewrote live board")}
}
