package v3
import("path/filepath";"time";"fmt";"sort";"math";"strings";"propsmodel/internal/data")
type CandidateSelectionRow struct { Date,Revision,Method,Category string; Selected,Resolved,Hits int; Loss,MarketLoss float64 }
func CandidateSelection(dir string,at time.Time)([]CandidateSelectionRow,error){
 out:=[]CandidateSelectionRow{}
 for _,pair:=range [][3]string{{JointLogFile,JointSettledFile,"joint"},{ProductionLogFile,ProductionSettledFile,"production"}}{
 fs,e:=Read[Forecast](filepath.Join(dir,pair[0]));if e!=nil{return nil,e};gs,e:=Read[Result](filepath.Join(dir,pair[1]));if e!=nil{return nil,e}
 id:=func(f Forecast)string{return fmt.Sprintf("%s/%s/%g/%s",key(f),f.LoggedAt,f.Line,f.Side)}
 grades:=map[string]Result{};for _,g:=range gs{grades[id(g.Forecast)]=g}
 sort.SliceStable(fs,func(i,j int)bool{if fs[i].LoggedAt!=fs[j].LoggedAt{return fs[i].LoggedAt<fs[j].LoggedAt};return key(fs[i])<key(fs[j])})
 type item struct{f Forecast;p float64};groups:=map[string][]item{};seen:=map[string]bool{};first:=map[string]string{}
 for _,f:=range fs{if f.Date<ChallengerFirstDate||f.Next==nil||!Valid(f)||seen[key(f)]{continue};tip,e:=time.Parse(time.RFC3339Nano,f.Tip);if e!=nil||!tip.Before(at){continue};seen[key(f)]=true
 cat:="props";if data.Stat(f.Stat).IsCombo(){cat="combos"};k:=f.Date+"/"+cat
 if first[k]==""{first[k]=f.LoggedAt};if f.LoggedAt!=first[k]{continue}
 if f.Next.Ensemble!=nil{groups[k+"/ensemble"]=append(groups[k+"/ensemble"],item{f,f.Next.Ensemble.Over})}
 if f.Next.GameScript!=nil{groups[k+"/game-script"]=append(groups[k+"/game-script"],item{f,f.Next.GameScript.Over})}
 }
 names:=[]string{};for k:=range groups{names=append(names,k)};sort.Strings(names)
 for _,k:=range names{items:=groups[k];sort.SliceStable(items,func(i,j int)bool{return math.Abs(items[i].p-.5)>math.Abs(items[j].p-.5)});if len(items)>15{items=items[:15]};parts:=strings.Split(k,"/");s:=CandidateSelectionRow{Date:parts[0],Category:parts[1],Method:parts[2],Revision:pair[2],Selected:len(items)}
 for _,v:=range items{g,ok:=grades[id(v.f)];stamp,z:=time.Parse(time.RFC3339Nano,g.Grade.SourceFetchedAt);if !ok||z!=nil||!stamp.Before(at)||!benchmarkGrade(v.f,g.Grade)||g.Grade.Result=="PUSH"{continue};y:=0.;if g.Grade.Actual>v.f.Line{y=1};s.Resolved++;if (v.p>=.5)==(y==1){s.Hits++};s.Loss+=ensembleLoss(v.p,y);s.MarketLoss+=ensembleLoss(v.f.MarketOver,y)}
 if s.Resolved>0{s.Loss/=float64(s.Resolved);s.MarketLoss/=float64(s.Resolved)};out=append(out,s)
 }
 };return out,nil
}
