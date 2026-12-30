package v3

import (
	"fmt"
	"math"
	"path/filepath"
	"propsmodel/internal/bets"
	"propsmodel/internal/combo"
	"propsmodel/internal/data"
 "propsmodel/internal/gamepace"
	"propsmodel/internal/feat"
	matchupctx "propsmodel/internal/matchup"
	"propsmodel/internal/model"
 "propsmodel/internal/minutesfit"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/picklog"
	"propsmodel/internal/predictor"
	"propsmodel/internal/rateupgrade"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"propsmodel/internal/settlement"
	"propsmodel/internal/v22shadow"
	"sort"
	"time"
)

type Engine struct {
 ResidualFit residualContextFit
 ResidualMinutesGate ResidualMinutesGate
 RotationGate TeamRotationGate
 RotationSamples []teamRotationSample
 ContextGates map[string]ContextGate
 SelectionResults []Result
 Ensemble map[string]EnsembleFit
 GameScripts ScriptFit
 Competitive CompetitiveMinutes
 HeadToHead map[string]HeadToHeadGate
 StrengthGames []StrengthGame
 OpponentProfiles map[int]opponentProfile
 LineupHistory map[lineupKey]lineupGame
 MatchupMinutes MatchupMinutesGate
 LearnedMinutes minutesfit.Model
	MinuteRisk MinuteRiskModel
	Correlation combo.Corr
	Production  *ProductionPlan
	Fresh       *predictor.Model
	PropCal     map[string]PropCalibration
	styleCache  map[int][]opportunity.Metric
	Lineups     LineupFit
	Priors      [data.NStats]float64
	cache       map[[2]int]Context
	Names       map[int]string
	Matchups    *matchupctx.Index
	Earlier     map[int][]data.PlayerGame
	Opportunity *opportunity.Index
	Minutes     rateupgrade.Model
	Learned     Learned
	m           *predictor.Model
	at          time.Time
}

func New(dir, date string, m *predictor.Model, at time.Time) (*Engine, error) {
	history, fetches, e := rateupgrade.LoadHistory(dir)
	if e != nil {
		return nil, e
	}
	rows, e := data.LoadStatsResearchDir(dir)
	if e != nil {
		return nil, e
	}
	var available []data.PlayerGame
	earlier := map[int][]data.PlayerGame{}
	for _, g := range rows {
		stamp, e := time.Parse(time.RFC3339Nano, fetches[[2]int{g.GameID, g.PlayerID}])
		if e == nil && stamp.Before(at) && g.Date < date && g.SourceFinal && g.BoxScoreComplete && g.AnalyticsReady && g.Minutes > 0 {
			available = append(available, g)
			earlier[g.PlayerID] = append(earlier[g.PlayerID], g)
		}
	}
	for p := range earlier {
		sort.Slice(earlier[p], func(i, j int) bool {
			a, b := earlier[p][i], earlier[p][j]
			if a.Date != b.Date {
				return a.Date < b.Date
			}
			return a.GameID < b.GameID
		})
	}
	ix, e := opportunity.LoadAt(dir, available, at)
	if e != nil {
		return nil, e
	}
	ix.AsOf = at
	frozen, e := Read[Forecast](filepath.Join(dir, LogFile))
	if e != nil {
		return nil, e
	}
	joint, e := Read[Forecast](filepath.Join(dir, JointLogFile))
	if e != nil {
		return nil, e
	}
	frozen = append(frozen, joint...)
	productionRows, err := Read[Forecast](filepath.Join(dir, ProductionLogFile))
	if err != nil {
		return nil, err
	}
	frozen = append(frozen, productionRows...)
	finals, e := settlement.Load(dir)
	if e != nil {
		return nil, e
	}
	boxes := map[[2]int]data.PlayerGame{}
	for _, g := range available {
		boxes[[2]int{g.GameID, g.PlayerID}] = g
	}
	training := map[string]*Training{}
	lineupTraining := map[string]*LineupTraining{}
	for _, f := range frozen {
		if f.Date >= date || data.Stat(f.Stat).IsCombo() || !Valid(f) {
			continue
		}
		g := finals.Grade(f.Entry, 0)
		stamp, er := time.Parse(time.RFC3339Nano, g.SourceFetchedAt)
		box, ok := boxes[[2]int{f.GameID, f.PlayerID}]
		if !g.Verified() || er != nil || !stamp.Before(at) || !ok || box.Date != f.Date {
			continue
		}
		k := fmt.Sprintf("%s/%d/%d", f.Date, f.GameID, f.PlayerID)
		r := training[k]
		if r == nil {
			r = &Training{Key: k, Date: f.Date, X: f.Context.Features, LocationMinutes: f.LocationMinutes, ActualMinutes: box.Minutes, Rate: f.LiveRate}
			training[k] = r
		}
		s := data.StatIndex(data.Stat(f.Stat))
		r.Actual[s] = g.Actual
		r.Known[s] = true
		if u := f.Upgrade; u != nil && u.Revision == Revision && u.LineupKnown && len(u.LineupFeatures) == len(lineupNames) {
			lr := lineupTraining[k]
			if lr == nil {
				lr = &LineupTraining{Key: k, Date: f.Date, X: u.LineupFeatures, Minutes: box.Minutes, Rate: u.LineupBaseRate}
				lineupTraining[k] = lr
			}
			lr.Actual[s] = g.Actual
			lr.Known[s] = true
		}
	}
	var train []Training
	for _, r := range training {
		train = append(train, *r)
	}
	sort.Slice(train, func(i, j int) bool { return train[i].Key < train[j].Key })
	lineupRows := []LineupTraining{}
	for _, r := range lineupTraining {
		lineupRows = append(lineupRows, *r)
	}
	sort.Slice(lineupRows, func(i, j int) bool { return lineupRows[i].Key < lineupRows[j].Key })
	names := map[int]string{}
	for _, g := range available {
		if g.TeamAbbr != "" {
			names[g.TeamID] = g.TeamAbbr
		}
	}
	plan, fresh, planErr := LoadProduction(dir, date, at, m)
	if planErr != nil {
		fmt.Printf("V3 production repair retained prior method: %v\n", planErr)
	}
	plan = effectiveProduction(plan)
	if plan == nil {
		fresh = nil
	}
	settledFile := JointSettledFile
	if plan != nil {
		settledFile = ProductionSettledFile
	}
	graded, e := Read[Result](filepath.Join(dir, settledFile))
	if e != nil {
		return nil, e
	}
	fitStarted:=time.Now()
    ownCal := fitPropCalibrations(graded, date, at)
	transferred, _, err := TransferCalibrations(dir, date, at, finals)
	if err != nil {
		return nil, err
	}
	for stat, c := range transferred {
		if !ownCal[stat].Active && c.Active {
			ownCal[stat] = c
		}
	}
	minutesRev:="joint";if settledFile==ProductionSettledFile{minutesRev="production"}
 fmt.Printf("V3 calibration and transfer: %s\n",time.Since(fitStarted))
 fitStarted=time.Now()
 minutesModel:=fitLearnedMinutes(graded,date,at,minutesRev)
 fmt.Printf("Learned minutes shadow: %s / %d player-games / %d dates / active=%t\n",minutesRev,minutesModel.N,minutesModel.Days,len(minutesModel.Coef)>0)
 scripts:=fitGameScripts(graded,available,date,at,minutesRev)
 fmt.Printf("Game scripts: %d verified games in %s history\n",scripts.Games,minutesRev)
 competitive:=fitCompetitiveMinutes(graded,date,at,minutesRev)
 headToHead:=fitHeadToHead(graded,earlier,date,at,minutesRev)
 if err:=writeContextGateReceipt(dir,date,at,minutesRev,competitive,headToHead);err!=nil{fmt.Printf("Context receipt unavailable: %v\n",err)}
 profileGames,_:=gamepace.Build(available)
 rotationRows:=rotationSamples(available)
 fmt.Printf("V3 minutes and matchup fits: %s\n",time.Since(fitStarted))
 fitStarted=time.Now()
 residualFit:=fitResidualContext(graded,date,at,minutesRev)
 residualGate:=fitResidualMinutesGate(graded,date,at,minutesRev)
 contextGates:=fitContextGates(graded,date,at,minutesRev)
 fmt.Printf("V3 residual and context fits: %s\n",time.Since(fitStarted))
 if err:=writeResidualUpgradeReceipt(dir,date,at,minutesRev,residualFit,residualGate,contextGates);err!=nil{fmt.Printf("Residual upgrade receipt unavailable: %v\n",err)}
 return &Engine{ResidualFit:residualFit,ResidualMinutesGate:residualGate,RotationGate:fitTeamRotationGate(graded,rotationRows,date,at,minutesRev),RotationSamples:rotationRows,ContextGates:contextGates,SelectionResults:graded,Ensemble:fitEnsembles(graded,date,at,minutesRev),GameScripts:scripts,StrengthGames:strengthGames(available),OpponentProfiles:opponentProfiles(profileGames,date,at),LineupHistory:lineupHistory(available),Competitive:competitive,HeadToHead:headToHead,MatchupMinutes:fitMatchupMinutes(graded,earlier,date,at,minutesRev),LearnedMinutes:minutesModel,MinuteRisk:fitMinuteRisk(graded,date,at),Correlation: combo.Load(filepath.Join(dir, "combocorr.json")), Production: plan, Fresh: fresh, PropCal: ownCal, Lineups: fitLineups(lineupRows, date), Priors: ix.ConversionPriors(date), cache: map[[2]int]Context{}, Earlier: earlier, Opportunity: ix, Minutes: rateupgrade.Fit(history, date, at), Learned: Fit(train, date), m: m, at: at, Names: names, Matchups: matchupctx.Build(available, date)}, nil
}
func price(p predictor.Pred, s data.Stat, line, market, blend float64, game, player int) (float64, error) {
	var q model.Probs
	var e error
	if s.IsCombo() {
		q, e = combo.CachedSimulate(p, combo.Default, 2000, int64(player)*1000003+int64(game)).ProbOver(s, line)
	} else {
		q, e = p.ProbOver(s, line)
	}
	return clamp(blend*q.Over+(1-blend)*market, .01, .99), e
}

// Build uses the exact checkpoint, quote and pregame V2 rotation. Existing
// absence/defense effects remain in live; only separately versioned tests differ.
func (e *Engine) Build(r replay.Record, completed time.Time) (Forecast, error) {
	empty := Forecast{}
	if len(r.Row.X) != len(feat.CommonSpecs) {
		return empty, fmt.Errorf("V3 feature schema mismatch")
	}
	for k := range r.Row.S {
		if len(r.Row.S[k]) != len(feat.StatSpecs[k]) {
			return empty, fmt.Errorf("V3 stat schema mismatch")
		}
	}
	at, ea := time.Parse(time.RFC3339Nano, r.At)
	tip, et := time.Parse(time.RFC3339Nano, r.Tip)
	if e.m.TrainedBefore == "" || e.m.TrainedBefore >= r.Date || r.SelectionPolicy != rotation.GuardedPolicy || r.Rotation == nil || r.Rotation.Policy != rotation.GuardedPolicy || r.Date != e.Learned.Before || r.Row.G.Date != r.Date || ea != nil || et != nil || at.After(e.at) || !completed.Before(tip) || completed.Before(e.at) || r.Period != "game" {
		return empty, fmt.Errorf("ineligible V3 source")
	}
	quote, eq := time.Parse(time.RFC3339Nano, r.QuoteAt)
	updated, eu := time.Parse(time.RFC3339Nano, r.UpdatedAt)
	if eq != nil || eu != nil || quote.After(completed) || updated.After(completed) || completed.Sub(quote) > 30*time.Minute || completed.Sub(updated) > 6*time.Hour {
		return empty, fmt.Errorf("V3 quote expired or invalid at completion")
	}
	base := e.m.Forecast(r.Row.Features(), predictor.Adjustments{})
	live := r.Policy.Apply(base)
	baseline, err := price(live, r.Stat, r.Line, r.Market, r.BlendWeight, r.Row.G.GameID, r.Row.G.PlayerID)
	if err != nil {
		return empty, err
	}
	if !r.Stat.IsCombo() && math.Abs(baseline-r.P1) > 1e-8 {
		return empty, fmt.Errorf("V2 reproduction mismatch")
	}
	key := [2]int{r.Row.G.GameID, r.Row.G.PlayerID}
	c, found := e.cache[key]
	if !found {
		c = Context{Role: role(r.Row.G.Pos)}
		c.MatchupResidual, c.MatchupGames = matchup(e.Earlier, r)
		for k, s := range data.Stats {
			c.Counts[k] = e.Opportunity.FitCount(r.Row.G.PlayerID, s, r.Date)
		}
		if e.cache != nil {
			e.cache[key] = c
		}
	}
	c.Features = features(r, live, c)
	originalLocation := e.Minutes.MinutesLocation(live, r.Row.G.PlayerID)
	legacy := opportunityPrediction(e.Learned.Apply(originalLocation, c.Features), base, live, c.Counts)
	legacyOver, _ := price(legacy, r.Stat, r.Line, r.Market, r.BlendWeight, r.Row.G.GameID, r.Row.G.PlayerID)
	location, workloadEvidence := workload(originalLocation, e.Earlier[r.Row.G.PlayerID], r)
	contextual := e.Learned.Apply(location, c.Features)
	lineupX, lineupKnown := lineupFeatures(e.Earlier, r)
	fullBeforeLineup, oppEvidence := refinedOpportunity(e.Opportunity, r.Row.G.PlayerID, r.Date, e.Priors, contextual, base, live, c.Counts)
	full, lineupActive := fullBeforeLineup, false
	contextWithLineup := contextual
	if lineupKnown {
		full, lineupActive = e.Lineups.apply(fullBeforeLineup, lineupX)
		contextWithLineup, _ = e.Lineups.apply(contextual, lineupX)
	}
	opportunityOnly, _ := refinedOpportunity(e.Opportunity, r.Row.G.PlayerID, r.Date, e.Priors, location, base, live, c.Counts)
	preds := map[string]predictor.Pred{"minutes": location, "context": contextWithLineup, "opportunity": opportunityOnly, "full": full}
	upgrade := &Upgrade{Revision: Revision, Workload: workloadEvidence, Opportunities: oppEvidence, LineupFeatures: lineupX, LineupKnown: lineupKnown, LineupN: e.Lineups.N, LineupActive: lineupActive, LineupBaseRate: fullBeforeLineup.Rate, LegacyDistribution: legacy, LegacyOver: legacyOver}
	variants := map[string]float64{}
	for name, p := range preds {
		v, er := price(p, r.Stat, r.Line, r.Market, r.BlendWeight, r.Row.G.GameID, r.Row.G.PlayerID)
		if er != nil || !finite(v) {
			return empty, fmt.Errorf("invalid V3 probability")
		}
		variants[name] = v
	}
	side, prob, odds := "OVER", variants["full"], r.OverOdds
	if prob < .5 {
		side, prob, odds = "UNDER", 1-prob, r.UnderOdds
	}
	mean := preds["full"].Mean(r.Stat)
	if r.Stat.IsCombo() {
		mean = 0
		for _, s := range r.Stat.Parts() {
			mean += preds["full"].Mean(s)
		}
	}
	tier := "LEAN"
	if (variants["minutes"]-.5)*(variants["full"]-.5) < 0 {
		tier = "CHECK"
	}
	f := Forecast{Entry: picklog.Entry{LoggedAt: completed.UTC().Format(time.RFC3339Nano), Date: r.Date, GameID: r.Row.G.GameID, PlayerID: r.Row.G.PlayerID, Player: r.Row.G.Name, Team: r.Row.G.TeamAbbr, Stat: string(r.Stat), Side: side, Line: r.Line, Odds: odds, Book: r.Book, Prob: prob, ProbRaw: prob, ProjMean: mean, ProjMin: preds["full"].Minutes, Tier: tier, Tip: r.Tip, QuoteAt: r.QuoteAt, SourceUpdatedAt: r.UpdatedAt, Period: "game", AuditVersion: 2, BookCount: r.BookCount, Edge: prob - bets.Implied(odds), Why: "V3 test: minutes, learned context and opportunity mix; 0 units"}, Policy: Policy, SourceID: v22shadow.SourceID(r), ModelID: r.ModelID, FitBefore: e.Learned.Before, BaselineOver: baseline, MarketOver: r.Market, Blend: r.BlendWeight, LiveRate: live.Rate, LocationMinutes: location.Minutes, Context: c, Variants: variants, Distributions: preds, TrainingN: e.Learned.N}
	f.Rotation = forecastRotationEvidence(r.Rotation)
	f.Upgrade = upgrade
	f.Source = e.sourceDetails(r, completed)
	if !Valid(f) {
		return empty, fmt.Errorf("V3 capture rejected")
	}
	return f, nil
}

// MainScoreFloor is a ranking-score threshold, not a calibrated win probability.
const MainScoreFloor = 55.
const SelectionPolicy = "v3-score-threshold-v1"

// ModelScore matches the displayed Wraith Model Score. Missing or malformed
// variants cannot qualify by pretending the models agree.
func ModelScore(f Forecast) float64 {
	lo, hi := 1., 0.
	if !finite(f.Prob) || f.Prob < 0 || f.Prob > 1 {
		return math.NaN()
	}
	for _, name := range []string{"minutes", "context", "opportunity", "full"} {
		p, ok := f.Variants[name]
		if !ok || !finite(p) || p < 0 || p > 1 {
			return math.NaN()
		}
		lo = math.Min(lo, p)
		hi = math.Max(hi, p)
	}
	return clamp(100*(f.Prob-.5*(hi-lo)), 0, 100)
}

// Rank first qualifies independently, then separates overlapping same-player markets.
// Existing frozen records are never passed back through this classification.
func Rank(rows []Forecast) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := ModelScore(rows[i]), ModelScore(rows[j])
		if !finite(a) {
			a = -1
		}
		if !finite(b) {
			b = -1
		}
		if a != b {
			return a > b
		}
		return key(rows[i]) < key(rows[j])
	})
	for i := range rows {
		r := &rows[i]
		r.Selection = SelectionPolicy
		if r.Tier == "CHECK" {
			continue
		}
		r.Tier = "LEAN"
        if r.Next!=nil && r.Next.SelectionEvidence!=nil {e:=r.Next.SelectionEvidence;if e.MainBlocked||(e.Support>=100&&e.Dates>=7&&!e.Eligible){continue}}
		if score := ModelScore(*r); finite(score) && score+1e-9 >= MainScoreFloor {
			r.Tier = "PAPER"
		}
	}
 diversifyMain(rows)
}

func forecastRotationEvidence(r *rotation.Context) *rotation.Context {
 if r == nil { return nil }
 return &rotation.Context{Policy:r.Policy,Reason:r.Reason,OwnStatus:r.OwnStatus,
  TeamRotation:r.TeamRotation,PregameLineups:r.PregameLineups,ConfirmedOut:r.ConfirmedOut,
  RelevantOut:r.RelevantOut,BaselineMinutes:r.BaselineMinutes,AllocationMinutes:r.AllocationMinutes,
  UsedMinutes:r.UsedMinutes,TeamMinutes:r.TeamMinutes,TeamGames:r.TeamGames,MatchedGames:r.MatchedGames,
  Supported:r.Supported,AllocationApplied:r.AllocationApplied,RateScale:r.RateScale}
}
