package v3

import (
	"fmt"
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/picklog"
	"sort"
	"time"
)

const WorkloadShadowPolicy = "v3-persistent-role-minutes-shadow-v1"

// Frozen samples are recent, distinct, verified appearances for the current
// team, available before capture. The new minutes are not a published pick.
type WorkloadSample struct {
	GameID int `json:"gameId"`
	Date string `json:"date"`
	FinalAt string `json:"finalAt"`
	Minutes float64 `json:"minutes"`
}

type WorkloadShadow struct {
	Policy string `json:"policy"`
	AsOf string `json:"asOf"`
	Samples []WorkloadSample `json:"samples"`
	RecentMedian float64 `json:"recentMedian"`
	PreviousMedian float64 `json:"previousMedian"`
	TargetMinutes float64 `json:"targetMinutes"`
	Over float64 `json:"over"`
}

func medianMinutes(samples []WorkloadSample) float64 {
	x:=make([]float64,len(samples))
	for i,s:=range samples{x[i]=s.Minutes}
	sort.Float64s(x)
	return x[len(x)/2] // always 3 or 5
}

// Require a persistent shift, not one injury/blowout or noisy mean. Follow the
// new role only when the incumbent remains on the old-role side of its median.
// Strong shrinkage and a three-minute cap are fixed initial research choices.
func workloadTarget(samples []WorkloadSample, baseline float64)(float64,float64,float64,bool){
	if len(samples)!=8||!finite(baseline)||baseline<=0||baseline>48{return 0,0,0,false}
	recent,prior:=medianMinutes(samples[:3]),medianMinutes(samples[3:])
	delta:=recent-prior
	if math.Abs(delta)<4{return 0,0,0,false}
	for _,s:=range samples[:3]{
		if math.Abs(s.Minutes-recent)>3||delta*(s.Minutes-prior)<=0||math.Abs(s.Minutes-prior)<2{return 0,0,0,false}
	}
	gap:=recent-baseline
	if gap*delta<=0||math.Abs(gap)<2{return 0,0,0,false}
	target:=clamp(baseline+clamp(.5*gap,-3,3),1,48)
	return recent,prior,target,math.Abs(target-baseline)>1e-6
}

func buildWorkloadShadow(f Forecast, hist []data.PlayerGame, team int, at time.Time)*WorkloadShadow{
	if team<=0||f.Next==nil{return nil}
	samples:=[]WorkloadSample{}
	seen:=map[int]bool{}
	// Engine.Earlier is already sorted by date/game and as-of filtered.
	for i:=len(hist)-1;i>=0&&len(samples)<8;i--{
		g:=hist[i]
		stamp,err:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
		age:=data.DayNumber(f.Date)-data.DayNumber(g.Date)
		if age<1||age>35||err!=nil||!stamp.Before(at)||!g.SourceFinal||!g.BoxScoreComplete||!g.AnalyticsReady||!finite(g.Minutes)||g.Minutes<=0||g.Minutes>70||g.GameID<=0||g.GameID==f.GameID||g.PlayerID!=f.PlayerID||seen[g.GameID]{continue}
		// Do not stitch pre-trade roles into the current team's workload.
		if g.TeamID!=team{return nil}
		seen[g.GameID]=true
		samples=append(samples,WorkloadSample{g.GameID,g.Date,g.SourceFetchedAt,g.Minutes})
	}
	recent,prior,target,ok:=workloadTarget(samples,f.ProjMin)
	if !ok{return nil}
	p:=f.Distributions["full"].WithTargetMinutes(target)
	over,err:=forecastPrice(f,p)
	if err!=nil||!finite(over)||math.Abs(p.Minutes-target)>1e-8{return nil}
	return &WorkloadShadow{WorkloadShadowPolicy,at.UTC().Format(time.RFC3339Nano),samples,recent,prior,target,over}
}

func validWorkloadShadow(f Forecast)bool{
	if f.Next==nil||f.Next.WorkloadShadow==nil{return true}
	s:=f.Next.WorkloadShadow
	at,err:=time.Parse(time.RFC3339Nano,s.AsOf)
	logged,le:=time.Parse(time.RFC3339Nano,f.LoggedAt)
	if s.Policy!=WorkloadShadowPolicy||err!=nil||le!=nil||at.After(logged)||s.AsOf!=f.Next.AsOf{return false}
	seen:=map[int]bool{}
	lastDate,lastID:=f.Date,0
	for _,r:=range s.Samples{
		t,e:=time.Parse(time.RFC3339Nano,r.FinalAt)
		age:=data.DayNumber(f.Date)-data.DayNumber(r.Date)
		if e!=nil||!t.Before(at)||age<1||age>35||r.GameID<=0||r.GameID==f.GameID||seen[r.GameID]||r.Date>lastDate||(r.Date==lastDate&&r.GameID>=lastID)||!finite(r.Minutes)||r.Minutes<=0||r.Minutes>70{return false}
		seen[r.GameID]=true
		lastDate,lastID=r.Date,r.GameID
	}
	a,b,target,ok:=workloadTarget(s.Samples,f.ProjMin)
	if !ok||!finite(s.RecentMedian)||!finite(s.PreviousMedian)||!finite(s.TargetMinutes)||!finite(s.Over)||math.Abs(a-s.RecentMedian)>1e-8||math.Abs(b-s.PreviousMedian)>1e-8||math.Abs(target-s.TargetMinutes)>1e-8{return false}
	p:=f.Distributions["full"].WithTargetMinutes(target)
	q,e:=forecastPrice(f,p)
	return e==nil&&finite(q)&&math.Abs(p.Minutes-target)<1e-8&&math.Abs(q-s.Over)<1e-8
}

type WorkloadComparison struct {
	Players int `json:"players"`
	Dates int `json:"dates"`
	IncumbentMAE float64 `json:"incumbentMAE"`
	ShadowMAE float64 `json:"shadowMAE"`
	IncumbentRMSE float64 `json:"incumbentRMSE"`
	ShadowRMSE float64 `json:"shadowRMSE"`
	Incumbent []Score `json:"incumbent"`
	Shadow []Score `json:"shadow"`
}

func scoreWorkloadShadow(rows []Forecast, grades map[string]picklog.Settled, minutes map[string]*float64, date string)*WorkloadComparison{
 return scoreSelectedWorkload(rows, grades, minutes, date, func(f Forecast)*WorkloadShadow{if f.Next==nil{return nil};return f.Next.WorkloadShadow})
}
func scoreSelectedWorkload(rows []Forecast, grades map[string]picklog.Settled, minutes map[string]*float64, date string, selectShadow func(Forecast)*WorkloadShadow)*WorkloadComparison{
 valid:=make([]Forecast,0,len(rows))
 for _,f:=range rows{if Valid(f){valid=append(valid,f)}}
 return orderedWorkloadRows(valid).score(grades,minutes,date,selectShadow)
}

// One stable ordering per report. Never sort the frozen input in place.
type workloadRows []Forecast

func orderedWorkloadRows(rows []Forecast) workloadRows {
	ordered:=append([]Forecast(nil),rows...)
	sort.SliceStable(ordered,func(i,j int)bool{
		if ordered[i].LoggedAt!=ordered[j].LoggedAt{return ordered[i].LoggedAt<ordered[j].LoggedAt}
		return key(ordered[i])<key(ordered[j])
	})
	return ordered
}

func (ordered workloadRows) score(grades map[string]picklog.Settled, minutes map[string]*float64, date string, selectShadow func(Forecast)*WorkloadShadow)*WorkloadComparison{
	out:=&WorkloadComparison{}
	old,newScores:=map[string]*Score{},map[string]*Score{}
	seen,players,days:=map[string]bool{},map[string]bool{},map[string]bool{}
	for _,f:=range ordered{
		s:=selectShadow(f)
		if f.Date>date||s==nil||seen[key(f)]{continue}
		seen[key(f)]=true
		g:=grades[key(f)]
		stamp,err:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
		tip,te:=time.Parse(time.RFC3339Nano,f.Tip)
		verified:=err==nil&&te==nil&&!stamp.Before(tip)&&g.Verified()&&g.GameID==f.GameID&&g.PlayerID==f.PlayerID&&g.Stat==f.Stat&&g.Line==f.Line&&g.Side==f.Side&&g.LoggedAt==f.LoggedAt&&finite(g.Actual)
		win:=(f.Side=="OVER"&&g.Actual>f.Line)||(f.Side=="UNDER"&&g.Actual<f.Line)
		if !verified||!((g.Result=="PUSH"&&g.Actual==f.Line)||((g.Result=="WIN"||g.Result=="LOSS")&&g.Actual!=f.Line&&win==(g.Result=="WIN"))){
			g=picklog.Settled{Entry:f.Entry,Result:"REVIEW"}
			verified=false
		}
		category:="props"
		if data.Stat(f.Stat).IsCombo(){category="combos"}
		names:=[]string{category+"/all",category+"/"+f.Stat}
		if f.ShortlistRank>0{names=append(names,category+"/first-shortlist")}
		for _,name:=range names{
			if old[name]==nil{old[name]=&Score{Name:name};newScores[name]=&Score{Name:name}}
			addScore(old[name],f,g,f.Variants["full"],f.BaselineOver)
			addScore(newScores[name],f,g,s.Over,f.BaselineOver)
		}
		// One player-game, not four singles plus four combos. Choose the
		// first valid captured forecast deterministically, never best error.
		k:=fmt.Sprintf("%s/%d/%d",f.Date,f.GameID,f.PlayerID)
		if players[k]{continue}
		if m:=minutes[key(f)];verified&&m!=nil&&finite(*m)&&*m>0&&*m<=70{
            players[k]=true
			a,b:=f.ProjMin-*m,s.TargetMinutes-*m
			out.Players++
			days[f.Date]=true
			out.IncumbentMAE+=math.Abs(a);out.ShadowMAE+=math.Abs(b)
			out.IncumbentRMSE+=a*a;out.ShadowRMSE+=b*b
		}
	}
	if len(old)==0{return nil}
	out.Dates=len(days)
	if out.Players>0{
		n:=float64(out.Players)
		out.IncumbentMAE/=n;out.ShadowMAE/=n
		out.IncumbentRMSE=math.Sqrt(out.IncumbentRMSE/n);out.ShadowRMSE=math.Sqrt(out.ShadowRMSE/n)
	}
	keys:=[]string{}
	for k:=range old{keys=append(keys,k)}
	sort.Strings(keys)
	for _,k:=range keys{
		for _,s:=range []*Score{old[k],newScores[k]}{
			if s.N>0{n:=float64(s.N);s.LogLoss/=n;s.Brier/=n;s.BaselineLogLoss/=n}
		}
		out.Incumbent=append(out.Incumbent,*old[k]);out.Shadow=append(out.Shadow,*newScores[k])
	}
	return out
}
