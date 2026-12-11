package main

// These fixed sensitivity comparisons use only already verified V5 questions.
// They diagnose components, do not train a correction or select live plays.
import (
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"sort"
)

type AblationSlice struct {
	Stat                 string   `json:"stat"`
	Variant              string   `json:"variant"`
	Questions            int      `json:"questions"`
	Dates                int      `json:"dates"`
	Brier                float64  `json:"brier"`
	LogLoss              float64  `json:"logLoss"`
	StatMAE              float64  `json:"statMAE"`
	GainVsBaseline       float64  `json:"gainVsBaseline"`
	DateClusteredSE      *float64 `json:"dateClusteredSE"`
	InsufficientEvidence bool     `json:"insufficientEvidence"`
}
type ablationAggregate struct {
	n                            int
	brier, loss, statError, gain float64
	dailyGain                    map[string]float64
	dailyN                       map[string]int
}
type v5Ablations map[string]*ablationAggregate

// Copy the exact frozen policy, removing one component at a time. This retains
// the minutes distribution shape rather than swapping only its average.
func ablationPredictions(base predictor.Pred, policy predictor.Adjustments) [4]predictor.Pred {
	minutesOnly := policy
	minutesOnly.Scale = [data.NStats]float64{}
	ratesOnly := predictor.Adjustments{Scale: policy.Scale}
	return [4]predictor.Pred{base, minutesOnly.Apply(base), ratesOnly.Apply(base), policy.Apply(base)}
}
func (a v5Ablations) observe(r replay.Record, base predictor.Pred, actual float64) error {
	preds := ablationPredictions(base, r.Policy)
	variants := [4]string{"baseline", "minutes-only", "rates-only", "full-v5"}
	y := 0.
	if actual > r.Line {
		y = 1
	}
	losses := [4]float64{}
	probs := [4]float64{}
	for i, p := range preds {
		raw, err := p.ProbOver(r.Stat, r.Line)
		if err != nil {
			return err
		}
		probs[i] = math.Max(.01, math.Min(.99, r.BlendWeight*raw.Over+(1-r.BlendWeight)*r.Market))
		losses[i] = -y*math.Log(probs[i]) - (1-y)*math.Log1p(-probs[i])
	}
	for i, id := range variants {
		key := string(r.Stat) + "/" + id
		g := a[key]
		if g == nil {
			g = &ablationAggregate{dailyGain: map[string]float64{}, dailyN: map[string]int{}}
			a[key] = g
		}
		gain := losses[0] - losses[i]
		g.n++
		g.brier += (probs[i] - y) * (probs[i] - y)
		g.loss += losses[i]
		g.statError += math.Abs(preds[i].Mean(r.Stat) - actual)
		g.gain += gain
		g.dailyGain[r.Date] += gain
		g.dailyN[r.Date]++
	}
	return nil
}
func (a v5Ablations) snapshot() []AblationSlice {
	keys := []string{}
	for k := range a {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := []AblationSlice{}
	for _, key := range keys {
		g := a[key]
		n := float64(g.n)
		days := len(g.dailyN)
		mean := g.gain / n
		row := AblationSlice{Questions: g.n, Dates: days, Brier: g.brier / n, LogLoss: g.loss / n, StatMAE: g.statError / n, GainVsBaseline: mean, InsufficientEvidence: g.n < 50 || days < 5}
		for i, c := range key {
			if c == '/' {
				row.Stat = key[:i]
				row.Variant = key[i+1:]
				break
			}
		}
		if days > 1 {
			variance := 0.
			for day, sum := range g.dailyGain {
				v := sum - mean*float64(g.dailyN[day])
				variance += v * v
			}
			se := math.Sqrt(float64(days)/float64(days-1)*variance) / n
			row.DateClusteredSE = &se
		}
		out = append(out, row)
	}
	return out
}
