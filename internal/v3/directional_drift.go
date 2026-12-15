package v3
import("path/filepath";"time";"fmt";"sort";"propsmodel/internal/data")
type DirectionalDriftRow struct { Revision,Stat,Side string; WindowDays,N,Dates int; MeanConfidence,HitRate,Gap,LogLoss,MarketLoss float64 }
func DirectionalDrift(dir string,at time.Time)([]DirectionalDriftRow,error){
 out:=[]DirectionalDriftRow{};today:=data.DayNumber(at.UTC().Format("2006-01-02"))
 for _,pair:=range [][3]string{{JointLogFile,JointSettledFile,"joint"},{ProductionLogFile,ProductionSettledFile,"production"}}{
 fs,e:=Read[Forecast](filepath.Join(dir,pair[0]));if e!=nil{return nil,e};gs,e:=Read[Result](filepath.Join(dir,pair[1]));if e!=nil{return nil,e}
 id:=func(f Forecast)string{return fmt.Sprintf("%s/%s/%g/%s",key(f),f.LoggedAt,f.Line,f.Side)};grades:=map[string]Result{};for _,g:=range gs{grades[id(g.Forecast)]=g}
 sort.SliceStable(fs,func(i,j int)bool{return fs[i].LoggedAt<fs[j].LoggedAt});seen:=map[string]bool{}
 type group struct{r DirectionalDriftRow;days map[string]bool};groups:=map[string]*group{}
 for _,f:=range fs{age:=today-data.DayNumber(f.Date);if age<0||age>=30||!Valid(f)||seen[key(f)]{continue};seen[key(f)]=true;g,ok:=grades[id(f)];stamp,z:=time.Parse(time.RFC3339Nano,g.Grade.SourceFetchedAt);if !ok||z!=nil||!stamp.Before(at)||!benchmarkGrade(f,g.Grade)||g.Grade.Result=="PUSH"{continue}
 p,q:=f.Prob,f.MarketOver;if f.Side=="UNDER"{q=1-q};y:=0.;if g.Grade.Result=="WIN"{y=1}
 for _,w:=range []int{7,14,30}{if age>=w{continue};k:=fmt.Sprintf("%s/%s/%d",f.Stat,f.Side,w);s:=groups[k];if s==nil{s=&group{r:DirectionalDriftRow{Revision:pair[2],Stat:f.Stat,Side:f.Side,WindowDays:w},days:map[string]bool{}};groups[k]=s};s.r.N++;s.days[f.Date]=true;s.r.MeanConfidence+=p;s.r.HitRate+=y;s.r.LogLoss+=ensembleLoss(p,y);s.r.MarketLoss+=ensembleLoss(q,y)}
 }
 names:=[]string{};for k:=range groups{names=append(names,k)};sort.Strings(names);for _,k:=range names{s:=groups[k];n:=float64(s.r.N);s.r.Dates=len(s.days);s.r.MeanConfidence/=n;s.r.HitRate/=n;s.r.Gap=s.r.HitRate-s.r.MeanConfidence;s.r.LogLoss/=n;s.r.MarketLoss/=n;out=append(out,s.r)}
 };return out,nil
}
