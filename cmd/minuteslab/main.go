package main
import("encoding/json";"flag";"fmt";"os";"path/filepath";"propsmodel/internal/minuteslab")
func main(){
 dir:=flag.String("data","data","frozen input directory");out:=flag.String("out","run_evidence/minuteslab/report.json","read-only research artifact");flag.Parse()
 rows,e:=minuteslab.Load(*dir);if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
 r:=minuteslab.WalkForward(rows);b,e:=json.MarshalIndent(r,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)}
 if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 fmt.Printf("Minutes laboratory: %d verified player-games, %d warmup, %d walk-forward evaluations\n",r.Samples,r.Warmup,len(r.Predictions))
}
