package v3

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/combo"
	"propsmodel/internal/data"
	"propsmodel/internal/eval"
	"propsmodel/internal/feat"
	"propsmodel/internal/glm"
	"propsmodel/internal/pipeline"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"propsmodel/internal/v22shadow"
	"testing"
	"time"
)

func repairProof(stat, method string) RefreshCheck {
	metric := RefreshMetric{N: 120, BaselineLoss: .7, CandidateLoss: .68, BaselineBrier: .25, CandidateBrier: .24, BaselineMAE: 2, CandidateMAE: 1.8, BaselineHits: 60, CandidateHits: 66}
	daily := map[string]*RefreshMetric{}
	for _, d := range []string{"2026-12-06", "2026-12-07", "2026-12-08"} {
		m := metric
		m.N = 40
		m.BaselineHits = 20
		m.CandidateHits = 22
		daily[d] = &m
	}
	return RefreshCheck{RefreshMetric: metric, Stat: stat, Method: method, Dates: 3, Daily: daily}
}
func tinyModel(rate float64) *predictor.Model {
	m := &predictor.Model{Version: 6, TrainedBefore: "2026-12-09", Minutes: &glm.Linear{Intercept: 30}, Quant: make([][]float64, 5), Disabled: []string{feat.GroupTeammates, feat.GroupOppOut, feat.GroupMisses}}
	for i := range m.Quant {
		m.Quant[i] = make([]float64, predictor.Nodes)
	}
	for k := range m.Stat {
		m.Stat[k] = &glm.Model{Intercept: math.Log(rate), Alpha: .05}
	}
	return m
}
func TestProductionSelectionRejectsRegressionsAndFalseProof(t *testing.T) {
	good := repairProof("rebounds", "combined")
	if !acceptableRepair(good) {
		t.Fatal(good)
	}
	bad := good
	bad.CandidateLoss = .71
	if acceptableRepair(bad) {
		t.Fatal("regression accepted")
	}
	bad = good
	bad.CandidateHits = 59
	if acceptableRepair(bad) {
		t.Fatal("accuracy regression accepted")
	}
	bad = good
	bad.BaselineLoss = math.NaN()
	if acceptableRepair(bad) {
		t.Fatal("NaN accepted")
	}
	bad = good
	bad.N++
	if acceptableRepair(bad) {
		t.Fatal("inconsistent date proof accepted")
	}
	choices := chooseRepairs([]RefreshCheck{good, repairProof("assists", "refit")})
	if choices["rebounds"].Method != "combined" || choices["assists"].Method != "refit" {
		t.Fatal(choices)
	}
}
func TestProductionModelPairIdentityAndDate(t *testing.T) {
	dir := t.TempDir()
	base := tinyModel(.15)
	fresh := tinyModel(.18)
	c := repairProof("assists", "combined")
	plan := ProductionPlan{Revision: ProductionRevision, Date: "2026-12-10", AsOf: "2026-12-10T17:00:00Z", BaselineID: idOf(base), ModelID: idOf(fresh), TrainedBefore: fresh.TrainedBefore, Choices: map[string]ProductionChoice{"assists": {"combined", c}}, Calibration: eval.Calibration{ModelVersion: 6, TrainedBefore: "2026-06-13", Config: pipeline.ConfigName(base.Disabled), ByStat: map[string]eval.Cal{"assists": {Slope: .2, Market: .8}}}}
	plan.CalibrationID = idOf(plan.Calibration)
	atomicJSON(filepath.Join(dir, ProductionModelFile), fresh)
	atomicJSON(filepath.Join(dir, ProductionFile), plan)
	at, _ := time.Parse(time.RFC3339, "2026-12-10T18:00:00Z")
	if p, _, err := LoadProduction(dir, plan.Date, at, base); err != nil || p == nil {
		t.Fatal(err)
	}
	if _, _, err := LoadProduction(dir, "2026-12-11", at, base); err == nil {
		t.Fatal("wrong day accepted")
	}
	fresh.Stat[0].Intercept++
	atomicJSON(filepath.Join(dir, ProductionModelFile), fresh)
	if _, _, err := LoadProduction(dir, plan.Date, at, base); err == nil {
		t.Fatal("mismatched weights accepted")
	}
}
func TestProductionRepricesAndPreservesEarlierCohorts(t *testing.T) {
	dir := t.TempDir()
	f := fixture(t, data.Assists, 4.5)
	base := tinyModel(.15)
	fresh := tinyModel(.18)
	f.ModelID = idOf(base)
	r := replay.Record{Stat: data.Assists, Line: f.Line, Book: f.Book, ModelID: f.ModelID, QuoteAt: f.QuoteAt, UpdatedAt: f.SourceUpdatedAt, Date: f.Date, At: f.LoggedAt, Tip: f.Tip, Row: replay.Row{G: data.PlayerGame{GameID: f.GameID, PlayerID: f.PlayerID, TeamID: 1}}, Rotation: &rotation.Context{Policy: rotation.GuardedPolicy}, OverOdds: -110, UnderOdds: -115}
	r.Row.X = make([]*float64, len(feat.CommonSpecs))
	for k := range data.Stats {
		r.Row.S[k] = make([]*float64, len(feat.StatSpecs[k]))
	}
	f.SourceID = v22shadow.SourceID(r)
	at, _ := time.Parse(time.RFC3339Nano, f.LoggedAt)
	proof := repairProof("assists", "combined")
	historical := eval.Calibration{TrainedBefore: "2026-06-13", ModelVersion: 6, Config: pipeline.ConfigName(base.Disabled), ByStat: map[string]eval.Cal{"assists": {Slope: .2, Market: .8}}}
	plan := &ProductionPlan{Revision: ProductionRevision, Date: f.Date, AsOf: f.LoggedAt, BaselineID: idOf(base), ModelID: idOf(fresh), TrainedBefore: fresh.TrainedBefore, Choices: map[string]ProductionChoice{"assists": {"combined", proof}}, Calibration: historical, CalibrationID: idOf(historical)}
	engine := &Engine{Production: plan, Fresh: fresh, m: base, Earlier: jointHistory(), Learned: Learned{Before: f.Date}, at: at}
	original, _ := json.Marshal(f)
	old, err := (&Engine{Earlier: jointHistory(), at: at, Learned: Learned{Before: f.Date}}).Enhance([]Forecast{f}, []replay.Record{r}, at)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Append(dir, old); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, JointLogFile))
	repaired, err := engine.Enhance([]Forecast{f}, []replay.Record{r}, at)
	if err != nil || len(repaired) != 1 || !Valid(repaired[0]) {
		t.Fatal(err, repaired)
	}
	got := repaired[0]
	if got.Next.Production == nil || got.Next.Production.BeforeRepair == nil {
		t.Fatal("missing frozen prior forecast")
	}
	if math.Abs(got.Next.Production.BeforeRepair.Over-old[0].Variants["full"]) > 1e-8 {
		t.Fatal("prior probability differs from earlier V3 on identical line")
	}
	if got.Next.Production == nil || got.Next.Calibration.Source != HistoricalSource || got.Distributions["full"].Rate[data.StatIndex(data.Assists)] <= f.Distributions["full"].Rate[data.StatIndex(data.Assists)] {
		t.Fatal(got.Next)
	}
	after, _ := json.Marshal(f)
	if string(after) != string(original) {
		t.Fatal("earlier forecast mutated")
	}
	if n, e := Append(dir, repaired); e != nil || n != 1 {
		t.Fatal(n, e)
	}
	untouched, _ := os.ReadFile(filepath.Join(dir, JointLogFile))
	if string(before) != string(untouched) {
		t.Fatal("old cohort rewritten")
	}
	report, e := ReportFor(dir, f.Date)
	if e != nil || report.Revision != ProductionRevision || report.Archive == nil || report.Archive.Revision != NextPolicy {
		t.Fatal(report, e)
	}
	final(t, dir, false)
	if e := Grade(dir); e != nil {
		t.Fatal(e)
	}
	report, e = ReportFor(dir, f.Date)
	if e != nil || len(report.Props) != 1 || report.Props[0].ActualMinutes == nil || *report.Props[0].ActualMinutes != 32 {
		t.Fatal("repaired record failed final grading", e, report)
	}
	if n, e := Append(dir, repaired); e != nil || n != 0 {
		t.Fatal("first repair ticket replaced", n, e)
	}
	paired := clone(got)
	paired.Next.Production.BeforeRepair.Over = .99
	if Valid(paired) {
		t.Fatal("tampered prior probability accepted")
	}
	tampered := clone(got)
	tampered.Next.Production.AfterRate[0]++
	if Valid(tampered) {
		t.Fatal("display evidence differs from distribution")
	}
}
func TestCorrelationIsFrozenAndUsedInComboPricing(t *testing.T) {
	f := fixture(t, data.PRA, 29.5)
	p := f.Distributions["full"]
	raw, _ := unblendedPrice(p, data.PRA, f.Line, f.GameID, f.PlayerID)
	f.Next = &NextEvidence{Policy: NextPolicy, AsOf: f.LoggedAt, Calibration: PropCalibration{Stat: f.Stat}, RawOver: raw, Before: p, PreviousOver: f.Variants["full"], Correlation: &combo.Corr{PR: .3, PA: .2, RA: .2, Samples: 500, Updated: "2026-12-09"}}
	f.Next.RawOver, _ = forecastRaw(f, p)
	for name, pred := range f.Distributions {
		f.Variants[name], _ = forecastPrice(f, pred)
	}
	f.Prob = f.Variants["full"]
	f.Side = "OVER"
	if f.Prob < .5 {
		f.Side = "UNDER"
		f.Prob = 1 - f.Prob
	}
	if !Valid(f) {
		t.Fatal("fitted combo correlation failed integrity")
	}
	f.Next.Correlation.Updated = f.Date
	if Valid(f) {
		t.Fatal("same-day correlation accepted")
	}
	if validCorrelation(combo.Corr{PR: .8, PA: .8, RA: -.8, Samples: 500, Updated: "2026-12-01"}, f.Date) {
		t.Fatal("indefinite correlation accepted")
	}
}

// Optional integration exercise uses real saved feature vectors but intentionally
// synthetic fresh quote timestamps. It writes only a temporary test ledger;
// these are not historical predictions or publishable sportsbook quotes.
func TestProductionRealDataCapture(t *testing.T) {
	dir := os.Getenv("WRAITH_V3_REPLAY_DIR")
	if dir == "" {
		t.Skip("set WRAITH_V3_REPLAY_DIR for recovered-artifact integration")
	}
	at := time.Now().UTC()
	date := at.In(func() *time.Location { l, _ := time.LoadLocation("America/New_York"); return l }()).Format("2006-01-02")
	m, err := predictor.Load(filepath.Join(dir, "model.json"))
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(dir, date, m, at)
	if err != nil || e.Production == nil {
		t.Fatal("production plan unavailable", err)
	}
	records, err := Read[replay.Record](filepath.Join(dir, "v2_rotation", "guarded", "replay", "decisions_"+date+".jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	sources := []replay.Record{}
	rows := []Forecast{}
	seen := map[string]bool{}
	statSeen := map[data.Stat]bool{}
	for _, r := range records {
		k := fmt.Sprintf("%d/%s", r.Row.G.PlayerID, r.Stat)
		if seen[k] || r.BookCount < 3 || r.ModelID != idOf(m) {
			continue
		}
		seen[k] = true
		r.At = at.Format(time.RFC3339Nano)
		r.QuoteAt = r.At
		r.UpdatedAt = r.At
		r.Tip = at.Add(6 * time.Hour).Format(time.RFC3339Nano)
		f, er := e.Build(r, at)
		if er != nil {
			continue
		}
		rows = append(rows, f)
		sources = append(sources, r)
		statSeen[r.Stat] = true
		if len(rows) >= 24 && len(statSeen) >= 4 {
			break
		}
	}
	if len(rows) < 8 || len(statSeen) < 4 {
		t.Fatal("insufficient source coverage", len(rows), statSeen)
	}
	for _, stat := range []data.Stat{data.PR, data.PA, data.PRA, data.RA} {
		r := sources[0]
		r.Stat = stat
		r.Line = 20.5
		f, er := e.Build(r, at)
		if er != nil {
			t.Fatal("synthetic combo quote", er)
		}
		rows = append(rows, f)
		sources = append(sources, r)
		statSeen[stat] = true
	}
	fixed, err := e.Enhance(rows, sources, at)
	if err != nil {
		t.Fatal(err)
	}
	Rank(fixed)
	temp := t.TempDir()
	if n, err := Append(temp, fixed); err != nil || n != len(fixed) {
		t.Fatal(n, len(fixed), err)
	}
	report, err := ReportFor(temp, date)
	if err != nil || report.Revision != ProductionRevision || len(report.Props) == 0 || len(report.Combos) == 0 {
		t.Fatal("exportable repaired board missing", err, len(report.Props), len(report.Combos))
	}
	b, _ := json.Marshal(report)
	if err := os.WriteFile("/tmp/v3-production-integration.json", b, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("Synthetic-quote integration only: %d props, %d combos, %d stat families; no production files changed", len(report.Props), len(report.Combos), len(statSeen))
}

func TestProductionRejectsUnrecognizedMethodsAndMismatchedCalibration(t *testing.T) {
 dir:=t.TempDir()
 base,fresh:=tinyModel(.15),tinyModel(.18)
 at,_:=time.Parse(time.RFC3339,"2026-12-10T18:00:00Z")
 original:=ProductionPlan{Revision:ProductionRevision,Date:"2026-12-10",AsOf:"2026-12-10T17:00:00Z",BaselineID:idOf(base),ModelID:idOf(fresh),TrainedBefore:fresh.TrainedBefore,Choices:map[string]ProductionChoice{"assists":{"refit",repairProof("assists","refit")}},Calibration:eval.Calibration{ModelVersion:6,TrainedBefore:"2026-06-13",Config:pipeline.ConfigName(base.Disabled)}}
 original.CalibrationID=idOf(original.Calibration)
 if err:=atomicJSON(filepath.Join(dir,ProductionModelFile),fresh);err!=nil{t.Fatal(err)}
 verify:=func(p ProductionPlan,valid bool){
  t.Helper()
  if err:=atomicJSON(filepath.Join(dir,ProductionFile),p);err!=nil{t.Fatal(err)}
  got,_,err:=LoadProduction(dir,p.Date,at,base)
  if valid&&(err!=nil||got==nil){t.Fatal("valid recipe rejected",err)}
  if !valid&&err==nil{t.Fatal("invalid recipe accepted",p)}
 }
 verify(original,true)
 bad:=original;bad.CalibrationID="unrelated";verify(bad,false)
 bad=original;bad.Calibration.ModelVersion=5;bad.CalibrationID=idOf(bad.Calibration);verify(bad,false)
 bad=original;bad.Calibration.TrainedBefore=bad.Date;bad.CalibrationID=idOf(bad.Calibration);verify(bad,false)
 bad=original;bad.Choices=map[string]ProductionChoice{"assists":{"unsupported",repairProof("assists","unsupported")}};verify(bad,false)
 bad=original;bad.Choices=map[string]ProductionChoice{"unknown":{"refit",repairProof("unknown","refit")}};verify(bad,false)
 bad=original;bad.Choices=nil;verify(bad,false)
}
