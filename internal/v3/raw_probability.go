package v3

import (
	"propsmodel/internal/combo"
	"propsmodel/internal/data"
	"propsmodel/internal/model"
	"propsmodel/internal/predictor"
)

func unblendedPrice(p predictor.Pred, s data.Stat, line float64, game, player int) (float64, error) {
	var q model.Probs
	var e error
	if s.IsCombo() {
		q, e = combo.CachedSimulate(p, combo.Default, 2000, int64(player)*1000003+int64(game)).ProbOver(s, line)
	} else {
		q, e = p.ProbOver(s, line)
	}
	return q.Over, e
}

func forecastRaw(f Forecast, p predictor.Pred) (float64, error) {
	if data.Stat(f.Stat).IsCombo() && f.Next != nil && f.Next.Correlation != nil {
		q, err := combo.CachedSimulate(p, *f.Next.Correlation, 2000, int64(f.PlayerID)*1000003+int64(f.GameID)).ProbOver(data.Stat(f.Stat), f.Line)
		return q.Over, err
	}
	return unblendedPrice(p, data.Stat(f.Stat), f.Line, f.GameID, f.PlayerID)
}
