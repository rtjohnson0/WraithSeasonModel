package v3
import("math";"sort";"time";"propsmodel/internal/data")
type PlayerVolatility struct{
 Games int `json:"games"`
 Through string `json:"through"`
 Alpha float64 `json:"alpha"`
 BaseAlpha float64 `json:"baseAlpha"`
 Over float64 `json:"over"`
}
// Estimate dispersion conditional on actual minutes, using only earlier
// comparable same-team roles. Shrink heavily to the incumbent dispersion.
func playerVolatility(f Forecast,hist []data.PlayerGame,team int,at time.Time)*PlayerVolatility{
 if f.Next==nil||data.Stat(f.Stat).IsCombo(){return nil}
 k:=data.StatIndex(data.Stat(f.Stat));if k<0||k>=data.NStats{return nil}
 p:=f.Distributions["full"];if !finite(p.Alpha[k])||p.Alpha[k]<0||p.Rate[k]<=0{return nil}
 xs:=append([]data.PlayerGame(nil),hist...);sort.SliceStable(xs,func(i,j int)bool{if xs[i].Date!=xs[j].Date{return xs[i].Date>xs[j].Date};return xs[i].GameID>xs[j].GameID})
 type obs struct{m,y,w float64};var rows []obs;seen:=map[int]bool{};minutes,total,weight:=0.,0.,0.;through:=""
 for _,g:=range xs{
  age:=data.DayNumber(f.Date)-data.DayNumber(g.Date);ts,e:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt);y:=g.Value(data.Stat(f.Stat))
  if age<1||age>150||e!=nil||!ts.Before(at)||g.PlayerID!=f.PlayerID||g.TeamID!=team||g.GameID<=0||seen[g.GameID]||!g.SourceFinal||!g.BoxScoreComplete||!g.AnalyticsReady||!finite(g.Minutes)||g.Minutes<8||g.Minutes>48||math.Abs(g.Minutes-p.Minutes)>6||!finite(y)||y<0{continue}
  seen[g.GameID]=true;w:=math.Exp(-float64(age)/75);rows=append(rows,obs{g.Minutes,y,w});minutes+=w*g.Minutes;total+=w*y;weight+=w;if g.Date>through{through=g.Date};if len(rows)>=35{break}
 }
 if len(rows)<12||weight<6||minutes<150||total<=0{return nil}
 rate:=total/minutes;num,den:=0.,0.
 for _,r:=range rows{mu:=rate*r.m;num+=r.w*((r.y-mu)*(r.y-mu)-mu);den+=r.w*mu*mu}
 if den<=0||!finite(num)||!finite(den){return nil}
 empirical:=clamp(num/den,.0001,3);base:=p.Alpha[k]
 p.Alpha[k]=clamp((weight*empirical+40*base)/(weight+40),math.Max(.0001,base*.7),math.Max(.0001,base*1.3))
 over,e:=forecastPrice(f,p);if e!=nil||!finite(over)||over<=0||over>=1{return nil}
 return &PlayerVolatility{len(rows),through,p.Alpha[k],base,over}
}
