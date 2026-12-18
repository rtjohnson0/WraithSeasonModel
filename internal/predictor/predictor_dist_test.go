package predictor

import (
	"math"
	"testing"

	"propsmodel/internal/data"
)

func TestDistMatchesMeanAndProbOver(t *testing.T) {
	var p Pred
	for i := range p.MinNodes {
		p.MinNodes[i] = 30
	}
	p.Minutes = 30
	p.Rate[data.StatIndex(data.Points)] = 0.5
	p.Alpha[data.StatIndex(data.Points)] = 0.03
	d := p.Dist(data.Points, 60)
	var sum, mean float64
	for k, v := range d {
		sum += v
		mean += float64(k) * v
	}
	if math.Abs(sum-1) > 0.02 || math.Abs(mean-15) > 0.3 {
		t.Fatalf("distribution should sum to 1 with mean 15, got sum %.3f mean %.2f", sum, mean)
	}
	pr, err := p.ProbOver(data.Points, 14.5)
	if err != nil {
		t.Fatal(err)
	}
	var under float64
	for k := 0; k <= 14 && k < len(d); k++ {
		under += d[k]
	}
	if math.Abs(under-pr.Under) > 0.02 {
		t.Errorf("P(<=14) from the curve %.3f should match ProbOver's under %.3f", under, pr.Under)
	}
}

func TestZeroMinuteScenarioPreservesMixtureMass(t *testing.T) {
	var p Pred
	for i := range p.MinNodes {
		p.MinNodes[i] = 20
	}
	k := data.StatIndex(data.Points)
	p.Rate[k] = .5
	p.Alpha[k] = .03
	base, err := p.ProbOver(data.Points, .5)
	if err != nil {
		t.Fatal(err)
	}
	p.MinNodes[0] = 0
	w := p.NodeWeight(0)
	if w <= 0 || w >= 1 {
		t.Fatal("expected a nonzero scenario weight")
	}
	mixed, err := p.ProbOver(data.Points, .5)
	if err != nil || math.Abs(mixed.Over-(1-w)*base.Over) > 1e-9 {
		t.Fatalf("zero-minute probability mass lost: %+v %v", mixed, err)
	}
	baseZero := p
	baseZero.MinNodes[0] = 20
	b, err := baseZero.ProbOver(data.Points, 0)
	if err != nil {
		t.Fatal(err)
	}
	q, err := p.ProbOver(data.Points, 0)
	if err != nil || math.Abs(q.Push-(w+(1-w)*b.Push)) > 1e-9 || math.Abs(q.Over-1) > 1e-9 {
		t.Fatalf("zero-line push mass lost: %+v %v", q, err)
	}
	d := p.Dist(data.Points, 80)
	if math.Abs(d[0]-mixed.Under) > .001 {
		t.Fatalf("PMF and price differ: %v vs %v", d[0], mixed.Under)
	}
	p.Rate[k] = 0
	if _, err := p.ProbOver(data.Points, .5); err == nil {
		t.Fatal("invalid rate should not be mistaken for zero workload")
	}
}
