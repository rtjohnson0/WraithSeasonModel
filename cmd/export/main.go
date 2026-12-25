// Command export writes the website's data file from your pick logs.
//
//	go run ./cmd/export                       (latest logged day, out: site/public/data/picks.json)
//	go run ./cmd/export -date 2026-10-24
//
// The site reads this one file. Nothing private goes in it: no API keys, no bankroll, only the
// plays you would show a visitor (player, line, pick, grade, tier, result).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"propsmodel/internal/boardstate"
	"propsmodel/internal/data"
	"propsmodel/internal/gameboard"
	"propsmodel/internal/picklog"
	"propsmodel/internal/pipeline"
	"propsmodel/internal/quarter"
	"propsmodel/internal/runlog"
	"propsmodel/internal/v3"
)

func main() {
	dir := flag.String("data", "data", "data directory")
	out := flag.String("out", filepath.Join("site", "public", "data", "picks.json"), "file to write")
	date := flag.String("date", "", "board day YYYY-MM-DD (default: the latest day in the pick log)")
	recent := flag.Int("recent", 600, "how many recent settled plays to include")
	legacy := flag.Bool("legacy", false, "include unverified legacy results (forensic export only)")
	flag.Parse()

	entries, err := picklog.Load(filepath.Join(*dir, "picklog.jsonl"))
	if err != nil {
		fatal(err)
	}
	if !*legacy {
		var verified []picklog.Entry
		for _, e := range entries {
			if e.Verified() {
				verified = append(verified, e)
			}
		}
		entries = verified
	}
	settled, err := picklog.LoadSettled(filepath.Join(*dir, "settled.jsonl"))
	if err != nil {
		fatal(err)
	}
	if !*legacy {
		var verified []picklog.Settled
		for _, r := range settled {
			if r.Verified() {
				verified = append(verified, r)
			}
		}
		settled = verified
	}
	snapshot, err := boardstate.Load(*dir)
	if err != nil {
		fatal(err)
	}
	runs, err := runlog.Load(filepath.Join(*dir, "runs.jsonl"))
	if err != nil {
		fatal(err)
	}
	if *date == "" {
		if snapshot != nil {
			*date = snapshot.Date
		} else {
			*date = latestDate(entries)
		}
	}
	form, abbr, v3Form, opponentForm := loadFormWithOpponentHistory(*dir)
	res := newMatchupResolver(*dir, abbr)
	fixed := res.fill(entries)
	for i := range settled {
		m := []picklog.Entry{settled[i].Entry}
		fixed += res.fill(m)
		settled[i].Entry = m[0]
	}
	if fixed > 0 {
		fmt.Printf("Filled in team names for %d plays that were logged with only a game number.\n", fixed)
	}
	comboSettled, err := picklog.LoadSettled(filepath.Join(*dir, "combosettled.jsonl"))
	if err != nil {
		fatal(err)
	}
	if !*legacy {
		var verified []picklog.Settled
		for _, r := range comboSettled {
			if r.Verified() {
				verified = append(verified, r)
			}
		}
		comboSettled = verified
	}

	site := Site{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Board:       currentBoard(snapshot, *date, form, runlog.ForDate(runs, *date)),
		Record:      buildRecord(settled, *recent),
		Combos:      buildComboRecord(comboSettled, 120),
		Lines:       buildLinesRecord(*dir),
	}
	// The in-game tracker is observational: the saved pregame pick remains
	// immutable, while current box scores and strictly post-tip quotes are
	// included in the same public/Whop board payload. No second unauthenticated
	// static endpoint is introduced for private deployments.
	if raw, e := os.ReadFile(filepath.Join(*dir, "halftime.json")); e == nil {
		var live struct {
			Schema     int    `json:"schema"`
			Date       string `json:"date"`
			CapturedAt string `json:"capturedAt"`
		}
		if json.Unmarshal(raw, &live) == nil && live.Schema == 1 && live.Date == *date {
			site.Halftime = raw
		}
	}
	site.GameRecord, err = gameboard.LoadResults(*dir)
	if err != nil {
		fatal(err)
	}
	site.PreviousGameRecord, err = gameboard.LoadPreviousResults(*dir)
	if err != nil {
		fatal(err)
	}
	if raw, e := os.ReadFile(filepath.Join(*dir, "combohealth.json")); e == nil && json.Valid(raw) {
		site.ComboHealth = raw
	}
	site.Quarter, err = quarter.LoadBoard(*dir, *date)
	if err != nil {
		fatal(err)
	}
	site.GameMarkets, err = gameboard.Load(*dir, *date)
	if err != nil {
		fatal(err)
	}
	site.GameChallenger, err = gameboard.LoadNamed(*dir, *date, "gamechallenger.json")
	if err != nil {
		fatal(err)
	}
	site.GameChallengerRecord, err = gameboard.LoadPolicyResults(*dir, "game-pace-v1")
	if err != nil {
		fatal(err)
	}
	if snapshot != nil && snapshot.Date == *date {
		site.Status = &snapshot.Status
	}
	allHistory, err := picklog.LoadSettled(filepath.Join(*dir, "settled.jsonl"))
	if err != nil {
		fatal(err)
	}
	site.Archive = buildArchive(*dir, allHistory)
	comboHistory, _ := picklog.LoadSettled(filepath.Join(*dir, "combosettled.jsonl"))
	var oldCombos []picklog.Settled
	for _, r := range comboHistory {
		if !r.Verified() {
			oldCombos = append(oldCombos, r)
		}
	}
	site.HistoricalCombos = buildComboRecord(oldCombos, 120)
	if !*legacy {
		site.Record.ProvenanceNote = "Results require validated pregame quotes and identity-checked final player/game/stat actuals. Old or incomplete actuals are withheld until re-audited. Legacy logs are retained separately until their quotes can be audited."
	}
	var mf moreFile
	if raw, err := os.ReadFile(filepath.Join(*dir, "more.json")); err == nil {
		_ = json.Unmarshal(raw, &mf)
	}
	if snapshot == nil || snapshot.Date != mf.Date || mf.At != snapshot.At {
		mf = moreFile{}
	}
	attachMore(&site.Board, mf, form)
	attachContext(&site.Board, mf)
	attachNews(&site.Board, mf)
	if mf.Date == site.Board.Date {
		site.Board.Overs = mf.Overs
		enrichOvers(&site.Board, form)
	}
	attachCombos(&site.Board, mf, form)
	attachCases(&site.Board, trackRecords(settled))
	site.V2 = buildV2(*dir, form)
	if site.V2 != nil && (snapshot == nil || site.V2.At != snapshot.At) {
		site.V2 = nil
	}
	enrichMatchups(&site, *dir)
	if err := attachV3(&site, *dir, *date, v3Form, opponentForm); err != nil {
		fmt.Println("V3 record export unavailable; primary V2 retained:", err)
	}
	// Source-only deployments must not replace a published slate with missing state.
	// Use only the exact previously published board, never a best historical line.
	if snapshot == nil {
		var previous Site
		if raw, e := os.ReadFile(*out); e == nil && json.Unmarshal(raw, &previous) == nil && len(previous.Board.Games) > 0 && (*date == "" || previous.Board.Date == *date) {
			site.Board = previous.Board
			site.Status = previous.Status
			site.Quarter = previous.Quarter
			site.GameMarkets = previous.GameMarkets
			if len(site.GameRecord) == 0 {
				site.GameRecord = previous.GameRecord
			}
			site.V2 = previous.V2
		} else {
			fatal(fmt.Errorf("no saved board or matching published slate; run pretip before publishing"))
		}
	}
	site.ModelHealth = modelHealth(*dir, time.Now(), &site)
	if research, e := loadPlayerResearch(*dir, *date); e != nil {
		fmt.Println("Player research cache unavailable:", e)
	} else {
		// The same authenticated payload serves private deployments. Keep headroom
		// under the existing 25 MiB gateway limit; never block a valid forecast export.
		site.PlayerResearch = research
		if compact, e := json.Marshal(site); e != nil || len(compact) > 24*1024*1024 {
			site.PlayerResearch = nil
			fmt.Println("Player research omitted to preserve board publication size.")
		}
	}
	if err := attachResultMinutes(&site, *dir); err != nil {
		fmt.Println("Verified result minutes unavailable:", err)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fatal(err)
	}
	// Machine-consumed data: do not inflate historical research with indentation.
	// Compact JSON also reduces transfer and browser parsing costs.
	b, err := json.Marshal(site)
	if err != nil {
		fatal(err)
	}
	if err := os.WriteFile(*out, b, 0o644); err != nil {
		fatal(err)
	}
	fmt.Printf("Wrote %s: board for %s (%d plays in %d games, %d staked), record of %d graded plays across %d days.\n",
		*out, site.Board.Date, site.Board.Plays, len(site.Board.Games), site.Board.Staked, len(site.Record.Recent), site.Record.Days)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

// loadForm reads the stats history so each play can show the player's last five games. If the
// stats are not there the board still exports, just without the form charts.
func loadForm(dir string) (Form, map[int]string, Form) {
	a, b, c, _ := loadFormWithOpponentHistory(dir)
	return a, b, c
}

type OpponentForm func(pid int, stat, date string, gameID int, opponent string) *v3.OpponentHistory

func loadFormWithOpponentHistory(dir string) (Form, map[int]string, Form, OpponentForm) {
	d, err := pipeline.Load(dir, false)
	if err != nil {
		fmt.Fprintln(os.Stderr, "note: no stats history, so the form charts are left out:", err)
		return nil, nil, nil, nil
	}
	ix := d.Builder.Index()
	abbr := map[int]string{}
	for _, g := range d.Games {
		if g.TeamAbbr != "" {
			abbr[g.TeamID] = g.TeamAbbr
		}
	}
	makeForm := func(strict bool) Form {
		return func(pid int, stat, before string) ([]Game5, float64, int) {
			hist := ix.History(pid)
			var prior []data.PlayerGame
			for _, g := range hist {
				if g.Date < before && (!strict || (g.SourceFinal && g.AnalyticsReady && g.BoxScoreComplete)) {
					prior = append(prior, g)
				}
			}
			if len(prior) == 0 {
				return nil, 0, 0
			}
			season := prior[len(prior)-1].Season
			var sum float64
			var n int
			for _, g := range prior {
				if g.Season == season {
					sum += g.Value(data.Stat(stat))
					n++
				}
			}
			start := len(prior) - 10
			if start < 0 {
				start = 0
			}
			var out []Game5
			for _, g := range prior[start:] {
				opp := g.VisitorTeamID
				home := g.TeamID == g.HomeTeamID
				if !home {
					opp = g.HomeTeamID
				}
				out = append(out, Game5{Date: g.Date, Opp: abbr[opp], Home: home, Value: g.Value(data.Stat(stat)), Minutes: g.Minutes, Prior: g.Season != season})
			}
			avg := 0.0
			if n > 0 {
				avg = sum / float64(n)
			}
			return out, avg, n
		}
	}
	ids := map[string]int{}
	for id, name := range abbr {
		ids[name] = id
	}
	type historyKey struct {
		pid, gameID          int
		stat, date, opponent string
	}
	cache := map[historyKey]*v3.OpponentHistory{}
	opponentForm := func(pid int, stat, date string, gameID int, opponent string) *v3.OpponentHistory {
		k := historyKey{pid, gameID, stat, date, opponent}
		if h, ok := cache[k]; ok {
			return h
		}
		h := v3.OpponentHistoryFor(ix.History(pid), pid, ids[opponent], opponent, data.Stat(stat), date, gameID, time.Time{})
		cache[k] = h
		return h
	}
	return makeForm(false), abbr, makeForm(true), opponentForm
}
