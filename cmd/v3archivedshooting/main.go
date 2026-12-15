package main
import("encoding/json";"flag";"fmt";"os";"path/filepath";"propsmodel/internal/v3")
func main(){
 dir:=flag.String("data","","archived box directory");graded:=flag.String("graded","","archived graded report");out:=flag.String("out","run_evidence/archived-shooting/report.json","research report");flag.Parse()
 if *dir==""||*graded==""{panic("archive inputs required")}
 b,e:=os.ReadFile(*graded);if e!=nil{panic(e)}
 var source v3.FrozenGradeReport;if e=json.Unmarshal(b,&source);e!=nil{panic(e)}
 r,e:=v3.ArchivedShootingStudy(*dir,source);if e!=nil{panic(e)}
 b,e=json.MarshalIndent(r,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)}
 f,e:=os.OpenFile(*out,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{panic(e)}
 if _,e=f.Write(append(b,'\n'));e!=nil{f.Close();panic(e)};if e=f.Close();e!=nil{panic(e)}
 fmt.Printf("Archived shooting: %d eligible, %d covered\n",r.Eligible,r.Covered)
 for _,s:=range r.Scores{if s.Scope=="all"{fmt.Printf("MAE baseline %.4f / recent %.4f / volume %.4f\n",s.BaseMAE,s.RecentMAE,s.VolumeMAE)}}
}
