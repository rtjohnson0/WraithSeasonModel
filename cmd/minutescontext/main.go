// minutescontext collects postgame labels only. These files must never be
// substituted for pregame expected starters or pregame market inputs.
package main

import(
 "encoding/json"
 "flag"
 "fmt"
 "net/url"
 "os"
 "path/filepath"
 "sort"
 "strconv"
 "time"
 "propsmodel/internal/bdl"
)

type Game struct{
 ID int `json:"id"`
 Date string `json:"date"`
 Status string `json:"status"`
 Home struct{ID int} `json:"home_team"`
 Away struct{ID int} `json:"visitor_team"`
}
type Lineup struct{
 Game int `json:"game_id"`
 Starter *bool `json:"starter"`
 Player struct{ID int} `json:"player"`
 Team struct{ID int} `json:"team"`
}
type Quarter struct{
 Period *int `json:"period"`
 Game struct{ID int}
 Player struct{ID int}
 Team struct{ID int}
 Min json.RawMessage `json:"min"`
}
type Capture struct{
 Schema int `json:"schema"`
 Game Game `json:"game"`
 Captured string `json:"capturedAt"`
 Lineups []json.RawMessage `json:"actualLineups"`
 FourthQuarter []json.RawMessage `json:"fourthQuarter"`
}

func validLineups(game Game,rows []json.RawMessage)bool{
 starters:=map[int]int{};seen:=map[int]bool{}
 for _,raw:=range rows{
  var r Lineup
  if json.Unmarshal(raw,&r)!=nil||r.Game!=game.ID||r.Starter==nil||r.Player.ID<=0||seen[r.Player.ID]||(r.Team.ID!=game.Home.ID&&r.Team.ID!=game.Away.ID){return false}
  seen[r.Player.ID]=true
  if *r.Starter{starters[r.Team.ID]++}
 }
 return game.Home.ID>0&&game.Away.ID>0&&game.Home.ID!=game.Away.ID&&starters[game.Home.ID]==5&&starters[game.Away.ID]==5
}
func minutes(raw json.RawMessage)(float64,bool){
 var s string;if json.Unmarshal(raw,&s)!=nil{s=string(raw)}
 if s==""||s=="null"{return 0,false}
 var m,sec float64
 if n,e:=fmt.Sscanf(s,"%f:%f",&m,&sec);n==2&&e==nil{
  if m<0||sec<0||sec>=60||m+sec/60>12{return 0,false};return m+sec/60,true
 }
 v,e:=strconv.ParseFloat(s,64)
 return v,e==nil&&v>=0&&v<=12
}
func validQuarter(game Game,rows []json.RawMessage)bool{
 sum:=map[int]float64{};seen:=map[int]bool{}
 for _,raw:=range rows{
  var r Quarter
  if json.Unmarshal(raw,&r)!=nil||r.Game.ID!=game.ID||(r.Period!=nil&&*r.Period!=4)||r.Player.ID<=0||seen[r.Player.ID]||(r.Team.ID!=game.Home.ID&&r.Team.ID!=game.Away.ID){return false}
  m,ok:=minutes(r.Min);if !ok{return false}
  seen[r.Player.ID]=true;sum[r.Team.ID]+=m
 }
 // Full fourth quarter = 60 player-minutes per team. Partial responses
 // remain missing; explicit zero-minute rows are allowed.
 return sum[game.Home.ID]>=59&&sum[game.Home.ID]<=61&&sum[game.Away.ID]>=59&&sum[game.Away.ID]<=61
}
func complete(c Capture)bool{return c.Schema==1&&c.Game.Status=="Final"&&validLineups(c.Game,c.Lineups)&&validQuarter(c.Game,c.FourthQuarter)}
func collect(c *bdl.Client,g Game)(Capture,error){
 out:=Capture{Schema:1,Game:g}
 e:=c.Paginate("/nba/v1/lineups",url.Values{"game_ids[]":{strconv.Itoa(g.ID)}},func(r json.RawMessage)error{out.Lineups=append(out.Lineups,r);return nil})
 if e!=nil{return out,e}
 e=c.Paginate("/nba/v1/stats",url.Values{"game_ids[]":{strconv.Itoa(g.ID)},"period":{"4"}},func(r json.RawMessage)error{out.FourthQuarter=append(out.FourthQuarter,r);return nil})
 if e!=nil{return out,e}
 out.Captured=time.Now().UTC().Format(time.RFC3339Nano)
 if !complete(out){return out,fmt.Errorf("incomplete actual starters or fourth-quarter minutes for game %d",g.ID)}
 return out,nil
}
func games(c *bdl.Client,date string)([]Game,error){
 out:=[]Game{}
 e:=c.Paginate("/nba/v1/games",url.Values{"dates[]":{date}},func(raw json.RawMessage)error{
  var g Game;if e:=json.Unmarshal(raw,&g);e!=nil{return e}
  if g.Status=="Final"&&g.ID>0&&g.Date==date&&g.Home.ID>0&&g.Away.ID>0{out=append(out,g)}
  return nil
 });sort.Slice(out,func(i,j int)bool{return out[i].ID<out[j].ID});return out,e
}
func save(path string,c Capture)error{
 b,e:=json.Marshal(c);if e!=nil{return e}
 if e=os.WriteFile(path+".tmp",append(b,'\n'),0644);e!=nil{return e}
 return os.Rename(path+".tmp",path)
}
func main(){
 root:=flag.String("out","data/minutes_context","private cached postgame labels")
 days:=flag.Int("days",120,"maximum earlier dates to inspect")
 limit:=flag.Int("maxgames",35,"maximum games attempted per invocation")
 flag.Parse()
 if *days<1||*days>400||*limit<1||*limit>200{panic("invalid collection limits")}
 key:=os.Getenv("BALLDONTLIE_API_KEY");if key==""{fmt.Fprintln(os.Stderr,"missing BALLDONTLIE_API_KEY");os.Exit(1)}
 if e:=os.MkdirAll(*root,0755);e!=nil{panic(e)}
 loc,e:=time.LoadLocation("America/New_York");if e!=nil{panic(e)}
 now:=time.Now().In(loc);c:=bdl.New(key)
 attempted,saved,missing:=0,0,0
 for i:=1;i<=*days&&attempted<*limit;i++{
  date:=now.AddDate(0,0,-i).Format("2006-01-02")
  marker:=filepath.Join(*root,date+".complete")
  // Recent three dates recheck even if marked complete; older finished dates
  // avoid repeated schedule requests. Empty dates are not invented games.
  if i>3{if _,e:=os.Stat(marker);e==nil{continue}}
  gs,e:=games(c,date);if e!=nil{fmt.Fprintln(os.Stderr,"schedule collection failed for",date);os.Exit(1)}
  done:=true
  for _,g:=range gs{
   path:=filepath.Join(*root,fmt.Sprintf("%d.json",g.ID))
   if b,e:=os.ReadFile(path);e==nil{var old Capture;if json.Unmarshal(b,&old)==nil&&old.Game.ID==g.ID&&old.Game.Date==date&&complete(old){continue}}
   if attempted>=*limit{done=false;break}
   attempted++
   v,e:=collect(c,g)
   if e!=nil{missing++;done=false;fmt.Fprintf(os.Stderr,"game %d: incomplete/unavailable postgame labels\n",g.ID);continue}
   if e=save(path,v);e!=nil{panic(e)};saved++
  }
  if done{if e=os.WriteFile(marker,[]byte("complete\n"),0644);e!=nil{panic(e)}}
 }
 fmt.Printf("Postgame minutes labels: attempted %d, saved %d, unavailable %d\n",attempted,saved,missing)
}
