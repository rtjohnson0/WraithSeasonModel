package v3

import (
 "encoding/json"
 "os"
 "path/filepath"
 "time"
)

const CaptureHealthFile = "v3_capture_health.json"

type CaptureGame struct {
 Sources int `json:"sources"`
 Ready int `json:"ready"`
}
type CaptureHealth struct {
 Date string `json:"date"`
 At string `json:"at"`
 State string `json:"state"`
 Sources int `json:"sources"`
 Ready int `json:"ready"`
 Games map[int]CaptureGame `json:"games"`
}

// A run receipt is separate from immutable forecasts and the last successful
// live capture. A failed attempt must not rewrite either of those records.
func SaveCaptureHealth(dir, date string, games map[int]CaptureGame, failed bool, at time.Time) error {
 h:=CaptureHealth{Date:date,At:at.UTC().Format(time.RFC3339Nano),Games:games,State:"ready"}
 for _,g:=range games{h.Sources+=g.Sources;h.Ready+=g.Ready}
 switch {
 case failed:h.State="failed"
 case h.Sources==0:h.State="no-sources"
 case h.Ready==0:h.State="no-eligible"
 case h.Ready<h.Sources:h.State="partial"
 }
 raw,err:=json.Marshal(h);if err!=nil{return err}
 file,err:=os.CreateTemp(dir,".v3-health-");if err!=nil{return err};defer os.Remove(file.Name())
 if _,err=file.Write(raw);err!=nil{file.Close();return err}
 if err=file.Close();err!=nil{return err}
 return os.Rename(file.Name(),filepath.Join(dir,CaptureHealthFile))
}
func captureHealth(dir,date string,now time.Time)*CaptureHealth {
 raw,err:=os.ReadFile(filepath.Join(dir,CaptureHealthFile));if err!=nil{return nil}
 var h CaptureHealth
 if json.Unmarshal(raw,&h)!=nil||h.Date!=date{return nil}
 at,err:=time.Parse(time.RFC3339Nano,h.At);if err!=nil||at.After(now){return nil}
 sources,ready:=0,0
 for id,g:=range h.Games{if id<=0||g.Sources<0||g.Ready<0||g.Ready>g.Sources{return nil};sources+=g.Sources;ready+=g.Ready}
 if sources!=h.Sources||ready!=h.Ready{return nil}
 switch h.State{case "failed":case "no-sources":if sources!=0{return nil};case "no-eligible":if sources==0||ready!=0{return nil};case "partial":if ready<=0||ready>=sources{return nil};case "ready":if ready<=0||ready!=sources{return nil};default:return nil}
 return &h
}
