// Package minutesfit implements the shared chronological minutes residual model.
package minutesfit
import("math";"sort";"time";"crypto/sha256";"encoding/hex";"encoding/json";"propsmodel/internal/linalg")
const Policy="minutes-residual-walkforward-v1"
const minTrain=200
const minDays=7
const ridge=120.
const window=90*24*time.Hour
type Sample struct {
 Date, Key, Revision string
 Player, Team int
 Captured, Final time.Time
 Baseline, Actual float64
 X []float64
 Out []int
 Group string
}

func finite(x float64)bool{return !math.IsNaN(x)&&!math.IsInf(x,0)}
func clamp(x,a,b float64)float64{return math.Max(a,math.Min(b,x))}
type Model struct {
 Before, Through, AsOf, Revision, FitID string
 Coef []float64
 N,Days int
 Player, Team map[int]Moment
 Pair map[[2]int]Moment
}
type Moment struct{N int;Sum float64}
func update(m Moment,x float64)Moment{m.N++;m.Sum+=x;return m}
func dot(a,b []float64)float64{v:=0.;for i:=range a{v+=a[i]*b[i]};return v}

func Fit(rows []Sample,date string,at time.Time,rev string)Model{
 m:=Model{Before:date,AsOf:at.UTC().Format(time.RFC3339Nano),Revision:rev,Player:map[int]Moment{},Team:map[int]Moment{},Pair:map[[2]int]Moment{}}
 var train []Sample;days:=map[string]bool{};seen:=map[string]bool{}
 ordered:=append([]Sample(nil),rows...);sort.SliceStable(ordered,func(i,j int)bool{if !ordered[i].Captured.Equal(ordered[j].Captured){return ordered[i].Captured.Before(ordered[j].Captured)};return ordered[i].Key<ordered[j].Key})
 for _,r:=range ordered{
  if r.Revision!=rev||r.Date>=date||!r.Captured.Before(r.Final)||!r.Final.Before(at)||at.Sub(r.Captured)>window||seen[r.Key]||len(r.X)==0||!finite(r.Baseline)||r.Baseline<=0||r.Baseline>48||!finite(r.Actual)||r.Actual<=0||r.Actual>70{continue}
  good:=true;for _,x:=range r.X{good=good&&finite(x)}
  if !good||(len(train)>0&&len(r.X)!=len(train[0].X)){continue}
  seen[r.Key]=true;days[r.Date]=true;train=append(train,r);if r.Date>m.Through{m.Through=r.Date}
 }
 m.N=len(train);m.Days=len(days)
 if m.N<minTrain||m.Days<minDays{return m}
 raw,err:=json.Marshal(train);if err!=nil{return m};hash:=sha256.Sum256(raw);m.FitID=hex.EncodeToString(hash[:])
 n:=len(train[0].X);a:=make([][]float64,n);b:=make([]float64,n)
 for i:=range a{a[i]=make([]float64,n);a[i][i]=ridge}
 for _,r:=range train{
  y:=clamp(r.Actual-r.Baseline,-15,15)
  for i,x:=range r.X{b[i]+=x*y;for j,z:=range r.X{a[i][j]+=x*z}}
 }
 var e error;m.Coef,e=linalg.SolveSPD(a,b);if e!=nil{m.Coef=nil;return m}
 for _,r:=range train{
  residual:=clamp(r.Actual-r.Baseline-dot(m.Coef,r.X),-12,12)
  m.Player[r.Player]=update(m.Player[r.Player],residual)
  if r.Team>0{m.Team[r.Team]=update(m.Team[r.Team],residual)}
 }
 // Teammate-specific residual beyond pooled and player/team effects. Shrink
 // hard; average concurrent absences instead of summing overlapping effects.
 for _,r:=range train{
  residual:=clamp(r.Actual-r.Baseline-dot(m.Coef,r.X)-m.personal(r),-12,12)
  for _,id:=range r.Out{k:=[2]int{r.Player,id};m.Pair[k]=update(m.Pair[k],residual)}
 }
 return m
}
func (m Model)personal(r Sample)float64{
 p,t:=m.Player[r.Player],m.Team[r.Team]
 return p.Sum/float64(p.N+30)+.5*t.Sum/float64(t.N+80)
}

// Receipt contains only coefficients and the local player/team/absence moments
// needed to reproduce this one prediction. FitID identifies the training rows;
// it is not a signature or proof of their contents without the source ledger.
type Receipt struct{
 Policy string `json:"policy"`
 Before string `json:"before"`
 Through string `json:"through"`
 AsOf string `json:"asOf"`
 Revision string `json:"revision"`
 FitID string `json:"fitId"`
 N int `json:"n"`
 Days int `json:"days"`
 Coef []float64 `json:"coef"`
 Player Moment `json:"player"`
 Team Moment `json:"team"`
 Pairs []PairMoment `json:"pairs"`
}
type PairMoment struct{
 ID int `json:"id"`
 Moment Moment `json:"moment"`
}
func (m Model) Receipt(r Sample)(Receipt,bool){
 if len(m.Coef)==0||len(m.Coef)!=len(r.X)||r.Revision!=m.Revision{return Receipt{},false}
 x:=Receipt{Policy,m.Before,m.Through,m.AsOf,m.Revision,m.FitID,m.N,m.Days,append([]float64(nil),m.Coef...),m.Player[r.Player],m.Team[r.Team],nil}
 for _,id:=range r.Out{x.Pairs=append(x.Pairs,PairMoment{id,m.Pair[[2]int{r.Player,id}]})}
 return x,true
}
func validMoment(m Moment,n int)bool{return m.N>=0&&m.N<=n&&finite(m.Sum)&&math.Abs(m.Sum)<=12*float64(m.N)+1e-8}
func (m Receipt) Predict(r Sample)(float64,bool){
 fit,e:=time.Parse(time.RFC3339Nano,m.AsOf)
 through,t:=time.Parse("2006-01-02",m.Through)
 before,b:=time.Parse("2006-01-02",m.Before)
 hash,h:=hex.DecodeString(m.FitID)
 if m.Policy!=Policy||m.Revision!=r.Revision||m.Before!=r.Date||e!=nil||t!=nil||b!=nil||!through.Before(before)||fit.After(r.Captured)||h!=nil||len(hash)!=32||m.N<minTrain||m.Days<minDays||m.Days>m.N||len(m.Coef)!=len(r.X)||len(m.Pairs)!=len(r.Out)||!finite(r.Baseline)||r.Baseline<=0||r.Baseline>48||!validMoment(m.Player,m.N)||!validMoment(m.Team,m.N){return r.Baseline,false}
 for i,x:=range r.X{if !finite(x)||!finite(m.Coef[i]){return r.Baseline,false}}
 d:=dot(m.Coef,r.X)+m.Player.Sum/float64(m.Player.N+30)+.5*m.Team.Sum/float64(m.Team.N+80)
 pair,n:=0.,0;seen:=map[int]bool{}
 for i,p:=range m.Pairs{
  if p.ID<=0||p.ID!=r.Out[i]||seen[p.ID]||!validMoment(p.Moment,m.N){return r.Baseline,false}
  seen[p.ID]=true
  if p.Moment.N>=3{pair+=p.Moment.Sum/float64(p.Moment.N+15);n++}
 }
 if n>0{d+=pair/float64(n)}
 if !finite(d){return r.Baseline,false}
 return clamp(r.Baseline+clamp(d,-4,4),1,48),true
}
func (m Model)Predict(r Sample)(float64,bool){
 receipt,ok:=m.Receipt(r);if !ok{return r.Baseline,false};return receipt.Predict(r)
}
