package v3

import(
 "fmt"
 "math"
 "propsmodel/internal/picklog"
 "sort"
 "time"
)
const MinuteRiskPolicy="v3-minutes-empirical-risk-v1"
const riskNodes=21

type riskResidual struct{Date string;Value float64}
type MinuteRiskModel struct{
 Before, AsOf string
 Groups map[string][]riskResidual
}
type MinuteRiskEvidence struct{
 Policy string `json:"policy"`
 Before string `json:"before"`
 AsOf string `json:"asOf"`
 Group string `json:"group"`
 N int `json:"n"`
 Days int `json:"days"`
 Residuals [riskNodes]float64 `json:"residualQuantiles"`
 Nodes [riskNodes]float64 `json:"nodes"`
}
func riskBand(f Forecast)string{
 if f.ProjMin<20{return "under20"}
 if f.ProjMin<26{return "20-26"}
 if f.ProjMin<32{return "26-32"}
 return "32+"
}
func riskGroup(f Forecast)string{
 // Captured pregame flags, never inferred from realized short minutes.
 if len(f.Context.Features)==len(FeatureNames){
  if f.Context.Features[9]>0{return riskBand(f)+"/questionable"}
  if f.Context.Features[8]>0{return riskBand(f)+"/returning"}
 }
 return riskBand(f)+"/other"
}
func fitMinuteRisk(rows []Result,date string,at time.Time)MinuteRiskModel{
 m:=MinuteRiskModel{Before:date,AsOf:at.UTC().Format(time.RFC3339Nano),Groups:map[string][]riskResidual{}}
 ordered:=append([]Result(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{a,b:=ordered[i],ordered[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a.Forecast)<key(b.Forecast)})
 seen:=map[string]bool{}
 for _,r:=range ordered{
  f,g:=r.Forecast,r.Grade
  logged,e:=time.Parse(time.RFC3339Nano,f.LoggedAt);final,z:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
  if e!=nil||z!=nil||f.Date>=date||!final.Before(at)||at.Sub(logged)>90*24*time.Hour||!Valid(f){continue}
  k:=fmt.Sprintf("%s/%d/%d",f.Date,f.GameID,f.PlayerID)
  if seen[k]{continue};seen[k]=true
  if !benchmarkGrade(f,g)||r.ActualMinutes==nil||!finite(*r.ActualMinutes)||*r.ActualMinutes<=0||*r.ActualMinutes>70{continue}
  v:=riskResidual{f.Date,*r.ActualMinutes-f.ProjMin}
  for _,name:=range []string{riskGroup(f),riskBand(f),"all"}{m.Groups[name]=append(m.Groups[name],v)}
 }
 return m
}
func (m MinuteRiskModel)Forecast(f Forecast)*MinuteRiskEvidence{
 if m.Before!=f.Date||f.Next==nil||m.AsOf!=f.Next.AsOf{return nil}
 // Back off to larger pools, not fabricated injury risk when support is weak.
 for _,name:=range []string{riskGroup(f),riskBand(f),"all"}{
  rows:=m.Groups[name];days:=map[string]bool{};x:=[]float64{}
  for _,r:=range rows{days[r.Date]=true;x=append(x,r.Value)}
  min:=80;if name=="all"{min=200}
  if len(x)<min||len(days)<7{continue}
  sort.Float64s(x)
  e:=&MinuteRiskEvidence{Policy:MinuteRiskPolicy,Before:m.Before,AsOf:m.AsOf,Group:name,N:len(x),Days:len(days)}
  for i:=range e.Nodes{
   // Midpoint empirical quantiles, equally weighted; actual minutes include
   // overtime, unlike the 240-minute regulation allocation. Display only.
   j:=int((float64(i)+.5)*float64(len(x))/riskNodes)
   e.Residuals[i]=x[j];e.Nodes[i]=clamp(f.ProjMin+x[j],0,70)
  }
  return e
 }
 return nil
}
func validMinuteRisk(f Forecast)bool{
 if f.Next==nil||f.Next.MinuteRisk==nil{return true}
 e:=f.Next.MinuteRisk
 if e.Policy!=MinuteRiskPolicy||e.Before!=f.Date||e.AsOf!=f.Next.AsOf||e.N<80||e.Days<7||e.Days>e.N||(e.Group=="all"&&e.N<200)||(e.Group!="all"&&e.Group!=riskBand(f)&&e.Group!=riskGroup(f)){return false}
 for i,v:=range e.Residuals{
  if !finite(v)||v< -48||v>70||!finite(e.Nodes[i])||(i>0&&v<e.Residuals[i-1])||math.Abs(e.Nodes[i]-clamp(f.ProjMin+v,0,70))>1e-8{return false}
 }
 return true
}
type weightedMinute struct{v,w float64}
func incumbentNodes(f Forecast)[]weightedMinute{
 p:=f.Distributions["full"];out:=[]weightedMinute{}
 for i,n:=range p.MinNodes{w:=p.NodeWeight(i);if w>0{out=append(out,weightedMinute{n,w})}}
 sort.Slice(out,func(i,j int)bool{return out[i].v<out[j].v})
 return out
}
func riskCandidate(e *MinuteRiskEvidence)[]weightedMinute{
 out:=[]weightedMinute{};for _,v:=range e.Nodes{out=append(out,weightedMinute{v,1./riskNodes})};return out
}
func minuteQuantile(nodes []weightedMinute,q float64)float64{
 w:=0.;for _,n:=range nodes{w+=n.w;if w>=q-1e-10{return n.v}}
 return nodes[len(nodes)-1].v
}
func minuteCRPS(nodes []weightedMinute,y float64)float64{
 a,b:=0.,0.
 for _,n:=range nodes{a+=n.w*math.Abs(n.v-y);for _,p:=range nodes{b+=n.w*p.w*math.Abs(n.v-p.v)}}
 return a-.5*b
}
func shortProb(nodes []weightedMinute,target float64)float64{
 p:=0.;for _,n:=range nodes{if n.v<target{p+=n.w}};return p
}
type MinuteRiskScore struct{
 Scope string `json:"scope"`
 N int `json:"n"`
 Dates int `json:"dates"`
 BaseCRPS float64 `json:"baseCRPS"`
 CandidateCRPS float64 `json:"candidateCRPS"`
 BaseCoverage float64 `json:"baseCoverage"`
 CandidateCoverage float64 `json:"candidateCoverage"`
 BaseWidth float64 `json:"baseWidth"`
 CandidateWidth float64 `json:"candidateWidth"`
 BaseShortBrier float64 `json:"baseShortBrier"`
 CandidateShortBrier float64 `json:"candidateShortBrier"`
 ShortEvents int `json:"shortEvents"`
 days map[string]bool
}
func scoreMinuteRisk(rows []Forecast,grades map[string]picklog.Settled,minutes map[string]*float64,date string)[]MinuteRiskScore{
 groups:=map[string]*MinuteRiskScore{};seen:=map[string]bool{}
 ordered:=append([]Forecast(nil),rows...)
 sort.SliceStable(ordered,func(i,j int)bool{a,b:=ordered[i],ordered[j];if a.LoggedAt!=b.LoggedAt{return a.LoggedAt<b.LoggedAt};return key(a)<key(b)})
 for _,f:=range ordered{
  if f.Date>date||!Valid(f){continue}
  k:=fmt.Sprintf("%s/%d/%d",f.Date,f.GameID,f.PlayerID);if seen[k]{continue};seen[k]=true
  if f.Next==nil||f.Next.MinuteRisk==nil{continue}
  y:=minutes[key(f)];if !benchmarkGrade(f,grades[key(f)])||y==nil||!finite(*y)||*y<=0||*y>70{continue}
  a,b:=incumbentNodes(f),riskCandidate(f.Next.MinuteRisk);if len(a)==0{continue}
  al,ah:=minuteQuantile(a,.1),minuteQuantile(a,.9);bl,bh:=minuteQuantile(b,.1),minuteQuantile(b,.9)
  target:=f.ProjMin*.5;event:=0.;if *y<target{event=1}
  for _,name:=range []string{"all",riskBand(f),riskGroup(f)}{
   s:=groups[name];if s==nil{s=&MinuteRiskScore{Scope:name,days:map[string]bool{}};groups[name]=s}
   s.N++;s.days[f.Date]=true;s.Dates=len(s.days)
   s.BaseCRPS+=minuteCRPS(a,*y);s.CandidateCRPS+=minuteCRPS(b,*y)
   if *y>=al&&*y<=ah{s.BaseCoverage++};if *y>=bl&&*y<=bh{s.CandidateCoverage++}
   s.BaseWidth+=ah-al;s.CandidateWidth+=bh-bl
   p,q:=shortProb(a,target)-event,shortProb(b,target)-event
   s.BaseShortBrier+=p*p;s.CandidateShortBrier+=q*q;s.ShortEvents+=int(event)
  }
 }
 keys:=[]string{};for k:=range groups{keys=append(keys,k)};sort.Strings(keys)
 out:=[]MinuteRiskScore{};for _,k:=range keys{s:=groups[k];n:=float64(s.N);s.BaseCRPS/=n;s.CandidateCRPS/=n;s.BaseCoverage/=n;s.CandidateCoverage/=n;s.BaseWidth/=n;s.CandidateWidth/=n;s.BaseShortBrier/=n;s.CandidateShortBrier/=n;out=append(out,*s)}
 return out
}
