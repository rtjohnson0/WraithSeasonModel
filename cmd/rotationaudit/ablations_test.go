package main

import (
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"reflect"
	"testing"
)

func ablationFixture() predictor.Pred {
	p := predictor.Pred{Minutes: 30}
	for i := range p.MinNodes {
		p.MinNodes[i] = 30
	}
	p.Rate[0] = .6
	p.Alpha[0] = .1
	return p
}
func TestAblationsSeparateFrozenMinutesAndRates(t *testing.T) {
	base := ablationFixture()
	target := 32.
	policy := predictor.Adjustments{TargetMinutes: &target, Scale: [data.NStats]float64{1.1, 1, 1, 1}}
	p := ablationPredictions(base, policy)
	if p[0] != base || p[1].Rate != base.Rate || p[2].MinNodes != base.MinNodes {
		t.Fatal("ablation changed a frozen component")
	}
	if p[1].MinNodes != p[3].MinNodes || p[2].Rate != p[3].Rate {
		t.Fatal("isolated components do not reconstruct full V5")
	}
	if p[3] != policy.Apply(base) {
		t.Fatal("full V5 differs from production policy")
	}
}
func TestAblationsRetainIdenticalQuestionAndDateCounts(t *testing.T) {
	base := ablationFixture()
	a := v5Ablations{}
	r := replay.Record{Date: "2026-12-07", Stat: data.Points, Line: 18.5, BlendWeight: .5, Market: .5}
	for _, day := range []string{"2026-12-07", "2026-12-08"} {
		r.Date = day
		if err := a.observe(r, base, 20); err != nil {
			t.Fatal(err)
		}
	}
	rows := a.snapshot()
	if len(rows) != 4 {
		t.Fatal(rows)
	}
	for _, row := range rows {
		if row.Questions != 2 || row.Dates != 2 || !row.InsufficientEvidence || row.GainVsBaseline != 0 || row.DateClusteredSE == nil || *row.DateClusteredSE != 0 {
			t.Fatal("mismatched or unstable comparison", row)
		}
		if math.IsNaN(row.LogLoss) || row.LogLoss <= 0 {
			t.Fatal("invalid proper score")
		}
	}
	// A no-change policy must produce identical scores for all variants.
	for _, row := range rows[1:] {
		if row.Brier != rows[0].Brier || row.StatMAE != rows[0].StatMAE {
			t.Fatal("no-op ablation changed scores")
		}
	}
	if !reflect.DeepEqual(rows, a.snapshot()) {
		t.Fatal("snapshot depends on map order")
	}
}
