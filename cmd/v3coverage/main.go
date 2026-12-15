package main
import("encoding/json";"flag";"fmt";"os";"path/filepath";"time";"propsmodel/internal/v3")
func main(){
 dir:=flag.String("data","data","frozen ledgers");out:=flag.String("out","run_evidence/v3-research-coverage/report.json","coverage report");flag.Parse()
 r,e:=v3.ResearchCoverageAudit(*dir,time.Now().UTC());if e!=nil{panic(e)}
 b,e:=json.MarshalIndent(r,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)}
 if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 for _,s:=range r.Slates{fmt.Printf("%s %s %s: %d questions, %d resolved, %d pending, candidate coverage %v, duplicate ranks %d, missing ranks %d\n",s.Date,s.Revision,s.Category,s.Questions,s.Resolved,s.Pending,s.Candidates,s.DuplicateRanks,s.MissingRanks)}
}
