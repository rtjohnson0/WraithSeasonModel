package gameboard

import "math"

// ForecastEvidence is frozen independently of the inherited V2 context. Keeping
// both permits paired score-error and probability comparisons after settlement.
type ForecastEvidence struct {
	MarginActive                         bool   `json:"marginActive"`
	TotalActive                          bool   `json:"totalActive"`
	EvaluationGames                      int    `json:"evaluationGames"`
	EvaluationDates                      int    `json:"evaluationDates"`
	Revision                             string `json:"revision"`
	Through                              string `json:"through"`
	Games                                int    `json:"games"`
	Dates                                int    `json:"dates"`
	Active                               bool   `json:"active"`
	PaceActive                           bool   `json:"paceActive"`
	PaceGames                            int    `json:"paceGames"`
	Margin, Total                        float64
	BaseMargin, BaseTotal                float64
	MarginSigma, TotalSigma              float64
	Pace, HomeEfficiency, AwayEfficiency float64
}

func (f *ForecastEvidence) Valid(date string) bool {
	if f == nil || f.Revision != "v3-games-scores-v2" || f.Through >= date || f.Games < 0 || f.Dates < 0 || f.MarginSigma < 8 || f.TotalSigma < 12 || f.Total <= 0 {
		return false
	}
	for _, x := range []float64{f.Margin, f.Total, f.BaseMargin, f.BaseTotal, f.MarginSigma, f.TotalSigma, f.Pace, f.HomeEfficiency, f.AwayEfficiency} {
		if math.IsNaN(x) || math.IsInf(x, 0) {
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
