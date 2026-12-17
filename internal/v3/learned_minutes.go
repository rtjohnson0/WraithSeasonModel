package v3
import("fmt";"math";"sort";"strings";"time";"propsmodel/internal/minutesfit";"propsmodel/internal/picklog")

// MinutesFeatures is shared by the retrospective lab and live shadow. No
// postgame input or target is used in this function.
func MinutesFeatures(f Forecast,rev string)(minutesfit.Sample,bool){
 at,e:=time.Parse(time.RFC3339Nano,f.LoggedAt)
 if e!=nil||len(f.Context.Features)!=len(FeatureNames)||!finite(f.ProjMin)||f.ProjMin<=0||f.ProjMin>48||!finite(f.LocationMinutes){return minutesfit.Sample{},false}
 s:=minutesfit.Sample{Date:f.Date,Key:fmt.Sprintf("%s/%d/%d",f.Date,f.GameID,f.PlayerID),Revision:rev,Player:f.PlayerID,Captured:at,Baseline:f.ProjMin,Group:"other"}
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
 for _,v:=range x{if !finite(v){return minutesfit.Sample{},false}}
 s.X=x
 if starter==1{s.Group="starter-absence"}else if len(s.Out)>0{s.Group="teammate-out"}
 return s,true
}
func MinutesTrainingSample(f Forecast,g picklog.Settled,m *float64,rev string)(minutesfit.Sample,bool){
 if !Valid(f)||!benchmarkGrade(f,g)||m==nil||!finite(*m)||*m<=0||*m>70{return minutesfit.Sample{},false}
 s,ok:=MinutesFeatures(f,rev);if !ok{return s,false}
 final,e:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt);if e!=nil||!s.Captured.Before(final){return minutesfit.Sample{},false}
 s.Final=final;s.Actual=*m;return s,true
}
func minutesRevision(f Forecast)string{if f.Next==nil{return "initial"};if f.Next.Production!=nil{return "production"};return "joint"}
func fitLearnedMinutes(rows []Result,date string,at time.Time,revision string)minutesfit.Model{
 var samples []minutesfit.Sample
 ordered:=append([]Result(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{a,b:=ordered[i].Forecast,ordered[j].Forecast;if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
 for _,r:=range ordered{
  if r.Date>=date||minutesRevision(r.Forecast)!=revision{continue}
  if s,ok:=MinutesTrainingSample(r.Forecast,r.Grade,r.ActualMinutes,revision);ok{samples=append(samples,s)}
 }
 return minutesfit.Fit(samples,date,at,revision)
}
type LearnedMinutesEvidence struct{
 Fit minutesfit.Receipt `json:"fit"`
 Target float64 `json:"target"`
 Over float64 `json:"over"`
}
func learnedMinutesShadow(f Forecast,m minutesfit.Model)*LearnedMinutesEvidence{
 s,ok:=MinutesFeatures(f,minutesRevision(f));if !ok{return nil}
 receipt,ok:=m.Receipt(s);if !ok{return nil}
 target,ok:=receipt.Predict(s);if !ok||!finite(target)||target<=0||target>48{return nil}
 p:=f.Distributions["full"].WithTargetMinutes(target);q,e:=forecastPrice(f,p)
 if e!=nil||!finite(q)||math.Abs(p.Minutes-target)>1e-8{return nil}
 return &LearnedMinutesEvidence{receipt,target,q}
}
func validLearnedMinutes(f Forecast)bool{
 if f.Next==nil||f.Next.LearnedMinutes==nil{return true}
 e:=f.Next.LearnedMinutes
 fit,fe:=time.Parse(time.RFC3339Nano,e.Fit.AsOf);stage,se:=time.Parse(time.RFC3339Nano,f.Next.AsOf)
 if fe!=nil||se!=nil||fit.After(stage){return false}
 s,ok:=MinutesFeatures(f,minutesRevision(f));if !ok{return false}
 target,ok:=e.Fit.Predict(s);if !ok||!finite(e.Target)||!finite(e.Over)||math.Abs(e.Target-target)>1e-8{return false}
 p:=f.Distributions["full"].WithTargetMinutes(target);q,err:=forecastPrice(f,p)
 return err==nil&&finite(q)&&math.Abs(p.Minutes-target)<1e-8&&math.Abs(q-e.Over)<1e-8
}
