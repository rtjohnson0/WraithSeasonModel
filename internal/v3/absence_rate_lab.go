package v3

import (
 "fmt"
 "math"
 "path/filepath"
 "sort"
 "strings"
 "time"
 "propsmodel/internal/data"
 "propsmodel/internal/picklog"
)

const AbsenceRatePolicy = "v3-absence-rate-residual-lab-v1"

type absenceRateRow struct {
 F Forecast
 G picklog.Settled
 Minutes float64
 At, Final time.Time
 Team int
 Out []int
}

func absenceRateInputs(f Forecast)(int,[]int){
 if f.Next==nil||f.Next.Team.Team<=0||f.Source==nil||f.Source.Lineup==nil{return 0,nil}
 at,e:=time.Parse(time.RFC3339Nano,f.LoggedAt)
 captured,ce:=time.Parse(time.RFC3339Nano,f.Source.CapturedAt)
 if e!=nil||ce!=nil||captured.After(at){return 0,nil}
 // Require the missing teammate to appear in the saved own-team replacement
 // evidence. Opponent absences and unrelated injury rows are not recipients.
 own:=map[int]bool{}
 for _,p:=range f.Source.Lineup.OwnReplacements{if p.Baseline>=15&&p.Projected==0{own[p.PlayerID]=true}}
 seen:=map[int]bool{};ids:=[]int{}
 for _,o:=range f.Source.Lineup.ConfirmedOut{
  stamp,err:=time.Parse(time.RFC3339Nano,o.At)
  if err!=nil||stamp.After(at)||at.Sub(stamp)>30*time.Minute||!strings.EqualFold(strings.TrimSpace(o.Status),"out")||o.PlayerID<=0||o.PlayerID==f.PlayerID||!own[o.PlayerID]||seen[o.PlayerID]{continue}
  seen[o.PlayerID]=true;ids=append(ids,o.PlayerID)
 }
 sort.Ints(ids)
 return f.Next.Team.Team,ids
}

type rateMoment struct{ N int; Expected, Actual float64 }
func (m rateMoment)add(expected,actual float64)rateMoment{
 m.N++;m.Expected+=expected
 // Bound influence of extreme shooting/conversion games; zero is genuine.
 m.Actual+=clamp(actual,0,3*expected)
 return m
}
func (m rateMoment)factor(prior float64)float64{return (m.Actual+prior)/(m.Expected+prior)}
type absencePair struct{Team,Player,Out int; Stat string}
type absenceRateFit struct{Pair map[absencePair]rateMoment; N int; Days int}

func fitAbsenceRates(rows []absenceRateRow,date string,at time.Time)absenceRateFit{
 m:=absenceRateFit{Pair:map[absencePair]rateMoment{}}
 days:=map[string]bool{};seen:=map[string]bool{}
 for _,r:=range rows{
  if r.F.Date>=date||!r.At.Before(r.Final)||!r.Final.Before(at)||at.Sub(r.At)>90*24*time.Hour||r.Team<=0||len(r.Out)==0||seen[key(r.F)]{continue}
  seen[key(r.F)]=true
  k:=data.StatIndex(data.Stat(r.F.Stat))
  expected:=r.F.Distributions["full"].Rate[k]*r.Minutes
  if !finite(expected)||expected<=0||!finite(r.G.Actual)||r.G.Actual<0{continue}
  m.N++;days[r.F.Date]=true
  for _,id:=range r.Out{p:=absencePair{r.Team,r.F.PlayerID,id,r.F.Stat};m.Pair[p]=m.Pair[p].add(expected,r.G.Actual)}
 }
 m.Days=len(days)
 return m
}
func (m absenceRateFit)factor(team,player int,stat string,ids []int)(float64,int){
 if m.N<100||m.Days<7{return 1,0}
 sum,n:=0.,0;seen:=map[int]bool{}
 for _,id:=range ids{
  if seen[id]{continue};seen[id]=true
  p:=m.Pair[absencePair{team,player,id,stat}]
  if p.N<5||p.Expected<=0{continue}
  // 10 expected games of prior mass, averaged across absences instead of
  // multiplying overlapping effects. Estimate residual beyond existing V3.
  sum+=math.Log(p.factor(10*p.Expected/float64(p.N)));n++
 }
 if n==0{return 1,0}
 return clamp(math.Exp(sum/float64(n)),.90,1.10),n
}

type AbsenceRateScore struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 Dates int `json:"dates"`
 BaseRateMAE float64 `json:"baseRateMAE"`
 TestRateMAE float64 `json:"testRateMAE"`
 BaseLogLoss float64 `json:"baseLogLoss"`
 TestLogLoss float64 `json:"testLogLoss"`
 BookLogLoss float64 `json:"bookLogLoss"`
 Decisions int `json:"decisions"`
 days map[string]bool
}
type AbsenceRateReport struct{
 Policy string `json:"policy"`
 EligibleRows int `json:"eligibleRows"`
 MatchedRows int `json:"matchedRows"`
 Scores []AbsenceRateScore `json:"scores"`
}
func AbsenceRateStudy(dir string,asOf time.Time)(AbsenceRateReport,error){
 report:=AbsenceRateReport{Policy:AbsenceRatePolicy,Scores:[]AbsenceRateScore{}}
 for _,spec:=range [][3]string{{JointLogFile,JointSettledFile,"joint"},{ProductionLogFile,ProductionSettledFile,"production"}}{
  fs,e:=Read[Forecast](filepath.Join(dir,spec[0]));if e!=nil{return report,e}
  gs,e:=Read[Result](filepath.Join(dir,spec[1]));if e!=nil{return report,e}
  gmap:=map[string]Result{};id:=func(f Forecast)string{return fmt.Sprintf("%s/%s/%g/%s",key(f),f.LoggedAt,f.Line,f.Side)}
  for _,g:=range gs{gmap[id(g.Forecast)]=g}
  sort.SliceStable(fs,func(i,j int)bool{a,b:=fs[i],fs[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  rows:=[]absenceRateRow{};seen:=map[string]bool{}
  for _,f:=range fs{
   if !Valid(f)||data.Stat(f.Stat).IsCombo()||seen[key(f)]{continue}
   seen[key(f)]=true
   team,out:=absenceRateInputs(f)
   if len(out)==0{continue}
   r,ok:=gmap[id(f)];if !ok||!benchmarkGrade(f,r.Grade)||r.ActualMinutes==nil||!finite(*r.ActualMinutes)||*r.ActualMinutes<=0||*r.ActualMinutes>70||r.Grade.SourceTeamID!=team{continue}
   at,ae:=time.Parse(time.RFC3339Nano,f.LoggedAt);final,fe:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
   if ae!=nil||fe!=nil||!at.Before(final)||!final.Before(asOf){continue}
   rows=append(rows,absenceRateRow{f,r.Grade,*r.ActualMinutes,at,final,team,out})
  }
  report.EligibleRows+=len(rows)
  fits:=map[string]absenceRateFit{};scores:=map[string]*AbsenceRateScore{}
  for _,r:=range rows{
   f:=r.F;m,ok:=fits[f.Date];if !ok{m=fitAbsenceRates(rows,f.Date,r.At);fits[f.Date]=m}
   factor,n:=m.factor(r.Team,f.PlayerID,f.Stat,r.Out);if n==0{continue}
   p:=f.Distributions["full"];k:=data.StatIndex(data.Stat(f.Stat));baseRate:=p.Rate[k];p.Rate[k]*=factor
   q,e:=forecastPrice(f,p);if e!=nil||!finite(q){continue}
   report.MatchedRows++
   actualRate:=r.G.Actual/r.Minutes
   for _,scope:=range []string{spec[2]+"/all",spec[2]+"/"+f.Stat,spec[2]+"/day/"+f.Date}{
    s:=scores[scope];if s==nil{s=&AbsenceRateScore{Scope:scope,days:map[string]bool{}};scores[scope]=s}
    s.N++;s.days[f.Date]=true;s.Dates=len(s.days)
    s.BaseRateMAE+=math.Abs(actualRate-baseRate);s.TestRateMAE+=math.Abs(actualRate-p.Rate[k])
    if r.G.Result=="PUSH"{continue}
    y:=0.;if r.G.Actual>f.Line{y=1}
    loss:=func(p float64)float64{p=clamp(p,.001,.999);return -y*math.Log(p)-(1-y)*math.Log1p(-p)}
    s.Decisions++;s.BaseLogLoss+=loss(f.Variants["full"]);s.TestLogLoss+=loss(q);s.BookLogLoss+=loss(f.MarketOver)
   }
  }
  names:=[]string{};for k:=range scores{names=append(names,k)};sort.Strings(names)
  for _,name:=range names{s:=scores[name];s.BaseRateMAE/=float64(s.N);s.TestRateMAE/=float64(s.N);if s.Decisions>0{n:=float64(s.Decisions);s.BaseLogLoss/=n;s.TestLogLoss/=n;s.BookLogLoss/=n};report.Scores=append(report.Scores,*s)}
 }
 return report,nil
}
