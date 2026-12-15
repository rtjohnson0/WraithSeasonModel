package combo

import (
	"reflect"
	"testing"
)

func TestCachedSimulationMatchesDrawsAndSeparatesInputs(t *testing.T) {
	p, c := pred(30), Corr{PR: .1, PA: .2, RA: .1}
	got := CachedSimulate(p, c, 1000, 42)
	if !reflect.DeepEqual(got, Simulate(p, c, 1000, 42)) {
		t.Fatal("cache changed numerical draws")
	}
	if got != CachedSimulate(p, c, 1000, 42) {
		t.Fatal("matching draw not reused")
	}
	changed := p
	changed.MinWeights[0] = 1
	if got == CachedSimulate(changed, c, 1000, 42) {
		t.Fatal("minutes weights omitted from key")
	}
	c.PA += .01
	if got == CachedSimulate(p, c, 1000, 42) || got == CachedSimulate(p, c, 1000, 43) || got == CachedSimulate(p, c, 999, 42) {
		t.Fatal("different simulation reused")
	}
}
