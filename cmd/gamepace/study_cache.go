package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"propsmodel/internal/gamepace"
	"time"
)

// A fast publication may reuse an earlier completed study; never a future fit.
// Fresh game quotes, rotations, model fitting and decision logging still run.
func cachedStudy(dir, date string) (gamepace.Study, bool) {
	var s gamepace.Study
	b, e := os.ReadFile(filepath.Join(dir, "gamepace_study.json"))
	if e != nil || json.Unmarshal(b, &s) != nil {
		return s, false
	}
	before, eb := time.Parse("2006-01-02", s.Before)
	today, et := time.Parse("2006-01-02", date)
	return s, eb == nil && et == nil && s.Policy == gamepace.Policy && s.Games >= 300 && s.Dates >= 30 && !before.After(today) && today.Sub(before) <= 7*24*time.Hour
}
func saveStudy(dir string, s gamepace.Study) {
	b, e := json.Marshal(s)
	if e == nil {
		_ = os.WriteFile(filepath.Join(dir, "gamepace_study.json"), b, 0600)
	}
}
