package main

import (
	"path/filepath"
	"sort"
	"propsmodel/internal/predictor"
	"propsmodel/internal/v3"
	"time"
	_ "time/tzdata"
)

// Only allowlisted, non-sensitive metadata. A source-only deploy cannot change
// the model cutoff or the timestamp of a frozen prediction.
type ModelHealth struct {
	CheckedAt string `json:"checkedAt"`
	EasternDate string `json:"easternDate"`
	PrimaryBoardDate string `json:"primaryBoardDate,omitempty"`
	PrimaryCapturedAt string `json:"primaryCapturedAt,omitempty"`
	BaseTrainedBefore string `json:"baseTrainedBefore,omitempty"`
	V3PlanStatus string `json:"v3PlanStatus"`
	V3TrainedBefore string `json:"v3TrainedBefore,omitempty"`
	V3PlanAsOf string `json:"v3PlanAsOf,omitempty"`
	V3SuspendedMethods []string `json:"v3SuspendedMethods,omitempty"`
	V3MethodCount int `json:"v3MethodCount"`
	V3LatestForecastAt string `json:"v3LatestForecastAt,omitempty"`
	V3LatestForecastDate string `json:"v3LatestForecastDate,omitempty"`
	V3LatestForecastTrainedBefore string `json:"v3LatestForecastTrainedBefore,omitempty"`
}

func modelHealth(dir string, at time.Time, site *Site) *ModelHealth {
	loc, _ := time.LoadLocation("America/New_York")
	day := at.In(loc).Format("2006-01-02")
	h := &ModelHealth{CheckedAt:at.UTC().Format(time.RFC3339Nano), EasternDate:day, V3PlanStatus:"unverified"}
	if site.V2 != nil {
		h.PrimaryBoardDate = site.V2.Board.Date
		h.PrimaryCapturedAt = site.V2.At
	}
	if base, err := predictor.Load(filepath.Join(dir,"model.json")); err == nil {
		h.BaseTrainedBefore = base.TrainedBefore
		if plan, _, err := v3.LoadProduction(dir,day,at,base); err == nil && plan != nil && len(plan.Choices)>0 {
			h.V3PlanStatus = "verified"
			h.V3TrainedBefore = plan.TrainedBefore
			h.V3PlanAsOf = plan.AsOf
			h.V3MethodCount = len(plan.Choices)
			for stat, g := range plan.ForwardGuard {
				if g.Suspended {
					h.V3SuspendedMethods = append(h.V3SuspendedMethods, stat)
				}
			}
			sort.Strings(h.V3SuspendedMethods)
			if len(h.V3SuspendedMethods)==h.V3MethodCount {h.V3PlanStatus="suspended"}
		}
	}
	latest := time.Time{}
	if site.V3 != nil {
		for _, rows := range [][]v3.PublicPick{site.V3.Props,site.V3.Combos} {
			for _, row := range rows {
				if row.Next == nil || row.Next.Production == nil {continue}
				t, err := time.Parse(time.RFC3339Nano,row.Entry.LoggedAt)
				if err != nil || t.After(at) || !t.After(latest) {continue}
				latest=t
				h.V3LatestForecastAt=row.Entry.LoggedAt
				h.V3LatestForecastDate=row.Entry.Date
				h.V3LatestForecastTrainedBefore=row.Next.Production.TrainedBefore
			}
		}
	}
	return h
}
