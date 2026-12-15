package v3

import (
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/predictor"
	"sort"
	"time"
)

// PropCalibration learns each exact stat/combination separately from the new
// revision's own frozen raw predictions. No previous policy wins are imported.
type PropCalibration struct {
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
func fitPropCalibrations(rows []Result, date string, at time.Time) map[string]PropCalibration {
	groups := map[string][]calObservation{}
	seen := map[string]bool{}
	ordered := append([]Result(nil), rows...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].LoggedAt < ordered[j].LoggedAt })
	for _, r := range ordered {
		f := r.Forecast
		u := f.Next
		stamp, err := time.Parse(time.RFC3339Nano, r.Grade.SourceFetchedAt)
		if u == nil || u.Policy != NextPolicy || f.Date >= date || err != nil || !stamp.Before(at) || !Valid(f) || !r.Grade.Verified() || (r.Grade.Result != "WIN" && r.Grade.Result != "LOSS") || r.Grade.GameID != f.GameID || r.Grade.PlayerID != f.PlayerID || r.Grade.Stat != f.Stat || r.Grade.Line != f.Line || r.Grade.LoggedAt != f.LoggedAt || seen[key(f)] || !finite(u.RawOver) || u.RawOver < 0 || u.RawOver > 1 {
			continue
		}
		tip, te := time.Parse(time.RFC3339Nano, f.Tip)
		if te != nil || stamp.Before(tip) || r.Grade.Actual == f.Line {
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
		candidate := calibrationFit(obs[:cut])
		validationDates := map[string]bool{}
		gain, brier := 0., 0.
		for _, r := range obs[cut:] {
			p := candidate.probability(r.raw, r.market)
			base := clamp(r.blend*r.raw+(1-r.blend)*r.market, .01, .99)
			loss := func(p float64) float64 { return -r.y*math.Log(p) - (1-r.y)*math.Log1p(-p) }
			gain += loss(base) - loss(p)
			brier += (base-r.y)*(base-r.y) - (p-r.y)*(p-r.y)
			validationDates[r.date] = true
		}
		c.ValidationN = len(obs) - cut
		c.ValidationDays = len(validationDates)
		c.Gain = gain / float64(c.ValidationN)
		if c.ValidationN >= 50 && c.ValidationDays >= 4 && gain > 0 && brier >= 0 {
			fit := calibrationFit(obs)
			c.Intercept = fit.Intercept
			c.Model = fit.Model
			c.Market = fit.Market
			c.Active = true
			c.Reason = "Independent V3 model/book calibration improved log loss and Brier on later-date validation"
		}
		out[stat] = c
	}
	return out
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
