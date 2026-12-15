package main
import("encoding/json";"flag";"fmt";"os";"path/filepath";"time";"propsmodel/internal/v3")
func main(){
 dir:=flag.String("data","data","frozen ledgers");out:=flag.String("out","run_evidence/v3-pregame-freshness/report.json","report");flag.Parse()
 now:=time.Now().UTC();rows,e:=v3.PregameFreshnessAudit(*dir,now);if e!=nil{panic(e)}
 doc:=map[string]any{"policy":"v3-pregame-freshness-v1","asOf":now.Format(time.RFC3339Nano),"slates":rows,"note":"First valid frozen questions with elapsed tip only; not latest board refresh. Lineup coverage means the player is in an explicitly saved fresh starting lineup. Missing coverage can include bench players."}
 b,e:=json.MarshalIndent(doc,"","  ");if e!=nil{panic(e)};if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)};if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 fmt.Printf("Pregame freshness: %d slate/category cohorts\n",len(rows))
}
