// Command halftime captures a lightweight in-progress scoreboard and optional
// verified *post-tip* full-game sportsbook quotes for original pregame picks.
// It does not modify pregame pick logs, trained stats or selection rules.
package main

import (
 "encoding/json"
 "flag"
 "fmt"
 "math"
 "net/url"
 "os"
 "path/filepath"
 "sort"
 "strconv"
 "strings"
 "time"
 "propsmodel/internal/bdl"
 "propsmodel/internal/boardstate"
 "propsmodel/internal/data"
 "propsmodel/internal/picklog"
 "propsmodel/internal/props"
 "propsmodel/internal/v3"
)

type Game struct { HomeID, AwayID int; HomeScore, AwayScore *float64; ID int `json:"id"`; Status string `json:"status"`; Date string `json:"date"` }
type StatLine struct {
 Availability string `json:"availability,omitempty"`
 TeamID int `json:"team_id,omitempty"`
 GameID int `json:"game_id"`
 PlayerID int `json:"player_id"`
 Period int `json:"period"`
 Minutes *float64 `json:"minutes,omitempty"`
 Points float64 `json:"points"`
 Rebounds float64 `json:"rebounds"`
 Assists float64 `json:"assists"`
 Threes float64 `json:"threes"`
}
type Offer struct {
 Book string `json:"book"`
 Line float64 `json:"line"`
 OverOdds int `json:"overOdds"`
 UnderOdds int `json:"underOdds"`
 OverMarketProb float64 `json:"overMarketProb"`
 UnderMarketProb float64 `json:"underMarketProb"`
 UpdatedAt string `json:"updatedAt"`
}
type Box struct { Points float64 `json:"points"`; Rebounds float64 `json:"rebounds"`; Assists float64 `json:"assists"`; Threes float64 `json:"threes"` }
type Progress struct {
 Availability string `json:"availability,omitempty"`
 Research *HalftimeResearch `json:"-"`
 Model string `json:"model"`
 GameID int `json:"gameId"`
 Player string `json:"player"`
 Stat string `json:"stat"`
 OriginalLine float64 `json:"originalLine"`
 OriginalSide string `json:"originalSide"`
 OriginalOdds int `json:"originalOdds"`
 OriginalProb float64 `json:"originalPregameProb"`
 OriginalAt string `json:"originalAt"`
 Tip string `json:"tip"`
 Matchup string `json:"matchup"`
 GameStatus string `json:"gameStatus"`
 Current float64 `json:"current"`
 ActualMinutes *float64 `json:"actualMinutes,omitempty"`
 RemainingToOver int `json:"remainingToOver"`
 AtOrAboveLine bool `json:"atOrAboveLine"`
 HasLiveStats bool `json:"hasLiveStats"`
 Box *Box `json:"box,omitempty"`
 HalftimeBox *Box `json:"halftimeBox,omitempty"`
 Live *Offer `json:"live,omitempty"`
}
type Report struct { Schema int `json:"schema"`; Date string `json:"date"`; CapturedAt string `json:"capturedAt"`; DataStatus string `json:"dataStatus"`; Plays []Progress `json:"plays"` }

func probability(american int) float64 {
 if american > 0 {return 100/float64(100+american)}
 if american < 0 {return float64(-american)/float64(100-american)}
 return 0
}
func noVig(over,under int)(float64,float64) {
 a,b:=probability(over),probability(under)
 if a==0||b==0{return 0,0}
 return a/(a+b),b/(a+b)
}
func thresholdRemaining(line,current float64) int {
 // Strict O: at 6.5 with 4 assists -> 3 more; at 7 with 4 -> 4 more.
 r:=int(math.Floor(line-current))+1
 if r<0{return 0}
 return r
}
func running(status string) bool {
 s:=strings.ToLower(strings.TrimSpace(status))
 if s==""||strings.Contains(s,"final")||strings.Contains(s,"postpon")||strings.Contains(s,"cancel")||strings.Contains(s,"scheduled")||strings.Contains(s,"pre-game")||s=="not started" {return false}
 return strings.Contains(s,"half")||strings.Contains(s,"quarter")||strings.Contains(s,"qtr")||strings.Contains(s,"in progress")||strings.Contains(s,"end of")||strings.Contains(s,"overtime")||strings.Contains(s," ot")
}
func halftime(status string) bool {
 s:=strings.ToLower(strings.TrimSpace(status))
 switch s {case "halftime","half time","half-time","end of 2nd quarter","end of second quarter","end of 2nd","end of q2","end of 2nd qtr":return true}
 return false
}
func statValue(s StatLine, stat string)float64 {
 switch stat {case "points":return s.Points;case "rebounds":return s.Rebounds;case "assists":return s.Assists;case "threes":return s.Threes}
 var total float64
 if data.Stat(stat).IsCombo(){for _,part:=range data.Stat(stat).Parts(){total+=statValue(s,string(part))};return total}
 return math.NaN()
}
func liveMinutes(raw json.RawMessage)*float64 {
 if len(raw)==0||string(raw)=="null"||string(raw)=="\"\"" {return nil}
 // ParseMinutes is permissive; verify the provider value before using it.
 var s string
 if json.Unmarshal(raw,&s)!=nil{s=string(raw)}
 parts:=strings.Split(s,":")
 if len(parts)>2{return nil}
 m,e:=strconv.ParseFloat(parts[0],64)
 if e!=nil||math.IsNaN(m)||math.IsInf(m,0)||m<0{return nil}
 if len(parts)==2{
  sec,e:=strconv.ParseFloat(parts[1],64)
  if e!=nil||math.IsNaN(sec)||math.IsInf(sec,0)||sec<0||sec>=60{return nil}
  m+=sec/60
 }
 if m>70{return nil}
 return &m
}
// Only actual frozen first-slate selections. No hindsight shortlist
// reconstruction and no mixing older V3 revisions into the newest slate.
func v3LiveEntries(dir,date string)([]picklog.Entry,error){
 for _,name:=range []string{v3.ProductionLogFile,v3.JointLogFile,v3.LogFile}{
  rows,err:=v3.Read[v3.Forecast](filepath.Join(dir,name))
  if err!=nil{return nil,err}
  entries:=[]picklog.Entry{}
  found:=false
  seen:=map[string]bool{}
  for _,f:=range rows{
   if f.Date!=date||!v3.Valid(f){continue}
   found=true
   if f.ShortlistPolicy!=v3.FirstShortlistPolicy||f.ShortlistRank<1||f.ShortlistRank>15||seen[f.ID()]{continue}
   seen[f.ID()]=true
   entries=append(entries,f.Entry)
  }
  if found{return entries,nil}
 }
 return nil,nil
}
func parseStats(raw json.RawMessage)(StatLine,bool){
 var r struct{
  Game struct {ID int `json:"id"`} `json:"game"`
  Player struct{ID int `json:"id"`} `json:"player"`
  Period *int `json:"period"`
  Min json.RawMessage `json:"min"`
  Pts *float64 `json:"pts"`
  Reb *float64 `json:"reb"`
  Ast *float64 `json:"ast"`
  Fg3m *float64 `json:"fg3m"`
 }
 if json.Unmarshal(raw,&r)!=nil||r.Game.ID<=0||r.Player.ID<=0||r.Pts==nil||r.Reb==nil||r.Ast==nil||r.Fg3m==nil {return StatLine{},false}
 for _,v:=range []float64{*r.Pts,*r.Reb,*r.Ast,*r.Fg3m}{if math.IsNaN(v)||math.IsInf(v,0)||v<0||v!=math.Trunc(v){return StatLine{},false}}
 if r.Period!=nil&&*r.Period!=0{return StatLine{},false} // never mix 1Q with cumulative box score
 return StatLine{GameID:r.Game.ID,PlayerID:r.Player.ID,Minutes:liveMinutes(r.Min),Points:*r.Pts,Rebounds:*r.Reb,Assists:*r.Ast,Threes:*r.Fg3m},true
}
func parseLiveOffers(raw []byte,gameID int,now,tip time.Time)map[string]props.Line{
 best:=map[string]props.Line{}
 // BDL can return pregame quotes after tip. Those must NOT masquerade as live.
 for _,q:=range props.ParseResponse(raw,gameID){
  updated,err:=time.Parse(time.RFC3339,q.UpdatedAt)
  if err!=nil||!updated.After(tip)||updated.After(now.Add(60*time.Second))||now.Sub(updated)>3*time.Minute||!q.QuoteVerified||!props.ValidOdds(q.OverOdds)||!props.ValidOdds(q.UnderOdds){continue}
  if q.GameID!=gameID||!q.Stat.IsCombo()&&q.Stat!=data.Points&&q.Stat!=data.Rebounds&&q.Stat!=data.Assists&&q.Stat!=data.Threes {continue}
  key:=fmt.Sprintf("%d:%s",q.PlayerID,q.Stat)
  before,exists:=best[key]
  previousAt,_:=time.Parse(time.RFC3339,before.UpdatedAt)
  if !exists || updated.After(previousAt) || (updated.Equal(previousAt)&&math.Abs(probability(q.OverOdds)-probability(q.UnderOdds))<math.Abs(probability(before.OverOdds)-probability(before.UnderOdds))) {best[key]=q}
 }
 return best
}
func makeProgress(entries []picklog.Entry,model string,game Game,stats map[int]StatLine,offers map[string]props.Line,at string)[]Progress{
 out:=[]Progress{}
 for _,p:=range entries{
  if p.GameID!=game.ID||!p.FullGame()||!p.Verified()||p.PlayerID<=0 {continue}
  tip,te:=time.Parse(time.RFC3339,p.Tip)
  captured,ce:=time.Parse(time.RFC3339,p.LoggedAt)
  if te!=nil||ce!=nil||!captured.Before(tip) {continue}
  s,exists:=stats[p.PlayerID]
  if math.IsNaN(statValue(s,p.Stat)){continue}
  progress:=Progress{Model:model,GameID:game.ID,Player:p.Player,Stat:p.Stat,OriginalLine:p.Line,OriginalSide:p.Side,OriginalOdds:p.Odds,OriginalProb:p.Prob,OriginalAt:p.LoggedAt,Tip:p.Tip,Matchup:p.Matchup,GameStatus:game.Status,HasLiveStats:exists}
  if exists {
   progress.Box=&Box{Points:s.Points,Rebounds:s.Rebounds,Assists:s.Assists,Threes:s.Threes}
   if halftime(game.Status) {progress.HalftimeBox=progress.Box}
   progress.ActualMinutes=s.Minutes
   progress.Availability=s.Availability
   progress.Current=statValue(s,p.Stat)
   progress.RemainingToOver=thresholdRemaining(p.Line,progress.Current)
   progress.AtOrAboveLine=progress.Current>=p.Line
   if halftime(game.Status)&&model=="V3"&&!liveUnavailable(s.Availability){progress.Research=halftimeResearch(p,s,at);if progress.Research!=nil{progress.Research.Margin=marginResearch(*progress.Research,game,s.TeamID)}}
  }
  if q,found:=offers[fmt.Sprintf("%d:%s",p.PlayerID,p.Stat)];found&&exists&&halftime(game.Status)&&!liveUnavailable(s.Availability) {
   over,under:=noVig(q.OverOdds,q.UnderOdds)
   progress.Live=&Offer{Book:q.Vendor,Line:q.Line,OverOdds:q.OverOdds,UnderOdds:q.UnderOdds,OverMarketProb:over,UnderMarketProb:under,UpdatedAt:q.UpdatedAt}
  }
  if progress.Research!=nil&&progress.Live!=nil{progress.Research.LiveProbability=halftimeProbability(*progress.Research,*progress.Live)}
  out=append(out,progress)
 }
 return out
}
// The dedicated BDL live box-score endpoint returns cumulative player totals
// nested inside BOTH teams, not the historical /stats page format. Resolve
// game IDs by original schedule team IDs if a provider record omits the ID.
type apiBoxPlayer struct {
 Status json.RawMessage `json:"status"`
 Player struct{ID int `json:"id"`} `json:"player"`
 Min json.RawMessage `json:"min"`
 Pts *float64 `json:"pts"`
 Reb *float64 `json:"reb"`
 Ast *float64 `json:"ast"`
 Fg3m *float64 `json:"fg3m"`
}
type apiBoxTeam struct {
 ID int `json:"id"`
 Players []apiBoxPlayer `json:"players"`
}
func parseLiveBox(raw json.RawMessage, known map[string]int)(Game,map[int]StatLine,bool){
 var b struct{
  ID int `json:"id"`
  GameID int `json:"game_id"`
  Date string `json:"date"`
  Status string `json:"status"`
  HomeScore *float64 `json:"home_team_score"`
  AwayScore *float64 `json:"visitor_team_score"`
  Home apiBoxTeam `json:"home_team"`
  Away apiBoxTeam `json:"visitor_team"`
 }
 if json.Unmarshal(raw,&b)!=nil||!running(b.Status)||b.Home.ID<=0||b.Away.ID<=0 {return Game{},nil,false}
 expected:=known[fmt.Sprintf("%d/%d",b.Home.ID,b.Away.ID)]
 if expected<=0 {return Game{},nil,false}
 id:=b.ID
 if id==0 {id=b.GameID}
 if id>0&&id!=expected{return Game{},nil,false}
 stats:=map[int]StatLine{}
 for _,team:=range []apiBoxTeam{b.Home,b.Away}{
  for _,p:=range team.Players{
   if p.Player.ID<=0||p.Pts==nil||p.Reb==nil||p.Ast==nil||p.Fg3m==nil {continue}
   if !validLiveCounts(*p.Pts,*p.Reb,*p.Ast,*p.Fg3m){continue}
   if _,exists:=stats[p.Player.ID];exists{return Game{},nil,false}
   stats[p.Player.ID]=StatLine{TeamID:team.ID,GameID:expected,PlayerID:p.Player.ID,Minutes:liveMinutes(p.Min),Availability:decodeLiveAvailability(p.Status),
    Points:*p.Pts,Rebounds:*p.Reb,Assists:*p.Ast,Threes:*p.Fg3m}
  }
 }
 return Game{ID:expected,Status:b.Status,Date:b.Date,HomeID:b.Home.ID,AwayID:b.Away.ID,HomeScore:b.HomeScore,AwayScore:b.AwayScore},stats,true
}
func run(c *bdl.Client,dir,date string,now time.Time)(Report,error){
 snapshot,err:=boardstate.Load(dir)
 if err!=nil{return Report{},err}
 if snapshot==nil||snapshot.Date!=date{
  // An overnight game can be in progress after the site has moved to
  // tomorrow's slate. Rehydrate a READ-ONLY comparison from immutable
  // verified pre-tip picks, never from current in-play sportsbook offers.
  entries,e:=picklog.Load(filepath.Join(dir,"picklog.jsonl"))
  if e!=nil{return Report{},e}
  snapshot=&boardstate.Snapshot{Date:date}
  seen:=map[int]bool{}
  for _,p:=range entries{
   if p.Date!=date||!p.Verified()||p.GameID<=0||p.PlayerID<=0{continue}
   snapshot.Plays=append(snapshot.Plays,p)
   if !seen[p.GameID]{
    snapshot.Games=append(snapshot.Games,boardstate.Game{ID:p.GameID,Tip:p.Tip,Matchup:p.Matchup})
    seen[p.GameID]=true
   }
  }
 }
 var v2 struct {Date string `json:"date"`;Plays []picklog.Entry `json:"plays"`}
 if raw,err:=os.ReadFile(filepath.Join(dir,"v2.json"));err==nil{_ = json.Unmarshal(raw,&v2)}
 // A later pretip refresh may replace v2.json with only future games.
 // Restore each originally posted started-game V5 entry from the immutable
 // verified log, but do NOT resurrect removed pregame picks for unstarted games.
 if v2.Date!=date { v2.Date=date; v2.Plays=nil }
 {
  seen:=map[string]bool{}
  for _,p:=range v2.Plays {seen[p.ID()]=true}
  history,err:=picklog.Load(filepath.Join(dir,"v2_guardedlog.jsonl"))
  if err==nil {
   for _,p:=range history {
    if p.Date==date && !seen[p.ID()] {
     v2.Plays=append(v2.Plays,p)
     seen[p.ID()]=true
    }
   }
  }
 }
 v3Entries,err:=v3LiveEntries(dir,date)
 if err!=nil{
  fmt.Fprintln(os.Stderr,"V3 live shortlist unavailable:",err)
  v3Entries=nil
 }
 report:=Report{Schema:1,Date:date,CapturedAt:now.UTC().Format(time.RFC3339),DataStatus:"Live game boxes; market probabilities are sportsbook-implied, not model predictions",Plays:[]Progress{}}
 var league struct{Data []struct{
  ID int `json:"id"`
  Date string `json:"date"`
  Home struct{ID int `json:"id"`} `json:"home_team"`
  Away struct{ID int `json:"id"`} `json:"visitor_team"`
 } `json:"data"`}
 raw,err:=c.Get("/nba/v1/games",url.Values{"dates[]":{date}})
 if err!=nil{return report,err}
 if err=json.Unmarshal(raw,&league);err!=nil{return report,err}
 saved:=map[int]bool{}
 for _,g:=range snapshot.Games{saved[g.ID]=true}
 for _,p:=range append(append([]picklog.Entry(nil),v2.Plays...),v3Entries...){
  if p.Date==date&&p.Verified()&&p.PlayerID>0&&p.GameID>0 {
   saved[p.GameID]=true
  }
 }
 known:=map[string]int{}
 for _,g:=range league.Data{
  if saved[g.ID]&&g.Date==date&&g.Home.ID>0&&g.Away.ID>0{
   known[fmt.Sprintf("%d/%d",g.Home.ID,g.Away.ID)]=g.ID
  }
 }
 // One dedicated live-box request replaces repeated historical-stats
 // requests for every in-progress game. No score is inferred from absence.
 current,err:=c.Get("/nba/v1/box_scores/live",url.Values{})
 if err!=nil{return report,err}
 var boxes struct{Data []json.RawMessage `json:"data"`}
 if err=json.Unmarshal(current,&boxes);err!=nil{return report,err}
 for _,raw:=range boxes.Data{
  game,stats,ok:=parseLiveBox(raw,known)
  if !ok||game.Date!=date{continue}
  offers:=map[string]props.Line{}
  if halftime(game.Status){
   // One bounded quote request per actual halftime game; missing live
   // prices are not guessed or replaced with pregame odds.
   if quotes,e:=c.Get("/nba/v2/odds/player_props",url.Values{"game_id":{strconv.Itoa(game.ID)}});e==nil{
    tip:=now
    for _,item:=range snapshot.Games{if item.ID==game.ID{if v,e:=time.Parse(time.RFC3339,item.Tip);e==nil{tip=v}}}
    if tip.Equal(now) {for _,p:=range append(append([]picklog.Entry(nil),v2.Plays...),v3Entries...){if p.GameID==game.ID{if v,e:=time.Parse(time.RFC3339,p.Tip);e==nil{tip=v;break}}}}
    offers=parseLiveOffers(quotes,game.ID,now,tip)
   }
  }
  // Confirm the phase again after fetching odds. If Q3 has started, or
  // the confirmation fails, discard the quotes and research capture.
  if halftime(game.Status)&&len(offers)>0 {
   check,e:=c.Get("/nba/v1/box_scores/live",url.Values{})
   var fresh struct{Data []json.RawMessage `json:"data"`}
   confirmed:=false
   if e==nil&&json.Unmarshal(check,&fresh)==nil {
    for _,raw:=range fresh.Data {
     g,s,ok:=parseLiveBox(raw,known)
     if ok&&g.ID==game.ID&&g.Date==date {game,stats=g,s;confirmed=halftime(g.Status);break}
    }
   }
   if !confirmed {offers=map[string]props.Line{};if halftime(game.Status){game.Status="In Progress (phase unconfirmed)"}}
  }
  report.Plays=append(report.Plays,makeProgress(snapshot.Plays,"Board",game,stats,offers,report.CapturedAt)...)
  if v2.Date==date{report.Plays=append(report.Plays,makeProgress(v2.Plays,"V2",game,stats,offers,report.CapturedAt)...)}
  report.Plays=append(report.Plays,makeProgress(v3Entries,"V3",game,stats,offers,report.CapturedAt)...)
 }
 sort.SliceStable(report.Plays,func(i,j int)bool{
  a,b:=report.Plays[i],report.Plays[j]
  if halftime(a.GameStatus)!=halftime(b.GameStatus){return halftime(a.GameStatus)}
  if (a.Live!=nil)!=(b.Live!=nil){return a.Live!=nil}
  if a.Live!=nil&&b.Live!=nil{
   ap:=math.Max(a.Live.OverMarketProb,a.Live.UnderMarketProb)
   bp:=math.Max(b.Live.OverMarketProb,b.Live.UnderMarketProb)
   if ap!=bp{return ap>bp}
  }
  if a.GameID!=b.GameID{return a.GameID<b.GameID}
  return a.Player<b.Player
 })
 return report,nil
}
func main(){
 dataDir:=flag.String("data","data","directory holding pregame boards")
 out:=flag.String("out","data/halftime.json","site data report output")
 researchOut:=flag.String("research-out","","optional separate halftime research artifact")
 gradePath:=flag.String("grade-research","","grade previously saved research artifact without API access")
 flag.Parse()
 if *gradePath!=""{if err:=gradeHalftimeResearch(*dataDir,*gradePath);err!=nil{panic(err)};return}
 key:=os.Getenv("BALLDONTLIE_API_KEY")
 if key==""{fmt.Fprintln(os.Stderr,"missing BALLDONTLIE_API_KEY");os.Exit(1)}
 loc,_:=time.LoadLocation("America/New_York")
 now:=time.Now()
 client:=bdl.New(key)
 eastern:=now.In(loc)
 report,err:=run(client,*dataDir,eastern.Format("2006-01-02"),now)
 if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
 // West Coast games can run past Eastern midnight. Use the previous
 // slate only if today's slate has no live tracked rows.
 if eastern.Hour()<3&&len(report.Plays)==0{
  prior,e:=run(client,*dataDir,eastern.AddDate(0,0,-1).Format("2006-01-02"),now)
  if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}
  if len(prior.Plays)>0{report=prior}
 }
 if err=os.MkdirAll(filepath.Dir(*out),0755);err!=nil{panic(err)}
 b,err:=json.MarshalIndent(report,"","  ");if err!=nil{panic(err)}
 if err=os.WriteFile(*out,append(b,'\n'),0644);err!=nil{panic(err)}
 if *researchOut!=""{if err:=saveHalftimeResearch(*researchOut,report);err!=nil{panic(err)}}
 fmt.Printf("Live halftime board: %d pregame props with verified current stats, saved %s\n",len(report.Plays),*out)
}
