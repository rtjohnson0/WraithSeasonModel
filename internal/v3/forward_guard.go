package v3

import (
	"math"
	"propsmodel/internal/data"
	"sort"
	"time"
)

// RegressionPolicy is a conservative, method-specific circuit breaker. It
// does not promote alternatives or claim statistical independence of props.
const RegressionPolicy = "forward-regression-guard-v1"

type RegressionDay struct {
	N int `json:"n"`
	LossDelta float64 `json:"lossDelta"`
	BrierDelta float64 `json:"brierDelta"`
	HitDelta int `json:"hitDelta"`
}
type RegressionEvidence struct {
	Policy string `json:"policy"`
	Method string `json:"method"`
	N int `json:"n"`
	Days int `json:"days"`
	LossDelta float64 `json:"lossDelta"`
	BrierDelta float64 `json:"brierDelta"`
	HitDelta int `json:"hitDelta"`
	WorseDays int `json:"worseDays"`
	Daily map[string]RegressionDay `json:"daily"`
	Suspended bool `json:"suspended"`
}

func regressionDecision(g RegressionEvidence) bool {
	return g.N >= 200 && g.Days >= 7 && g.LossDelta >= .01 &&
		g.BrierDelta > 0 && g.HitDelta < 0 && g.WorseDays*3 >= g.Days*2
}

func summarizeRegression(method string, daily map[string]RegressionDay) RegressionEvidence {
	g := RegressionEvidence{Policy:RegressionPolicy, Method:method, Daily:daily, Days:len(daily)}
	keys := make([]string,0,len(daily))
	for d := range daily {keys=append(keys,d)}
	sort.Strings(keys)
	for _, d := range keys {
		v:=daily[d]
		g.N += v.N
		g.LossDelta += v.LossDelta
		g.BrierDelta += v.BrierDelta
		g.HitDelta += v.HitDelta
		if v.LossDelta > 0 {g.WorseDays++}
	}
	if g.N>0 {
		g.LossDelta/=float64(g.N)
		g.BrierDelta/=float64(g.N)
	}
	g.Suspended=regressionDecision(g)
	return g
}

func validRegressionEvidence(g RegressionEvidence, date string) bool {
	if g.Policy!=RegressionPolicy || !finite(g.LossDelta) || !finite(g.BrierDelta) {return false}
	for d,v:=range g.Daily {
		age:=data.DayNumber(date)-data.DayNumber(d)
		if _,err:=time.Parse("2006-01-02",d);err!=nil||age<1||age>30||v.N<=0||
			!finite(v.LossDelta)||!finite(v.BrierDelta)||v.HitDelta < -v.N||v.HitDelta>v.N {return false}
	}
	x:=summarizeRegression(g.Method,g.Daily)
	return x.N==g.N&&x.Days==g.Days&&x.WorseDays==g.WorseDays&&x.HitDelta==g.HitDelta&&
		math.Abs(x.LossDelta-g.LossDelta)<1e-9&&math.Abs(x.BrierDelta-g.BrierDelta)<1e-9&&x.Suspended==g.Suspended
}

// Use only already frozen, verified, earlier-date matched decisions where
// this exact method actually ran. Same-day grades and later corrections are
// excluded. No reconstructed probabilities, combos, or old unpaired rows.
func forwardRegressionGuard(rows []Result, choices map[string]ProductionChoice, date string, at time.Time) map[string]RegressionEvidence {
	daily:=map[string]map[string]RegressionDay{}
	for stat:=range choices {daily[stat]=map[string]RegressionDay{}}
	seen:=map[string]bool{}
	ordered:=append([]Result(nil),rows...)
	sort.SliceStable(ordered,func(i,j int)bool{return ordered[i].LoggedAt<ordered[j].LoggedAt})
	for _,r:=range ordered {
		f,g:=r.Forecast,r.Grade
		choice,ok:=choices[f.Stat]
		age:=data.DayNumber(date)-data.DayNumber(f.Date)
		if !ok||age<1||age>30||data.Stat(f.Stat).IsCombo()||f.Next==nil||f.Next.Production==nil||f.Next.Production.BeforeRepair==nil||f.Next.Production.Methods[f.Stat]!=choice.Method||seen[key(f)]||!Valid(f){continue}
		stamp,err:=time.Parse(time.RFC3339Nano,g.SourceFetchedAt)
		tip,te:=time.Parse(time.RFC3339Nano,f.Tip)
		if err!=nil||te!=nil||stamp.Before(tip)||!stamp.Before(at)||!g.Verified()||
			g.GameID!=f.GameID||g.PlayerID!=f.PlayerID||g.Stat!=f.Stat||g.LoggedAt!=f.LoggedAt||g.Line!=f.Line||g.Side!=f.Side||
			!finite(g.Actual)||g.Actual==f.Line||(g.Result!="WIN"&&g.Result!="LOSS"){continue}
		win:=(f.Side=="OVER"&&g.Actual>f.Line)||(f.Side=="UNDER"&&g.Actual<f.Line)
		if win!=(g.Result=="WIN"){continue}
		seen[key(f)]=true
		y:=0.
		if g.Actual>f.Line{y=1}
		p,q:=f.Variants["full"],f.Next.Production.BeforeRepair.Over
		loss:=func(p float64)float64{p=clamp(p,.001,.999);return -y*math.Log(p)-(1-y)*math.Log1p(-p)}
		hit:=func(p float64)int{if (p>=.5&&y==1)||(p<.5&&y==0){return 1};return 0}
		d:=daily[f.Stat][f.Date]
		d.N++
		d.LossDelta+=loss(p)-loss(q)
		d.BrierDelta+=(p-y)*(p-y)-(q-y)*(q-y)
		d.HitDelta+=hit(p)-hit(q)
		daily[f.Stat][f.Date]=d
	}
	out:=map[string]RegressionEvidence{}
	for stat,choice:=range choices{out[stat]=summarizeRegression(choice.Method,daily[stat])}
	return out
}

// Keep the validated candidate and its evidence on disk for inspection.
// Apply only non-suspended methods. If all fail, use the pre-repair joint
// engine. The incumbent V2 checkpoint and existing logs are never changed.
func effectiveProduction(plan *ProductionPlan) *ProductionPlan {
	if plan==nil{return nil}
	copy:=*plan
	copy.Choices=map[string]ProductionChoice{}
	for stat,c:=range plan.Choices {
		if !plan.ForwardGuard[stat].Suspended {copy.Choices[stat]=c}
	}
	if len(copy.Choices)==0{return nil}
	return &copy
}
