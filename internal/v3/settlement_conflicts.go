package v3
import("path/filepath";"time";"fmt")
type SettlementConflictsReport struct { Questions int; DuplicateGrades int; ConflictingGrades int; UnmatchedGrades int }
func SettlementConflicts(dir string,at time.Time)(SettlementConflictsReport,error){
 var out SettlementConflictsReport
 for _,pair:=range [][2]string{{JointLogFile,JointSettledFile},{ProductionLogFile,ProductionSettledFile}}{
  fs,e:=Read[Forecast](filepath.Join(dir,pair[0]));if e!=nil{return out,e};gs,e:=Read[Result](filepath.Join(dir,pair[1]));if e!=nil{return out,e}
  id:=func(f Forecast)string{return fmt.Sprintf("%s/%s/%g/%s/%s/%d",key(f),f.LoggedAt,f.Line,f.Side,f.Book,f.Odds)}
  by:=map[string]Forecast{};for _,f:=range fs{if Valid(f){by[id(f)]=f}}
  out.Questions+=len(by);seen:=map[string]Result{};conflict:=map[string]bool{}
  for _,g:=range gs{k:=id(g.Forecast);f,ok:=by[k];stamp,z:=time.Parse(time.RFC3339Nano,g.Grade.SourceFetchedAt);if z!=nil||!stamp.Before(at){continue};if !ok||!benchmarkGrade(f,g.Grade){out.UnmatchedGrades++;continue};if old,ok:=seen[k];ok{out.DuplicateGrades++;if old.Grade.Actual!=g.Grade.Actual||old.Grade.Result!=g.Grade.Result{conflict[k]=true}}else{seen[k]=g}}
  out.ConflictingGrades+=len(conflict)
 }
 return out,nil
}
