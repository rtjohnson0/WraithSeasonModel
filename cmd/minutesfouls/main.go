// minutesfouls tests historical personal-foul exposure risk, not injury causes
// or the exact time at which foul trouble occurred.
package main

import(
 "bufio"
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
 "propsmodel/internal/v3"
)
type Box struct{
 Game,Player,Team int
 Date string
 At time.Time
 Minutes float64
 Fouls int
}
type rawBox struct{
 Endpoint string `json:"_stats_endpoint"`
 Fetched string `json:"_stats_fetched_at"`
 Period *int `json:"period"`
 Min json.RawMessage `json:"min"`
 PF *int `json:"pf"`
 Game struct{ID int;Date,Status string;Home int `json:"home_team_id"`;Away int `json:"visitor_team_id"`}
 Player,Team struct{ID int}
}
func finite(x float64)bool{return !math.IsNaN(x)&&!math.IsInf(x,0)}
func decode(raw []byte)(Box,bool){
 var r rawBox
 if json.Unmarshal(raw,&r)!=nil||r.Endpoint!="/nba/v1/stats"||r.Game.Status!="Final"||(r.Period!=nil&&*r.Period!=0)||r.Game.ID<=0||r.Player.ID<=0||r.Team.ID<=0||(r.Team.ID!=r.Game.Home&&r.Team.ID!=r.Game.Away)||r.PF==nil||*r.PF<0||*r.PF>6{return Box{},false}
 date:=data.NormalizeDate(r.Game.Date);d,e:=time.Parse("2006-01-02",date)
 at,z:=time.Parse(time.RFC3339Nano,r.Fetched);m:=data.ParseMinutes(r.Min)
 if e!=nil||z!=nil||at.Before(d)||!finite(m)||m<=0||m>70{return Box{},false}
 return Box{r.Game.ID,r.Player.ID,r.Team.ID,date,at,m,*r.PF},true
}
func load(dir string)([]Box,error){
 paths,e:=filepath.Glob(filepath.Join(dir,"stats_*.jsonl"));if e!=nil{return nil,e}
 var out []Box
 for _,p:=range paths{
  f,e:=os.Open(p);if e!=nil{return nil,e};sc:=bufio.NewScanner(f);sc.Buffer(make([]byte,65536),1<<24)
  for sc.Scan(){if b,ok:=decode([]byte(strings.TrimPrefix(sc.Text(),"\ufeff")));ok{out=append(out,b)}}
  e=sc.Err();f.Close();if e!=nil{return nil,e}
 }
 return out,nil
}
type Profile struct{
 N int
 Minutes float64
 Fouls int
}
func add(p Profile,b Box)Profile{p.N++;p.Minutes+=b.Minutes;p.Fouls+=b.Fouls;return p}
type Fit struct{League Profile;Players map[int]Profile}
func fit(boxes []Box,date string,at time.Time)Fit{
 f:=Fit{Players:map[int]Profile{}}
 latest:=map[[2]int]Box{};ambiguous:=map[[2]int]bool{}
 for _,b:=range boxes{
  if b.Date>=date||!b.At.Before(at)||at.Sub(b.At)>120*24*time.Hour||data.DayNumber(date)-data.DayNumber(b.Date)>120{continue}
  k:=[2]int{b.Game,b.Player}
  old,ok:=latest[k]
  if !ok||b.At.After(old.At){latest[k]=b;ambiguous[k]=false}else if b.At.Equal(old.At)&&(b.Fouls!=old.Fouls||b.Minutes!=old.Minutes||b.Team!=old.Team){ambiguous[k]=true}
 }
 keys:=make([][2]int,0,len(latest));for k:=range latest{keys=append(keys,k)}
 sort.Slice(keys,func(i,j int)bool{if keys[i][0]!=keys[j][0]{return keys[i][0]<keys[j][0]};return keys[i][1]<keys[j][1]})
 for _,k:=range keys{
  if ambiguous[k]{continue};b:=latest[k];f.League=add(f.League,b);f.Players[b.Player]=add(f.Players[b.Player],b)
 }
 return f
}
// A Poisson model is an explicit initial approximation, not a simulation of
// foul calls, fouling out, or a causal estimate of minutes lost.
func fivePlus(lambda float64)float64{
 if lambda<=0{return 0}
 term:=math.Exp(-lambda);sum:=term
 for k:=1;k<=4;k++{term*=lambda/float64(k);sum+=term}
 return math.Max(0,math.Min(1,1-sum))
}
func (f Fit)predict(player int,m float64)(float64,float64,bool){
 if f.League.N<500||f.League.Minutes<=0||!finite(m)||m<=0||m>48{return 0,0,false}
 prior:=float64(f.League.Fouls)/f.League.Minutes;p:=f.Players[player]
 if p.N<5{return 0,0,false}
 // 300 minutes of league prior to stabilize personal foul-rate estimates.
 rate:=(float64(p.Fouls)+300*prior)/(p.Minutes+300)
 return fivePlus(prior*m),fivePlus(rate*m),true
}
type Score struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 Dates int `json:"dates"`
 HighFoulEvents int `json:"highFoulEvents"`
 BaseBrier float64 `json:"baseBrier"`
 PlayerBrier float64 `json:"playerBrier"`
 HighFoulShort int `json:"highFoulShortWorkloads"`
 OtherShort int `json:"otherShortWorkloads"`
 days map[string]bool
}
func evaluate(dir string,boxes []Box)([]Score,error){
 var out []Score
 // Select latest final versions for labels only; training selects the version
 // actually available before the forecast. Never use the target's PF as input.
 latest:=map[[2]int]Box{};ambiguous:=map[[2]int]bool{}
 for _,b:=range boxes{k:=[2]int{b.Game,b.Player};old,ok:=latest[k];if !ok||b.At.After(old.At){latest[k]=b;ambiguous[k]=false}else if b.At.Equal(old.At)&&(b.Fouls!=old.Fouls||b.Minutes!=old.Minutes||b.Team!=old.Team){ambiguous[k]=true}}
 for _,spec:=range [][3]string{{v3.JointLogFile,v3.JointSettledFile,"joint"},{v3.ProductionLogFile,v3.ProductionSettledFile,"production"}}{
  forecasts,e:=v3.Read[v3.Forecast](filepath.Join(dir,spec[0]));if e!=nil{return nil,e}
  grades,e:=v3.Read[v3.Result](filepath.Join(dir,spec[1]));if e!=nil{return nil,e}
  key:=func(f v3.Forecast)string{return fmt.Sprintf("%s/%d/%d/%s/%s/%g/%s",f.Date,f.GameID,f.PlayerID,f.Stat,f.LoggedAt,f.Line,f.Side)}
  byKey:=map[string]v3.Result{};for _,g:=range grades{byKey[key(g.Forecast)]=g}
  sort.SliceStable(forecasts,func(i,j int)bool{a,b:=forecasts[i],forecasts[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
  seen:=map[[2]int]bool{};fits:=map[string]Fit{};groups:=map[string]*Score{}
  for _,f:=range forecasts{
   if !v3.Valid(f){continue}
   k:=[2]int{f.GameID,f.PlayerID};if seen[k]{continue};seen[k]=true
   b,ok:=latest[k];r,found:=byKey[key(f)]
   if !ok||ambiguous[k]||!found||b.Date!=f.Date||!r.Grade.Verified()||r.Grade.GameID!=f.GameID||r.Grade.PlayerID!=f.PlayerID||r.Grade.LoggedAt!=f.LoggedAt||r.Grade.Stat!=f.Stat||r.Grade.Side!=f.Side||r.Grade.Line!=f.Line||r.Grade.SourceTeamID!=b.Team||r.ActualMinutes==nil||math.Abs(*r.ActualMinutes-b.Minutes)>1e-8{continue}
   at,e:=time.Parse(time.RFC3339Nano,f.LoggedAt);tip,t:=time.Parse(time.RFC3339Nano,f.Tip);final,z:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt)
   if e!=nil||t!=nil||z!=nil||!at.Before(tip)||b.At.Before(tip)||!b.At.Equal(final){continue}
   model,ok:=fits[f.Date];if !ok{model=fit(boxes,f.Date,at);fits[f.Date]=model}
   p,q,ok:=model.predict(f.PlayerID,f.ProjMin);if !ok{continue}
   y:=0.;if b.Fouls>=5{y=1}
   band:="32+";if f.ProjMin<20{band="under20"}else if f.ProjMin<26{band="20-26"}else if f.ProjMin<32{band="26-32"}
   for _,scope:=range []string{spec[2]+"/all",spec[2]+"/"+band}{
    s:=groups[scope];if s==nil{s=&Score{Scope:scope,days:map[string]bool{}};groups[scope]=s}
    s.N++;s.days[f.Date]=true;s.Dates=len(s.days);s.HighFoulEvents+=int(y)
    s.BaseBrier+=(p-y)*(p-y);s.PlayerBrier+=(q-y)*(q-y)
    if b.Minutes<f.ProjMin*.5{if y==1{s.HighFoulShort++}else{s.OtherShort++}}
   }
  }
  names:=[]string{};for k:=range groups{names=append(names,k)};sort.Strings(names)
  for _,k:=range names{s:=groups[k];n:=float64(s.N);s.BaseBrier/=n;s.PlayerBrier/=n;out=append(out,*s)}
 }
 return out,nil
}
func main(){
 dir:=flag.String("data","data","frozen boxes/forecasts");out:=flag.String("out","run_evidence/minutesfouls/report.json","read-only foul-risk research");flag.Parse()
 rows,e:=load(*dir);if e!=nil{panic(e)}
 scores,e:=evaluate(*dir,rows);if e!=nil{panic(e)}
 report:=struct{Policy string;BoxVersions int;Scores []Score;Note string}{"minutes-personal-foul-risk-v1",len(rows),scores,"Full-game five-plus personal fouls, conditional on participation. Not timing of foul trouble, fouling-out probability, injury cause, or a validated minutes reduction. Prior data only. No production changes."}
 b,e:=json.MarshalIndent(report,"","  ");if e!=nil{panic(e)}
 if e=os.MkdirAll(filepath.Dir(*out),0755);e!=nil{panic(e)}
 if e=os.WriteFile(*out,append(b,'\n'),0644);e!=nil{panic(e)}
 fmt.Printf("Foul exposure study: %d valid box versions; %d matched score groups\n",len(rows),len(scores))
}
