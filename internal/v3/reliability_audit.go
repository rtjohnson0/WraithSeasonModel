package v3

import (
 "fmt"
 "math"
 "path/filepath"
 "sort"
 "time"
 "propsmodel/internal/data"
)

type ReliabilityBin struct {
 Scope string `json:"scope"`
 Band string `json:"band"`
 Count int `json:"count"`
 Dates int `json:"dates"`
 MeanConfidence float64 `json:"meanConfidence"`
 ActualRate float64 `json:"actualRate"`
 Gap float64 `json:"gap"`
 MarketMean float64 `json:"marketMean"`
 ModelBrier float64 `json:"modelBrier"`
 MarketBrier float64 `json:"marketBrier"`
 DailyGapSE *float64 `json:"dailyGapSE,omitempty"`
 daily map[string]dayGap
}
type dayGap struct{N int;Sum float64}
type ReliabilityReport struct {
 Policy string `json:"policy"`
 AsOf string `json:"asOf"`
 Bins []ReliabilityBin `json:"bins"`
 Missing int `json:"missingOrReview"`
 Pushes int `json:"pushes"`
}
func reliabilityBand(p float64)string{
 if p<.55{return "50-55"}
 if p<.60{return "55-60"}
 if p<.65{return "60-65"}
 if p<.70{return "65-70"}
 return "70+"
}
func (b *ReliabilityBin)add(date string,p,q,y float64){
 if b.daily==nil{b.daily=map[string]dayGap{}}
 b.Count++;b.MeanConfidence+=p;b.MarketMean+=q;b.ActualRate+=y
 b.ModelBrier+=(p-y)*(p-y);b.MarketBrier+=(q-y)*(q-y)
 d:=b.daily[date];d.N++;d.Sum+=y-p;b.daily[date]=d
}
func (b *ReliabilityBin)finish(){
 if b.Count==0{return}
 n:=float64(b.Count);b.MeanConfidence/=n;b.MarketMean/=n;b.ActualRate/=n;b.ModelBrier/=n;b.MarketBrier/=n;b.Gap=b.ActualRate-b.MeanConfidence
 b.Dates=len(b.daily)
 // Cluster standard error by slate date rather than pretending correlated
 // player/stat questions are independent. Descriptive, not a significance gate.
 if b.Dates>=7{
  dates:=make([]string,0,len(b.daily));for date:=range b.daily{dates=append(dates,date)};sort.Strings(dates)
  sum:=0.
  for _,date:=range dates{d:=b.daily[date];v:=d.Sum-float64(d.N)*b.Gap;sum+=v*v}
  k:=float64(b.Dates);se:=math.Sqrt(k/(k-1)*sum)/n;b.DailyGapSE=&se
 }
}
func ReliabilityAudit(dir string,asOf time.Time)(ReliabilityReport,error){
 out:=ReliabilityReport{Policy:"v3-confidence-reliability-audit-v1",AsOf:asOf.UTC().Format(time.RFC3339Nano),Bins:[]ReliabilityBin{}}
 bins:=map[string]*ReliabilityBin{}
 for _,spec:=range [][3]string{{LogFile,SettledFile,"initial"},{JointLogFile,JointSettledFile,"joint"},{ProductionLogFile,ProductionSettledFile,"production"}}{
  rows,e:=Read[Forecast](filepath.Join(dir,spec[0]));if e!=nil{return out,e}
  grades,e:=Read[Result](filepath.Join(dir,spec[1]));if e!=nil{return out,e}
  id:=func(f Forecast)string{return fmt.Sprintf("%s/%s/%g/%s",key(f),f.LoggedAt,f.Line,f.Side)}
  byKey:=map[string]Result{};for _,g:=range grades{byKey[id(g.Forecast)]=g}
  sort.SliceStable(rows,func(i,j int)bool{a,b:=rows[i],rows[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  seen:=map[string]bool{}
  for _,f:=range rows{
   if !Valid(f)||seen[key(f)]{continue};seen[key(f)]=true
   logged,e:=time.Parse(time.RFC3339Nano,f.LoggedAt);tip,t:=time.Parse(time.RFC3339Nano,f.Tip)
   if e!=nil||t!=nil||!logged.Before(tip)||!tip.Before(asOf){continue}
   g,ok:=byKey[id(f)]
   if !ok||!benchmarkGrade(f,g.Grade){out.Missing++;continue}
   final,z:=time.Parse(time.RFC3339Nano,g.Grade.SourceFetchedAt)
   if z!=nil||!final.Before(asOf){out.Missing++;continue}
   if g.Grade.Result=="PUSH"{out.Pushes++;continue}
   // Compare the probability of the same published side for both models.
   p,q:=f.Variants["full"],f.MarketOver
   if f.Side=="UNDER"{p=1-p;q=1-q}
   if !finite(p)||p<.5||p>1||!finite(q)||q<0||q>1{continue}
   y:=0.;if g.Grade.Result=="WIN"{y=1}
   category:="singles";if data.Stat(f.Stat).IsCombo(){category="combos"}
   scopes:=[]string{category+"/all",category+"/"+f.Stat,category+"/"+f.Side}
   if f.ShortlistRank>0{scopes=append(scopes,category+"/first-shortlist")}
   if asOf.Sub(tip)<30*24*time.Hour{scopes=append(scopes,category+"/30d")}
   band:=reliabilityBand(p)
   for _,scope:=range scopes{
    scope=spec[2]+"/"+scope;k:=scope+"/"+band
    b:=bins[k];if b==nil{b=&ReliabilityBin{Scope:scope,Band:band};bins[k]=b}
    b.add(f.Date,p,q,y)
   }
  }
 }
 keys:=[]string{};for k:=range bins{keys=append(keys,k)};sort.Strings(keys)
 for _,k:=range keys{b:=bins[k];b.finish();out.Bins=append(out.Bins,*b)}
 return out,nil
}
