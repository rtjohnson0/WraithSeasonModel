// Package halfcontext validates completed-game quarter labels for research.
package halfcontext
import("encoding/json";"math";"strconv";"strings";"time")
type Game struct{ID int `json:"id"`;Date string `json:"date"`;Status string `json:"status"`;Home struct{ID int} `json:"home_team"`;Away struct{ID int} `json:"visitor_team"`}
type Quarter struct{
 Period *int `json:"period"`
 Game struct{ID int} `json:"game"`
 Player struct{ID int} `json:"player"`
 Team struct{ID int} `json:"team"`
 Min json.RawMessage `json:"min"`
 Pts,Reb,Ast,Fg3m *float64
}
type Player struct{ID int `json:"id"`;Team int `json:"team"`;FirstMinutes float64 `json:"firstMinutes"`;SecondMinutes float64 `json:"secondMinutes"`;First [4]float64 `json:"first"`;Second [4]float64 `json:"second"`}
type Capture struct{Schema int `json:"schema"`;Game Game `json:"game"`;CapturedAt string `json:"capturedAt"`;Players []Player `json:"players"`}
func Minutes(raw json.RawMessage)(float64,bool){
 var s string;if json.Unmarshal(raw,&s)!=nil{s=string(raw)}
 parts:=strings.Split(s,":");if len(parts)>2{return 0,false}
 m,e:=strconv.ParseFloat(parts[0],64);if e!=nil||math.IsNaN(m)||math.IsInf(m,0)||m<0{return 0,false}
 if len(parts)==2{v,e:=strconv.ParseFloat(parts[1],64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0)||v<0||v>=60{return 0,false};m+=v/60}
 return m,m<=12
}
func count(x *float64)bool{return x!=nil&&!math.IsNaN(*x)&&!math.IsInf(*x,0)&&*x>=0&&*x==math.Trunc(*x)}
// Four explicit quarter responses, both team minute budgets validated. A
// player absent from a complete quarter has zero minutes/stat counts there.
func Build(g Game,at time.Time,quarters [4][]json.RawMessage)(Capture,bool){
 out:=Capture{Schema:1,Game:g,CapturedAt:at.UTC().Format(time.RFC3339Nano)}
 day,e:=time.Parse("2006-01-02",g.Date)
 if e!=nil||at.Before(day)||g.ID<=0||g.Status!="Final"||g.Home.ID<=0||g.Away.ID<=0||g.Home.ID==g.Away.ID{return out,false}
 players:=map[int]Player{};order:=[]int{}
 for i,rows:=range quarters{
  sums:=map[int]float64{};seen:=map[int]bool{}
  for _,raw:=range rows{
   var r Quarter
   if json.Unmarshal(raw,&r)!=nil||r.Period==nil||*r.Period!=i+1||r.Game.ID!=g.ID||r.Player.ID<=0||seen[r.Player.ID]||(r.Team.ID!=g.Home.ID&&r.Team.ID!=g.Away.ID){return out,false}
   m,ok:=Minutes(r.Min);if !ok||!count(r.Pts)||!count(r.Reb)||!count(r.Ast)||!count(r.Fg3m){return out,false}
   if m==0&&(*r.Pts+*r.Reb+*r.Ast+*r.Fg3m)>0{return out,false}
   seen[r.Player.ID]=true;sums[r.Team.ID]+=m
   p,exists:=players[r.Player.ID];if !exists{p=Player{ID:r.Player.ID,Team:r.Team.ID};order=append(order,p.ID)}else if p.Team!=r.Team.ID{return out,false}
   stats:=[4]float64{*r.Pts,*r.Reb,*r.Ast,*r.Fg3m}
   if i<2{p.FirstMinutes+=m;for k,x:=range stats{p.First[k]+=x}}else{p.SecondMinutes+=m;for k,x:=range stats{p.Second[k]+=x}}
   players[p.ID]=p
  }
  for _,id:=range []int{g.Home.ID,g.Away.ID}{if sums[id]<59||sums[id]>61{return out,false}}
 }
 for _,id:=range order{out.Players=append(out.Players,players[id])}
 return out,true
}
