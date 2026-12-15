package main
import("encoding/json";"flag";"os";"path/filepath";"time";"propsmodel/internal/v3")
func main(){dir:=flag.String("data","data","frozen data");out:=flag.String("out","run_evidence/settlement-conflicts/report.json","report");flag.Parse();r,e:=v3.SettlementConflicts(*dir,time.Now().UTC());if e!=nil{panic(e)};b,e:=json.MarshalIndent(r,"","  ");if e!=nil{panic(e)};if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)};if e=os.WriteFile(*out,b,0644);e!=nil{panic(e)}}
