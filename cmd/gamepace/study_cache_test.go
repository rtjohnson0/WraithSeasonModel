package main

import (
	"propsmodel/internal/gamepace"
	"testing"
)

func TestFastStudyCannotUseFutureOrOtherPolicy(t *testing.T) {
	dir := t.TempDir()
	s := gamepace.Study{Policy: gamepace.Policy, Before: "2026-12-14", Games: 500, Dates: 40}
	saveStudy(dir, s)
	if _, ok := cachedStudy(dir, "2026-12-14"); !ok {
		t.Fatal("same-date earlier-game study missing")
	}
	if _, ok := cachedStudy(dir, "2026-12-13"); ok {
		t.Fatal("future study accepted")
	}
	if _, ok := cachedStudy(dir, "2026-12-22"); ok {
		t.Fatal("stale study accepted")
	}
	s.Policy = "legacy"
	saveStudy(dir, s)
	if _, ok := cachedStudy(dir, "2026-12-14"); ok {
		t.Fatal("different model accepted")
	}
}
