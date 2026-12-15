package main
import("encoding/json";"flag";"fmt";"os";"path/filepath";"time";"propsmodel/internal/v3")
func main(){
 dir:=flag.String("data","data","frozen data directory");out:=flag.String("out","run_evidence/v3-challenger-gate/report.json","readiness artifact");flag.Parse()
 r,e:=v3.ChallengerReadiness(*dir,time.Now().UTC());if e!=nil{panic(e)}
 b,e:=json.MarshalIndent(r,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)}
 if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 for _,s:=range r.Scores{fmt.Printf("%s: %d resolved / %d dates / %.1f%% coverage / review=%t\n",s.Scope,s.N,s.Days,100*s.Coverage,s.Ready)}
}
