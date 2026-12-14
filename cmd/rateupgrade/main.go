// Command rateupgrade compares new numerical calculations on frozen, later-date
// questions. It never changes production forecasts or picks.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/picklog"
	"propsmodel/internal/predictor"
	"propsmodel/internal/rateupgrade"
	"propsmodel/internal/replay"
	"propsmodel/internal/settlement"
	"propsmodel/internal/v22shadow"
	"sort"
	"time"
	_ "time/tzdata"
)

type score struct {
	Status          string `json:"status"`
	N, Days         int
	Live, Candidate float64
	ByDate          map[string][]float64 `json:"-"`
	SE              *float64
}

func (s *score) add(date string, a, b float64) {
	if s.ByDate == nil {
		s.ByDate = map[string][]float64{}
	}
	s.N++
	s.Live += a
	s.Candidate += b
	s.ByDate[date] = append(s.ByDate[date], a-b)
}
func (s *score) finish() {
	if s.N == 0 {
		s.Status = "awaiting_verified_results"
		return
	}
	s.Status = "chronological_retrospective"
	s.Live /= float64(s.N)
	s.Candidate /= float64(s.N)
	s.Days = len(s.ByDate)
	if s.Days > 1 {
		mean := s.Live - s.Candidate
		v := 0.
		for _, xs := range s.ByDate {
			sum := 0.
			for _, x := range xs {
				sum += x
			}
			v += (sum - mean*float64(len(xs))) * (sum - mean*float64(len(xs)))
		}
		se := math.Sqrt(float64(s.Days)/float64(s.Days-1)*v) / float64(s.N)
		s.SE = &se
	}
}
func loss(p, y float64) float64 {
	p = math.Max(.001, math.Min(.999, p))
	return -y*math.Log(p) - (1-y)*math.Log1p(-p)
}
func main() {
	dir := flag.String("data", "data", "source directory")
	out := flag.String("out", "run_evidence/rate-upgrade/report.json", "private report")
	loc, err := time.LoadLocation("America/New_York")
	check(err)
	before := flag.String("before", time.Now().In(loc).Format("2006-01-02"), "only earlier dates")
	questions := flag.String("questions", "run_evidence/guarded-v5/v22_questions.jsonl", "strict rotation-audit private question file")
	flag.Parse()
	approved := map[string]bool{}
	qf, e := os.Open(*questions)
	check(e)
	qs := bufio.NewScanner(qf)
	qs.Buffer(make([]byte, 65536), 1<<24)
	for qs.Scan() {
		var q struct {
			SourceID string `json:"sourceID"`
		}
		check(json.Unmarshal(qs.Bytes(), &q))
		approved[q.SourceID] = true
	}
	check(qs.Err())
	qf.Close()
	history, fetches, e := rateupgrade.LoadHistory(*dir)
	check(e)
	rows, e := data.LoadStatsResearchDir(*dir)
	check(e)
	ix, e := opportunity.Load(*dir, rows)
	check(e)
	finals, e := settlement.Load(*dir)
	check(e)
	files, e := filepath.Glob(filepath.Join(*dir, "v2_rotation/guarded/replay/decisions_*.jsonl"))
	check(e)
	chosen := map[string]replay.Record{}
	models := map[string]*predictor.Model{}
	excluded := map[string]int{}
	for _, file := range files {
		f, e := os.Open(file)
		check(e)
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 65536), 1<<24)
		for sc.Scan() {
			var r replay.Record
			check(json.Unmarshal(sc.Bytes(), &r))
			if r.Date >= *before {
				continue
			}
			at, ea := time.Parse(time.RFC3339Nano, r.At)
			tip, et := time.Parse(time.RFC3339Nano, r.Tip)
			q, eq := time.Parse(time.RFC3339Nano, r.QuoteAt)
			u, eu := time.Parse(time.RFC3339Nano, r.UpdatedAt)
			if r.SelectionPolicy != "rotation-v5" || r.Period != "game" || r.BookCount < 3 || ea != nil || et != nil || eq != nil || eu != nil || !at.Before(tip) || q.After(at) || u.After(at) || at.Sub(q) > 30*time.Minute || at.Sub(u) > 6*time.Hour {
				excluded["metadata/timing"]++
				continue
			}
			m := models[r.ModelID]
			if m == nil {
				b, e := os.ReadFile(filepath.Join(*dir, "v2_rotation/guarded/replay/model_"+r.ModelID+".json"))
				if e != nil {
					excluded["checkpoint"]++
					continue
				}
				h := sha256.Sum256(b)
				if hex.EncodeToString(h[:]) != r.ModelID {
					excluded["checkpoint"]++
					continue
				}
				m, e = predictor.Load(filepath.Join(*dir, "v2_rotation/guarded/replay/model_"+r.ModelID+".json"))
				check(e)
				models[r.ModelID] = m
			}
			if m.TrainedBefore == "" || m.TrainedBefore >= r.Date {
				excluded["training cutoff"]++
				continue
			}
			p, e := replay.Recompute(m, r)
			if e != nil || math.Abs(p-r.P1) > 1e-9 {
				excluded["reproduction"]++
				continue
			}
			if !approved[v22shadow.SourceID(r)] {
				excluded["strict rotation audit"]++
				continue
			}
			key := fmt.Sprintf("%s/%d/%d/%s", r.Date, r.Row.G.GameID, r.Row.G.PlayerID, r.Stat)
			old, ok := chosen[key]
			oldAt, _ := time.Parse(time.RFC3339Nano, old.At)
			if !ok || at.Before(oldAt) {
				chosen[key] = r
			}
		}
		check(sc.Err())
		f.Close()
	}
	frozen := map[string]v22shadow.Forecast{}
	forwardFiles, _ := filepath.Glob(filepath.Join(*dir, "v22_shadow/forecasts_*.json"))
	for _, path := range forwardFiles {
		b, e := os.ReadFile(path)
		check(e)
		var rows []v22shadow.Forecast
		check(json.Unmarshal(b, &rows))
		for _, f := range rows {
			if f.RateUpgrade != nil {
				old, ok := frozen[f.SourceID]
				fa, _ := time.Parse(time.RFC3339Nano, f.CapturedAt)
				oa, _ := time.Parse(time.RFC3339Nano, old.CapturedAt)
				if !ok || fa.Before(oa) {
					frozen[f.SourceID] = f
				}
			}
		}
	}
	prospective := map[string]*score{"minutesMAE": {}, "v3LogLoss": {}, "v3MinutesMAE": {}, "minutesLogLoss": {}, "pointsLogLoss": {}, "assistsLogLoss": {}}
	seenForward := map[string]bool{}
	seenV3 := map[string]bool{}
	seenV3Historical := map[string]bool{}
	scores := map[string]*score{"v3LogLoss": {}, "v3MinutesMAE": {}, "minutesLogLoss": {}, "minutesMAE": {}, "pointsLogLoss": {}, "assistsLogLoss": {}}
	seenM := map[string]bool{}
	fits := map[string]rateupgrade.Model{}
	keys := []string{}
	for k := range chosen {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := chosen[keys[i]], chosen[keys[j]]
		aa, _ := time.Parse(time.RFC3339Nano, a.At)
		bb, _ := time.Parse(time.RFC3339Nano, b.At)
		if !aa.Equal(bb) {
			return aa.Before(bb)
		}
		return keys[i] < keys[j]
	})
	for _, key := range keys {
		r := chosen[key]
		entry := picklog.Entry{Date: r.Date, LoggedAt: r.At, Tip: r.Tip, Period: "game", GameID: r.Row.G.GameID, PlayerID: r.Row.G.PlayerID, Player: r.Row.G.Name, Team: r.Row.G.TeamAbbr, Stat: string(r.Stat), Side: "OVER", Line: r.Line}
		grade := finals.Grade(entry, 0)
		minutes, ok := finals.ActualMinutes(entry)
		if !ok || (grade.Result != "WIN" && grade.Result != "LOSS") {
			excluded["final/push"]++
			continue
		}
		at, _ := time.Parse(time.RFC3339Nano, r.At)
		fitkey := r.Date + "/" + r.At
		fit, ok := fits[fitkey]
		if !ok {
			fit = rateupgrade.Fit(history, r.Date, at)
			fits[fitkey] = fit
		}
		m := models[r.ModelID]
		live := m.Forecast(r.Row.Features(), r.Policy)
		count := rateupgrade.CountAsOf(ix, fetches, r, at)
		result, e := rateupgrade.Compute(r, live, fit, count)
		check(e)
		key := fmt.Sprintf("%s/%d/%d", r.Date, entry.GameID, entry.PlayerID)
		if result.MinutesActive && !seenM[key] {
			scores["minutesMAE"].add(r.Date, math.Abs(minutes-live.Minutes), math.Abs(minutes-result.Minutes))
			seenM[key] = true
		}
		y := 0.
		if grade.Result == "WIN" {
			y = 1
		}
		if result.V3Prediction != nil {
			scores["v3LogLoss"].add(r.Date, loss(r.P1, y), loss(result.V3Over, y))
			if !seenV3Historical[key] {
				scores["v3MinutesMAE"].add(r.Date, math.Abs(minutes-live.Minutes), math.Abs(minutes-result.V3Prediction.Minutes))
				seenV3Historical[key] = true
			}
		}
		if result.MinutesActive {
			scores["minutesLogLoss"].add(r.Date, loss(r.P1, y), loss(result.MinutesOver, y))
		}
		if f, ok := frozen[v22shadow.SourceID(r)]; ok {
			captured, ec := time.Parse(time.RFC3339Nano, f.CapturedAt)
			tip, _ := time.Parse(time.RFC3339Nano, r.Tip)
			if ec == nil && !captured.Before(at) && captured.Before(tip) && f.Date == r.Date && f.Tip == r.Tip && rateupgrade.ValidateFrozen(r, *f.RateUpgrade) {
				x := *f.RateUpgrade
				if x.V3Policy == rateupgrade.V3Policy && x.V3Prediction != nil {
					prospective["v3LogLoss"].add(r.Date, loss(r.P1, y), loss(x.V3Over, y))
					if !seenV3[key] {
						prospective["v3MinutesMAE"].add(r.Date, math.Abs(minutes-live.Minutes), math.Abs(minutes-x.V3Prediction.Minutes))
						seenV3[key] = true
					}
				}
				if x.MinutesActive {
					prospective["minutesLogLoss"].add(r.Date, loss(r.P1, y), loss(x.MinutesOver, y))
					if !seenForward[key] {
						prospective["minutesMAE"].add(r.Date, math.Abs(minutes-live.Minutes), math.Abs(minutes-x.Minutes))
						seenForward[key] = true
					}
				}
				if x.PointsActive {
					prospective["pointsLogLoss"].add(r.Date, loss(r.P1, y), loss(x.PointsOver, y))
				}
				if x.AssistActive {
					prospective["assistsLogLoss"].add(r.Date, loss(r.P1, y), loss(x.AssistOver, y))
				}
			} else {
				excluded["forward math/timing"]++
			}
		}
		if result.PointsActive && r.Stat == data.Points {
			scores["pointsLogLoss"].add(r.Date, loss(r.P1, y), loss(result.PointsOver, y))
		}
		if result.AssistActive && r.Stat == data.Assists {
			scores["assistsLogLoss"].add(r.Date, loss(r.P1, y), loss(result.AssistOver, y))
		}
	}
	for _, s := range prospective {
		s.finish()
	}
	for _, s := range scores {
		s.finish()
	}
	report := map[string]any{"policy": rateupgrade.Policy, "before": *before, "generatedAt": time.Now().UTC().Format(time.RFC3339Nano), "scores": scores, "prospective": prospective, "excluded": excluded, "trainingRows": len(history), "note": "Chronological retrospective comparison; no same-day labels or finals unavailable at original capture. Minutes learned from selected-play history, not all players. Points calibration trained on V5 probabilities and evaluated separately from the new minutes transform. Assist distribution uses revised-data availability conservatively and moment-matched count distributions. Not proof of improved live selection; no automatic promotion."}
	check(os.MkdirAll(filepath.Dir(*out), 0755))
	b, e := json.MarshalIndent(report, "", "  ")
	check(e)
	check(os.WriteFile(*out, b, 0600))
	fmt.Println(string(b))
}
func check(e error) {
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
