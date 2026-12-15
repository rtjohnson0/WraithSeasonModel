package main
import("encoding/json";"flag";"fmt";"net/url";"os";"path/filepath";"sort";"strconv";"time";"propsmodel/internal/bdl";"propsmodel/internal/halfcontext")
func main(){
 root:=flag.String("out","data/half_context","quarter labels");days:=flag.Int("days",60,"lookback");limit:=flag.Int("maxgames",12,"attempt limit");flag.Parse()
 if *days<1||*days>120||*limit<1||*limit>40{panic("invalid bounds")}
 key:=os.Getenv("BALLDONTLIE_API_KEY");if key==""{panic("missing API key")}
 if e:=os.MkdirAll(*root,0755);e!=nil{panic(e)}
 loc,e:=time.LoadLocation("America/New_York");if e!=nil{panic(e)};now:=time.Now().In(loc);c:=bdl.New(key)
 attempted,saved,unavailable:=0,0,0
 // Rotate the starting date each day to avoid permanent starvation by
 // inaccessible recent games. Still inspect yesterday on every invocation.
 offsets:=[]int{1};for n:=0;n<*days-1;n++{offsets=append(offsets,2+(now.YearDay()+n)%(*days-1))}
 for _,d:=range offsets{if attempted>=*limit{break}
  date:=now.AddDate(0,0,-d).Format("2006-01-02");marker:=filepath.Join(*root,date+".complete")
  if d>1{if _,e:=os.Stat(marker);e==nil{continue}}
  var games []halfcontext.Game
  e:=c.Paginate("/nba/v1/games",url.Values{"dates[]":{date}},func(raw json.RawMessage)error{var g halfcontext.Game;if e:=json.Unmarshal(raw,&g);e!=nil{return e};if g.Date==date&&g.Status=="Final"&&g.ID>0{games=append(games,g)};return nil})
  if e!=nil{panic("schedule unavailable")}
  sort.Slice(games,func(i,j int)bool{return games[i].ID<games[j].ID});complete:=true
  for _,g:=range games{
   path:=filepath.Join(*root,fmt.Sprintf("%d.json",g.ID));if _,e:=os.Stat(path);e==nil{continue}
   if attempted>=*limit{complete=false;break};attempted++
   var qs [4][]json.RawMessage;ok:=true
   for i:=range qs{e=c.Paginate("/nba/v1/stats",url.Values{"game_ids[]":{strconv.Itoa(g.ID)},"period":{strconv.Itoa(i+1)}},func(raw json.RawMessage)error{qs[i]=append(qs[i],raw);return nil});if e!=nil{ok=false;break}}
   v,valid:=halfcontext.Build(g,time.Now(),qs)
   if !ok||!valid{unavailable++;complete=false;continue}
   b,e:=json.Marshal(v);if e!=nil{panic(e)};if e=os.WriteFile(path+".tmp",append(b,'\n'),0644);e!=nil{panic(e)};if e=os.Rename(path+".tmp",path);e!=nil{panic(e)};saved++
  }
  if complete&&len(games)>0{if e=os.WriteFile(marker,[]byte("complete\n"),0644);e!=nil{panic(e)}}
 }
 fmt.Printf("Regulation half labels: %d attempted / %d saved / %d unavailable\n",attempted,saved,unavailable)
}
