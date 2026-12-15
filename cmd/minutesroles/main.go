// minutesroles joins postgame starter and fourth-quarter labels to frozen
// pregame decisions. Actual starting status is an outcome, never a live input.
package main

import(
 "encoding/json"
 "flag"
 "fmt"
 "math"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "time"
 "propsmodel/internal/data"
 "propsmodel/internal/opportunity"
 "propsmodel/internal/picklog"
 "propsmodel/internal/rotation"
 "propsmodel/internal/settlement"
)
type label struct{
 Schema int
 CapturedAt string
 Game struct{ID int;Date,Status string;Home struct{ID int}`json:"home_team"`;Away struct{ID int}`json:"visitor_team"`}
 ActualLineups []struct{GameID int`json:"game_id"`;Starter *bool;Player,Team struct{ID int}}
 FourthQuarter []struct{Period *int;Game,Player,Team struct{ID int};Min json.RawMessage}
}
type Role struct{
 Player,Team,Game int
 Date string
 Captured time.Time
 Starter bool
 Q4 float64
}
func finite(x float64)bool{return !math.IsNaN(x)&&!math.IsInf(x,0)}
func clamp(x,a,b float64)float64{return math.Max(a,math.Min(b,x))}
func loadLabels(root string)(map[[2]int]Role,error){
 files,e:=filepath.Glob(filepath.Join(root,"*.json"));if e!=nil{return nil,e}
 out:=map[[2]int]Role{}
 for _,path:=range files{
  b,e:=os.ReadFile(path);if e!=nil{return nil,e}
  var l label;if e=json.Unmarshal(b,&l);e!=nil{return nil,e}
  at,e:=time.Parse(time.RFC3339Nano,l.CapturedAt);if e!=nil||l.Schema!=1||l.Game.Status!="Final"||l.Game.ID<=0||l.Game.Home.ID<=0||l.Game.Away.ID<=0||l.Game.Home.ID==l.Game.Away.ID{continue}
  if _,e:=time.Parse("2006-01-02",l.Game.Date);e!=nil{continue}
  starts:=map[int]int{};rows:=map[int]Role{};valid:=true
  teamOK:=func(t int)bool{return t==l.Game.Home.ID||t==l.Game.Away.ID}
  for _,r:=range l.ActualLineups{
   if r.GameID!=l.Game.ID||r.Starter==nil||!teamOK(r.Team.ID)||r.Player.ID<=0||rows[r.Player.ID].Player>0{valid=false;break}
   rows[r.Player.ID]=Role{r.Player.ID,r.Team.ID,l.Game.ID,l.Game.Date,at,*r.Starter,0}
   if *r.Starter{starts[r.Team.ID]++}
  }
  if !valid||starts[l.Game.Home.ID]!=5||starts[l.Game.Away.ID]!=5{continue}
  mins:=map[int]float64{};sum:=map[int]float64{}
  for _,r:=range l.FourthQuarter{
   m:=data.ParseMinutes(r.Min)
   if r.Game.ID!=l.Game.ID||(r.Period!=nil&&*r.Period!=4)||!teamOK(r.Team.ID)||r.Player.ID<=0||rows[r.Player.ID].Team!=r.Team.ID||!finite(m)||m<0||m>12||len(r.Min)==0||string(r.Min)=="null"||string(r.Min)=="\"\""{valid=false;break}
   if _,ok:=mins[r.Player.ID];ok{valid=false;break}
   mins[r.Player.ID]=m;sum[r.Team.ID]+=m
  }
  if !valid||sum[l.Game.Home.ID]<59||sum[l.Game.Home.ID]>61||sum[l.Game.Away.ID]<59||sum[l.Game.Away.ID]>61{continue}
  // Only explicit period rows are joined. Omitted rows are unknown, not 0.
  for id,m:=range mins{r:=rows[id];r.Q4=m;out[[2]int{r.Game,r.Player}]=r}
 }
 return out,nil
}
type Box struct{Role;Minutes float64;Final time.Time;Margin float64}
type boxKey struct{Game,Player int}
func attachBoxes(dir string,roles map[[2]int]Role)([]Box,error){
 rows,e:=data.LoadStatsResearchDir(dir);if e!=nil{return nil,e}
 out:=[]Box{};seen:=map[boxKey]bool{}
 for _,g:=range rows{
  r,ok:=roles[[2]int{g.GameID,g.PlayerID}];if !ok||r.Team!=g.TeamID||r.Date!=g.Date||!g.SourceFinal||!g.BoxScoreComplete||!g.AnalyticsReady||!finite(g.Minutes)||g.Minutes<=0||g.Minutes>70||r.Q4>g.Minutes+.1{continue}
  at,e:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt);if e!=nil{continue}
  k:=boxKey{g.GameID,g.PlayerID};if seen[k]{continue};seen[k]=true
  out=append(out,Box{r,g.Minutes,at,math.Abs(g.FinalHomeScore-g.FinalAwayScore)})
 }
 sort.Slice(out,func(i,j int)bool{a,b:=out[i],out[j];if a.Date!=b.Date{return a.Date<b.Date};if a.Game!=b.Game{return a.Game<b.Game};return a.Player<b.Player})
 return out,nil
}
type Aggregate struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 MeanMinutes float64 `json:"meanMinutes"`
 MeanQ4 float64 `json:"meanQ4"`
}
func describe(rows []Box)[]Aggregate{
 groups:=map[string]*Aggregate{}
 for _,b:=range rows{
  role:="bench";if b.Starter{role="starter"}
  margin:="margin-under15";if b.Margin>=15{margin="margin15plus"}
  for _,key:=range []string{role,role+"/"+margin,fmt.Sprintf("team/%d/%s",b.Team,role),fmt.Sprintf("player/%d/%d/%s",b.Team,b.Player,role)}{
   s:=groups[key];if s==nil{s=&Aggregate{Scope:key};groups[key]=s};s.N++;s.MeanMinutes+=b.Minutes;s.MeanQ4+=b.Q4
  }
 }
 keys:=[]string{};for k:=range groups{keys=append(keys,k)};sort.Strings(keys)
 out:=[]Aggregate{};for _,k:=range keys{s:=groups[k];s.MeanMinutes/=float64(s.N);s.MeanQ4/=float64(s.N);out=append(out,*s)}
 return out
}
func expectedRole(f picklog.Entry,team int,at time.Time)(bool,string,bool){
 if f.Rotation==nil{return false,"",false}
 var best *opportunity.Projected
 for _,l:=range f.Rotation.PregameLineups{
  if l.Game!=f.GameID||l.Team!=team||len(l.Lineup)!=5||(l.Status!="expected"&&l.Status!="confirmed"){continue}
  captured,e:=time.Parse(time.RFC3339Nano,l.Captured);updated,u:=time.Parse(time.RFC3339Nano,l.Updated)
  if e!=nil||u!=nil||captured.After(at)||updated.After(captured)||at.Sub(captured)>30*time.Minute{continue}
  seen,slots:=map[int]bool{},map[string]bool{};valid:=true
  for _,p:=range l.Lineup{if p.Player.ID<=0||seen[p.Player.ID]||slots[p.Position]||!strings.Contains("|PG|SG|SF|PF|C|","|"+p.Position+"|"){valid=false;break};seen[p.Player.ID]=true;slots[p.Position]=true}
  if !valid{continue}
  if best==nil||l.Captured>best.Captured{copy:=l;best=&copy}
 }
 if best==nil{return false,"",false}
 for _,p:=range best.Lineup{if p.Player.ID==f.PlayerID{return true,best.Status,true}}
 return false,best.Status,true
}
type Result struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 RoleCorrect int `json:"roleCorrect"`
 CandidateN int `json:"candidateN"`
 BaseMAE float64 `json:"baseMAE"`
 CandidateMAE float64 `json:"candidateMAE"`
}
func compare(dir string,rows []Box)([]Result,error){
 entries,e:=picklog.Load(filepath.Join(dir,"v2_guardedlog.jsonl"));if e!=nil{return nil,e}
 if len(entries)==0{return nil,nil}
 ix,e:=settlement.Load(dir);if e!=nil{return nil,e}
 byGame:=map[[2]int]Box{};history:=map[[2]int][]Box{}
 for _,b:=range rows{byGame[[2]int{b.Game,b.Player}]=b;history[[2]int{b.Team,b.Player}]=append(history[[2]int{b.Team,b.Player}],b)}
 sort.SliceStable(entries,func(i,j int)bool{a,b:=entries[i],entries[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return a.Stat<b.Stat})
 seen:=map[[2]int]bool{};groups:=map[string]*Result{}
 for _,f:=range entries{
  at,e:=time.Parse(time.RFC3339Nano,f.LoggedAt);tip,t:=time.Parse(time.RFC3339Nano,f.Tip)
  q,qe:=time.Parse(time.RFC3339Nano,f.QuoteAt);u,ue:=time.Parse(time.RFC3339Nano,f.SourceUpdatedAt)
  if e!=nil||t!=nil||qe!=nil||ue!=nil||!at.Before(tip)||q.After(at)||u.After(at)||at.Sub(q)>30*time.Minute||at.Sub(u)>6*time.Hour||!f.Verified()||f.Rotation==nil||f.Rotation.Policy!=rotation.GuardedPolicy||!finite(f.ProjMin)||f.ProjMin<=0||f.ProjMin>48{continue}
  k:=[2]int{f.GameID,f.PlayerID};if seen[k]{continue};seen[k]=true
  b,ok:=byGame[k];if !ok||b.Date!=f.Date{continue}
  g:=ix.Grade(f,0);if !g.Verified()||g.SourceTeamID!=b.Team||g.SourceFetchedAt!=b.Final.Format(time.RFC3339Nano)&&!b.Final.Equal(parse(g.SourceFetchedAt)){continue}
  m,ok:=ix.VerifiedMinutes(f);if !ok||math.Abs(m-b.Minutes)>1e-6{continue}
  starter,status,ok:=expectedRole(f,b.Team,at);if !ok{continue}
  role:="bench";if starter{role="starter"}
  prior:=[]float64{}
  for _,h:=range history[[2]int{b.Team,b.Player}]{
   if h.Date<f.Date&&h.Starter==starter&&h.Captured.Before(at)&&h.Final.Before(at)&&at.Sub(h.Final)<90*24*time.Hour{prior=append(prior,h.Minutes)}
  }
  // The target game's actual role only grades the pregame expected role.
  // Earlier actual role labels may inform a future expectation, not an old one.
  candidate:=f.ProjMin
  if len(prior)>=5{
   sort.Float64s(prior);median:=prior[len(prior)/2];if len(prior)%2==0{median=(median+prior[len(prior)/2-1])/2}
   candidate=clamp(f.ProjMin+clamp(.5*(median-f.ProjMin),-4,4),1,48)
  }
  for _,name:=range []string{"all",status,role,status+"/"+role}{
   s:=groups[name];if s==nil{s=&Result{Scope:name};groups[name]=s};s.N++;if starter==b.Starter{s.RoleCorrect++}
   if len(prior)>=5{s.CandidateN++;s.BaseMAE+=math.Abs(b.Minutes-f.ProjMin);s.CandidateMAE+=math.Abs(b.Minutes-candidate)}
  }
 }
 keys:=[]string{};for k:=range groups{keys=append(keys,k)};sort.Strings(keys)
 out:=[]Result{};for _,k:=range keys{s:=groups[k];if s.CandidateN>0{s.BaseMAE/=float64(s.CandidateN);s.CandidateMAE/=float64(s.CandidateN)};out=append(out,*s)}
 return out,nil
}
func parse(s string)time.Time{t,_:=time.Parse(time.RFC3339Nano,s);return t}
func main(){
 dir:=flag.String("data","data","frozen forecast and box directory");root:=flag.String("labels","data/minutes_context","actual postgame label cache");out:=flag.String("out","run_evidence/minutesroles/report.json","research report");flag.Parse()
 labels,e:=loadLabels(*root);if e!=nil{panic(e)}
 rows,e:=attachBoxes(*dir,labels);if e!=nil{panic(e)}
 result,e:=compare(*dir,rows);if e!=nil{panic(e)}
 report:=struct{Labels,PlayerGames int;Descriptions []Aggregate;ExpectedRole []Result;Note string}{len(labels),len(rows),describe(rows),result,"Final-margin groups are descriptive, not pregame inputs. Candidate requires older role labels already captured before original forecast; backfilled labels cannot train old questions. Team groups are not coach identity."}
 b,e:=json.MarshalIndent(report,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)}
 if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 fmt.Printf("Minutes role study: %d joined player-games\n",len(rows))
}
