package v22shadow

import (
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"strings"
	"testing"
	"time"
)

func fixture() (replay.Record, predictor.Pred, predictor.Pred, time.Time) {
	base := predictor.Pred{Minutes: 30}
	for i := range base.MinNodes {
		base.MinNodes[i] = 30
	}
	base.Rate[0] = .6
	base.Alpha[0] = .1
	target := 34.
	policy := predictor.Adjustments{TargetMinutes: &target, Scale: [data.NStats]float64{1.1, 1, 1, 1}}
	live := policy.Apply(base)
	now, _ := time.Parse(time.RFC3339, "2026-12-11T18:00:00Z")
	r := replay.Record{Date: "2026-12-11", At: now.Format(time.RFC3339), Tip: "2026-12-11T23:00:00Z", QuoteAt: "2026-12-11T17:59:00Z", UpdatedAt: "2026-12-11T17:58:00Z", Period: "game", ModelID: strings.Repeat("a", 64), SelectionPolicy: rotation.GuardedPolicy, BookCount: 3, Rotation: &rotation.Context{Policy: rotation.GuardedPolicy}, Stat: data.Points, Line: 18.5, Market: .5, BlendWeight: .5, Policy: policy, Row: replay.Row{G: data.PlayerGame{GameID: 1, PlayerID: 2, Date: "2026-12-11"}}}
	r.P1, _ = Probability(r, live)
	return r, base, live, now
}
func TestHalfMinutesPreservesRatesAndDistributionShape(t *testing.T) {
	_, base, live, _ := fixture()
	oldBase, oldLive := base, live
	p := HalfMinutes(base, live)
	if math.Abs(p.Minutes-32) > 1e-9 || p.Rate != live.Rate || p.Alpha != live.Alpha || p.MinWeights != live.MinWeights {
		t.Fatal("changed production assumptions", p)
	}
	for i := range p.MinNodes {
		if math.Abs(p.MinNodes[i]-(base.MinNodes[i]+live.MinNodes[i])/2) > 1e-9 {
			t.Fatal("node not midpoint")
		}
	}
	if base != oldBase || live != oldLive {
		t.Fatal("mutated input")
	}
	if HalfMinutes(base, base) != base {
		t.Fatal("no-op changes baseline")
	}
}
func TestBuildFreezesOnlyCurrentPregameMatchingForecasts(t *testing.T) {
	r, base, live, now := fixture()
	f, err := Build(r, base, live, now)
	if err != nil || f.Policy != Policy || f.LiveOver != r.P1 || f.SourceID != SourceID(r) || math.Abs(f.CandidateMinutes-32) > 1e-9 {
		t.Fatal(f, err)
	}
	late := now.Add(6 * time.Hour)
	if _, err := Build(r, base, live, late); err == nil {
		t.Fatal("accepted post-tip reconstruction")
	}
	stale := now.Add(31 * time.Minute)
	if _, err := Build(r, base, live, stale); err == nil {
		t.Fatal("accepted stale quotes")
	}
	r.P1 += .01
	if _, err := Build(r, base, live, now); err == nil {
		t.Fatal("accepted probability mismatch")
	}
	r.P1 = f.LiveOver
	r.ModelID = ""
	if _, err := Build(r, base, live, now); err == nil {
		t.Fatal("accepted missing checkpoint")
	}
}
func TestSaveIsImmutableAndIsolated(t *testing.T) {
	r, b, l, now := fixture()
	f, err := Build(r, b, l, now)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := Save(dir, now, []Forecast{f}); err != nil {
		t.Fatal(err)
	}
	if err := Save(dir, now, []Forecast{f}); err == nil {
		t.Fatal("overwrote frozen run")
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 || files[0].Name() != "v22_shadow" {
		t.Fatal("wrote production path")
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "v22_shadow", "forecasts_*.json"))
	if len(matches) != 1 {
		t.Fatal(matches)
	}
}
