package main
import("encoding/json";"flag";"fmt";"os";"path/filepath";"time";"propsmodel/internal/v3")
func main(){
 dir:=flag.String("data","data","frozen ledgers");out:=flag.String("out","run_evidence/v3-player-errors/report.json","output");flag.Parse()
 now:=time.Now().UTC();rows,e:=v3.PlayerErrorAudit(*dir,now);if e!=nil{panic(e)}
 r:=map[string]any{"policy":"v3-player-error-audit-v1","asOf":now.Format(time.RFC3339Nano),"scores":rows,"note":"Descriptive mean errors; no player-specific correction or betting performance claim. Player rows require five dates. Minutes errors are per-stat matched rows, not pooled unique player-games."}
 b,e:=json.MarshalIndent(r,"","  ");if e!=nil{panic(e)};if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)};if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 fmt.Printf("Player error audit: %d supported descriptive groups\n",len(rows))
}
