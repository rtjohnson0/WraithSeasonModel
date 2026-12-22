package v3
import("math";"sort";"time";"propsmodel/internal/data")
type ResidualMinuteTrial struct{
 PlayerID int `json:"playerId"`
 Before float64 `json:"before"`
 Candidate float64 `json:"candidate"`
 Games int `json:"games"`
}
type ResidualMinutesGate struct{ N,Days,WinningDays int; BaseMAE,TestMAE,BaseMSE,TestMSE float64; Through string }
func(g ResidualMinutesGate)active(date string)bool{return g.N>=150&&g.Days>=7&&g.WinningDays*2>g.Days&&g.Through!=""&&g.Through<date&&g.TestMAE+.1<g.BaseMAE&&g.TestMSE<g.BaseMSE}
func fitResidualMinutesGate(rows []Result,date string,at time.Time,rev string)ResidualMinutesGate{
 g:=ResidualMinutesGate{};seen:=map[[2]int]bool{};days:=map[string]float64{}
 xs:=append([]Result(nil),rows...);sort.SliceStable(xs,func(i,j int)bool{return xs[i].LoggedAt<xs[j].LoggedAt})
 for _,r:=range xs{f:=r.Forecast;age:=data.DayNumber(date)-data.DayNumber(f.Date);stamp,e:=time.Parse(time.RFC3339Nano,r.Grade.SourceFetchedAt);id:=[2]int{f.GameID,f.PlayerID}
  if age<1||age>60||e!=nil||!stamp.Before(at)||f.Next==nil||minutesRevision(f)!=rev||seen[id]||!Valid(f)||!benchmarkGrade(f,r.Grade)||r.ActualMinutes==nil||!finite(*r.ActualMinutes)||*r.ActualMinutes<=0||*r.ActualMinutes>48{continue}
  for _,v:=range f.Next.Team.ResidualMinuteTrials{if v.PlayerID!=f.PlayerID{continue};seen[id]=true;a,b:=v.Before-*r.ActualMinutes,v.Candidate-*r.ActualMinutes;g.N++;g.BaseMAE+=math.Abs(a);g.TestMAE+=math.Abs(b);g.BaseMSE+=a*a;g.TestMSE+=b*b;days[f.Date]+=math.Abs(a)-math.Abs(b);if f.Date>g.Through{g.Through=f.Date};break}
 }
 g.Days=len(days);for _,x:=range days{if x>0{g.WinningDays++}}
 if g.N>0{n:=float64(g.N);g.BaseMAE/=n;g.TestMAE/=n;g.BaseMSE/=n;g.TestMSE/=n};return g
}
// Opposing supported residuals provide the only donors and recipients. No
// independently shifted player can inflate total regulation minutes, and
// injured/departed players with zero minutes cannot gain minutes.
func residualMinuteBudget(b TeamBudget,m residualContextFit,g ResidualMinutesGate,date string)TeamBudget{
 if !b.Available||m.Through==""||m.Through>=date{return b}
 delta:=make([]float64,len(b.Players));support:=make([]int,len(b.Players));up,down:=0.,0.
 for i,p:=range b.Players{if p.Minutes<10{continue};h:=m.Minutes[residualMinuteKey{b.Team,p.PlayerID,playerBand(p.Minutes)}];if h.N<8{continue}
  d:=clamp(h.Sum/float64(h.N+12),-3,3);d=clamp(d,1-p.Minutes,48-p.Minutes);delta[i]=d;support[i]=h.N;if d>0{up+=d}else{down-=d}
 }
 transfer:=math.Min(up,down);if transfer<.25{return b}
 out:=b;out.Players=append([]BudgetPlayer(nil),b.Players...);out.ResidualMinuteTrials=[]ResidualMinuteTrial{}
 apply:=g.active(date);out.ResidualMinutesApplied=apply
 for i,p:=range b.Players{d:=delta[i];if d>0{d*=transfer/up}else if d<0{d*=transfer/down};if math.Abs(d)<1e-9{continue}
  target:=p.Minutes+d;out.ResidualMinuteTrials=append(out.ResidualMinuteTrials,ResidualMinuteTrial{p.PlayerID,p.Minutes,target,support[i]})
  if apply{v:=&out.Players[i];v.Minutes=target;v.FGA*=target/p.Minutes;v.ThreeAttempts*=target/p.Minutes}
 }
 if apply{out.FGATarget=0;out.ThreeTarget=0;out.FGACoverage=0;out.ThreeCoverage=0
  for _,p:=range out.Players{out.FGATarget+=p.FGA;out.ThreeTarget+=p.ThreeAttempts;if p.FgaKnown{out.FGACoverage+=p.Minutes/240};if p.ThreesKnown{out.ThreeCoverage+=p.Minutes/240}}
  out.Reason+="; validated player residual minute transfer"
 }
 return out
}
func validResidualMinuteBudget(b TeamBudget)bool{
 if len(b.ResidualMinuteTrials)==0{return !b.ResidualMinutesApplied}
 if !b.Available{return false};seen:=map[int]bool{};sum:=0.
 for _,v:=range b.ResidualMinuteTrials{if v.PlayerID<=0||seen[v.PlayerID]||v.Games<8||!finite(v.Before)||!finite(v.Candidate)||v.Before<10||v.Before>48||v.Candidate<1||v.Candidate>48||math.Abs(v.Before-v.Candidate)>3+1e-8{return false}
  seen[v.PlayerID]=true;sum+=v.Candidate-v.Before;found:=false;for _,p:=range b.Players{if p.PlayerID==v.PlayerID{want:=v.Before;if b.ResidualMinutesApplied{want=v.Candidate};if math.Abs(p.Minutes-want)>1e-8{return false};found=true;break}};if !found{return false}
 }
 return math.Abs(sum)<1e-7
}
