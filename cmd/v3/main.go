// v3 grades only frozen V3 forecasts and captures the current game challenger.
package main

import (
	"flag"
	"fmt"
	"os"
	"propsmodel/internal/gameboard"
	"propsmodel/internal/v3"
	"time"
	_ "time/tzdata"
)

func main() {
	dir := flag.String("data", "data", "data directory")
	date := flag.String("date", "", "slate date, Eastern")
	settle := flag.Bool("settle", false, "grade existing forecasts only; never capture historical forecasts")
	flag.Parse()
	now := time.Now()
	loc, _ := time.LoadLocation("America/New_York")
	if *date == "" {
		*date = now.In(loc).Format("2006-01-02")
	}
	if _, e := time.Parse("2006-01-02", *date); e != nil {
		fail(e)
	}
	if e := v3.Grade(*dir); e != nil {
		fail(e)
	}
	if e := gameboard.SettlePolicy(*dir, v3.GamePolicy); e != nil {
		fail(e)
	}
	if !*settle {
		if e := v3.CaptureGames(*dir, *date, time.Now); e != nil {
			fail(e)
		}
	}
	r, e := v3.ReportFor(*dir, *date)
	if e != nil {
		fail(e)
	}
	fmt.Printf("V3 %s: %d frozen prop questions, %d combo questions, %d game-market results. Records remain separate from V2.\n", r.Policy, len(r.Props), len(r.Combos), len(r.Games))
}
func fail(e error) { fmt.Fprintln(os.Stderr, "V3:", e); os.Exit(1) }
