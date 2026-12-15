package v3

import (
 "fmt"
 "math"
 "path/filepath"
 "sort"
 "time"
 "propsmodel/internal/data"
)

// Fixed before prospective evaluation. These are operational review thresholds,
// not statistical significance, a production switch, or proof of profitability.
const ChallengerGatePolicy="v3-prospective-probability-gate-v1"
const ChallengerFirstDate="2026-12-16"

type ChallengerGateScore struct {
 Scope string `json:"scope"`
 Eligible int `json:"eligible"`
 Captured int `json:"captured"`
 N int `json:"resolved"`
 Pushes int `json:"pushes"`
 Pending int `json:"pending"`
 Days int `json:"dates"`
 ImprovedDays int `json:"improvedDates"`
 Coverage float64 `json:"coverage"`
 BaseLoss float64 `json:"baseLoss"`
 TestLoss float64 `json:"testLoss"`
 MarketLoss float64 `json:"marketLoss"`
 BaseBrier float64 `json:"baseBrier"`
 TestBrier float64 `json:"testBrier"`
 MarketBrier float64 `json:"marketBrier"`
 BaseHits int `json:"baseHits"`
 TestHits int `json:"testHits"`
 Ready bool `json:"readyForReview"`
 Reasons []string `json:"reasons"`
 IncumbentGainSE *float64 `json:"incumbentGainSE,omitempty"`
 MarketGainSE *float64 `json:"marketGainSE,omitempty"`
 IncumbentGainLower *float64 `json:"incumbentGainLower,omitempty"`
 MarketGainLower *float64 `json:"marketGainLower,omitempty"`
 daily map[string]float64
 clusters map[string]gateCluster
}
type ChallengerGateReport struct {
 Policy string `json:"policy"`
 Since string `json:"since"`
 AsOf string `json:"asOf"`
 Scores []ChallengerGateScore `json:"scores"`
 Note string `json:"note"`
}
type gateCluster struct { N int; Base, Market float64 }
func (s *ChallengerGateScore)add(date string,p,q,market,y float64){
 if s.daily==nil{s.daily=map[string]float64{}}
 s.N++;s.BaseLoss+=ensembleLoss(p,y);s.TestLoss+=ensembleLoss(q,y);s.MarketLoss+=ensembleLoss(market,y)
 s.daily[date]+=ensembleLoss(p,y)-ensembleLoss(q,y)
 if s.clusters==nil{s.clusters=map[string]gateCluster{}}
 d:=s.clusters[date];d.N++;d.Base+=ensembleLoss(p,y)-ensembleLoss(q,y);d.Market+=ensembleLoss(market,y)-ensembleLoss(q,y);s.clusters[date]=d
 s.BaseBrier+=(p-y)*(p-y);s.TestBrier+=(q-y)*(q-y);s.MarketBrier+=(market-y)*(market-y)
 if (p>=.5)==(y==1){s.BaseHits++};if (q>=.5)==(y==1){s.TestHits++}
}
func (s *ChallengerGateScore)finish(){
 s.Days=len(s.daily)
 for _,delta:=range s.daily{if delta>0{s.ImprovedDays++}}
 if s.Eligible>0{s.Coverage=float64(s.Captured)/float64(s.Eligible)}
 if s.N>0{n:=float64(s.N);s.BaseLoss/=n;s.TestLoss/=n;s.MarketLoss/=n;s.BaseBrier/=n;s.TestBrier/=n;s.MarketBrier/=n}
 s.Reasons=[]string{}
 if s.Days>=14&&s.N>0{
  base,market:=s.BaseLoss-s.TestLoss,s.MarketLoss-s.TestLoss
  dates:=make([]string,0,len(s.clusters));for date:=range s.clusters{dates=append(dates,date)};sort.Strings(dates)
  vb,vm:=0.,0.;for _,date:=range dates{d:=s.clusters[date];x:=d.Base-float64(d.N)*base;y:=d.Market-float64(d.N)*market;vb+=x*x;vm+=y*y}
  correction:=float64(s.Days)/float64(s.Days-1);sb,sm:=math.Sqrt(correction*vb)/float64(s.N),math.Sqrt(correction*vm)/float64(s.N)
  lb,lm:=base-2.2*sb,market-2.2*sm;s.IncumbentGainSE=&sb;s.MarketGainSE=&sm;s.IncumbentGainLower=&lb;s.MarketGainLower=&lm
 }

 if s.N<300||s.Days<14{s.Reasons=append(s.Reasons,"Need 300 resolved questions and 14 dates")}
 if s.Coverage<.7{s.Reasons=append(s.Reasons,"Candidate covers less than 70% of eligible captured questions")}
 if s.BaseLoss-s.TestLoss<.001||s.MarketLoss-s.TestLoss<.001{s.Reasons=append(s.Reasons,"Log-loss gain below .001 against incumbent or market")}
 if s.TestBrier>s.BaseBrier||s.TestBrier>s.MarketBrier{s.Reasons=append(s.Reasons,"Brier worse than incumbent or market")}
 if s.ImprovedDays*3<s.Days*2{s.Reasons=append(s.Reasons,"Incumbent log loss improved on fewer than two-thirds of dates")}
 if s.TestHits<s.BaseHits{s.Reasons=append(s.Reasons,"Directional accuracy regressed")}
 s.Ready=len(s.Reasons)==0
}
func ChallengerReadiness(dir string,at time.Time)(ChallengerGateReport,error){
 out:=ChallengerGateReport{Policy:ChallengerGatePolicy,Since:ChallengerFirstDate,AsOf:at.UTC().Format(time.RFC3339Nano),Scores:[]ChallengerGateScore{},Note:"Review only. Separate methods and revisions; no automatic switch. First-shortlist scores are on the original frozen selections, not a new candidate-ranked shortlist."}
 for _,spec:=range [][3]string{{JointLogFile,JointSettledFile,"joint"},{ProductionLogFile,ProductionSettledFile,"production"}}{
  fs,e:=Read[Forecast](filepath.Join(dir,spec[0]));if e!=nil{return out,e}
  gs,e:=Read[Result](filepath.Join(dir,spec[1]));if e!=nil{return out,e}
  id:=func(f Forecast)string{return fmt.Sprintf("%s/%s/%g/%s",key(f),f.LoggedAt,f.Line,f.Side)}
  grades:=map[string]Result{};for _,r:=range gs{grades[id(r.Forecast)]=r}
  sort.SliceStable(fs,func(i,j int)bool{a,b:=fs[i],fs[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  seen:=map[string]bool{};groups:=map[string]*ChallengerGateScore{}
  for _,f:=range fs{
   if f.Date<ChallengerFirstDate||f.Next==nil||minutesRevision(f)!=spec[2]||!Valid(f)||seen[key(f)]{continue}
   tip,e:=time.Parse(time.RFC3339Nano,f.Tip);if e!=nil||!tip.Before(at){continue}
   seen[key(f)]=true
   category:="props";if data.Stat(f.Stat).IsCombo(){category="combos"}
   r,found:=grades[id(f)];final,z:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
   gradeOK:=found&&z==nil&&final.Before(at)&&benchmarkGrade(f,r.Grade)
   method:=func(name string,q float64,covered bool){
    scopes:=[]string{category+"/all",category+"/"+f.Stat}
    if f.ShortlistRank>0{scopes=append(scopes,category+"/first-shortlist")}
    for _,scope:=range scopes{
     k:=spec[2]+"/"+name+"/"+scope
     s:=groups[k];if s==nil{s=&ChallengerGateScore{Scope:k};groups[k]=s}
     s.Eligible++
     if !covered||!finite(q)||q<=0||q>=1{continue}
     s.Captured++
     if !gradeOK{s.Pending++;continue}
     if r.Grade.Result=="PUSH"{s.Pushes++;continue}
     y:=0.;if r.Grade.Actual>f.Line{y=1}
     s.add(f.Date,f.Variants["full"],q,f.MarketOver,y)
    }
   }
   q:=0.;if f.Next.Ensemble!=nil{q=f.Next.Ensemble.Over};method("ensemble",q,f.Next.Ensemble!=nil)
   if category=="props"{
    q=0.;if f.Next.GameScript!=nil{q=f.Next.GameScript.Over};method("game-script",q,f.Next.GameScript!=nil)
   }
  }
  // Include explicit zero-data groups even before the first forward slate.
  for _,name:=range []string{"ensemble/props/all","ensemble/combos/all","game-script/props/all"}{
   k:=spec[2]+"/"+name;if groups[k]==nil{groups[k]=&ChallengerGateScore{Scope:k}}
  }
  names:=[]string{};for k:=range groups{names=append(names,k)};sort.Strings(names)
  for _,k:=range names{s:=groups[k];s.finish();out.Scores=append(out.Scores,*s)}
 }
 return out,nil
}
