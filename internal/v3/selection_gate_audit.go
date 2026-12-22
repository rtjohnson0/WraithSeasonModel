package v3

import (
 "math"
 "path/filepath"
 "sort"
 "time"
 "propsmodel/internal/picklog"
)

const marginGuardReason = "Conservative probability does not clear the quoted price by 1.5 percentage points"

// All variants are research-only. The relaxed margins are counterfactual
// screening cohorts, not fully repriced workload-safe selections.
func gateAuditArms(f Forecast) []string {
 if f.Next==nil || f.Next.SelectionEvidence==nil || f.Tier=="CHECK" || !finite(ModelScore(f)) || ModelScore(f)<MainScoreFloor || math.Abs(float64(f.Odds))<100 { return nil }
 e:=f.Next.SelectionEvidence
 if e.GuardVersion!=MainGuardVersion || !finite(e.Edge) || !finite(e.ConservativeProbability) {return nil}
 arms:=[]string{"score-qualified"}
 if !e.MainBlocked {arms=append(arms,"incumbent-pass")}
 if e.MainBlocked && e.GuardReason==marginGuardReason && e.Edge>=0 {
  arms=append(arms,"margin-rejected-nonnegative")
  if e.Edge>=.005 {arms=append(arms,"margin-rejected-0.5pp")}
  if e.Edge>=.01 {arms=append(arms,"margin-rejected-1pp")}
 }
 if e.MainBlocked && e.GuardReason!=marginGuardReason {arms=append(arms,"other-guard-rejected")}
 if !e.MainBlocked && e.Edge>=.025 {arms=append(arms,"incumbent-pass-2.5pp")}
 return arms
}

type GateAuditSlice struct {
 Date, Revision, Stat, Side, Arm string
 Count, Resolved, Wins, Pushes, Games, ResolvedGames int
 MeanProbability, MeanConservative, Brier, LogLoss, Units, ROI float64
 games, resolvedGames map[int]bool
}
type GateAuditReport struct {
 AsOf string
 Rows []GateAuditSlice
 // Counts of each first-capture rejection reason; no outcome required.
 Reasons map[string]int
}
func SelectionGateAudit(dir string, at time.Time) (GateAuditReport,error) {
 out:=GateAuditReport{AsOf:at.UTC().Format(time.RFC3339Nano), Rows:[]GateAuditSlice{},Reasons:map[string]int{}}
 groups:=map[string]*GateAuditSlice{}
 for _,pair:=range [][2]string{{JointLogFile,JointSettledFile},{ProductionLogFile,ProductionSettledFile}} {
  fs,err:=Read[Forecast](filepath.Join(dir,pair[0]));if err!=nil{return out,err}
  gs,err:=Read[Result](filepath.Join(dir,pair[1]));if err!=nil{return out,err}
  grades:=map[string][]picklog.Settled{};for _,g:=range gs{grades[key(g.Forecast)]=append(grades[key(g.Forecast)],g.Grade)}
  sort.SliceStable(fs,func(i,j int)bool{return fs[i].LoggedAt<fs[j].LoggedAt})
  seen:=map[string]bool{}
  for _,f:=range fs {
   tip,te:=time.Parse(time.RFC3339Nano,f.Tip);logged,le:=time.Parse(time.RFC3339Nano,f.LoggedAt)
   if te!=nil||le!=nil||!logged.Before(tip)||!tip.Before(at)||!Valid(f)||seen[key(f)]{continue};seen[key(f)]=true
   arms:=gateAuditArms(f);if len(arms)==0{continue}
   ev:=f.Next.SelectionEvidence;out.Reasons[ev.GuardReason]++
   var grade *picklog.Settled
   conflict:=false
   for _,g:=range grades[key(f)] {ts,e:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt);if e!=nil||!ts.Before(at)||!benchmarkGrade(f,g){continue}
    if grade!=nil && (grade.Actual!=g.Actual||grade.Result!=g.Result){conflict=true;break};copy:=g;grade=&copy
   }
   if conflict{grade=nil}
   for _,arm:=range arms {
    rev:=minutesRevision(f);id:=f.Date+"/"+rev+"/"+f.Stat+"/"+f.Side+"/"+arm
    s:=groups[id];if s==nil{s=&GateAuditSlice{Date:f.Date,Revision:rev,Stat:f.Stat,Side:f.Side,Arm:arm,games:map[int]bool{},resolvedGames:map[int]bool{}};groups[id]=s}
    s.Count++;s.games[f.GameID]=true;s.MeanProbability+=f.Prob;s.MeanConservative+=ev.ConservativeProbability
    if grade==nil{continue};if grade.Result=="PUSH"{s.Pushes++;continue}
    s.Resolved++;s.resolvedGames[f.GameID]=true;y:=0.;if grade.Result=="WIN"{y=1;s.Wins++;s.Units+=picklog.Payout(f.Odds)}else{s.Units--}
    p:=clamp(f.Prob,.001,.999);s.Brier+=(p-y)*(p-y);s.LogLoss+=ensembleLoss(p,y)
   }
  }
 }
 ids:=[]string{};for id:=range groups{ids=append(ids,id)};sort.Strings(ids)
 for _,id:=range ids{s:=groups[id];s.Games=len(s.games);s.ResolvedGames=len(s.resolvedGames);s.MeanProbability/=float64(s.Count);s.MeanConservative/=float64(s.Count);if s.Resolved>0{n:=float64(s.Resolved);s.Brier/=n;s.LogLoss/=n;s.ROI=s.Units/n};out.Rows=append(out.Rows,*s)}
 return out,nil
}
