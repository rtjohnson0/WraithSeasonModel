package v3

import (
 "fmt"
 "path/filepath"
 "sort"
 "time"
 "propsmodel/internal/data"
)
type ResearchCoverage struct {
 Revision string `json:"revision"`
 Date string `json:"date"`
 Category string `json:"category"`
 Questions int `json:"questions"`
 Invalid int `json:"invalid"`
 Repeated int `json:"repeated"`
 Resolved int `json:"resolved"`
 Pushes int `json:"pushes"`
 Pending int `json:"pending"`
 Shortlist int `json:"shortlist"`
 DuplicateRanks int `json:"duplicateRanks"`
 MissingRanks int `json:"missingRanks"`
 Candidates map[string]int `json:"candidates"`
 ranks map[int]int
}
type ResearchCoverageReport struct{
 Policy string `json:"policy"`
 AsOf string `json:"asOf"`
 Slates []ResearchCoverage `json:"slates"`
 Note string `json:"note"`
}
func ResearchCoverageAudit(dir string,at time.Time)(ResearchCoverageReport,error){
 out:=ResearchCoverageReport{Policy:"v3-research-coverage-v1",AsOf:at.UTC().Format(time.RFC3339Nano),Slates:[]ResearchCoverage{},Note:"Count original captured questions, not all offered props. Missing candidates are not losses. Rank anomalies require review, not retrospective reranking."}
 groups:=map[string]*ResearchCoverage{}
 for _,spec:=range [][3]string{{LogFile,SettledFile,"initial"},{JointLogFile,JointSettledFile,"joint"},{ProductionLogFile,ProductionSettledFile,"production"}}{
  fs,e:=Read[Forecast](filepath.Join(dir,spec[0]));if e!=nil{return out,e}
  gs,e:=Read[Result](filepath.Join(dir,spec[1]));if e!=nil{return out,e}
  id:=func(f Forecast)string{return fmt.Sprintf("%s/%s/%g/%s",key(f),f.LoggedAt,f.Line,f.Side)}
  grades:=map[string]Result{};for _,g:=range gs{grades[id(g.Forecast)]=g}
  sort.SliceStable(fs,func(i,j int)bool{a,b:=fs[i],fs[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  seen:=map[string]bool{}
  for _,f:=range fs{
   cat:="singles";if data.Stat(f.Stat).IsCombo(){cat="combos"}
   name:=spec[2]+"/"+f.Date+"/"+cat
   s:=groups[name];if s==nil{s=&ResearchCoverage{Revision:spec[2],Date:f.Date,Category:cat,Candidates:map[string]int{"ensemble":0,"game-script":0,"learned-minutes":0,"learned-team":0,"minute-risk":0,"starter-absence":0,"team-workload":0,"persistent-role":0,"production-repair":0},ranks:map[int]int{}};groups[name]=s}
   captured,err:=time.Parse(time.RFC3339Nano,f.LoggedAt)
   if err!=nil||captured.After(at)||!Valid(f)||minutesRevision(f)!=spec[2]{s.Invalid++;continue}
   if seen[key(f)]{s.Repeated++;continue};seen[key(f)]=true
   s.Questions++
   if f.ShortlistRank>0{s.Shortlist++;s.ranks[f.ShortlistRank]++}
   if n:=f.Next;n!=nil{
    for name,ok:=range map[string]bool{"ensemble":n.Ensemble!=nil,"game-script":n.GameScript!=nil,"learned-minutes":n.LearnedMinutes!=nil,"learned-team":n.LearnedTeam!=nil,"minute-risk":n.MinuteRisk!=nil,"starter-absence":n.StarterWorkload!=nil,"team-workload":n.TeamWorkload!=nil,"persistent-role":n.WorkloadShadow!=nil,"production-repair":n.Production!=nil}{if ok{s.Candidates[name]++}}
   }
   g,found:=grades[id(f)];final,err:=time.Parse(time.RFC3339Nano,g.Grade.SourceFetchedAt)
   if !found||err!=nil||final.After(at)||!benchmarkGrade(f,g.Grade){s.Pending++;continue}
   if g.Grade.Result=="PUSH"{s.Pushes++}else{s.Resolved++}
  }
 }
 names:=[]string{};for name:=range groups{names=append(names,name)};sort.Strings(names)
 for _,name:=range names{s:=groups[name];s.DuplicateRanks,s.MissingRanks=rankAnomalies(s.ranks);out.Slates=append(out.Slates,*s)}
 return out,nil
}
func rankAnomalies(ranks map[int]int)(duplicates,missing int){
 max:=0
 for r,n:=range ranks{if r>max{max=r};if n>1{duplicates+=n-1}}
 for r:=1;r<=max;r++{if ranks[r]==0{missing++}}
 return
}
