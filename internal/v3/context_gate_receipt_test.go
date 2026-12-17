package v3
import("testing";"time";"path/filepath";"os";"encoding/json")
func TestContextGateReceiptReportsInactive(t *testing.T){
 dir:=filepath.Join(t.TempDir(),"data");if err:=os.Mkdir(dir,0755);err!=nil{t.Fatal(err)}
 at,_:=time.Parse(time.RFC3339,"2026-12-17T12:00:00Z")
 if err:=writeContextGateReceipt(dir,"2026-12-17",at,"production",CompetitiveMinutes{N:12},map[string]HeadToHeadGate{"points":{N:5}});err!=nil{t.Fatal(err)}
 raw,err:=os.ReadFile(filepath.Join(dir,"..","run_evidence","context-gates","report.json"));if err!=nil{t.Fatal(err)}
 var r ContextGateReceipt;if err=json.Unmarshal(raw,&r);err!=nil||r.Competitive.Active||r.HeadToHead["points"].Active||r.Date!="2026-12-17"{t.Fatal(r,err)}
}
