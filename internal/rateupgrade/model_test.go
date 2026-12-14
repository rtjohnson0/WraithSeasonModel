package rateupgrade

import (
	"fmt"
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"reflect"
	"testing"
	"time"
)

func training() []Datum {
	var rows []Datum
	for d := 1; d <= 10; d++ {
		for j := 0; j < 15; j++ {
			y := 0.
			if j%2 == 0 {
				y = 1
			}
			rows = append(rows, Datum{Key: fmt.Sprintf("%d/%d", d, j), Date: fmt.Sprintf("2026-11-%02d", d), LoggedAt: fmt.Sprintf("2026-11-%02dT12:00:00Z", d), FinalAt: fmt.Sprintf("2026-11-%02dT23:00:00Z", d), Player: j, Stat: "points", Minutes: 30, ActualMinutes: 32, POver: .8, Y: y})
		}
	}
	return rows
}
func prediction() predictor.Pred {
	p := predictor.Pred{Minutes: 30}
	for i := range p.MinNodes {
		p.MinNodes[i] = 20 + float64(i)*20/float64(predictor.Nodes-1)
	}
	p.Minutes = 0
	for i, n := range p.MinNodes {
		p.Minutes += n * p.NodeWeight(i)
	}
	p.Rate[0] = .6
	p.Rate[2] = .2
	p.Alpha[0] = .1
	p.Alpha[2] = .1
	return p
}
func TestEarlierOnlyAndDuplicatesCannotIncreaseEvidence(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, "2026-11-11T12:00:00Z")
	rows := training()
	a := Fit(rows, "2026-11-11", at)
	if !a.PointsActive || !a.MinutesActive || a.PointsN != 150 || a.MinutesN != 150 {
		t.Fatal(a)
	}
	doubled := append(append([]Datum{}, rows...), rows...)
	if !reflect.DeepEqual(a, Fit(doubled, "2026-11-11", at)) {
		t.Fatal("duplicated evidence")
	}
	for _, r := range rows {
		r.Date = "2026-11-11"
		r.ActualMinutes = 48
		r.Y = 1
		doubled = append(doubled, r)
	}
	r := rows[0]
	r.Key = "future-final"
	r.FinalAt = "2026-11-12T00:00:00Z"
	doubled = append(doubled, r)
	if !reflect.DeepEqual(a, Fit(doubled, "2026-11-11", at)) {
		t.Fatal("future labels changed model")
	}
}
func TestCalibrationIsLearnedAndMinutesChangesStatProbabilities(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, "2026-11-11T12:00:00Z")
	m := Fit(training(), "2026-11-11", at)
	if m.CalibratePoints(.8) >= .8 || m.CalibratePoints(.7) >= m.CalibratePoints(.8) {
		t.Fatal("not regularized monotonic calibration")
	}
	p := prediction()
	old := p
	new := m.Minutes(p, 0)
	if new.Minutes <= p.Minutes || new.Minutes-p.Minutes > 1.5000001 || p != old || new.Rate != p.Rate {
		t.Fatal("invalid workload correction")
	}
	a, _ := p.ProbOver(data.Points, 18.5)
	b, _ := new.ProbOver(data.Points, 18.5)
	if a.Over == b.Over {
		t.Fatal("minutes did not affect stats")
	}
	if (Model{}).Minutes(p, 0) != p || (Model{}).CalibratePoints(.6) != .6 {
		t.Fatal("missing evidence did not fall back")
	}
}
func TestAssistMixtureUsesConversionAndMinutesUncertainty(t *testing.T) {
	p := prediction()
	c := opportunity.CountModel{Available: true, ChanceRate: .4, Conversion: .5, ConversionVariance: .01, ChanceAlpha: .05}
	q, e := AssistProbability(p, c, 5)
	if e != nil || q.Push <= 0 || math.Abs(q.Over+q.Under-1) > 1e-9 {
		t.Fatal(q, e)
	}
	point := p
	for i := range point.MinNodes {
		point.MinNodes[i] = p.Minutes
	}
	constant, _ := AssistProbability(point, c, 5)
	if math.Abs(constant.Over-q.Over) < 1e-6 {
		t.Fatal("minutes distribution ignored")
	}
	no, _ := AssistProbability(p, opportunity.CountModel{}, 5)
	old, _ := p.ProbOver(data.Assists, 5)
	if no != old {
		t.Fatal("tracking fallback differs")
	}
}

func TestAssistsTrainingRejectsLateBoxScores(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, "2026-11-11T12:00:00Z")
	ix := &opportunity.Index{History: map[int][]data.PlayerGame{}, Rows: map[opportunity.Key]opportunity.Observation{}}
	fetches := map[[2]int]string{}
	for d := 1; d <= 10; d++ {
		g := data.PlayerGame{PlayerID: 1, GameID: d, Date: fmt.Sprintf("2026-11-%02d", d), Minutes: 30, Ast: 4}
		ix.History[1] = append(ix.History[1], g)
		v := 8.
		ix.Rows[opportunity.Key{Player: 1, Game: d, Type: "passing"}] = opportunity.Observation{Date: g.Date, Captured: "2026-11-10T23:00:00Z", Stats: map[string]*float64{"potential_ast": &v}}
		fetches[[2]int{d, 1}] = "2026-11-10T23:00:00Z"
	}
	r := replay.Record{Date: "2026-11-11", Stat: data.Assists, Row: replay.Row{G: data.PlayerGame{PlayerID: 1}}}
	good := CountAsOf(ix, fetches, r, at)
	if !good.Available || good.Games != 10 {
		t.Fatal(good)
	}
	for k := range fetches {
		fetches[k] = "2026-11-12T00:00:00Z"
	}
	late := CountAsOf(ix, fetches, r, at)
	if late.Available {
		t.Fatal("future box successes trained conversion")
	}
	if len(ix.History[1]) != 10 {
		t.Fatal("history was mutated")
	}
}
func TestFrozenMathCannotBeChangedOrPoisoned(t *testing.T) {
	p := prediction()
	r := replay.Record{Date: "2026-11-11", Stat: data.Points, Line: 18.5, Market: .5, BlendWeight: .5}
	r.P1, _ = blendProbability(r, p)
	x, e := Compute(r, p, Model{Before: r.Date, Slope: 1}, opportunity.CountModel{})
	if e != nil || !ValidateFrozen(r, x) {
		t.Fatal(x, e)
	}
	x.MinutesOver += .01
	if ValidateFrozen(r, x) {
		t.Fatal("accepted altered probability")
	}
	x.MinutesOver = math.NaN()
	if ValidateFrozen(r, x) {
		t.Fatal("accepted NaN")
	}
}

func TestV3LocationOnlyRetainsSpreadWithoutExtraWidening(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, "2026-11-11T12:00:00Z")
	m := Fit(training(), "2026-11-11", at)
	p := prediction()
	location := m.MinutesLocation(p, 0)
	if location.Minutes <= p.Minutes || location.Rate != p.Rate || location.Alpha != p.Alpha {
		t.Fatal("V3 changed rate assumptions")
	}
	shift := location.Minutes - p.Minutes
	for i, n := range location.MinNodes {
		if math.Abs((n-p.MinNodes[i])-shift) > 1e-8 {
			t.Fatal("V3 widened distribution away from bounds")
		}
	}
	r := replay.Record{Date: "2026-11-11", Stat: data.Points, Line: 18.5, Market: .5, BlendWeight: .5}
	r.P1, _ = blendProbability(r, p)
	result, e := Compute(r, p, m, opportunity.CountModel{})
	if e != nil || result.V3Policy != V3Policy || result.V3Prediction == nil || !ValidateFrozen(r, result) {
		t.Fatal(result, e)
	}
	result.V3Over += .1
	if ValidateFrozen(r, result) {
		t.Fatal("altered V3 probability accepted")
	}
}
