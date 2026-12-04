// opportunitystudy writes independent research, never production picks.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/comboaudit"
	"propsmodel/internal/data"
	"propsmodel/internal/model"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/picklog"
	"time"
)

type score struct {
	N            int     `json:"n"`
	BaselineMAE  float64 `json:"baselineMAE"`
	CandidateMAE float64 `json:"candidateMAE"`
	Unavailable  int     `json:"unavailable"`
}
type forecast struct {
	Entry    picklog.Entry          `json:"quote"`
	Model    opportunity.CountModel `json:"model"`
	Mean     float64                `json:"mean"`
	Variance float64                `json:"variance"`
	RawOver  float64                `json:"rawOver"`
}

func main() {
	dir := flag.String("data", "data", "data directory")
	out := flag.String("out", "run_evidence/opportunity-count", "independent output directory")
	flag.Parse()
	rows, err := data.LoadStatsResearchDir(*dir)
	check(err)
	ix, err := opportunity.Load(*dir, rows)
	check(err)
	settled, err := picklog.LoadSettled(filepath.Join(*dir, "v2_guardedsettled.jsonl"))
	check(err)
	review := comboaudit.BuildSingles(settled, rows, "")
	scores := map[data.Stat]*score{data.Threes: {}, data.Assists: {}}
	for _, r := range review.Rows {
		stat := data.Stat(r.Stat)
		s := scores[stat]
		if s == nil {
			continue
		}
		at, err := time.Parse(time.RFC3339Nano, r.LoggedAt)
		if err != nil {
			s.Unavailable++
			continue
		}
		ix.AsOf = at
		m := ix.FitCount(r.PlayerID, stat, r.Date)
		if !m.Available {
			s.Unavailable++
			continue
		}
		mean, _ := m.Moments(r.ProjectedMinutes)
		s.N++
		s.BaselineMAE += math.Abs(r.Actual - r.Projection)
		s.CandidateMAE += math.Abs(r.Actual - mean)
	}
	for _, s := range scores {
		if s.N > 0 {
			s.BaselineMAE /= float64(s.N)
			s.CandidateMAE /= float64(s.N)
		}
	}
	now := time.Now().UTC()
	ix.AsOf = now
	var board struct {
		Date  string          `json:"date"`
		Plays []picklog.Entry `json:"plays"`
	}
	b, err := os.ReadFile(filepath.Join(*dir, "v2.json"))
	check(err)
	check(json.Unmarshal(b, &board))
	var forward []forecast
	for _, q := range board.Plays {
		if !q.Verified() || !q.FullGame() || q.Date != board.Date {
			continue
		}
		st := data.Stat(q.Stat)
		if scores[st] == nil {
			continue
		}
		tip, et := time.Parse(time.RFC3339Nano, q.Tip)
		at, ea := time.Parse(time.RFC3339Nano, q.QuoteAt)
		if et != nil || ea != nil || !now.Before(tip) || at.After(now) || now.Sub(at) > 30*time.Minute {
			continue
		}
		updated, eu := time.Parse(time.RFC3339Nano, q.SourceUpdatedAt)
		if eu != nil || updated.After(now) || now.Sub(updated) > 6*time.Hour {
			continue
		}
		m := ix.FitCount(q.PlayerID, st, board.Date)
		if !m.Available {
			continue
		}
		mean, variance := m.Moments(q.ProjMin)
		p, e := model.ProbOver(mean, variance, q.Line)
		if e != nil {
			continue
		}
		q.Units = 0
		q.Tier = "OPPORTUNITYRESEARCH"
		forward = append(forward, forecast{q, m, mean, variance, p.Over})
	}
	report := map[string]any{"policy": "opportunity-count-v1", "at": now.Format(time.RFC3339Nano), "scores": scores, "forward": forward, "note": "Independent research only. Historical opportunity reconstruction uses earlier game dates and original capture cutoff for tracking; revised box scores may differ from original knowledge. Minutes fixed at frozen V5 forecast; raw count probabilities are moment-matched approximations, without fitted market calibration or full minutes mixture. No production forecasts, picks or records changed. Historical posted-cohort comparison is exploratory, not a promotion test."}
	check(os.MkdirAll(*out, 0755))
	b, err = json.MarshalIndent(report, "", "  ")
	check(err)
	check(os.WriteFile(filepath.Join(*out, "report.json"), b, 0644))
	// Freeze each run separately; never replace an earlier decision with a later line.
	if len(forward) > 0 {
		check(os.WriteFile(filepath.Join(*out, now.Format("20060102T150405.000000000Z")+".json"), b, 0644))
	}
	summary, _ := json.Marshal(scores)
	fmt.Printf("Opportunity study: %d frozen pre-tip research quotes; scores=%s\n", len(forward), summary)
}
func check(e error) {
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
