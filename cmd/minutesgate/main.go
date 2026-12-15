// minutesgate evaluates prospectively frozen workload challengers. It writes
// a readiness receipt, not a live configuration or production model.
package main

import(
 "encoding/json"
 "flag"
 "fmt"
 "math"
 "os"
 "path/filepath"
 "sort"
 "time"
 "propsmodel/internal/v3"
 "propsmodel/internal/picklog"
)
const Policy="minutes-forward-promotion-gate-v1"
// Fixed before evaluation: dates already observed while developing the
// candidates cannot satisfy the prospective promotion requirement.
const FirstDate="2026-12-16"
const MinPlayers=300
const MinDates=14
type Eval struct{
 N int `json:"n"`
 BaseMAE float64 `json:"baseMAE"`
 TestMAE float64 `json:"testMAE"`
 BaseRMSE float64 `json:"baseRMSE"`
 TestRMSE float64 `json:"testRMSE"`
}
type PropEval struct{
 N int `json:"n"`
 BaseLoss float64 `json:"baseLoss"`
 TestLoss float64 `json:"testLoss"`
}
type Gate struct{
 Policy string `json:"policy"`
 Revision string `json:"revision"`
 Method string `json:"method"`
 Since string `json:"since"`
 Dates int `json:"dates"`
 ImprovedDates int `json:"improvedDates"`
 Minutes Eval `json:"minutes"`
 WorkloadBands map[string]Eval `json:"workloadBands"`
 Props map[string]PropEval `json:"props"`
 Eligible bool `json:"eligibleForPromotionReview"`
 Reasons []string `json:"reasons"`
}
type Observation struct{
 Date,PlayerGame,Question,Stat string
 Baseline,Test,Actual,P,Q,Y float64
 Push bool
}
func finite(x float64)bool{return !math.IsNaN(x)&&!math.IsInf(x,0)}
func add(e Eval,a,b float64)Eval{e.N++;e.BaseMAE+=math.Abs(a);e.TestMAE+=math.Abs(b);e.BaseRMSE+=a*a;e.TestRMSE+=b*b;return e}
func finish(e Eval)Eval{if e.N>0{n:=float64(e.N);e.BaseMAE/=n;e.TestMAE/=n;e.BaseRMSE=math.Sqrt(e.BaseRMSE/n);e.TestRMSE=math.Sqrt(e.TestRMSE/n)};return e}
func loss(p,y float64)float64{p=math.Max(.001,math.Min(.999,p));return -y*math.Log(p)-(1-y)*math.Log1p(-p)}
func addProp(e PropEval,p,q,y float64)PropEval{e.N++;e.BaseLoss+=loss(p,y);e.TestLoss+=loss(q,y);return e}
func band(m float64)string{if m<20{return "under20"};if m<26{return "20-26"};if m<32{return "26-32"};return "32+"}
func evaluate(rows []Observation,rev,method string)Gate{
 g:=Gate{Policy:Policy,Revision:rev,Method:method,Since:FirstDate,WorkloadBands:map[string]Eval{},Props:map[string]PropEval{},Reasons:[]string{}}
 days:=map[string]Eval{};players,questions:=map[string]bool{},map[string]bool{}
 for _,r:=range rows{
  if r.Date<FirstDate||r.PlayerGame==""||r.Question==""||!finite(r.Baseline)||!finite(r.Test)||!finite(r.Actual)||r.Baseline<=0||r.Baseline>48||r.Test<=0||r.Test>48||r.Actual<=0||r.Actual>70{continue}
  if !players[r.PlayerGame]{
   players[r.PlayerGame]=true;a,b:=r.Actual-r.Baseline,r.Actual-r.Test
   g.Minutes=add(g.Minutes,a,b);days[r.Date]=add(days[r.Date],a,b);k:=band(r.Baseline);g.WorkloadBands[k]=add(g.WorkloadBands[k],a,b)
  }
  if !r.Push&&!questions[r.Question]&&finite(r.P)&&finite(r.Q)&&r.P>=0&&r.P<=1&&r.Q>=0&&r.Q<=1&&(r.Y==0||r.Y==1){
   questions[r.Question]=true
   for _,k:=range []string{"all",r.Stat}{g.Props[k]=addProp(g.Props[k],r.P,r.Q,r.Y)}
  }
 }
 g.Dates=len(days);for _,v:=range days{if v.TestMAE<v.BaseMAE{g.ImprovedDates++}}
 g.Minutes=finish(g.Minutes)
 for k,v:=range g.WorkloadBands{g.WorkloadBands[k]=finish(v)}
 for k,v:=range g.Props{n:=float64(v.N);v.BaseLoss/=n;v.TestLoss/=n;g.Props[k]=v}
 if g.Minutes.N<MinPlayers||g.Dates<MinDates{g.Reasons=append(g.Reasons,"Insufficient prospective player-games or dates")}
 if g.Minutes.BaseMAE<=0||g.Minutes.TestMAE>g.Minutes.BaseMAE*.97{g.Reasons=append(g.Reasons,"MAE improvement below 3%")}
 if g.Minutes.BaseRMSE<=0||g.Minutes.TestRMSE>g.Minutes.BaseRMSE*.97{g.Reasons=append(g.Reasons,"RMSE improvement below 3%")}
 if g.ImprovedDates*3<g.Dates*2{g.Reasons=append(g.Reasons,"Improvement on fewer than two-thirds of dates")}
 p:=g.Props["all"];if p.N<300||p.TestLoss>p.BaseLoss{g.Reasons=append(g.Reasons,"Insufficient matched prop evidence or worse overall log loss")}
 for k,v:=range g.WorkloadBands{if v.N>=50&&v.TestMAE>v.BaseMAE*1.05{g.Reasons=append(g.Reasons,"Workload band regression: "+k)}}
 for k,v:=range g.Props{if k!="all"&&v.N>=100&&v.TestLoss>v.BaseLoss+.005{g.Reasons=append(g.Reasons,"Prop-market log loss regression: "+k)}}
 sort.Strings(g.Reasons);g.Eligible=len(g.Reasons)==0
 return g
}
func validGrade(f v3.Forecast,g picklog.Settled,at time.Time)bool{
 final,e:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt);tip,t:=time.Parse(time.RFC3339Nano,f.Tip)
 if e!=nil||t!=nil||final.Before(tip)||!final.Before(at)||!g.Verified()||g.GameID!=f.GameID||g.PlayerID!=f.PlayerID||g.Stat!=f.Stat||g.LoggedAt!=f.LoggedAt||g.Side!=f.Side||g.Line!=f.Line||g.Odds!=f.Odds||g.Book!=f.Book||!finite(g.Actual){return false}
 if g.Actual==f.Line{return g.Result=="PUSH"}
 win:=(f.Side=="OVER"&&g.Actual>f.Line)||(f.Side=="UNDER"&&g.Actual<f.Line)
 return (win&&g.Result=="WIN")||(!win&&g.Result=="LOSS")
}
func collect(dir string,at time.Time)([]Gate,error){
 var out []Gate
 for _,spec:=range [][3]string{{v3.JointLogFile,v3.JointSettledFile,"joint"},{v3.ProductionLogFile,v3.ProductionSettledFile,"production"}}{
  forecasts,e:=v3.Read[v3.Forecast](filepath.Join(dir,spec[0]));if e!=nil{return nil,e}
  settled,e:=v3.Read[v3.Result](filepath.Join(dir,spec[1]));if e!=nil{return nil,e}
  key:=func(f v3.Forecast)string{return fmt.Sprintf("%s/%d/%d/%s/%s/%g/%s",f.Date,f.GameID,f.PlayerID,f.Stat,f.LoggedAt,f.Line,f.Side)}
  byKey:=map[string]v3.Result{};for _,r:=range settled{byKey[key(r.Forecast)]=r}
  sort.SliceStable(forecasts,func(i,j int)bool{a,b:=forecasts[i],forecasts[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  groups:=map[string][]Observation{}
  seen:=map[string]bool{}
  for _,f:=range forecasts{
   if f.Date<FirstDate||!v3.Valid(f){continue}
   player:=fmt.Sprintf("%s/%d/%d",f.Date,f.GameID,f.PlayerID);question:=player+"/"+f.Stat
   if seen[question]{continue};seen[question]=true
   if f.Next==nil{continue}
   r,ok:=byKey[key(f)];if !ok||r.ActualMinutes==nil||!validGrade(f,r.Grade,at){continue}
   y:=0.;if r.Grade.Actual>f.Line{y=1}
   add:=func(method string,m,p float64){
    groups[method]=append(groups[method],Observation{f.Date,player,question,f.Stat,f.ProjMin,m,*r.ActualMinutes,f.Variants["full"],p,y,r.Grade.Result=="PUSH"})
   }
   if s:=f.Next.WorkloadShadow;s!=nil{add("persistent-role",s.TargetMinutes,s.Over)}
   if s:=f.Next.StarterWorkload;s!=nil{add("starter-absence",s.TargetMinutes,s.Over)}
   if s:=f.Next.TeamWorkload;s!=nil{add("conserved-team",s.Target,s.Over)}
 if s:=f.Next.LearnedMinutes;s!=nil{add("learned-residual",s.Target,s.Over)}
 if s:=f.Next.LearnedTeam;s!=nil{add("learned-team",s.Target,s.Over)}
  }
  for _,method:=range []string{"persistent-role","starter-absence","conserved-team","learned-residual","learned-team"}{out=append(out,evaluate(groups[method],spec[2],method))}
 }
 return out,nil
}
func main(){
 dir:=flag.String("data","data","frozen records");out:=flag.String("out","run_evidence/minutesgate/receipt.json","readiness receipt");flag.Parse()
 at:=time.Now().UTC();rows,e:=collect(*dir,at);if e!=nil{panic(e)}
 report:=struct{Policy string;At time.Time;Gates []Gate;Note string}{Policy,at,rows,"Readiness only. No model weights, selection rules, ledger revisions or active forecasts are modified. Correlated player-games are not independent evidence."}
 b,e:=json.MarshalIndent(report,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)}
 if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 fmt.Println("Minutes promotion readiness:",len(rows),"separate candidate/revision gates")
}
