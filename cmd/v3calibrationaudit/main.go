package main
import("encoding/json";"flag";"fmt";"os";"path/filepath";"time";"propsmodel/internal/v3")
func main(){
 dir:=flag.String("data","data","frozen data");out:=flag.String("out","run_evidence/v3-calibration-audit/report.json","research report");flag.Parse()
 at:=time.Now().UTC();r,e:=v3.CalibrationAudit(*dir,at.Format("2006-01-02"),at);if e!=nil{panic(e)}
 b,e:=json.MarshalIndent(r,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)};if e=os.WriteFile(*out,b,0644);e!=nil{panic(e)}
 fmt.Println("Calibration audit: positive chosen-side gap = underconfidence; negative = overconfidence.")
}
