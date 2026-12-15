// v3replay freezes component forecasts and grades them in separate invocations.
package main
import(
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "flag"
 "fmt"
 "os"
 "time"
 "propsmodel/internal/v3"
)
func main(){
 mode:=flag.String("mode","","freeze or grade")
 dir:=flag.String("data","data","isolated archived data directory")
 from:=flag.String("from","","first historical date")
 through:=flag.String("through","","last historical date")
 cal:=flag.String("calibration","","calibration from a separately dated pre-window artifact")
 calAt:=flag.String("calibration-at","","artifact creation time (RFC3339)")
 frozen:=flag.String("frozen","","frozen prediction JSON path")
 sha:=flag.String("sha256","","expected prediction digest for grading")
 out:=flag.String("out","","new output file (never overwrite)")
 flag.Parse()
 if *out==""{fail(fmt.Errorf("-out is required"))}
 var result any
 switch *mode{
 case "freeze":
  at,e:=time.Parse(time.RFC3339Nano,*calAt);if e!=nil{fail(e)}
  r,e:=v3.FreezeHistoricalComponents(*dir,*from,*through,*cal,at);if e!=nil{fail(e)};result=r
 case "grade":
  b,e:=os.ReadFile(*frozen);if e!=nil{fail(e)}
  r,e:=v3.GradeHistoricalComponents(*dir,b,*sha);if e!=nil{fail(e)};result=r
 default:fail(fmt.Errorf("choose -mode freeze or -mode grade"))
 }
 b,e:=json.MarshalIndent(result,"","  ");if e!=nil{fail(e)}
 f,e:=os.OpenFile(*out,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{fail(e)}
 if _,e=f.Write(b);e!=nil{f.Close();fail(e)};if e=f.Close();e!=nil{fail(e)}
 h:=sha256.Sum256(b);fmt.Printf("Wrote %s; SHA256 %s\n",*out,hex.EncodeToString(h[:]))
}
func fail(e error){fmt.Fprintln(os.Stderr,e);os.Exit(1)}
