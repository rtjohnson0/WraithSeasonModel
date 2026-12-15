package main

import(
 "encoding/json"
 "fmt"
 "math"
 "os"
 "path/filepath"
 "time"
 "propsmodel/internal/picklog"
 "propsmodel/internal/settlement"
)
const halftimeResearchPolicy="v3-halftime-remaining-mean-v1"
type HalftimeResearch struct{
 Policy string `json:"policy"`
 Question picklog.Entry `json:"question"`
 CapturedAt string `json:"capturedAt"`
 FirstHalfMinutes float64 `json:"firstHalfMinutes"`
 FirstHalfTotal float64 `json:"firstHalfTotal"`
 RemainingMinutes float64 `json:"remainingMinutes"`
 WorkloadMean float64 `json:"workloadMean"`
 AdaptiveMean float64 `json:"adaptiveMean"`
 Margin *MarginResearch `json:"margin,omitempty"`
 LiveProbability *HalftimeProbability `json:"liveProbability,omitempty"`
}
func validLiveCounts(values ...float64)bool{
 for _,v:=range values{if math.IsNaN(v)||math.IsInf(v,0)||v<0||v!=math.Trunc(v){return false}}
 return true
}
func researchFinite(x float64)bool{return !math.IsNaN(x)&&!math.IsInf(x,0)}
func halftimeResearch(p picklog.Entry,s StatLine,at string)*HalftimeResearch{
 captured,e:=time.Parse(time.RFC3339Nano,at);tip,t:=time.Parse(time.RFC3339Nano,p.Tip);original,z:=time.Parse(time.RFC3339Nano,p.LoggedAt)
 if e!=nil||t!=nil||z!=nil||!original.Before(tip)||!tip.Before(captured)||!p.Verified()||!p.FullGame()||p.GameID!=s.GameID||p.PlayerID!=s.PlayerID||s.Minutes==nil||!researchFinite(*s.Minutes)||*s.Minutes<=0||*s.Minutes>24||!researchFinite(p.ProjMin)||p.ProjMin<=0||p.ProjMin>48||!researchFinite(p.ProjMean)||p.ProjMean<0{return nil}
 y:=statValue(s,p.Stat);if !validLiveCounts(y){return nil}
 m:=*s.Minutes
 // Fixed, unvalidated controls: split the difference between expected
 // remaining workload and first-half usage; shrink observed production to
 // original per-minute rate with 24 minutes of prior exposure.
 remaining:=math.Min(24,.5*math.Max(0,p.ProjMin-m)+.5*m)
 rate:=p.ProjMean/p.ProjMin
 adaptive:=(y+24*rate)/(m+24)
 return &HalftimeResearch{halftimeResearchPolicy,p,at,m,y,remaining,y+remaining*rate,y+remaining*adaptive,nil,nil}
}
type ResearchArtifact struct{
 Policy string `json:"policy"`
 Date string `json:"date"`
 CapturedAt string `json:"capturedAt"`
 Rows []HalftimeResearch `json:"rows"`
}
func saveHalftimeResearch(path string,r Report)error{
 out:=ResearchArtifact{Policy:halftimeResearchPolicy,Date:r.Date,CapturedAt:r.CapturedAt,Rows:[]HalftimeResearch{}}
 seen:=map[string]bool{}
 for _,p:=range r.Plays{if p.Research!=nil{
  q:=p.Research.Question;k:=fmt.Sprintf("%d/%d/%s",q.GameID,q.PlayerID,q.Stat)
  if !seen[k]{seen[k]=true;out.Rows=append(out.Rows,*p.Research)}
 }}
 if len(out.Rows)==0{return nil}
 b,e:=json.MarshalIndent(out,"","  ");if e!=nil{return e}
 if e=os.MkdirAll(filepath.Dir(path),0755);e!=nil{return e}
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return e}
 defer f.Close();_,e=f.Write(append(b,'\n'));return e
}
func gradeHalftimeResearch(dir,path string)error{
 b,e:=os.ReadFile(path);if e!=nil{return e}
 var r ResearchArtifact;if e=json.Unmarshal(b,&r);e!=nil{return e}
 if r.Policy!=halftimeResearchPolicy{return fmt.Errorf("unknown halftime policy")}
 ix,e:=settlement.Load(dir);if e!=nil{return e}
 seen:=map[string]bool{};n,pending:=0,0;baseline,workload,adaptive,minuteErr:=0.,0.,0.,0.
 for _,s:=range r.Rows{
  p:=s.Question;k:=fmt.Sprintf("%d/%d/%s",p.GameID,p.PlayerID,p.Stat)
  at,ae:=time.Parse(time.RFC3339Nano,s.CapturedAt);tip,te:=time.Parse(time.RFC3339Nano,p.Tip)
  if seen[k]||s.Policy!=r.Policy||p.Date!=r.Date||s.CapturedAt!=r.CapturedAt||ae!=nil||te!=nil||!tip.Before(at)||!p.Verified()||!researchFinite(s.FirstHalfMinutes)||s.FirstHalfMinutes<=0||s.FirstHalfMinutes>24||!validLiveCounts(s.FirstHalfTotal)||!researchFinite(p.ProjMin)||p.ProjMin<=0||p.ProjMin>48||!researchFinite(p.ProjMean)||p.ProjMean<0{return fmt.Errorf("invalid or duplicate halftime row %s",k)}
  seen[k]=true
  m:=math.Min(24,.5*math.Max(0,p.ProjMin-s.FirstHalfMinutes)+.5*s.FirstHalfMinutes)
  rate:=p.ProjMean/p.ProjMin
  w:=s.FirstHalfTotal+m*rate;a:=s.FirstHalfTotal+m*(s.FirstHalfTotal+24*rate)/(s.FirstHalfMinutes+24)
  if !researchFinite(s.RemainingMinutes)||!researchFinite(s.WorkloadMean)||!researchFinite(s.AdaptiveMean)||math.Abs(m-s.RemainingMinutes)>1e-8||math.Abs(w-s.WorkloadMean)>1e-8||math.Abs(a-s.AdaptiveMean)>1e-8{return fmt.Errorf("research forecast mismatch")}
  g:=ix.Grade(p,0);final,fe:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
  actualMinutes,ok:=ix.VerifiedMinutes(p)
  if !g.Verified()||fe!=nil||!final.After(at)||!ok||!researchFinite(actualMinutes)||actualMinutes<s.FirstHalfMinutes||!researchFinite(g.Actual)||g.Actual<s.FirstHalfTotal{pending++;continue}
  n++;baseline+=math.Abs(g.Actual-p.ProjMean);workload+=math.Abs(g.Actual-w);adaptive+=math.Abs(g.Actual-a);minuteErr+=math.Abs(actualMinutes-s.FirstHalfMinutes-m)
 }
 fmt.Printf("Halftime research: %d matched / %d pending or review\n",n,pending)
 if n>0{d:=float64(n);fmt.Printf("Matched full-game mean MAE: pregame %.4f / workload %.4f / adaptive %.4f; remaining minutes MAE %.4f\n",baseline/d,workload/d,adaptive/d,minuteErr/d)}
 return nil
}
