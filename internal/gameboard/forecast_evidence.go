package gameboard

import "math"

// ForecastEvidence is frozen independently of the inherited V2 context. Keeping
// both permits paired score-error and probability comparisons after settlement.
type ForecastEvidence struct {
	Strength                             *StrengthEvidence `json:"strength,omitempty"`
	MarginModel                          *MarginEvidence   `json:"marginModel,omitempty"`
	CoverValidation                      *CoverEvidence    `json:"coverValidation,omitempty"`
	MarginActive                         bool              `json:"marginActive"`
	TotalActive                          bool              `json:"totalActive"`
	EvaluationGames                      int               `json:"evaluationGames"`
	EvaluationDates                      int               `json:"evaluationDates"`
	Revision                             string            `json:"revision"`
	Through                              string            `json:"through"`
	Games                                int               `json:"games"`
	Dates                                int               `json:"dates"`
	Active                               bool              `json:"active"`
	PaceActive                           bool              `json:"paceActive"`
	PaceGames                            int               `json:"paceGames"`
	Margin, Total                        float64
	BaseMargin, BaseTotal                float64
	MarginSigma, TotalSigma              float64
	Pace, HomeEfficiency, AwayEfficiency float64
}

func (f *ForecastEvidence) Valid(date string) bool {
	if f == nil || (f.Revision != "v3-games-scores-v2" && f.Revision != "v3-games-scores-v3") || f.Through >= date || f.Games < 0 || f.Dates < 0 || f.MarginSigma < 8 || f.TotalSigma < 12 || f.Total <= 0 {
		return false
	}
	for _, x := range []float64{f.Margin, f.Total, f.BaseMargin, f.BaseTotal, f.MarginSigma, f.TotalSigma, f.Pace, f.HomeEfficiency, f.AwayEfficiency} {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	if s := f.Strength; s != nil {
		if s.Through >= date {
			return false
		}
		for _, x := range []float64{s.Pace, s.RatingMargin, s.ProposedMargin, s.Home.AdjustedOffense, s.Home.AdjustedDefense, s.Away.AdjustedOffense, s.Away.AdjustedDefense} {
			if math.IsNaN(x) || math.IsInf(x, 0) {
				return false
			}
		}
		if s.Available && (s.Games < 80 || s.Home.Games < 8 || s.Away.Games < 8 || s.Pace <= 0) {
			return false
		}
		if s.Applied && (f.CoverValidation == nil || !f.CoverValidation.Ready) {
			return false
		}
	}
	if c := f.CoverValidation; c != nil {
		if c.Through >= date {
			return false
		}
		for _, x := range []float64{c.BaselineLoss, c.CandidateLoss, c.BaselineBrier, c.CandidateBrier} {
			if math.IsNaN(x) || math.IsInf(x, 0) {
				return false
			}
		}
		if c.Ready && (c.N < 30 || c.Dates < 7 || c.CandidateLoss >= c.BaselineLoss || c.CandidateBrier >= c.BaselineBrier) {
			return false
		}
	}
	if m := f.MarginModel; m != nil {
		for _, x := range []float64{m.PooledSigma, m.CandidateSigma} {
			if math.IsNaN(x) || math.IsInf(x, 0) || x < 8 {
				return false
			}
		}
		if m.Active && (m.Games < 40 || m.Dates < 10) {
			return false
		}
		if m.Applied && (f.CoverValidation == nil || !f.CoverValidation.Ready) {
			return false
		}
	}
	if f.Active && (f.Games < 80 || f.Dates < 14) {
		return false
	}
	return !f.PaceActive || f.PaceGames >= 80
}

// FirstSideProbability keeps home handicap and Over/Under push handling in one
// place for capture and integrity checking. ML and spreads share the margin.
func (f *ForecastEvidence) FirstSideProbability(market string, line float64) (p, push float64) {
	var win, lose float64
	switch market {
	case "total":
		win, lose, push = TotalProb(f.Total, f.TotalSigma, line)
	case "spread": // home wins when home margin + signed home handicap > 0
		win, lose, push = TotalProb(f.Margin, f.MarginSigma, -line)
	case "moneyline":
		win, lose, _ = TotalProb(f.Margin, f.MarginSigma, 0.5)
		push = 0
		lose = 1 - win
	default:
		return math.NaN(), 0
	}
	return win / (win + lose), push
}
