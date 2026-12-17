package v3

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/combo"
	"propsmodel/internal/data"
	"propsmodel/internal/eval"
	"propsmodel/internal/pipeline"
	"propsmodel/internal/predictor"
	"sort"
	"time"
)

const ProductionRevision = "v3-production-repair-v1"
const ProductionFile = "v3_production.json"
const ProductionModelFile = "v3_production_model.json"
const HistoricalSource = "validated-v6-calibration-transfer-v1"

type ProductionChoice struct {
	Method   string       `json:"method"`
	Evidence RefreshCheck `json:"evidence"`
}
type ProductionPlan struct {
	ForwardGuard map[string]RegressionEvidence `json:"forwardGuard,omitempty"`
	Revision      string                      `json:"revision"`
	Date          string                      `json:"date"`
	AsOf          string                      `json:"asOf"`
	BaselineID    string                      `json:"baselineID"`
	ModelID       string                      `json:"modelID"`
	TrainedBefore string                      `json:"trainedBefore"`
	Inputs        string                      `json:"inputs"`
	Choices       map[string]ProductionChoice `json:"choices"`
	Checks        []RefreshCheck              `json:"checks"`
	Calibration   eval.Calibration            `json:"calibration"`
	CalibrationID string                      `json:"calibrationID"`
	Correlation   combo.Corr                  `json:"correlation"`
}
// RepairComparison freezes the exact joint V3 probability and calibration
// before the newly fitted rates and transferred calibration are applied.
type RepairComparison struct {
	Over float64 `json:"over"`
	Calibration PropCalibration `json:"calibration"`
}

type ProductionEvidence struct {
	BeforeRepair *RepairComparison `json:"beforeRepair,omitempty"`
	Revision      string                  `json:"revision"`
	ModelID       string                  `json:"modelID"`
	BaselineID    string                  `json:"baselineID"`
	TrainedBefore string                  `json:"trainedBefore"`
	AsOf          string                  `json:"asOf"`
	Methods       map[string]string       `json:"methods"`
	BeforeRate    [data.NStats]float64    `json:"beforeRate"`
	AfterRate     [data.NStats]float64    `json:"afterRate"`
	BeforeAlpha   [data.NStats]float64    `json:"beforeAlpha"`
	AfterAlpha    [data.NStats]float64    `json:"afterAlpha"`
	Proof         map[string]RefreshCheck `json:"proof"`
}

func idOf(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func acceptableRepair(c RefreshCheck) bool {
	if len(c.Daily) != c.Dates || c.N <= 0 {
		return false
	}
	for _, v := range []float64{c.BaselineLoss, c.CandidateLoss, c.BaselineBrier, c.CandidateBrier, c.BaselineMAE, c.CandidateMAE} {
		if !finite(v) || v < 0 {
			return false
		}
	}
	n, bh, ch := 0, 0, 0
	bl, cl, bb, cb, bm, cm := 0., 0., 0., 0., 0., 0.
	for date, d := range c.Daily {
		if _, err := time.Parse("2006-01-02", date); err != nil || d == nil || d.N <= 0 {
			return false
		}
		for _, v := range []float64{d.BaselineLoss, d.CandidateLoss, d.BaselineBrier, d.CandidateBrier, d.BaselineMAE, d.CandidateMAE} {
			if !finite(v) || v < 0 {
				return false
			}
		}
		n += d.N
		bh += d.BaselineHits
		ch += d.CandidateHits
		w := float64(d.N)
		bl += w * d.BaselineLoss
		cl += w * d.CandidateLoss
		bb += w * d.BaselineBrier
		cb += w * d.CandidateBrier
		bm += w * d.BaselineMAE
		cm += w * d.CandidateMAE
	}
	if n != c.N || bh != c.BaselineHits || ch != c.CandidateHits || bh < 0 || ch < 0 || bh > n || ch > n {
		return false
	}
	for _, pair := range [][2]float64{{bl, c.BaselineLoss}, {cl, c.CandidateLoss}, {bb, c.BaselineBrier}, {cb, c.CandidateBrier}, {bm, c.BaselineMAE}, {cm, c.CandidateMAE}} {
		if math.Abs(pair[0]/float64(n)-pair[1]) > 1e-8 {
			return false
		}
	}
	if c.N < 100 || c.Dates < 3 || c.BaselineLoss <= c.CandidateLoss || c.BaselineBrier <= c.CandidateBrier || c.CandidateMAE > c.BaselineMAE || c.CandidateHits < c.BaselineHits {
		return false
	}
	positive := 0
	for _, d := range c.Daily {
		if d.BaselineLoss > d.CandidateLoss {
			positive++
		}
	}
	return positive*2 > c.Dates
}
func chooseRepairs(checks []RefreshCheck) map[string]ProductionChoice {
	choices := map[string]ProductionChoice{}
	// Fixed preference order; do not hunt thresholds or select a winning day.
	for _, stat := range data.Stats {
		for _, method := range []string{"combined", "refit", "opportunity", "dispersion"} {
			for _, c := range checks {
				if c.Stat == string(stat) && c.Method == method && acceptableRepair(c) {
					choices[string(stat)] = ProductionChoice{method, c}
					break
				}
			}
			if _, ok := choices[string(stat)]; ok {
				break
			}
		}
	}
	return choices
}
func inputDigest(dir, date string) string {
	h := sha256.New()
	fmt.Fprintln(h, ProductionRevision, RegressionPolicy)
	files := []string{}
	for _, pat := range []string{"stats_*.jsonl", "v2_guardedsettled.jsonl", ProductionSettledFile, "model.json", "calibration.json", "combocorr.json", "context/passing_*.jsonl", "context/rebounding_*.jsonl"} {
		matches, _ := filepath.Glob(filepath.Join(dir, pat))
		files = append(files, matches...)
	}
	replays, _ := filepath.Glob(filepath.Join(dir, "v2_rotation/guarded/replay/decisions_*.jsonl"))
	for _, p := range replays {
		if filepath.Base(p) < "decisions_"+date+".jsonl" {
			files = append(files, p)
		}
	}
	sort.Strings(files)
	for _, p := range files {
		b, e := os.ReadFile(p)
		if e == nil {
			fmt.Fprintln(h, filepath.ToSlash(p[len(dir):]))
			h.Write(b)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}
func atomicJSON(path string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err = os.WriteFile(path+".tmp", b, 0644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// RefreshProduction retains the fitted V3 model instead of discarding it. V2's
// model/calibration pair remains untouched. Failed checks keep the old method.
func RefreshProduction(dir, date string, at time.Time) (ProductionPlan, error) {
	return RefreshProductionWithCandidate(dir, date, at, "")
}

// RefreshProductionWithCandidate optionally retains the fitted research weights
// even when selection rejects promotion. The caller supplies an evidence path,
// never the live model path. Prediction code does not read this candidate.
func RefreshProductionWithCandidate(dir, date string, at time.Time, candidatePath string) (ProductionPlan, error) {
	baseline, err := predictor.Load(filepath.Join(dir, "model.json"))
	if err != nil {
		return ProductionPlan{}, err
	}
	digest := inputDigest(dir, date)
	if old, _, e := LoadProduction(dir, date, at, baseline); e == nil && old != nil && old.Inputs == digest {
		return *old, nil
	}
	games, err := data.LoadStatsResearchDir(dir)
	if err != nil {
		return ProductionPlan{}, err
	}
	fresh, err := FreshBoxModel(games, date, at, baseline.Disabled)
	if err != nil {
		return ProductionPlan{}, err
	}
	if candidatePath != "" {
		if err = atomicJSON(candidatePath, fresh); err != nil {
			return ProductionPlan{}, fmt.Errorf("retain research candidate: %w", err)
		}
	}
	checks, err := StudyRefreshAt(dir, date, at)
	if err != nil {
		return ProductionPlan{}, err
	}
	choices := chooseRepairs(checks)
	if len(choices) == 0 {
		return ProductionPlan{}, fmt.Errorf("no V3 rate method passed earlier-date comparisons")
	}
	graded, err := Read[Result](filepath.Join(dir, ProductionSettledFile))
	if err != nil {
		return ProductionPlan{}, err
	}
	guard := forwardRegressionGuard(graded, choices, date, at)
	for stat, evidence := range guard {
		if evidence.Suspended {
			fmt.Fprintf(os.Stderr, "V3 forward guard: %s %s suspended after %d graded questions across %d dates\n", stat, evidence.Method, evidence.N, evidence.Days)
		}
	}
	historical, _ := eval.LoadCalibration(filepath.Join(dir, "calibration.json"))
	plan := ProductionPlan{Revision: ProductionRevision, Date: date, AsOf: at.UTC().Format(time.RFC3339Nano), BaselineID: idOf(baseline), ModelID: idOf(fresh), TrainedBefore: fresh.TrainedBefore, Inputs: digest, Choices: choices, ForwardGuard: guard, Checks: checks, Calibration: historical, CalibrationID: idOf(historical), Correlation: combo.Load(filepath.Join(dir, "combocorr.json"))}
	if err = atomicJSON(filepath.Join(dir, ProductionModelFile), fresh); err != nil {
		return plan, err
	}
	return plan, atomicJSON(filepath.Join(dir, ProductionFile), plan)
}
func LoadProduction(dir, date string, at time.Time, baseline *predictor.Model) (*ProductionPlan, *predictor.Model, error) {
	b, err := os.ReadFile(filepath.Join(dir, ProductionFile))
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var plan ProductionPlan
	if err = json.Unmarshal(b, &plan); err != nil {
		return nil, nil, err
	}
	stamp, err := time.Parse(time.RFC3339Nano, plan.AsOf)
	if err != nil || stamp.After(at) || plan.Date != date || plan.Revision != ProductionRevision || plan.BaselineID != idOf(baseline) || plan.TrainedBefore == "" || plan.TrainedBefore >= date {
		return nil, nil, fmt.Errorf("V3 production plan date/source mismatch")
	}
	fresh, err := predictor.Load(filepath.Join(dir, ProductionModelFile))
	if err != nil {
		return nil, nil, err
	}
	if idOf(fresh) != plan.ModelID || fresh.Version != baseline.Version || pipeline.ConfigName(fresh.Disabled) != pipeline.ConfigName(baseline.Disabled) || fresh.TrainedBefore != plan.TrainedBefore || plan.Calibration.Config != pipeline.ConfigName(baseline.Disabled) {
		return nil, nil, fmt.Errorf("V3 production model identity mismatch")
	}
	// Verify the complete calibration identity even when no combined arm is
	// selected. A mismatched pair must never look like a valid recipe.
	if plan.CalibrationID != idOf(plan.Calibration) || plan.Calibration.ModelVersion != baseline.Version || len(plan.Choices)==0 {
		return nil,nil,fmt.Errorf("V3 production calibration identity or choices mismatch")
	}
	if _,err:=time.Parse("2006-01-02",plan.TrainedBefore);err!=nil {
		return nil,nil,fmt.Errorf("invalid V3 training cutoff")
	}
	if _,err:=time.Parse("2006-01-02",plan.Calibration.TrainedBefore);err!=nil||plan.Calibration.TrainedBefore>=date {
		return nil,nil,fmt.Errorf("invalid V3 calibration cutoff")
	}
	for stat, choice := range plan.Choices {
		known:=false
		for _,s:=range data.Stats { if stat==string(s){known=true;break} }
		if !known {return nil,nil,fmt.Errorf("unsupported V3 production stat")}
		switch choice.Method {
		case "combined","refit","opportunity","dispersion":
		default:return nil,nil,fmt.Errorf("unsupported V3 production method")
		}
	}
	for stat, guard := range plan.ForwardGuard {
		choice, ok := plan.Choices[stat]
		if !ok || guard.Method != choice.Method || !validRegressionEvidence(guard, date) {
			return nil, nil, fmt.Errorf("invalid V3 forward regression evidence")
		}
	}
	for stat, c := range plan.Choices {
		if c.Method == "combined" {
			if _, ok := historicalChoice(&plan, stat, date); !ok {
				return nil, nil, fmt.Errorf("combined V3 recipe missing matching historical calibration")
			}
		}
		if c.Evidence.Stat != stat || c.Method != c.Evidence.Method || !acceptableRepair(c.Evidence) {
			return nil, nil, fmt.Errorf("unvalidated V3 production choice")
		}
		for d := range c.Evidence.Daily {
			if d >= date {
				return nil, nil, fmt.Errorf("future V3 repair evidence")
			}
		}
	}
	return &plan, fresh, nil
}
func (e *Engine) productionRepair(f Forecast, p predictor.Pred, rBase, freshBase predictor.Pred) (predictor.Pred, *ProductionEvidence) {
	plan := e.Production
	if plan == nil || e.Fresh == nil {
		return p, nil
	}
	proof := &ProductionEvidence{Revision: ProductionRevision, ModelID: plan.ModelID, BaselineID: plan.BaselineID, TrainedBefore: plan.TrainedBefore, AsOf: plan.AsOf, Methods: map[string]string{}, BeforeRate: p.Rate, BeforeAlpha: p.Alpha, Proof: map[string]RefreshCheck{}}
	for k, stat := range data.Stats {
		choice, ok := plan.Choices[string(stat)]
		if !ok {
			continue
		}
		before := p
		switch choice.Method {
		case "refit", "combined":
			if !finite(rBase.Rate[k]) || rBase.Rate[k] <= 0 || !finite(freshBase.Rate[k]) || freshBase.Rate[k] <= 0 || !finite(freshBase.Alpha[k]) || freshBase.Alpha[k] < 0 {
				continue
			}
			p.Rate[k] *= clamp(freshBase.Rate[k]/rBase.Rate[k], .8, 1.2)
			p.Alpha[k] = .5*p.Alpha[k] + .5*freshBase.Alpha[k]
		case "opportunity":
			// Replace the earlier V3 opportunity factor, rather than stacking two
			// versions of the same opportunity correction on the final rate.
			if f.Upgrade != nil {
				for _, v := range f.Upgrade.Opportunities {
					if v.Stat == string(stat) && v.Available && v.RateFactor > 0 {
						p.Rate[k] /= v.RateFactor
					}
				}
			}
			var applied bool
			p, applied = OpportunityRepair(e.Opportunity, p, rBase, f.PlayerID, f.Date, stat)
			if !applied {
				p = before
				continue
			}
		case "dispersion":
			var applied bool
			p, applied = DispersionRepair(e.Opportunity, p, f.PlayerID, f.Date, stat)
			if !applied {
				continue
			}
		default:
			continue
		}
		if !finite(p.Rate[k]) || p.Rate[k] < 0 || !finite(p.Alpha[k]) || p.Alpha[k] < 0 {
			p = before
			continue
		}
		proof.Methods[string(stat)] = choice.Method
		proof.Proof[string(stat)] = choice.Evidence
	}
	proof.AfterRate = p.Rate
	proof.AfterAlpha = p.Alpha
	return p, proof
}
func historicalChoice(plan *ProductionPlan, stat, date string) (PropCalibration, bool) {
	if plan == nil || plan.CalibrationID != idOf(plan.Calibration) || plan.Calibration.ModelVersion != predictor.CurrentVersion || plan.Calibration.TrainedBefore == "" || plan.Calibration.TrainedBefore >= date {
		return PropCalibration{}, false
	}
	choice, ok := plan.Choices[stat]
	if !ok || choice.Method != "combined" {
		return PropCalibration{}, false
	}
	c, ok := plan.Calibration.ByStat[stat]
	if !ok {
		return PropCalibration{}, false
	}
	through := ""
	for d := range choice.Evidence.Daily {
		if d > through {
			through = d
		}
	}
	s := choice.Evidence
	return PropCalibration{Source: HistoricalSource, SourceID: plan.CalibrationID, FittedThrough: plan.Calibration.TrainedBefore, Config: plan.Calibration.Config, Stat: stat, N: s.N, Days: s.Dates, Through: through, Active: true, Intercept: c.Intercept, Model: c.Slope, Market: c.Market, ValidationN: s.N, ValidationDays: s.Dates, Gain: s.BaselineLoss - s.CandidateLoss, Reason: "V6 historical calibration transferred with the refreshed rate model after exact-line walk-forward improvement; V3 results remain separate"}, true
}
func validProduction(f Forecast) bool {
	n := f.Next
	if n == nil || n.Production == nil {
		return true
	}
	p := n.Production
	stamp, err := time.Parse(time.RFC3339Nano, p.AsOf)
	logged, el := time.Parse(time.RFC3339Nano, f.LoggedAt)
	if p.Revision != ProductionRevision || p.BaselineID != f.ModelID || err != nil || el != nil || stamp.After(logged) || p.TrainedBefore == "" || p.TrainedBefore >= f.Date || len(p.ModelID) != 64 || len(p.BaselineID) != 64 {
		return false
	}
	for _, id := range []string{p.ModelID, p.BaselineID} {
		if b, e := hex.DecodeString(id); e != nil || len(b) != 32 {
			return false
		}
	}
	full := f.Distributions["full"]
	if c := p.BeforeRepair; c != nil {
		if !finite(c.Over) || c.Over <= 0 || c.Over >= 1 || c.Calibration.Stat != f.Stat ||
			c.Calibration.Through >= f.Date || c.Calibration.Source == HistoricalSource {
			return false
		}
		before := full
		before.Rate, before.Alpha = p.BeforeRate, p.BeforeAlpha
		prior := f
		next := *n
		next.Production = nil
		next.Calibration = c.Calibration
		prior.Next = &next
		over, err := forecastPrice(prior, before)
		if err != nil || !finite(over) || math.Abs(over-c.Over) > 1e-8 {
			return false
		}
	}
	for k, stat := range data.Stats {
		if !finite(p.BeforeRate[k]) || !finite(p.BeforeAlpha[k]) || !finite(p.AfterRate[k]) || !finite(p.AfterAlpha[k]) || math.Abs(p.AfterRate[k]-full.Rate[k]) > 1e-8 || math.Abs(p.AfterAlpha[k]-full.Alpha[k]) > 1e-8 {
			return false
		}
		if method, ok := p.Methods[string(stat)]; ok {
			c, found := p.Proof[string(stat)]
			if !found || c.Stat != string(stat) || method != c.Method || !acceptableRepair(c) {
				return false
			}
			for d := range c.Daily {
				if d >= f.Date {
					return false
				}
			}
		}
	}
	return true
}

func validCorrelation(c combo.Corr, date string) bool {
	_, err := time.Parse("2006-01-02", c.Updated)
	if err != nil || c.Updated >= date || c.Samples < 100 || 1+2*c.PR*c.PA*c.RA-c.PR*c.PR-c.PA*c.PA-c.RA*c.RA <= 1e-6 {
		return false
	}
	for _, v := range []float64{c.PR, c.PA, c.RA} {
		if !finite(v) || math.Abs(v) > .8 {
			return false
		}
	}
	return true
}
