package v3

// A component-only replay on frozen guarded V2 questions. No V3 board or live
// record is synthesized. The methods are fixed before scoring any final.
import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math"
 "os"
 "path/filepath"
 "sort"
 "time"

 "propsmodel/internal/data"
 "propsmodel/internal/eval"
 "propsmodel/internal/opportunity"
 "propsmodel/internal/picklog"
 "propsmodel/internal/pipeline"
 "propsmodel/internal/predictor"
 "propsmodel/internal/replay"
 "propsmodel/internal/rotation"
 "propsmodel/internal/settlement"
)

const FrozenReplayRules = "dec15-fixed-components-v1"

type FrozenQuestion struct {
 Entry picklog.Entry `json:"question"`
 ModelID string `json:"modelID"`
 TrainingThrough string `json:"trainingThrough"`
 FreshThrough string `json:"freshThrough,omitempty"`
 FitCutoff string `json:"fitCutoff"`
 BaselineOver float64 `json:"baselineOver"`
 CandidateOver float64 `json:"candidateOver"`
 MarketOver float64 `json:"marketOver"`
 BaselineMean float64 `json:"baselineMean"`
 CandidateMean float64 `json:"candidateMean"`
 Minutes float64 `json:"projectedMinutes"`
 OverOdds int `json:"overOdds"`
 UnderOdds int `json:"underOdds"`
 Method string `json:"method"`
 Reason string `json:"reason"`
 Selection *replay.Selection `json:"v2Selection,omitempty"`
 Rotation *rotation.Context `json:"pregameRotation,omitempty"`
}
type FrozenComponentReport struct {
 Rules string `json:"rules"`
 Scope string `json:"scope"`
 From string `json:"from"`
 Through string `json:"through"`
 CalibrationSHA string `json:"calibrationSHA"`
 CalibrationCapturedAt string `json:"calibrationCapturedAt"`
 Exclusions map[string]int `json:"exclusions"`
 Questions []FrozenQuestion `json:"questions"`
}
func validateHistoricalWindow(from, through string, calAt time.Time) error {
 f,e:=time.Parse("2006-01-02",from); t,e2:=time.Parse("2006-01-02",through)
 if e!=nil || e2!=nil || t.Before(f) || calAt.IsZero() { return fmt.Errorf("invalid date range or calibration provenance") }
 // The known selection dates cannot be relabeled as independent evidence.
 if through >= "2026-12-11" { return fmt.Errorf("retrospective component window must end before Dec 11; use prospective evaluation for the new live board") }
 if !calAt.Before(f) { return fmt.Errorf("calibration artifact must predate the test window") }
 return nil
}
func hashBytes(b []byte) string { h:=sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func fixedReplayMethod(s data.Stat) string {
 switch s {case data.Assists,data.Rebounds: return "combined";case data.Threes:return "opportunity";default:return "unchanged"}
}
func questionKey(r replay.Record) string {
 return fmt.Sprintf("%s/%d/%d/%s",r.Date,r.Row.G.GameID,r.Row.G.PlayerID,r.Stat)
}
func sourceTime(s string) time.Time { t,_:=time.Parse(time.RFC3339Nano,s);return t }
func FreezeHistoricalComponents(dir, from, through, calPath string, calAt time.Time) (FrozenComponentReport,error) {
 out:=FrozenComponentReport{Rules:FrozenReplayRules,Scope:"retrospective V2 component replay; not untouched holdout, live V3, or V3 shortlist",From:from,Through:through,CalibrationCapturedAt:calAt.UTC().Format(time.RFC3339Nano),Exclusions:map[string]int{},Questions:[]FrozenQuestion{}}
 if err:=validateHistoricalWindow(from,through,calAt);err!=nil{return out,err}
 cb,err:=os.ReadFile(calPath);if err!=nil{return out,err};out.CalibrationSHA=hashBytes(cb)
 var historical eval.Calibration
 if err=json.Unmarshal(cb,&historical);err!=nil{return out,err}
 if historical.TrainedBefore=="" || historical.TrainedBefore>=from{return out,fmt.Errorf("calibration training cutoff overlaps test")}
 // Only earlier completed observations enter FreshBoxModel and LoadAt.
 // No settlement index, actual labels, or result ledger is consulted here.
 games,err:=data.LoadStatsResearchDir(dir);if err!=nil{return out,err}
 root:=filepath.Join(dir,rotation.EvidenceDirectory(rotation.GuardedPolicy),"replay")
 files,err:=filepath.Glob(filepath.Join(root,"decisions_*.jsonl"));if err!=nil{return out,err};sort.Strings(files)
 models:=map[string]*predictor.Model{}
 for _,file:=range files {
  date:=filepath.Base(file)[len("decisions_"):len("decisions_")+10]
  if date<from || date>through {continue}
  rows,err:=Read[replay.Record](file);if err!=nil{return out,err}
  sort.SliceStable(rows,func(i,j int)bool{
   a,b:=sourceTime(rows[i].At),sourceTime(rows[j].At)
   if !a.Equal(b){return a.Before(b)}
   if questionKey(rows[i])!=questionKey(rows[j]){return questionKey(rows[i])<questionKey(rows[j])}
   if rows[i].Book!=rows[j].Book{return rows[i].Book<rows[j].Book}
   return rows[i].Line<rows[j].Line
  })
  seen:=map[string]bool{}
  fresh:=map[string]*predictor.Model{}
  var cutoff time.Time
  var op *opportunity.Index
  for _,r:=range rows {
   g:=r.Row.G
   at,tip,q,u:=sourceTime(r.At),sourceTime(r.Tip),sourceTime(r.QuoteAt),sourceTime(r.UpdatedAt)
   if r.Date!=date || g.Date!=date || g.GameID<=0 || g.PlayerID<=0 || g.Name=="" || g.TeamAbbr=="" || r.Period!="game" || r.SelectionPolicy!=rotation.GuardedPolicy || r.Rotation==nil || r.Rotation.Policy!=rotation.GuardedPolicy || (r.Stat!=data.Points && r.Stat!=data.Rebounds && r.Stat!=data.Assists && r.Stat!=data.Threes) {out.Exclusions["identity, period, policy or stat"]++;continue}
   if at.IsZero() || tip.IsZero() || q.IsZero() || u.IsZero() || !at.Before(tip) || q.After(at) || u.After(at) || at.Sub(q)>30*time.Minute || at.Sub(u)>6*time.Hour || r.OverOdds==0 || r.UnderOdds==0 || !finiteProbability(r.Market) || !finiteProbability(r.P1) || !finite(r.Line) || r.Line<0 {out.Exclusions["quote/time invalid"]++;continue}
   entry:=picklog.Entry{AuditVersion:2,Date:r.Date,LoggedAt:r.At,Tip:r.Tip,Period:r.Period,GameID:g.GameID,PlayerID:g.PlayerID,Player:g.Name,Team:g.TeamAbbr,Stat:string(r.Stat),Side:"OVER",Line:r.Line,Odds:r.OverOdds,Book:r.Book,QuoteAt:r.QuoteAt,SourceUpdatedAt:r.UpdatedAt}
   if !entry.Verified(){out.Exclusions["unverified ticket"]++;continue}
   key:=questionKey(r);if seen[key]{out.Exclusions["later or duplicate quote"]++;continue}
   m:=models[r.ModelID]
   if m==nil {
    if b,e:=hex.DecodeString(r.ModelID);e!=nil || len(b)!=32 {out.Exclusions["checkpoint identity"]++;continue}
    b,e:=os.ReadFile(filepath.Join(root,"model_"+r.ModelID+".json"));if e!=nil || hashBytes(b)!=r.ModelID {out.Exclusions["checkpoint missing/hash mismatch"]++;continue}
    if e=json.Unmarshal(b,&m);e!=nil || m==nil {out.Exclusions["checkpoint invalid"]++;continue};models[r.ModelID]=m
   }
   if m.TrainedBefore=="" || m.TrainedBefore>=date {out.Exclusions["future/unknown model cutoff"]++;continue}
   p,e:=replay.Recompute(m,r);if e!=nil || !finite(p) || math.Abs(p-r.P1)>1e-8 {out.Exclusions["V2 numerical reproduction"]++;continue}
   original:=m.Forecast(r.Row.Features(),r.Policy)
   p,e=price(original,r.Stat,r.Line,r.Market,r.BlendWeight,g.GameID,g.PlayerID)
   if e!=nil || !finite(p) || math.Abs(p-r.P1)>1e-8 {out.Exclusions["V2 blend reproduction"]++;continue}
   if cutoff.IsZero() {
    cutoff=at
    op,err=opportunity.LoadAt(dir,availableBefore(games,date,cutoff.UnixNano()),cutoff)
    if err!=nil{return out,err}
   }
   seen[key]=true
   f:=FrozenQuestion{Entry:entry,ModelID:r.ModelID,TrainingThrough:m.TrainedBefore,FitCutoff:cutoff.UTC().Format(time.RFC3339Nano),BaselineOver:p,CandidateOver:p,MarketOver:r.Market,BaselineMean:original.Mean(r.Stat),CandidateMean:original.Mean(r.Stat),Minutes:original.Minutes,OverOdds:r.OverOdds,UnderOdds:r.UnderOdds,Method:"unchanged",Reason:"fixed policy retains original",Selection:r.Selection,Rotation:r.Rotation}
   var candidate predictor.Pred
   switch fixedReplayMethod(r.Stat) {
   case "combined":
    c,ok:=historical.ByStat[string(r.Stat)]
    if !ok || historical.ModelVersion!=m.Version || historical.Config!=pipeline.ConfigName(m.Disabled) {f.Reason="matching historical calibration unavailable";break}
    fm,ok:=fresh[r.ModelID]
    if !ok {
     fm,err=FreshBoxModel(games,date,cutoff,m.Disabled)
     if err!=nil {fm=nil};fresh[r.ModelID]=fm
    }
    if fm==nil || fm.TrainedBefore=="" || fm.TrainedBefore>=date {f.Reason="earlier-only fresh model unavailable";break}
    candidate=freshRates(original,original,fm.Forecast(r.Row.Features(),r.Policy))
    raw,e:=unblendedPrice(candidate,r.Stat,r.Line,g.GameID,g.PlayerID)
    if e!=nil || !finiteProbability(raw) {f.Reason="candidate raw probability invalid";break}
    p:=c.Apply(raw,r.Market)
    if !finiteProbability(p){f.Reason="candidate calibrated probability invalid";break}
    f.Method="combined";f.Reason="bounded rate refit and archived calibration";f.CandidateOver=p;f.CandidateMean=candidate.Mean(r.Stat);f.FreshThrough=fm.TrainedBefore
   case "opportunity":
    var ok bool
    candidate,ok=OpportunityRepair(op,original,m.Predict(r.Row.Features()),g.PlayerID,date,r.Stat)
    if !ok {f.Reason="as-of opportunity coverage unavailable";break}
    p,e:=price(candidate,r.Stat,r.Line,r.Market,r.BlendWeight,g.GameID,g.PlayerID)
    if e!=nil || !finiteProbability(p) {f.Reason="candidate probability invalid";break}
    f.Method="opportunity";f.Reason="as-of opportunity volume/conversion; fixed shrink and cap";f.CandidateOver=p;f.CandidateMean=candidate.Mean(r.Stat)
   }
   out.Questions=append(out.Questions,f)
  }
 }
 if len(out.Questions)==0{return out,fmt.Errorf("no eligible frozen questions")}
 return out,nil
}
type FrozenGrade struct {
 Question FrozenQuestion `json:"forecast"`
 Grade picklog.Settled `json:"grade"`
 ActualMinutes *float64 `json:"actualMinutes,omitempty"`
}
type FrozenGradeReport struct {
 Rules string `json:"rules"`
 Scope string `json:"scope"`
 FrozenSHA string `json:"frozenSHA"`
 Pending int `json:"pendingOrReview"`
 Pushes int `json:"pushes"`
 Pool map[string]*RefreshMetric `json:"pool"`
 Applied map[string]*RefreshMetric `json:"appliedOnly"`
 Daily map[string]*RefreshMetric `json:"daily"`
 Diagnostics map[string]*RefreshMetric `json:"diagnostics"`
 Rows []FrozenGrade `json:"rows"`
}
func confidenceBucket(p float64) string {
 c:=math.Max(p,1-p);if c<.55{return "50-55"};if c<.60{return "55-60"};if c<.65{return "60-65"};return "65+"
}
func addFrozenMetric(dst map[string]*RefreshMetric,key string,q FrozenQuestion,actual float64) {
 s:=dst[key];if s==nil{s=&RefreshMetric{};dst[key]=s}
 y:=0.;if actual>q.Entry.Line{y=1}
 scoreRefresh(s,y,actual,q.BaselineOver,q.CandidateOver,q.BaselineMean,q.CandidateMean)
}
func GradeHistoricalComponents(dir string,b []byte,expected string) (FrozenGradeReport,error) {
 out:=FrozenGradeReport{Rules:FrozenReplayRules,FrozenSHA:hashBytes(b),Pool:map[string]*RefreshMetric{},Applied:map[string]*RefreshMetric{},Daily:map[string]*RefreshMetric{},Diagnostics:map[string]*RefreshMetric{},Rows:[]FrozenGrade{}}
 if expected=="" || out.FrozenSHA!=expected{return out,fmt.Errorf("frozen prediction digest mismatch")}
 var frozen FrozenComponentReport
 if err:=json.Unmarshal(b,&frozen);err!=nil{return out,err}
 if frozen.Rules!=FrozenReplayRules || len(frozen.Questions)==0{return out,fmt.Errorf("unknown or empty frozen manifest")}
 if err:=validateHistoricalWindow(frozen.From,frozen.Through,sourceTime(frozen.CalibrationCapturedAt));err!=nil{return out,err}
 out.Scope=frozen.Scope
 ix,err:=settlement.Load(dir);if err!=nil{return out,err}
 boxes,err:=data.LoadStatsResearchDir(dir);if err!=nil{return out,err}
 actuals:=map[[2]int]data.PlayerGame{}
 for _,g:=range boxes{if g.SourceFinal && g.BoxScoreComplete && g.Minutes>0 {k:=[2]int{g.GameID,g.PlayerID};if prev,ok:=actuals[k];!ok || sourceTime(g.SourceFetchedAt).After(sourceTime(prev.SourceFetchedAt)){actuals[k]=g}}}
 seen:=map[string]bool{}
 for _,q:=range frozen.Questions {
  e:=q.Entry;k:=fmt.Sprintf("%s/%d/%d/%s",e.Date,e.GameID,e.PlayerID,e.Stat)
  if seen[k] || e.Date<frozen.From || e.Date>frozen.Through || !finiteProbability(q.BaselineOver) || !finiteProbability(q.CandidateOver) || !e.Verified(){return out,fmt.Errorf("invalid/duplicate frozen question %s",k)};seen[k]=true
  g:=ix.Grade(e,0)
  row:=FrozenGrade{Question:q,Grade:g}
  if box,ok:=actuals[[2]int{e.GameID,e.PlayerID}];ok && box.Date==e.Date && box.SourceFetchedAt==g.SourceFetchedAt {v:=box.Minutes;row.ActualMinutes=&v}
  out.Rows=append(out.Rows,row)
  if !g.Verified() || sourceTime(g.SourceFetchedAt).IsZero() || !sourceTime(g.SourceFetchedAt).After(sourceTime(e.Tip)) {out.Pending++;continue}
  if g.Actual==e.Line {out.Pushes++;continue}
  if g.Result!="WIN" && g.Result!="LOSS"{out.Pending++;continue}
  addFrozenMetric(out.Pool,"all",q,g.Actual);addFrozenMetric(out.Pool,e.Stat,q,g.Actual)
  addFrozenMetric(out.Daily,e.Date,q,g.Actual)
  if q.Method!="unchanged"{addFrozenMetric(out.Applied,"all",q,g.Actual);addFrozenMetric(out.Applied,e.Stat,q,g.Actual)}
  side:="OVER";if q.CandidateOver<.5{side="UNDER"}
  addFrozenMetric(out.Diagnostics,"candidate-side/"+side,q,g.Actual)
  addFrozenMetric(out.Diagnostics,"candidate-confidence/"+confidenceBucket(q.CandidateOver),q,g.Actual)
  addFrozenMetric(out.Diagnostics,"method/"+q.Method,q,g.Actual)
  if q.Selection!=nil{addFrozenMetric(out.Diagnostics,"earliest-v2-selection/"+q.Selection.Status,q,g.Actual)}
  if row.ActualMinutes!=nil {
   delta:=*row.ActualMinutes-q.Minutes;bucket:="within-5"
   if delta < -5{bucket="below-by-5+"}else if delta>5{bucket="above-by-5+"}
   addFrozenMetric(out.Diagnostics,"minutes/"+bucket,q,g.Actual)
  }else{addFrozenMetric(out.Diagnostics,"minutes/unknown",q,g.Actual)}
 }
 for _,m:=range []map[string]*RefreshMetric{out.Pool,out.Applied,out.Daily,out.Diagnostics}{for _,s:=range m{averageRefresh(s)}}
 return out,nil
}
