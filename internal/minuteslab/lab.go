// Package minuteslab is a read-only walk-forward minutes experiment.
// It deliberately never installs weights or changes the live V3 board.
package minuteslab

import (
 "fmt"
 "math"
 "path/filepath"
 "sort"
 "time"
 "propsmodel/internal/minutesfit"
 "propsmodel/internal/picklog"
 "propsmodel/internal/v3"
)

const Policy=minutesfit.Policy
type Sample=minutesfit.Sample
type Model=minutesfit.Model
type Moment=minutesfit.Moment
func finite(x float64)bool{return !math.IsNaN(x)&&!math.IsInf(x,0)}
func clamp(x,a,b float64)float64{return math.Max(a,math.Min(b,x))}
func Fit(rows []Sample,date string,at time.Time,rev string)Model{return minutesfit.Fit(rows,date,at,rev)}
func extract(f v3.Forecast,g picklog.Settled,m *float64,rev string)(Sample,bool){return v3.MinutesTrainingSample(f,g,m,rev)}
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
