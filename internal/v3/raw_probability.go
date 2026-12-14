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
		q, e = combo.Simulate(p, combo.Default, 2000, int64(player)*1000003+int64(game)).ProbOver(s, line)
	} else {
		q, e = p.ProbOver(s, line)
	}
	return q.Over, e
}
