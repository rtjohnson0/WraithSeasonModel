package v3

import (
	"math"
 "path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/predictor"
	"sort"
	"time"
)

// PropCalibration learns each exact stat/combination separately from the new
// revision's own frozen raw predictions. No previous policy wins are imported.
type PropCalibration struct {
 SingleOverN int `json:"singleOverN,omitempty"`
 SingleUnderN int `json:"singleUnderN,omitempty"`
 SingleOverGain float64 `json:"singleOverGain,omitempty"`
 SingleUnderGain float64 `json:"singleUnderGain,omitempty"`
 ComboOverN int `json:"comboOverN,omitempty"`
 ComboUnderN int `json:"comboUnderN,omitempty"`
 ComboOverGain float64 `json:"comboOverGain,omitempty"`
 ComboUnderGain float64 `json:"comboUnderGain,omitempty"`
	SourceID       string  `json:"sourceID,omitempty"`
	FittedThrough  string  `json:"fittedThrough,omitempty"`
	Config         string  `json:"config,omitempty"`
	Source         string  `json:"source,omitempty"`
	Stat           string  `json:"stat"`
	N              int     `json:"n"`
	Days           int     `json:"days"`
	Through        string  `json:"through"`
	Active         bool    `json:"active"`
	Intercept      float64 `json:"intercept"`
	Model          float64 `json:"model"`
	Market         float64 `json:"market"`
	ValidationN    int     `json:"validationN"`
	ValidationDays int     `json:"validationDays"`
	Gain           float64 `json:"gain"`
	Reason         string  `json:"reason"`
 MarketLogGain float64 `json:"marketLogGain"`
 MarketBrierGain float64 `json:"marketBrierGain"`
 ValidationWinningDays int `json:"validationWinningDays,omitempty"`
 ValidationBrierGain float64 `json:"validationBrierGain,omitempty"`
 OverSupport int `json:"overSupport,omitempty"`
 UnderSupport int `json:"underSupport,omitempty"`
 OverGap float64 `json:"overGap,omitempty"`
 UnderGap float64 `json:"underGap,omitempty"`
}
type calObservation struct {
	date, key             string
	raw, market, blend, y float64
}

func calibrationFit(rows []calObservation) PropCalibration {
	c := PropCalibration{Model: .5, Market: .5}
	for it := 0; it < 40; it++ {
		coef := []float64{c.Intercept, c.Model, c.Market}
		prior := []float64{0, .5, .5}
		pen := []float64{50, 100, 100}
		var h [3][3]float64
		var g [3]float64
		for i := 0; i < 3; i++ {
			g[i] = pen[i] * (coef[i] - prior[i])
			h[i][i] = pen[i]
		}
		for _, r := range rows {
			x := [3]float64{1, logit(r.raw), logit(r.market)}
			p := logistic(coef[0] + coef[1]*x[1] + coef[2]*x[2])
			v := p * (1 - p)
			for i := 0; i < 3; i++ {
				g[i] += (p - r.y) * x[i]
				for j := 0; j < 3; j++ {
					h[i][j] += v * x[i] * x[j]
				}
			}
		}
		delta, ok := solve3(h, g)
		if !ok {
			break
		}
		c.Intercept -= delta[0]
		c.Model -= delta[1]
		c.Market -= delta[2]
		if math.Abs(delta[0])+math.Abs(delta[1])+math.Abs(delta[2]) < 1e-8 {
			break
		}
	}
	c.Intercept = clamp(c.Intercept, -.25, .25)
	c.Model = clamp(c.Model, .1, 1.5)
	c.Market = clamp(c.Market, 0, 1.5)
	return c
}
func solve3(a [3][3]float64, b [3]float64) ([3]float64, bool) {
	for i := 0; i < 3; i++ {
		pivot := i
		for j := i + 1; j < 3; j++ {
			if math.Abs(a[j][i]) > math.Abs(a[pivot][i]) {
				pivot = j
			}
		}
		if math.Abs(a[pivot][i]) < 1e-12 {
			return b, false
		}
		a[i], a[pivot] = a[pivot], a[i]
		b[i], b[pivot] = b[pivot], b[i]
		d := a[i][i]
		for k := i; k < 3; k++ {
			a[i][k] /= d
		}
		b[i] /= d
		for j := 0; j < 3; j++ {
			if j == i {
				continue
			}
			v := a[j][i]
			for k := i; k < 3; k++ {
				a[j][k] -= v * a[i][k]
			}
			b[j] -= v * b[i]
		}
	}
	return b, true
}
func (c PropCalibration) probability(raw, market float64) float64 {
	return clamp(logistic(c.Intercept+c.Model*logit(raw)+c.Market*logit(market)), .01, .99)
}
// Fit a convex log-odds blend on earlier settled dates only. Constraining
// the slopes to sum to one avoids amplifying two correlated signals.
func fitMarketResidual(rows []calObservation) PropCalibration {
 best:=PropCalibration{Market:1}
 minimum:=math.Inf(1)
 for step:=0;step<=20;step++ {
  w:=float64(step)/20
  bias:=0.
  for iter:=0;iter<10;iter++ {
   grad,curvature:=50*bias,50.
   for _,r:=range rows {
    p:=logistic(bias+w*logit(clamp(r.raw,.01,.99))+(1-w)*logit(clamp(r.market,.01,.99)))
    grad+=p-r.y
    curvature+=p*(1-p)
   }
   bias=clamp(bias-grad/curvature,-.25,.25)
  }
  c:=PropCalibration{Intercept:bias,Model:w,Market:1-w}
  score:=25*bias*bias+w*w
  for _,r:=range rows {
   p:=c.probability(clamp(r.raw,.01,.99),clamp(r.market,.01,.99))
   score-=r.y*math.Log(p)+(1-r.y)*math.Log1p(-p)
  }
  if score<minimum {minimum=score;best=c}
 }
 return best
}

func fitPropCalibrations(rows []Result, date string, at time.Time) map[string]PropCalibration {
	groups := map[string][]calObservation{}
 type receipt struct{ captured, settled time.Time; incumbent float64; side string }
 receipts:=map[string]receipt{}
	seen := map[string]bool{}
	ordered := append([]Result(nil), rows...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].LoggedAt < ordered[j].LoggedAt })
	for _, r := range ordered {
		f := r.Forecast
		u := f.Next
		stamp, err := time.Parse(time.RFC3339Nano, r.Grade.SourceFetchedAt)
		if !finite(f.MarketOver)||f.MarketOver<=0||f.MarketOver>=1||u == nil || u.Policy != NextPolicy || f.Date >= date || err != nil || !stamp.Before(at) || !Valid(f) || !r.Grade.Verified() || (r.Grade.Result != "WIN" && r.Grade.Result != "LOSS") || r.Grade.GameID != f.GameID || r.Grade.PlayerID != f.PlayerID || r.Grade.Stat != f.Stat || r.Grade.Line != f.Line || r.Grade.LoggedAt != f.LoggedAt || seen[key(f)] || !finite(u.RawOver) || u.RawOver < 0 || u.RawOver > 1 {
			continue
		}
		tip, te := time.Parse(time.RFC3339Nano, f.Tip)
		logged,le:=time.Parse(time.RFC3339Nano,f.LoggedAt)
 if te != nil || le!=nil || !logged.Before(tip) || !benchmarkGrade(f,r.Grade) || stamp.Before(tip) || r.Grade.Actual == f.Line {
			continue
		}
		win := r.Grade.Actual > f.Line
		if f.Side == "UNDER" {
			win = r.Grade.Actual < f.Line
		}
		if win != (r.Grade.Result == "WIN") {
			continue
		}
		seen[key(f)] = true
		y := 0.
		if r.Grade.Actual > f.Line {
			y = 1
		}
		incumbent:=f.Variants["full"]
 if !finite(incumbent)||incumbent<=0||incumbent>=1{continue}
 receipts[key(f)]=receipt{logged,stamp,incumbent,f.Side}
 groups[f.Stat] = append(groups[f.Stat], calObservation{f.Date, key(f), u.RawOver, f.MarketOver, f.Blend, y})
	}
	out := map[string]PropCalibration{}
	for stat, obs := range groups {
		sort.SliceStable(obs, func(i, j int) bool {
			if obs[i].date != obs[j].date {
				return obs[i].date < obs[j].date
			}
			return obs[i].key < obs[j].key
		})
		days := map[string]bool{}
		for _, r := range obs {
			days[r.date] = true
		}
		c := PropCalibration{Stat: stat, N: len(obs), Days: len(days), Through: obs[len(obs)-1].date, Reason: "Collecting independent V3 raw predictions; inherited blend retained"}
		for _,r:=range obs {v:=receipts[r.key];if v.side=="OVER"{c.OverSupport++;c.OverGap+=r.y-v.incumbent}else if v.side=="UNDER"{c.UnderSupport++;c.UnderGap+=v.incumbent-r.y}}
 if c.OverSupport>0{c.OverGap/=float64(c.OverSupport)};if c.UnderSupport>0{c.UnderGap/=float64(c.UnderSupport)}
 if len(obs) < 200 || len(days) < 14 {
			out[stat] = c
			continue
		}
		cut := len(obs) * 3 / 4
		for cut > 0 && obs[cut-1].date == obs[cut].date {
			cut--
		}
		if cut < 100 {
			out[stat] = c
			continue
		}
		c.Reason = "Independent candidate has not cleared later-date log-loss and Brier validation; inherited blend retained"
        // Holdout starts at the earliest actual capture on the first validation
        // date. A prior slate's grade fetched after that cutoff is unavailable.
        cutoff:=receipts[obs[cut].key].captured
        for _,r:=range obs[cut:]{if t:=receipts[r.key].captured;t.Before(cutoff){cutoff=t}}
        train:=[]calObservation{}
        for _,r:=range obs[:cut]{if receipts[r.key].settled.Before(cutoff){train=append(train,r)}}
        if len(train)<100 {out[stat]=c;continue}
        candidate := fitMarketResidual(train)
        validationDates := map[string]float64{}
        gain, brier := 0., 0.
        for _, r := range obs[cut:] {
            p := candidate.probability(r.raw, r.market)
            // Compare against the exact probability customers saw, not a
            // weaker reconstructed raw/book blend.
            base := clamp(receipts[r.key].incumbent,.01,.99)
            loss := func(p float64) float64 { return -r.y*math.Log(p) - (1-r.y)*math.Log1p(-p) }
            delta:=loss(base)-loss(p)
            market:=clamp(r.market,.01,.99)
            c.MarketLogGain+=loss(market)-loss(p)
            c.MarketBrierGain+=(market-r.y)*(market-r.y)-(p-r.y)*(p-r.y)
            if data.Stat(stat).IsCombo(){
                switch receipts[r.key].side {
                case "OVER": c.ComboOverN++; c.ComboOverGain+=delta
                case "UNDER": c.ComboUnderN++; c.ComboUnderGain+=delta
                }
            }
            if !data.Stat(stat).IsCombo() {
                c.recordSingleGain(receipts[r.key].side,delta)
            }
            gain += delta
            brier += (base-r.y)*(base-r.y) - (p-r.y)*(p-r.y)
            validationDates[r.date]+=delta
        }
        c.ValidationN = len(obs) - cut
        c.ValidationDays = len(validationDates)
        c.Gain = gain / float64(c.ValidationN)
        c.ValidationBrierGain=brier/float64(c.ValidationN)
        for _,gain:=range validationDates{if gain>0{c.ValidationWinningDays++}}
        c.MarketLogGain/=float64(c.ValidationN)
        c.MarketBrierGain/=float64(c.ValidationN)
        if c.ComboOverN>0{c.ComboOverGain/=float64(c.ComboOverN)}
        if c.ComboUnderN>0{c.ComboUnderGain/=float64(c.ComboUnderN)}
        if calibrationPromotion(c) && !data.Stat(stat).IsCombo() && !c.singleDirectionsOK() {
            c.Reason="Incumbent retained: singles need 20 holdout forecasts per frozen side and nonnegative log-loss gain on each"
        } else if calibrationPromotion(c) && data.Stat(stat).IsCombo() && !comboDirectionCheck(c) {
            c.Reason="Incumbent retained: combo needs 20 holdout forecasts per side and nonnegative log-loss gain on both sides"
        } else if calibrationPromotion(c) && !(finite(c.MarketLogGain)&&finite(c.MarketBrierGain)&&c.MarketLogGain>0&&c.MarketBrierGain>0){
            c.Reason="Incumbent retained: challenger did not beat the frozen market on both held-out scores"
        } else if calibrationPromotion(c) {
            fit := candidate // deploy the exact coefficients evaluated on the holdout
            c.Intercept = fit.Intercept
            c.Model = fit.Model
            c.Market = fit.Market
            c.Active = true
            c.Reason = "Independent V3 calibration improved the market and frozen incumbent on later-date log loss, Brier and majority of dates"
        }
		out[stat] = c
	}
	return out
}
// Positive aggregate gain alone is insufficient: improvement must also
// survive date clustering, and both proper scoring rules must agree.
func calibrationPromotion(c PropCalibration) bool {
 return c.ValidationN>=50 && c.ValidationDays>=4 && c.ValidationWinningDays*2>c.ValidationDays && finite(c.Gain)&&c.Gain>0 && finite(c.ValidationBrierGain)&&c.ValidationBrierGain>0
}

// CalibrationAudit uses the same fitter as the production engine, separately
// for each revision. Positive chosen-side gap indicates underconfidence.
func CalibrationAudit(dir,date string,at time.Time)(map[string]map[string]PropCalibration,error){
 out:=map[string]map[string]PropCalibration{}
 for _,p:=range [][2]string{{"joint",JointSettledFile},{"production",ProductionSettledFile}}{
  rows,err:=Read[Result](filepath.Join(dir,p[1]));if err!=nil{return nil,err}
  out[p[0]]=fitPropCalibrations(rows,date,at)
 }
 return out,nil
}

func forecastPrice(f Forecast, p predictor.Pred) (float64, error) {
	if f.Next != nil && f.Next.Calibration.Active {
		raw, err := forecastRaw(f, p)
		if err != nil {
			return 0, err
		}
		return f.Next.Calibration.probability(raw, f.MarketOver), nil
	}
	if f.Next != nil && f.Next.Correlation != nil {
		raw, err := forecastRaw(f, p)
		return clamp(f.Blend*raw+(1-f.Blend)*f.MarketOver, .01, .99), err
	}
	return price(p, statOf(f), f.Line, f.MarketOver, f.Blend, f.GameID, f.PlayerID)
}

func statOf(f Forecast) data.Stat { return data.Stat(f.Stat) }

func comboDirectionCheck(c PropCalibration) bool {
 return c.ComboOverN>=20 && c.ComboUnderN>=20 && finite(c.ComboOverGain) && finite(c.ComboUnderGain) && c.ComboOverGain>=0 && c.ComboUnderGain>=0
}

// Use the incumbent side frozen at capture, never the outcome or the
// challenger's preferred direction. Maintain means for audit serialization.
func (c *PropCalibration) recordSingleGain(side string, delta float64) {
 switch side {
 case "OVER":
  c.SingleOverN++
  c.SingleOverGain+=(delta-c.SingleOverGain)/float64(c.SingleOverN)
 case "UNDER":
  c.SingleUnderN++
  c.SingleUnderGain+=(delta-c.SingleUnderGain)/float64(c.SingleUnderN)
 }
}

func (c PropCalibration) singleDirectionsOK() bool {
 return c.SingleOverN>=20 && c.SingleUnderN>=20 &&
  c.SingleOverN+c.SingleUnderN==c.ValidationN &&
  finite(c.SingleOverGain) && finite(c.SingleUnderGain) &&
  c.SingleOverGain>=0 && c.SingleUnderGain>=0
}
