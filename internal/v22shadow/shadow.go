// Package v22shadow freezes a research-only minutes challenger. No API here
// writes picks, changes selection, trains on outcomes or supplies live staking.
package v22shadow

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/predictor"
	"propsmodel/internal/rateupgrade"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"time"
)

const Policy = "v22-half-minutes-v1"

// HalfMinutes retains V5's rate and dispersion assumptions and moves each
// minutes node halfway toward the unadjusted frozen baseline. No fitted knobs.
func HalfMinutes(base, live predictor.Pred) predictor.Pred {
	p := live
	p.Minutes = 0
	for i := range p.MinNodes {
		p.MinNodes[i] = (base.MinNodes[i] + live.MinNodes[i]) / 2
		p.Minutes += p.MinNodes[i] * p.NodeWeight(i)
	}
	return p
}
func SourceID(r replay.Record) string {
	b, err := json.Marshal(r)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

type Forecast struct {
	RateUpgrade      *rateupgrade.Result `json:"rateUpgrade,omitempty"`
	Policy           string              `json:"policy"`
	CapturedAt       string              `json:"capturedAt"`
	SourceID         string              `json:"sourceID"`
	ModelID          string              `json:"modelID"`
	Date             string              `json:"date"`
	Tip              string              `json:"tip"`
	BaseMinutes      float64             `json:"baseMinutes"`
	LiveMinutes      float64             `json:"liveMinutes"`
	CandidateMinutes float64             `json:"candidateMinutes"`
	LiveOver         float64             `json:"liveOver"`
	CandidateOver    float64             `json:"candidateOver"`
}

func Probability(r replay.Record, p predictor.Pred) (float64, error) {
	raw, err := p.ProbOver(r.Stat, r.Line)
	if err != nil {
		return 0, err
	}
	prob := r.BlendWeight*raw.Over + (1-r.BlendWeight)*r.Market
	if math.IsNaN(prob) || math.IsInf(prob, 0) {
		return 0, fmt.Errorf("nonfinite probability")
	}
	return math.Max(.01, math.Min(.99, prob)), nil
}
func Build(r replay.Record, base, live predictor.Pred, now time.Time) (Forecast, error) {
	f := Forecast{}
	at, ea := time.Parse(time.RFC3339Nano, r.At)
	tip, et := time.Parse(time.RFC3339Nano, r.Tip)
	quote, eq := time.Parse(time.RFC3339Nano, r.QuoteAt)
	updated, eu := time.Parse(time.RFC3339Nano, r.UpdatedAt)
	if r.SelectionPolicy != rotation.GuardedPolicy || r.Rotation == nil || r.Rotation.Policy != rotation.GuardedPolicy || r.Row.G.Date != r.Date || r.BookCount < 3 || r.Period != "game" || r.Row.G.GameID <= 0 || r.Row.G.PlayerID <= 0 || ea != nil || et != nil || eq != nil || eu != nil || at.After(now) || !now.Before(tip) || quote.After(at) || updated.After(at) || now.Sub(quote) > 30*time.Minute || now.Sub(updated) > 6*time.Hour || r.BlendWeight < 0 || r.BlendWeight > 1 || r.Market <= 0 || r.Market >= 1 {
		return f, fmt.Errorf("ineligible pregame V5 evidence")
	}
	id, err := hex.DecodeString(r.ModelID)
	if err != nil || len(id) != 32 {
		return f, fmt.Errorf("missing model checkpoint")
	}
	p, err := Probability(r, live)
	if err != nil || math.Abs(p-r.P1) > 1e-9 {
		return f, fmt.Errorf("live probability mismatch")
	}
	candidate := HalfMinutes(base, live)
	cp, err := Probability(r, candidate)
	if err != nil {
		return f, err
	}
	source := SourceID(r)
	if source == "" {
		return f, fmt.Errorf("unserializable capture")
	}
	return Forecast{Policy: Policy, CapturedAt: now.UTC().Format(time.RFC3339Nano), SourceID: source, ModelID: r.ModelID, Date: r.Date, Tip: r.Tip, BaseMinutes: base.Minutes, LiveMinutes: live.Minutes, CandidateMinutes: candidate.Minutes, LiveOver: r.P1, CandidateOver: cp}, nil
}

// Save creates a new immutable run file. A repeated timestamp fails rather than
// replacing earlier forecasts. Workflow artifacts/cache retain this ignored data.
func Save(dir string, at time.Time, rows []Forecast) error {
	if len(rows) == 0 {
		return nil
	}
	folder := filepath.Join(dir, "v22_shadow")
	if err := os.MkdirAll(folder, 0700); err != nil {
		return err
	}
	b, err := json.Marshal(rows)
	if err != nil {
		return err
	}
	path := filepath.Join(folder, "forecasts_"+at.UTC().Format("20060102T150405.000000000Z")+".json")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
