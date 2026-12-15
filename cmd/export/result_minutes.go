package main

import (
	"math"
	"propsmodel/internal/settlement"
)

// Only enrich display rows whose exact frozen ticket still matches the verified
// final. This never changes a grade, actual, deduplication rule or record total.
func enrichResultMinutes(rows []Result, ix *settlement.Index) {
	for i := range rows {
		r := &rows[i]
		if r.Result != "WIN" && r.Result != "LOSS" && r.Result != "PUSH" {
			continue
		}
		grade := ix.Grade(r.entry, 0)
		if !grade.Verified() || grade.Result != r.Result || grade.Actual != r.Actual {
			continue
		}
		if minutes, ok := ix.VerifiedMinutes(r.entry); ok && !math.IsNaN(minutes) && !math.IsInf(minutes, 0) && minutes >= 0 {
			r.ActualMinutes = &minutes
		}
	}
}
func attachResultMinutes(site *Site, dir string) error {
	ix, err := settlement.Load(dir)
	if err != nil {
		return err
	}
	enrichResultMinutes(site.Record.Recent, ix)
	enrichResultMinutes(site.Combos.Recent, ix)
	if site.V2 != nil {
		enrichResultMinutes(site.V2.Record.Recent, ix)
		enrichResultMinutes(site.V2.Combos.Recent, ix)
	}
	return nil
}
