package rateupgrade

import (
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"

	"time"
)

const V3Policy = "v3-minutes-location-v1"

type Result struct {
	V3Policy                                  string          `json:"v3Policy,omitempty"`
	V3Prediction                              *predictor.Pred `json:"v3Prediction,omitempty"`
	V3Over                                    float64         `json:"v3Over,omitempty"`
	Prediction                                predictor.Pred  `json:"prediction"`
	Policy                                    string          `json:"policy"`
	Minutes                                   float64         `json:"minutes"`
	Mean                                      float64         `json:"mean"`
	MinutesOver                               float64         `json:"minutesOver"`
	PointsOver                                float64         `json:"pointsOver"`
	AssistOver                                float64         `json:"assistOver"`
	MinutesActive, PointsActive, AssistActive bool
	Fit                                       Model                  `json:"fit"`
	Assist                                    opportunity.CountModel `json:"assist"`
}

func Compute(r replay.Record, live predictor.Pred, fit Model, count opportunity.CountModel) (Result, error) {
	p := fit.Minutes(live, r.Row.G.PlayerID)
	over, e := blendProbability(r, p)
	if e != nil {
		return Result{}, e
	}
	out := Result{Prediction: p, Policy: Policy, Minutes: p.Minutes, Mean: p.Mean(r.Stat), MinutesOver: over, PointsOver: r.P1, AssistOver: r.P1, MinutesActive: fit.MinutesActive, Fit: fit}
	if fit.MinutesActive {
		location := fit.MinutesLocation(live, r.Row.G.PlayerID)
		vp, err := blendProbability(r, location)
		if err != nil {
			return out, err
		}
		out.V3Policy = V3Policy
		out.V3Prediction = &location
		out.V3Over = vp
	}
	if r.Stat == data.Points {
		out.PointsOver = fit.CalibratePoints(r.P1)
		out.PointsActive = fit.PointsActive
	}
	if r.Stat == data.Assists && count.Available {
		raw, err := AssistProbability(p, count, r.Line)
		if err != nil {
			return out, err
		}
		out.AssistOver = r.BlendWeight*raw.Over + (1-r.BlendWeight)*r.Market
		out.Mean, _ = count.Moments(p.Minutes)
		out.AssistActive = true
		out.Assist = count
	}
	return out, nil
}

// CountAsOf also excludes revised box-score successes not available at capture.
// Tracking itself is independently timestamp-filtered by FitCount.
func CountAsOf(ix *opportunity.Index, fetches map[[2]int]string, r replay.Record, at time.Time) opportunity.CountModel {
	if ix == nil || r.Stat != data.Assists {
		return opportunity.CountModel{}
	}
	old := ix.History[r.Row.G.PlayerID]
	var filtered []data.PlayerGame
	for _, g := range old {
		stamp, e := time.Parse(time.RFC3339Nano, fetches[[2]int{g.GameID, g.PlayerID}])
		if e == nil && stamp.Before(at) {
			filtered = append(filtered, g)
		}
	}
	ix.History[r.Row.G.PlayerID] = filtered
	ix.AsOf = at
	out := ix.FitCount(r.Row.G.PlayerID, data.Assists, r.Date)
	ix.History[r.Row.G.PlayerID] = old
	return out
}

func blendProbability(r replay.Record, p predictor.Pred) (float64, error) {
	q, e := p.ProbOver(r.Stat, r.Line)
	return r.BlendWeight*q.Over + (1-r.BlendWeight)*r.Market, e
}

// ValidateFrozen checks saved numeric outputs against their frozen distribution
// and calibration coefficients. It never refits them using later history.
func ValidateFrozen(r replay.Record, x Result) bool {
	for _, v := range []float64{x.MinutesOver, x.PointsOver, x.AssistOver, x.Fit.Intercept, x.Fit.Slope} {
		if !finite(v) {
			return false
		}
	}
	if x.MinutesActive != x.Fit.MinutesActive || x.PointsActive != (r.Stat == data.Points && x.Fit.PointsActive) {
		return false
	}
	if x.V3Policy != "" {
		if x.V3Policy != V3Policy || x.V3Prediction == nil || !finite(x.V3Over) {
			return false
		}
		p, e := blendProbability(r, *x.V3Prediction)
		if e != nil || math.Abs(p-x.V3Over) > 1e-9 {
			return false
		}
	}
	if x.Policy != Policy || x.Fit.Before != r.Date || !finite(x.Minutes) || x.Minutes < 0 || x.Minutes > 48 || x.Minutes != x.Prediction.Minutes {
		return false
	}
	p, e := blendProbability(r, x.Prediction)
	if e != nil || !finite(p) || math.Abs(p-x.MinutesOver) > 1e-9 {
		return false
	}
	if x.PointsActive && (r.Stat != data.Points || math.Abs(x.Fit.CalibratePoints(r.P1)-x.PointsOver) > 1e-9) {
		return false
	}
	if x.AssistActive {
		if r.Stat != data.Assists || !x.Assist.Available || x.Assist.Through >= r.Date {
			return false
		}
		raw, e := AssistProbability(x.Prediction, x.Assist, r.Line)
		if e != nil || math.Abs(r.BlendWeight*raw.Over+(1-r.BlendWeight)*r.Market-x.AssistOver) > 1e-9 {
			return false
		}
	}
	return true
}
