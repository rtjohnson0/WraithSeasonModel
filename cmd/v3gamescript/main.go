package main
import("encoding/json";"flag";"fmt";"os";"path/filepath";"time";"propsmodel/internal/v3")
func main(){
 dir:=flag.String("data","data","frozen forecasts and boxes");out:=flag.String("out","run_evidence/v3-game-script/report.json","research report");flag.Parse()
 now:=time.Now().UTC();loc,e:=time.LoadLocation("America/New_York");if e!=nil{panic(e)}
 r,e:=v3.GameScriptStudy(*dir,now.In(loc).Format("2006-01-02"),now);if e!=nil{panic(e)}
 b,e:=json.MarshalIndent(r,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)}
 if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 for _,c:=range r.Coverage{fmt.Printf("%s: %d games, spread bands %v, dates %v\n",c.Revision,c.Games,c.SpreadGames,c.SpreadDates)}
 fmt.Printf("Game-script walk-forward: %d matched questions\n",r.Compared)
}
