package v3

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/eval"
	"propsmodel/internal/feat"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/picklog"
	"propsmodel/internal/pipeline"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"propsmodel/internal/settlement"
	"sort"
	"time"
)

type RefreshMetric struct {
	N              int     `json:"n"`
	BaselineLoss   float64 `json:"baselineLoss"`
	CandidateLoss  float64 `json:"candidateLoss"`
	BaselineMAE    float64 `json:"baselineMAE"`
	CandidateMAE   float64 `json:"candidateMAE"`
	BaselineBrier  float64 `json:"baselineBrier"`
	CandidateBrier float64 `json:"candidateBrier"`
	BaselineHits   int     `json:"baselineHits"`
	CandidateHits  int     `json:"candidateHits"`
}
type RefreshCheck struct {
	RefreshMetric
	Stat   string                    `json:"stat"`
	Method string                    `json:"method"`
	Dates  int                       `json:"dates"`
	Daily  map[string]*RefreshMetric `json:"daily"`
}

func scoreRefresh(s *RefreshMetric, y, actual, base, p, bm, cm float64) {
	loss := func(p float64) float64 {
		return -y*math.Log(clamp(p, .001, .999)) - (1-y)*math.Log1p(-clamp(p, .001, .999))
	}
	s.N++
	s.BaselineLoss += loss(base)
	s.CandidateLoss += loss(p)
	s.BaselineMAE += math.Abs(actual - bm)
	s.CandidateMAE += math.Abs(actual - cm)
	s.BaselineBrier += (base - y) * (base - y)
	s.CandidateBrier += (p - y) * (p - y)
	if (base >= .5) == (y == 1) {
		s.BaselineHits++
	}
	if (p >= .5) == (y == 1) {
		s.CandidateHits++
	}
}
func averageRefresh(s *RefreshMetric) {
	if s.N > 0 {
		n := float64(s.N)
		s.BaselineLoss /= n
		s.CandidateLoss /= n
		s.BaselineMAE /= n
		s.CandidateMAE /= n
		s.BaselineBrier /= n
		s.CandidateBrier /= n
	}
}

// FreshBoxModel refuses same-day games and source downloads unavailable at the
// training cutoff. Supplemental advanced rows without download provenance are
// deliberately excluded; frozen replay features remain unchanged at scoring.
func FreshBoxModel(games []data.PlayerGame, date string, at time.Time, disabled []string) (*predictor.Model, error) {
	available := []data.PlayerGame{}
	for _, g := range games {
		stamp, err := time.Parse(time.RFC3339Nano, g.SourceFetchedAt)
		if err == nil && stamp.Before(at) && g.Date < date && g.SourceFinal && g.BoxScoreComplete && g.AnalyticsReady {
			available = append(available, g)
		}
	}
	builder := feat.NewBuilder(available, nil)
	rows := builder.Rows(pipeline.MinAvgMinutes)
	return predictor.Train(rows, disabled)
}
func freshRates(p, old, fresh predictor.Pred) predictor.Pred {
	for k := range p.Rate {
		if old.Rate[k] > 0 && finite(fresh.Rate[k]) {
			p.Rate[k] *= clamp(fresh.Rate[k]/old.Rate[k], .8, 1.2)
			p.Alpha[k] = .5*p.Alpha[k] + .5*fresh.Alpha[k]
		}
	}
	return p
}
func StudyRefresh(dir, date string) ([]RefreshCheck, error) {
	return StudyRefreshAt(dir, date, time.Now())
}
func StudyRefreshAt(dir, date string, asOf time.Time) ([]RefreshCheck, error) {
	games, err := data.LoadStatsResearchDir(dir)
	if err != nil {
		return nil, err
	}
	ix, err := settlement.Load(dir)
	if err != nil {
		return nil, err
	}
	files, _ := filepath.Glob(filepath.Join(dir, rotation.EvidenceDirectory(rotation.GuardedPolicy), "replay", "decisions_*.jsonl"))
	sort.Strings(files)
	eligible := []string{}
	for _, p := range files {
		if filepath.Base(p) < "decisions_"+date+".jsonl" {
			eligible = append(eligible, p)
		}
	}
	if len(eligible) > 14 {
		eligible = eligible[len(eligible)-14:]
	}
	files = eligible
	historical, hasHistorical := eval.LoadCalibration(filepath.Join(dir, "calibration.json"))
	models := map[string]*predictor.Model{}
	scores := map[string]*RefreshCheck{}
	for _, file := range files {
		rows, err := Read[replay.Record](file)
		if err != nil {
			return nil, err
		}
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].At < rows[j].At })
		if len(rows) == 0 || rows[0].Date >= date {
			continue
		}
		at, err := time.Parse(time.RFC3339Nano, rows[0].At)
		if err != nil {
			return nil, err
		}
		var fresh *predictor.Model
		ixDay, err := opportunity.LoadAt(dir, availableBefore(games, rows[0].Date, at.UnixNano()), at)
		if err != nil {
			return nil, err
		}
		seen := map[string]bool{}
		for _, r := range rows {
			if r.Period != "game" || r.Stat.IsCombo() || r.SelectionPolicy != rotation.GuardedPolicy || r.Date >= date || !finiteProbability(r.Market) || r.OverOdds == 0 || r.UnderOdds == 0 {
				continue
			}
			key := fmt.Sprintf("%d/%d/%s", r.Row.G.GameID, r.Row.G.PlayerID, r.Stat)
			if seen[key] {
				continue
			}
			entry := picklog.Entry{AuditVersion: 2, Date: r.Date, LoggedAt: r.At, Tip: r.Tip, Period: r.Period, GameID: r.Row.G.GameID, PlayerID: r.Row.G.PlayerID, Player: r.Row.G.Name, Team: r.Row.G.TeamAbbr, Stat: string(r.Stat), Side: "OVER", Line: r.Line, Odds: r.OverOdds, Book: r.Book, QuoteAt: r.QuoteAt, SourceUpdatedAt: r.UpdatedAt}
			capture, ea := time.Parse(time.RFC3339Nano, r.At)
			quote, eq := time.Parse(time.RFC3339Nano, r.QuoteAt)
			updated, eu := time.Parse(time.RFC3339Nano, r.UpdatedAt)
			if !entry.Verified() || ea != nil || eq != nil || eu != nil || !capture.Before(asOf) || quote.After(capture) || updated.After(capture) || capture.Sub(quote) > 30*time.Minute || capture.Sub(updated) > 6*time.Hour || r.Row.G.GameID <= 0 || r.Row.G.PlayerID <= 0 {
				continue
			}
			g := ix.Grade(entry, 0)
			final, ef := time.Parse(time.RFC3339Nano, g.SourceFetchedAt)
			if ef != nil || !final.Before(asOf) || !g.Verified() || (g.Result != "WIN" && g.Result != "LOSS") {
				continue
			}
			m := models[r.ModelID]
			if m == nil {
				b, e := os.ReadFile(filepath.Join(filepath.Dir(file), "model_"+r.ModelID+".json"))
				if e != nil {
					continue
				}
				hash := sha256.Sum256(b)
				if hex.EncodeToString(hash[:]) != r.ModelID {
					continue
				}
				if json.Unmarshal(b, &m) != nil {
					continue
				}
				models[r.ModelID] = m
			}
			if m.TrainedBefore == "" || m.TrainedBefore >= r.Date {
				continue
			}
			if _, err := replay.Recompute(m, r); err != nil {
				continue
			}
			original := m.Forecast(r.Row.Features(), r.Policy)
			base, e := price(original, r.Stat, r.Line, r.Market, r.BlendWeight, r.Row.G.GameID, r.Row.G.PlayerID)
			if e != nil || math.Abs(base-r.P1) > 1e-8 {
				continue
			}
			seen[key] = true
			if fresh == nil {
				fmt.Fprintf(os.Stderr, "V3 refresh study: fitting strictly earlier box scores for %s...\n", r.Date)
				fresh, err = FreshBoxModel(games, r.Date, at, m.Disabled)
				if err != nil {
					return nil, err
				}
				fmt.Fprintf(os.Stderr, "  %d rows through %s\n", fresh.Rows, fresh.TrainedBefore)
			}

			candidates := map[string]predictor.Pred{"refit": freshRates(original, original, fresh.Forecast(r.Row.Features(), r.Policy))}
			if op, ok := OpportunityRepair(ixDay, original, m.Predict(r.Row.Features()), r.Row.G.PlayerID, r.Date, r.Stat); ok {
				candidates["opportunity"] = op
			}
			if hasHistorical && historical.ModelVersion == m.Version && historical.TrainedBefore < r.Date && historical.Config == pipeline.ConfigName(m.Disabled) {
				candidates["historical-calibration"] = original
				if r.Stat == data.Assists || r.Stat == data.Rebounds {
					candidates["combined"] = candidates["refit"]
				}
			}
			if dp, ok := DispersionRepair(ixDay, original, r.Row.G.PlayerID, r.Date, r.Stat); ok {
				candidates["dispersion"] = dp
			}
			y := 0.
			if g.Actual > r.Line {
				y = 1
			}
			for method, candidate := range candidates {
				p, e := price(candidate, r.Stat, r.Line, r.Market, r.BlendWeight, r.Row.G.GameID, r.Row.G.PlayerID)
				if method == "historical-calibration" || method == "combined" {
					raw, er := unblendedPrice(candidate, r.Stat, r.Line, r.Row.G.GameID, r.Row.G.PlayerID)
					if er != nil {
						continue
					}
					c, ok := historical.ByStat[string(r.Stat)]
					if !ok {
						continue
					}
					p = c.Apply(raw, r.Market)
				}
				if e != nil {
					continue
				}
				sk := string(r.Stat) + "/" + method
				s := scores[sk]
				if s == nil {
					s = &RefreshCheck{Stat: string(r.Stat), Method: method, Daily: map[string]*RefreshMetric{}}
					scores[sk] = s
				}
				scoreRefresh(&s.RefreshMetric, y, g.Actual, base, p, original.Mean(r.Stat), candidate.Mean(r.Stat))
				day := s.Daily[r.Date]
				if day == nil {
					day = &RefreshMetric{}
					s.Daily[r.Date] = day
				}
				scoreRefresh(day, y, g.Actual, base, p, original.Mean(r.Stat), candidate.Mean(r.Stat))
			}

		}
	}
	out := []RefreshCheck{}
	keys := []string{}
	for key := range scores {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		s := scores[key]
		s.Dates = len(s.Daily)
		averageRefresh(&s.RefreshMetric)
		for _, d := range s.Daily {
			averageRefresh(d)
		}
		out = append(out, *s)
	}
	return out, nil
}
