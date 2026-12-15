// Package minuteslab is a read-only walk-forward minutes experiment.
// It deliberately never installs weights or changes the live V3 board.
package minuteslab

import (
 "fmt"
 "math"
 "path/filepath"
 "sort"
 "strings"
 "time"
 "propsmodel/internal/linalg"
 "propsmodel/internal/picklog"
 "propsmodel/internal/v3"
)

const Policy = "minutes-residual-walkforward-v1"
const minTrain=200
const minDays=7
const ridge=120.
const window=90*24*time.Hour

type Sample struct {
 Date, Key, Revision string
 Player, Team int
 Captured, Final time.Time
 Baseline, Actual float64
 X []float64
 Out []int
 Group string
}

func finite(x float64)bool{return !math.IsNaN(x)&&!math.IsInf(x,0)}
func clamp(x,a,b float64)float64{return math.Max(a,math.Min(b,x))}
func extract(f v3.Forecast,g picklog.Settled,m *float64,rev string)(Sample,bool){
 var s Sample
 at,e:=time.Parse(time.RFC3339Nano,f.LoggedAt);tip,t:=time.Parse(time.RFC3339Nano,f.Tip);final,z:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
 if e!=nil||t!=nil||z!=nil||!at.Before(tip)||final.Before(tip)||!v3.Valid(f)||!g.Verified()||g.GameID!=f.GameID||g.PlayerID!=f.PlayerID||g.Stat!=f.Stat||g.Line!=f.Line||g.Side!=f.Side||g.Odds!=f.Odds||g.Book!=f.Book||g.LoggedAt!=f.LoggedAt||m==nil||!finite(*m)||*m<=0||*m>70{return s,false}
 if !finite(g.Actual){return s,false}
 win:=(f.Side=="OVER"&&g.Actual>f.Line)||(f.Side=="UNDER"&&g.Actual<f.Line)
 if !(g.Result=="PUSH"&&g.Actual==f.Line)&&!((g.Result=="WIN"||g.Result=="LOSS")&&g.Actual!=f.Line&&win==(g.Result=="WIN")){return s,false}
 s=Sample{Date:f.Date,Key:fmt.Sprintf("%s/%d/%d",f.Date,f.GameID,f.PlayerID),Revision:rev,Player:f.PlayerID,Captured:at,Final:final,Baseline:f.ProjMin,Actual:*m,Group:"other"}
 if f.Next!=nil{s.Team=f.Next.Team.Team}
 // Existing frozen context: workload, missing minutes/positions, market
 // spread, rest and return signals. No actual starters or final margins.
 x:=[]float64{1,(f.ProjMin-26)/12,(f.LocationMinutes-f.ProjMin)/5}
 for _,k:=range []int{1,2,5,6,7,8,9,18,19,20}{x=append(x,clamp(f.Context.Features[k],-3,3))}
 recent:=[]float64{}
 knownLineup:=0.
 if f.Source!=nil{
  captured,er:=time.Parse(time.RFC3339Nano,f.Source.CapturedAt)
  if er==nil&&!captured.After(at){
   seen:=map[int]bool{}
   for _,v:=range f.Source.Recent{if v.Date<f.Date&&v.GameID>0&&v.GameID!=f.GameID&&!seen[v.GameID]&&finite(v.Minutes)&&v.Minutes>0&&v.Minutes<=70{recent=append(recent,v.Minutes);seen[v.GameID]=true}}
   if l:=f.Source.Lineup;l!=nil{
    knownLineup=1
    seenOut:=map[int]bool{}
    for _,o:=range l.ConfirmedOut{
     stamp,err:=time.Parse(time.RFC3339Nano,o.At)
     if err==nil&&!stamp.After(at)&&at.Sub(stamp)<=30*time.Minute&&o.PlayerID>0&&o.PlayerID!=f.PlayerID&&!seenOut[o.PlayerID]&&strings.EqualFold(o.Status,"out"){s.Out=append(s.Out,o.PlayerID);seenOut[o.PlayerID]=true}
    }
   }
  }
 }
 gap,short,has:=0.,0.,0.
 if len(recent)>=5{
  a:=append([]float64(nil),recent[len(recent)-5:]...);sort.Float64s(a)
  gap=clamp((a[2]-f.ProjMin)/10,-2,2);has=1
  for _,m:=range a{if m<.5*a[2]{short+=.2}}
 }
 starter:=0.
 if f.Next!=nil&&f.Next.StarterWorkload!=nil{starter=1}
 x=append(x,gap,short,has,knownLineup,float64(len(s.Out))/5,starter)
 s.X=x
 if starter==1{s.Group="starter-absence"}else if len(s.Out)>0{s.Group="teammate-out"}
 return s,true
}

func Load(dir string)([]Sample,error){
 var all []Sample
 for _,p:=range [][3]string{{v3.LogFile,v3.SettledFile,"initial"},{v3.JointLogFile,v3.JointSettledFile,"joint"},{v3.ProductionLogFile,v3.ProductionSettledFile,"production"}}{
  forecasts,e:=v3.Read[v3.Forecast](filepath.Join(dir,p[0]));if e!=nil{return nil,e}
  results,e:=v3.Read[v3.Result](filepath.Join(dir,p[1]));if e!=nil{return nil,e}
  // Grade identity includes the original timestamp and line. A later revised
  // or duplicate stat question cannot silently replace the original.
  key:=func(f v3.Forecast)string{return fmt.Sprintf("%s/%d/%d/%s/%s/%g/%s",f.Date,f.GameID,f.PlayerID,f.Stat,f.LoggedAt,f.Line,f.Side)}
  grades:=map[string]v3.Result{};for _,g:=range results{grades[key(g.Forecast)]=g}
  sort.SliceStable(forecasts,func(i,j int)bool{a,b:=forecasts[i],forecasts[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return a.Stat<b.Stat})
  seen:=map[string]bool{}
  for _,f:=range forecasts{
   k:=fmt.Sprintf("%s/%d/%d",f.Date,f.GameID,f.PlayerID)
   if seen[k]||!v3.Valid(f){continue}
   seen[k]=true
   g,ok:=grades[key(f)];if !ok{continue}
   if s,ok:=extract(f,g.Grade,g.ActualMinutes,p[2]);ok{all=append(all,s)}
  }
 }
 legacy,e:=loadGuardedMinutes(dir);if e!=nil{return nil,e}
 return append(all,legacy...),nil
}

type Model struct {
 Coef []float64
 N,Days int
 Player, Team map[int]Moment
 Pair map[[2]int]Moment
}
type Moment struct{N int;Sum float64}
func update(m Moment,x float64)Moment{m.N++;m.Sum+=x;return m}
func dot(a,b []float64)float64{v:=0.;for i:=range a{v+=a[i]*b[i]};return v}

func Fit(rows []Sample,date string,at time.Time,rev string)Model{
 m:=Model{Player:map[int]Moment{},Team:map[int]Moment{},Pair:map[[2]int]Moment{}}
 var train []Sample;days:=map[string]bool{};seen:=map[string]bool{}
 ordered:=append([]Sample(nil),rows...);sort.SliceStable(ordered,func(i,j int)bool{return ordered[i].Captured.Before(ordered[j].Captured)})
 for _,r:=range ordered{
  if r.Revision!=rev||r.Date>=date||!r.Captured.Before(r.Final)||!r.Final.Before(at)||at.Sub(r.Captured)>window||seen[r.Key]||len(r.X)==0||!finite(r.Baseline)||r.Baseline<=0||r.Baseline>48||!finite(r.Actual)||r.Actual<=0||r.Actual>70{continue}
  good:=true;for _,x:=range r.X{good=good&&finite(x)}
  if !good||(len(train)>0&&len(r.X)!=len(train[0].X)){continue}
  seen[r.Key]=true;days[r.Date]=true;train=append(train,r)
 }
 m.N=len(train);m.Days=len(days)
 if m.N<minTrain||m.Days<minDays{return m}
 n:=len(train[0].X);a:=make([][]float64,n);b:=make([]float64,n)
 for i:=range a{a[i]=make([]float64,n);a[i][i]=ridge}
 for _,r:=range train{
  y:=clamp(r.Actual-r.Baseline,-15,15)
  for i,x:=range r.X{b[i]+=x*y;for j,z:=range r.X{a[i][j]+=x*z}}
 }
 var e error;m.Coef,e=linalg.SolveSPD(a,b);if e!=nil{m.Coef=nil;return m}
 for _,r:=range train{
  residual:=clamp(r.Actual-r.Baseline-dot(m.Coef,r.X),-12,12)
  m.Player[r.Player]=update(m.Player[r.Player],residual)
  if r.Team>0{m.Team[r.Team]=update(m.Team[r.Team],residual)}
 }
 // Teammate-specific residual beyond pooled and player/team effects. Shrink
 // hard; average concurrent absences instead of summing overlapping effects.
 for _,r:=range train{
  residual:=clamp(r.Actual-r.Baseline-dot(m.Coef,r.X)-m.personal(r),-12,12)
  for _,id:=range r.Out{k:=[2]int{r.Player,id};m.Pair[k]=update(m.Pair[k],residual)}
 }
 return m
}
func (m Model)personal(r Sample)float64{
 p,t:=m.Player[r.Player],m.Team[r.Team]
 return p.Sum/float64(p.N+30)+.5*t.Sum/float64(t.N+80)
}
func (m Model)Predict(r Sample)(float64,bool){
 if len(m.Coef)==0||len(m.Coef)!=len(r.X){return r.Baseline,false}
 d:=dot(m.Coef,r.X)+m.personal(r)
 pair,n:=0.,0
 for _,id:=range r.Out{p:=m.Pair[[2]int{r.Player,id}];if p.N>=3{pair+=p.Sum/float64(p.N+15);n++}}
 if n>0{d+=pair/float64(n)}
 return clamp(r.Baseline+clamp(d,-4,4),1,48),true
}

type Score struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 Dates int `json:"dates"`
 BaseMAE float64 `json:"baseMAE"`
 CandidateMAE float64 `json:"candidateMAE"`
 BaseRMSE float64 `json:"baseRMSE"`
 CandidateRMSE float64 `json:"candidateRMSE"`
 BaseBias float64 `json:"baseBias"`
 CandidateBias float64 `json:"candidateBias"`
 days map[string]bool
}
type Prediction struct{
 Date,Key,Revision,Group string
 Captured,Final time.Time
 Baseline,Candidate,Actual float64
 TrainN,TrainDays int
}
type Report struct{
 Policy string `json:"policy"`
 Samples int `json:"samples"`
 Warmup int `json:"warmup"`
 Scores []Score `json:"scores"`
 Predictions []Prediction `json:"predictions"`
}
func WalkForward(rows []Sample)Report{
 out:=Report{Policy:Policy,Samples:len(rows),Scores:[]Score{},Predictions:[]Prediction{}}
 ordered:=append([]Sample(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{if ordered[i].Date!=ordered[j].Date{return ordered[i].Date<ordered[j].Date};return ordered[i].Captured.Before(ordered[j].Captured)})
 fits:=map[string]Model{};scores:=map[string]*Score{}
 seen:=map[string]bool{}
 for _,r:=range ordered{
  id:=r.Revision+"/"+r.Key;if seen[id]{continue};seen[id]=true
  k:=r.Revision+"/"+r.Date;m,ok:=fits[k]
  if !ok{m=Fit(rows,r.Date,r.Captured,r.Revision);fits[k]=m}
  p,ok:=m.Predict(r);if !ok{out.Warmup++;continue}
  out.Predictions=append(out.Predictions,Prediction{r.Date,r.Key,r.Revision,r.Group,r.Captured,r.Final,r.Baseline,p,r.Actual,m.N,m.Days})
  names:=[]string{r.Revision+"/all",r.Revision+"/"+r.Group,r.Revision+"/day/"+r.Date}
  for _,name:=range names{
   s:=scores[name];if s==nil{s=&Score{Scope:name,days:map[string]bool{}};scores[name]=s}
   a,b:=r.Actual-r.Baseline,r.Actual-p;s.N++;s.days[r.Date]=true;s.Dates=len(s.days)
   s.BaseMAE+=math.Abs(a);s.CandidateMAE+=math.Abs(b);s.BaseRMSE+=a*a;s.CandidateRMSE+=b*b;s.BaseBias+=a;s.CandidateBias+=b
  }
 }
 keys:=[]string{};for k:=range scores{keys=append(keys,k)};sort.Strings(keys)
 for _,k:=range keys{s:=scores[k];n:=float64(s.N);s.BaseMAE/=n;s.CandidateMAE/=n;s.BaseRMSE=math.Sqrt(s.BaseRMSE/n);s.CandidateRMSE=math.Sqrt(s.CandidateRMSE/n);s.BaseBias/=n;s.CandidateBias/=n;out.Scores=append(out.Scores,*s)}
 return out
}
