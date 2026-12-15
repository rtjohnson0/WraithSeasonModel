package main
import("encoding/json";"flag";"fmt";"os";"path/filepath";"time";"propsmodel/internal/v3")
func main(){
 dir:=flag.String("data","data","frozen combo forecasts and boxes");out:=flag.String("out","run_evidence/v3-combo-context/report.json","research report");flag.Parse()
 r,e:=v3.ComboContextStudy(*dir,time.Now().UTC());if e!=nil{panic(e)}
 b,e:=json.MarshalIndent(r,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)}
 if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 fmt.Printf("Combo context study: %d covered, %d resolved compared\n",r.Covered,r.Compared)
}
