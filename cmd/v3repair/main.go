// v3repair updates only the independently tracked V3 production recipe.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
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
	if *refresh {
		plan, err := v3.RefreshProduction(*dir, *date, now)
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
