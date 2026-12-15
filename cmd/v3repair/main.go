// v3repair updates only the independently tracked V3 production recipe.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"propsmodel/internal/predictor"
	"propsmodel/internal/settlement"
	"propsmodel/internal/v3"
	"time"
	_ "time/tzdata"
)

func main() {
	dir := flag.String("data", "data", "data directory")
	date := flag.String("date", "", "prediction date, Eastern; default today")
	study := flag.Bool("refresh-study", false, "read-only exact-line walk-forward comparisons")
	refresh := flag.Bool("refresh", false, "retain validated stat-specific V3 model/recipe; never changes V2")
	status := flag.Bool("status", false, "verify today's installed V3 model and recipe without changing files")
	candidate := flag.String("candidate-out", "", "optional research model path outside data (never used for predictions)")
	flag.Parse()
	now := time.Now().UTC()
	loc, _ := time.LoadLocation("America/New_York")
	if *date == "" {
		*date = now.In(loc).Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", *date); err != nil {
		fail(err)
	}
	var report any
	if *status {
		base, err := predictor.Load(filepath.Join(*dir, "model.json"))
		if err != nil {
			fail(err)
		}
		plan, _, err := v3.LoadProduction(*dir, *date, now, base)
		if err != nil {
			fail(err)
		}
		if plan == nil || len(plan.Choices) == 0 {
			fail(fmt.Errorf("no valid V3 production recipe for %s", *date))
		}
		report = plan
	} else if *refresh {
		plan, err := v3.RefreshProductionWithCandidate(*dir, *date, now, *candidate)
		if err != nil {
			fail(err)
		}
		report = plan
		fmt.Fprintf(os.Stderr, "V3 production model retained: %s through %s; %d validated stat methods. V2 unchanged.\n", plan.Date, plan.TrainedBefore, len(plan.Choices))
	} else if *study {
		r, err := v3.StudyRefresh(*dir, *date)
		if err != nil {
			fail(err)
		}
		report = r
	} else {
		ix, err := settlement.Load(*dir)
		if err != nil {
			fail(err)
		}
		cal, checks, err := v3.TransferCalibrations(*dir, *date, now, ix)
		if err != nil {
			fail(err)
		}
		report = struct {
			Cal    any `json:"calibrations"`
			Checks any `json:"checks"`
		}{cal, checks}
	}
	b, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fail(err)
	}
	fmt.Println(string(b))
}
func fail(err error) { fmt.Fprintln(os.Stderr, "V3 repair:", err); os.Exit(1) }
