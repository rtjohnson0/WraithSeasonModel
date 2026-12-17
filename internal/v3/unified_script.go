package v3
import("math";"time";"propsmodel/internal/data")
// UnifiedScript combines the existing margin/pace mixture with historical
// team rotation constraints. Each scenario conserves regulation minutes;
// overtime is explicitly not modeled by this candidate.
type UnifiedScript struct{
 Minutes float64 `json:"minutes"`
 Mean float64 `json:"mean"`
 Over float64 `json:"over"`
 TeamMinutes [scriptStates]float64 `json:"teamMinutes"`
 PlayerMinutes [scriptStates]float64 `json:"playerMinutes"`
}
func unifiedScript(f Forecast,profile RotationProfile)*UnifiedScript{
 if f.Next==nil||f.Next.GameScript==nil||data.Stat(f.Stat).IsCombo(){return nil}
 b:=f.Next.Team;s:=f.Next.GameScript
 if !b.Available||profile.CloseGames<5||profile.WideGames<5{return nil}
 if !finite(profile.CloseCoreMinutes)||!finite(profile.WideCoreMinutes){return nil}
 sum,core:=0.,0.;count:=0;seen:=map[int]bool{};base:=f.Distributions["full"];own:=-1.
 for _,p:=range b.Players{if p.PlayerID<=0||seen[p.PlayerID]||!finite(p.Minutes)||p.Minutes<0||p.Minutes>48{return nil};seen[p.PlayerID]=true;sum+=p.Minutes;if p.Minutes>=28{core+=p.Minutes;count++};if p.PlayerID==f.PlayerID{own=p.Minutes}}
 if math.Abs(sum-240)>1e-7||own<=0||math.Abs(own-base.Minutes)>1e-7||count<3||count>6||core<=0||core>=240{return nil}
 out:=&UnifiedScript{};num,den,wtotal:=0.,0.,0.;k:=data.StatIndex(data.Stat(f.Stat))
 for i,n:=range s.Nodes{
  if !finite(n.Weight)||n.Weight<0||!finite(n.Factor)||n.Factor<.9-1e-8||n.Factor>1.1+1e-8{return nil}
  // Close versus wide margin contrast is centered; moderate margin has
  // no team workload transfer. Respect all active players' bounds.
  delta:=clamp((profile.CloseCoreMinutes-profile.WideCoreMinutes)*.25,-6,6)
  if i>=4{delta=-delta}else if i>=2{delta=0}
  total,target:=0.,0.
  for _,p:=range b.Players{
   m:=p.Minutes
   if m>=28{m+=delta*m/core}else if m>0{m-=delta*m/(240-core)}
   if m<0||m>48||math.Abs(m-p.Minutes)>2{return nil}
   total+=m;if p.PlayerID==f.PlayerID{target=m}
  }
  if math.Abs(total-240)>1e-7||target<=0{return nil}
  out.TeamMinutes[i]=total;out.PlayerMinutes[i]=target
  p:=base.WithTargetMinutes(target);p.Rate[k]*=n.Factor
  q,e:=p.ProbOver(data.Stat(f.Stat),f.Line);if e!=nil||!finite(q.Over)||!finite(q.Push)||q.Push<0||q.Push>1{return nil}
  wtotal+=n.Weight;out.Minutes+=n.Weight*p.Minutes;out.Mean+=n.Weight*p.Mean(data.Stat(f.Stat));num+=n.Weight*(1-q.Push)*q.Over;den+=n.Weight*(1-q.Push)
 }
 if math.Abs(wtotal-1)>1e-7||den<=0{return nil};out.Over=scriptCal(f,num/den);if !finite(out.Over){return nil};return out
}
func teamScriptProfile(hist map[int][]data.PlayerGame,team int,date string,at time.Time)(RotationProfile,bool){
 rows:=[]data.PlayerGame{};for _,xs:=range hist{for _,g:=range xs{if g.TeamID==team&&g.Date<date&&data.DayNumber(date)-data.DayNumber(g.Date)<=120{rows=append(rows,g)}}}
 return rotationProfile(rotationSamples(rows),team,date,at)
}
