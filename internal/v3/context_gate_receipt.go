package v3

import (
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "time"
)

// ContextGateReceipt describes whether fixed candidates cleared the earlier
// evidence gates, not whether every forecast received an adjustment.
type ContextGateReceipt struct {
 Date string `json:"date"`
 AsOf string `json:"asOf"`
 Revision string `json:"revision"`
 Competitive CompetitiveMinutes `json:"competitive"`
 HeadToHead map[string]HeadToHeadGate `json:"headToHead"`
}
func writeContextGateReceipt(dir,date string,at time.Time,revision string,c CompetitiveMinutes,h map[string]HeadToHeadGate)error{
 receipt:=ContextGateReceipt{date,at.UTC().Format(time.RFC3339Nano),revision,c,h}
 b,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return err}
 folder:=filepath.Join(dir,"..","run_evidence","context-gates")
 if err=os.MkdirAll(folder,0755);err!=nil{return err}
 f,err:=os.CreateTemp(folder,".receipt-*");if err!=nil{return err};defer os.Remove(f.Name())
 if _,err=f.Write(append(b,'\n'));err!=nil{f.Close();return err}
 if err=f.Close();err!=nil{return err}
 if err=os.Rename(f.Name(),filepath.Join(folder,"report.json"));err!=nil{return err}
 fmt.Printf("Context gates: competitive active=%t n=%d dates=%d; head-to-head=%v\n",c.Active,c.N,c.Days,h)
 return nil
}
