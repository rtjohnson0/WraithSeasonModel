package v3
import("path/filepath";"time";"sort";"propsmodel/internal/data")
type ModelFreshnessRow struct { Date,Revision string; Questions,Models,EnsembleFits int; OldestFitAgeDays int; MissingEnsemble int }
func ModelFreshness(dir string,at time.Time)([]ModelFreshnessRow,error){
 out:=[]ModelFreshnessRow{}
 for _,pair:=range [][2]string{{JointLogFile,"joint"},{ProductionLogFile,"production"}}{
 fs,e:=Read[Forecast](filepath.Join(dir,pair[0]));if e!=nil{return nil,e}
 type group struct{r ModelFreshnessRow;models,fits map[string]bool};groups:=map[string]*group{};seen:=map[string]bool{}
 sort.SliceStable(fs,func(i,j int)bool{return fs[i].LoggedAt<fs[j].LoggedAt})
 for _,f:=range fs{stamp,z:=time.Parse(time.RFC3339Nano,f.LoggedAt);if z!=nil||stamp.After(at)||!Valid(f)||seen[key(f)]{continue};seen[key(f)]=true
 g:=groups[f.Date];if g==nil{g=&group{r:ModelFreshnessRow{Date:f.Date,Revision:pair[1]},models:map[string]bool{},fits:map[string]bool{}};groups[f.Date]=g};g.r.Questions++;g.models[f.ModelID]=true
 if f.Next==nil||f.Next.Ensemble==nil{g.r.MissingEnsemble++;continue};fit:=f.Next.Ensemble.Fit;g.fits[fit.FitID]=true;age:=data.DayNumber(f.Date)-data.DayNumber(fit.Through);if age>g.r.OldestFitAgeDays{g.r.OldestFitAgeDays=age}
 }
 dates:=[]string{};for d:=range groups{dates=append(dates,d)};sort.Strings(dates);for _,d:=range dates{g:=groups[d];g.r.Models=len(g.models);g.r.EnsembleFits=len(g.fits);out=append(out,g.r)}
 };return out,nil
}
