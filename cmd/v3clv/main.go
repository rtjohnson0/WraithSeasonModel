package main
import(
 "encoding/json"
 "flag"
 "fmt"
 "os"
 "path/filepath"
 "propsmodel/internal/v3"
 "time"
)
func main(){
 dir:=flag.String("data","data","model input directory")
 out:=flag.String("out","run_evidence/v3-closing-audit.json","aggregate research artifact")
 flag.Parse()
 rows,e:=v3.ClosingAudit(*dir,time.Now().UTC());if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 report:=struct{Schema int `json:"schema"`;Metric string `json:"metric"`;Rows []v3.ClosingCoverage `json:"rows"`}{1,"same-handicap near-tip implied break-even change, not actual closing odds",rows}
 b,e:=json.MarshalIndent(report,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)}
 if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 fmt.Printf("V3 closing audit: %d separate aggregate scopes\n",len(rows))
}
