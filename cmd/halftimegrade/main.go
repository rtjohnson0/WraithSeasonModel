// Grade first valid frozen halftime captures, never the most favorable poll.
package main
import("encoding/json";"flag";"fmt";"math";"os";"path/filepath";"sort";"time";"propsmodel/internal/picklog";"propsmodel/internal/settlement")
const policy="v3-halftime-remaining-mean-v1"
type row struct{
 Margin *marginReceipt
 LiveProbability *liveProbability
 Policy string
 Question picklog.Entry
 CapturedAt string
 FirstHalfMinutes,FirstHalfTotal,RemainingMinutes,WorkloadMean,AdaptiveMean float64
}
type artifact struct{Policy,Date,CapturedAt string;Rows []row}
type score struct{
 Scope string `json:"scope"`
 N int `json:"resolved"`
 Pending int `json:"pending"`
 Dates int `json:"dates"`
 PregameMAE float64 `json:"pregameMAE"`
 WorkloadMAE float64 `json:"workloadMAE"`
 AdaptiveMAE float64 `json:"adaptiveMAE"`
 RemainingMinutesMAE float64 `json:"remainingMinutesMAE"`
 days map[string]bool
}
type report struct{
 MarginScores []marginScore `json:"marginScores"`
 Policy string `json:"policy"`
 AsOf string `json:"asOf"`
 Files int `json:"files"`
 FirstCaptures int `json:"firstCaptures"`
 Repeated int `json:"repeated"`
 ProbabilityScores []probabilityScore `json:"probabilityScores"`
 Scores []score `json:"scores"`
 Note string `json:"note"`
}
func finite(x float64)bool{return !math.IsNaN(x)&&!math.IsInf(x,0)}
func key(r row)string{p:=r.Question;return fmt.Sprintf("%s/%d/%d/%s",p.Date,p.GameID,p.PlayerID,p.Stat)}
func validate(r row,a artifact)bool{
 p:=r.Question;at,e:=time.Parse(time.RFC3339Nano,r.CapturedAt);tip,t:=time.Parse(time.RFC3339Nano,p.Tip);logged,l:=time.Parse(time.RFC3339Nano,p.LoggedAt)
 if e!=nil||t!=nil||l!=nil||!logged.Before(tip)||!tip.Before(at)||r.CapturedAt!=a.CapturedAt||r.Policy!=policy||a.Policy!=policy||p.Date!=a.Date||!p.Verified()||!p.FullGame()||!finite(r.FirstHalfMinutes)||r.FirstHalfMinutes<=0||r.FirstHalfMinutes>24||!finite(r.FirstHalfTotal)||r.FirstHalfTotal<0||r.FirstHalfTotal!=math.Trunc(r.FirstHalfTotal)||!finite(p.ProjMin)||p.ProjMin<=0||p.ProjMin>48||!finite(p.ProjMean)||p.ProjMean<0{return false}
 m:=math.Min(24,.5*math.Max(0,p.ProjMin-r.FirstHalfMinutes)+.5*r.FirstHalfMinutes);rate:=p.ProjMean/p.ProjMin
 eq:=func(x,y float64)bool{return finite(x)&&math.Abs(x-y)<1e-8}
 return eq(m,r.RemainingMinutes)&&eq(r.FirstHalfTotal+m*rate,r.WorkloadMean)&&eq(r.FirstHalfTotal+m*(r.FirstHalfTotal+24*rate)/(r.FirstHalfMinutes+24),r.AdaptiveMean)
}
func first(rows []row)([]row,int,error){
 sort.SliceStable(rows,func(i,j int)bool{a,_:=time.Parse(time.RFC3339Nano,rows[i].CapturedAt);b,_:=time.Parse(time.RFC3339Nano,rows[j].CapturedAt);if !a.Equal(b){return a.Before(b)};return key(rows[i])<key(rows[j])})
 out:=[]row{};seen:=map[string]row{};repeat:=0
 for _,r:=range rows{k:=key(r);if old,ok:=seen[k];ok{
  if old.CapturedAt==r.CapturedAt{a,_:=json.Marshal(old);b,_:=json.Marshal(r);if string(a)!=string(b){return nil,0,fmt.Errorf("ambiguous first capture %s",k)}}
  repeat++;continue
 };seen[k]=r;out=append(out,r)}
 return out,repeat,nil
}
func main(){
 dir:=flag.String("data","data","verified finals");root:=flag.String("captures","run_evidence/halftime-captures","capture directory");out:=flag.String("out","run_evidence/halftime-grades/report.json","report");flag.Parse()
 paths,e:=filepath.Glob(filepath.Join(*root,"*.json"));if e!=nil{panic(e)}
 now:=time.Now().UTC();r:=report{Policy:policy,AsOf:now.Format(time.RFC3339Nano),Files:len(paths),Scores:[]score{},Note:"First available valid capture per question across downloaded receipts; missing/expired captures may reduce coverage. Mean accuracy only."}
 var all []row
 for _,p:=range paths{b,e:=os.ReadFile(p);if e!=nil{panic(e)};var a artifact;if e=json.Unmarshal(b,&a);e!=nil{panic(e)};if a.Policy!=policy{panic("wrong policy")};for _,v:=range a.Rows{at,_:=time.Parse(time.RFC3339Nano,v.CapturedAt);if !validate(v,a)||at.After(now){panic("invalid capture "+p)};all=append(all,v)}}
 rows,repeats,e:=first(all);if e!=nil{panic(e)};r.FirstCaptures,r.Repeated=len(rows),repeats
 ix,e:=settlement.Load(*dir);if e!=nil{panic(e)}
 r.ProbabilityScores=gradeProbabilities(rows,ix,now)
 r.MarginScores=gradeMargins(rows,ix,now)
 groups:=map[string]*score{}
 for _,v:=range rows{
  p:=v.Question;g:=ix.Grade(p,0);m,ok:=ix.VerifiedMinutes(p);at,_:=time.Parse(time.RFC3339Nano,v.CapturedAt);final,fe:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
  verified:=g.Verified()&&ok&&fe==nil&&final.After(at)&&!final.After(now)&&finite(m)&&m>=v.FirstHalfMinutes&&m<=70&&finite(g.Actual)&&g.Actual>=v.FirstHalfTotal
  for _,scope:=range []string{"all",p.Stat,"day/"+p.Date}{
   s:=groups[scope];if s==nil{s=&score{Scope:scope,days:map[string]bool{}};groups[scope]=s}
   if !verified{s.Pending++;continue};s.N++;s.days[p.Date]=true
   s.PregameMAE+=math.Abs(g.Actual-p.ProjMean);s.WorkloadMAE+=math.Abs(g.Actual-v.WorkloadMean);s.AdaptiveMAE+=math.Abs(g.Actual-v.AdaptiveMean);s.RemainingMinutesMAE+=math.Abs(m-v.FirstHalfMinutes-v.RemainingMinutes)
  }
 }
 names:=[]string{};for k:=range groups{names=append(names,k)};sort.Strings(names)
 for _,k:=range names{s:=groups[k];s.Dates=len(s.days);if s.N>0{n:=float64(s.N);s.PregameMAE/=n;s.WorkloadMAE/=n;s.AdaptiveMAE/=n;s.RemainingMinutesMAE/=n};r.Scores=append(r.Scores,*s)}
 b,e:=json.MarshalIndent(r,"","  ");if e!=nil{panic(e)};if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)};if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 fmt.Printf("Halftime research: %d receipts, %d first questions, %d repeated polls\n",r.Files,r.FirstCaptures,r.Repeated)
}
