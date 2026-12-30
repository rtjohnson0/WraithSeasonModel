// v3 grades only frozen V3 forecasts and captures the current game challenger.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"propsmodel/internal/gameboard"
	"propsmodel/internal/v3"
	"time"
	_ "time/tzdata"
)

func main() {
	dir := flag.String("data", "data", "data directory")
	date := flag.String("date", "", "slate date, Eastern")
	settle := flag.Bool("settle", false, "grade existing forecasts only; never capture historical forecasts")
	deferReport := flag.Bool("defer-report", false, "capture and write diagnostics, leaving full report assembly to the site export")
	quick := flag.Bool("quick", false, "settle only: skip duplicate diagnostics and full report assembly before pregame capture")
	review := flag.Bool("review", false, "read-only loss diagnostics and walk-forward game score review; never capture or settle")
	output := flag.String("out", "", "optional read-only review JSON output path")
	flag.Parse()
	if *deferReport && (*review || *settle) {
		fail(fmt.Errorf("-defer-report is only valid during game capture"))
	}
	if *quick && (!*settle || *review) {
		fail(fmt.Errorf("-quick requires -settle without -review"))
	}
	now := time.Now()
	loc, _ := time.LoadLocation("America/New_York")
	if *date == "" {
		*date = now.In(loc).Format("2006-01-02")
	}
	if _, e := time.Parse("2006-01-02", *date); e != nil {
		fail(e)
	}
	if *review {
		at := time.Now().UTC()
		d, e := v3.BuildDiagnostics(*dir, *date, at)
		if e != nil {
			fail(e)
		}
		rows, e := gameboard.LoadPolicyResults(*dir, "game-pace-v1")
		if e != nil {
			fail(e)
		}
		actual, e := v3.GameActualsForReview(*dir, *date, at)
		if e != nil {
			fail(e)
		}
		fit := v3.FitScoreModels(rows, actual, *date, at)
		study := v3.StudyScoreModels(rows, actual, at)
		report := struct {
			Diagnostics v3.Diagnostics `json:"diagnostics"`
			Games       int            `json:"gameTrainingN"`
			Dates       int            `json:"gameTrainingDates"`
			PaceGames   int            `json:"possessionTrainingN"`
			Study       v3.GameStudy   `json:"gameStudy"`
		}{d, fit.N, fit.Days, fit.PaceN, study}
		b, e := json.MarshalIndent(report, "", "  ")
		if e != nil {
			fail(e)
		}
		if *output != "" {
			if e = os.MkdirAll(filepath.Dir(*output), 0755); e != nil {
				fail(e)
			}
			if e = os.WriteFile(*output, b, 0644); e != nil {
				fail(e)
			}
		} else {
			fmt.Println(string(b))
		}
		return
	}
	if e := v3.Grade(*dir); e != nil {
		fail(e)
	}
	if e := gameboard.SettlePolicy(*dir, v3.GamePolicy); e != nil {
		fail(e)
	}
	if *quick {
		fmt.Println("V3 frozen results settled; diagnostics and full report deferred to final capture")
		return
	}
	if !*settle {
		if e := v3.CaptureGames(*dir, *date, time.Now); e != nil {
			fail(e)
		}
	}
	if e := v3.WriteDiagnostics(*dir, *date, time.Now().UTC()); e != nil {
		fail(e)
	}
	if *deferReport {
		fmt.Println("V3 game capture and diagnostics complete; full report deferred to merged site export")
		return
	}
	r, e := v3.ReportFor(*dir, *date)
	if e != nil {
		fail(e)
	}
	fmt.Printf("V3 %s: %d frozen prop questions, %d combo questions, %d game-market results. Records remain separate from V2.\n", r.Policy, len(r.Props), len(r.Combos), len(r.Games))
}
func fail(e error) { fmt.Fprintln(os.Stderr, "V3:", e); os.Exit(1) }
