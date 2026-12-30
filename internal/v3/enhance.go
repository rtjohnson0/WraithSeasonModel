package v3

import (
	"fmt"
	"math"
	"propsmodel/internal/bets"
	"propsmodel/internal/data"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/replay"
	"propsmodel/internal/v22shadow"
	"time"
)

func ratioFactor(a, b float64) float64 {
	if !finite(a) || !finite(b) || a < 0 || b <= 0 {
		return 1
	}
	return clamp(1+.25*(a/b-1), .94, 1.06)
}

// Enhance freezes a second, slate-wide stage before ranking/logging. It does not
// read outcomes, edit earlier records, or request another injury snapshot.
func (e *Engine) Enhance(rows []Forecast, records []replay.Record, at time.Time) ([]Forecast, error) {
	budgets := e.jointBudgets(rows, records)
	source := map[string]replay.Record{}
	for _, r := range records {
		source[v22shadow.SourceID(r)] = r
	}
	out := []Forecast{}
	missCache := map[[2]int]MissEnvironment{}
 scriptProfiles:=map[int]RotationProfile{}
 scriptProfileKnown:=map[int]bool{}

	// A slate has many players sharing the same historical evidence cohort.
	// Cache only historical aggregates, not the row's probability/odds decision.
	orderedHistory:=orderSelectionResults(e.SelectionResults)
    selectionCache := map[[5]string]selectionHistory{}
 directionalCache := map[[4]string]selectionHistory{}
 adaptiveByDate:=map[string]adaptiveIndex{}
	probabilityRejected := 0
	var firstProbabilityError error
	rejectProbability := func(f Forecast, stage string, err error) {
		probabilityRejected++
		if firstProbabilityError == nil {
			firstProbabilityError = fmt.Errorf("%s: player=%d game=%d stat=%s line=%g: %v", stage, f.PlayerID, f.GameID, f.Stat, f.Line, err)
		}
	}
rowLoop:
	for _, original := range rows {
		f := original
		r, ok := source[f.SourceID]
		if !ok || r.Date != f.Date || r.Stat != data.Stat(f.Stat) || r.Line != f.Line || r.Book != f.Book || r.ModelID != f.ModelID || r.Row.G.GameID != f.GameID || r.Row.G.PlayerID != f.PlayerID || r.Tip != f.Tip || r.QuoteAt != f.QuoteAt || r.UpdatedAt != f.SourceUpdatedAt {
			return nil, fmt.Errorf("joint-stage source identity missing or mismatched")
		}
		before := f.Distributions["full"]
		p := before
		b := budgets[[2]int{f.GameID, r.Row.G.TeamID}]
		if b.Team == 0 {
			b = TeamBudget{Team: r.Row.G.TeamID, Reason: "No complete projected rotation saved"}
		}
		var player *BudgetPlayer
		for i := range b.Players {
			if b.Players[i].PlayerID == f.PlayerID {
				player = &b.Players[i]
				break
			}
		}
		if b.Available && player != nil {
			if player.Minutes <= 0 {
				continue
			}
			p = p.WithTargetMinutes(player.Minutes)
		}
		roleHistory:=currentRoleHistory(e.Earlier[f.PlayerID],r.Row.G.TeamID,f.Date)
		role, matching := roleEvidence(roleHistory, f.Date, p.Minutes)
		cal := e.PropCal[f.Stat]
		cal.Stat = f.Stat
		if cal.Reason == "" {
			cal.Reason = "No graded forecasts from this revision; inherited blend retained"
		}
		n := &NextEvidence{Policy: NextPolicy, AsOf: at.UTC().Format(time.RFC3339Nano), Team: b, Role: role, Calibration: cal, Before: before, PreviousOver: f.Variants["full"], Rates: []RateEvidence{}, Styles: []opportunity.Metric{}, OpponentStyles: []opportunity.Metric{}, StyleNote: "Shot-style and defender tracking are descriptive context. They are not converted to an unfitted defense multiplier."}

		n.SimilarLineup=similarLineup(b,f.PlayerID,e.Earlier[f.PlayerID],e.LineupHistory,f.Date,at)
        if r.Rotation != nil {
			for _, signal := range r.Rotation.Opportunities {
				if signal.Stat == data.Points && signal.Available && signal.Games >= 5 && signal.Minutes > 0 && signal.Through < f.Date && finite(signal.Conversion) && signal.Conversion >= 0 {
					n.PointsOpportunity = &OpportunityEvidence{Stat: "points", Games: signal.Games, Available: true, ChanceRate: signal.Chances / signal.Minutes, Conversion: signal.Conversion, ExpectedChances: p.Minutes * signal.Chances / signal.Minutes, RateFactor: 1, Through: signal.Through, Reason: "Inherited V2 FGA + 0.44 FTA exposure; saved for production diagnostics without another rate adjustment"}
				}
			}
		}
		if e.Opportunity != nil {
			n.Styles = e.playerStyles(f.PlayerID, f.Date)
			if r.Rotation != nil {
				roster := r.Rotation.OpponentRotation
				if len(roster) == 0 {
					roster = r.Rotation.OpponentReplacements
				}
				n.OpponentStyles = weightedDefenderStyles(e.playerStyles, roster, f.Date)
			}
		}
		opponent := r.Row.G.HomeTeamID
		if opponent == r.Row.G.TeamID {
			opponent = r.Row.G.VisitorTeamID
		}
		n.SimilarOpponents=similarOpponentHistory(e.Earlier[f.PlayerID],f.PlayerID,r.Row.G.TeamID,f.Date,at,p.Minutes,similarOpponents(e.OpponentProfiles,opponent,r.Row.G.TeamID))
 missKey := [2]int{f.GameID, r.Row.G.TeamID}
		misses, covered := missCache[missKey]
		if !covered {
			misses = reboundEnvironment(e.Earlier, r.Row.G.TeamID, opponent, f.Date, budgets[[2]int{f.GameID, opponent}])
			missCache[missKey] = misses
		}
		n.ReboundEnvironment = misses
 n.ShotProfile=shotOpportunityProfile(e.Earlier[f.PlayerID],f.PlayerID,r.Row.G.TeamID,f.Date,at,p.Minutes)
		baseM, baseFga, base3, baseN := earlierProfile(roleHistory, f.Date)
		matchedM, matchedFga, matched3, matchedN := earlierProfile(matching, f.Date)
		for k, s := range data.Stats {
			rf, bf := 1., 1.
			reason := "Inherited per-minute production retained"
			if role.Changed && matchedN >= 5 && baseN >= 5 {
				if s == data.Points {
					rf = ratioFactor(matchedFga/matchedM, baseFga/baseM)
				}
				if s == data.Threes {
					rf = ratioFactor(matched3/matchedM, base3/baseM)
				}
				if (s == data.Assists || s == data.Rebounds) && e.Opportunity != nil && f.Upgrade != nil {
					ch, min := 0., 0.
					for _, v := range e.Opportunity.CountHistory(f.PlayerID, s, f.Date) {
						if math.Abs(v.Minutes-p.Minutes) <= 4 {
							ch += v.Chances
							min += v.Minutes
						}
					}
					for _, v := range f.Upgrade.Opportunities {
						if v.Stat == string(s) && v.Available && min >= 150 {
							rf = ratioFactor(ch/min, v.ChanceRate)
						}
					}
				}
				reason = "Comparable-workload opportunity rate, shrunk 75% toward the inherited rate"
			}
			if b.Available && player != nil && baseN >= 5 && baseM > 0 {
				if s == data.Points && b.FGACoverage >= .95 && baseFga > 0 && player.FgaKnown && finite(player.RoleFGA) && player.RoleFGA > 0 {
					rf = player.RoleFGA
					bf = clamp(player.FGA/(player.Minutes*baseFga/baseM*rf), .92, 1.08)
				}
				if s == data.Threes && b.ThreeCoverage >= .95 && base3 > 0 && player.ThreesKnown && finite(player.RoleThree) && player.RoleThree > 0 {
					rf = player.RoleThree
					bf = clamp(player.ThreeAttempts/(player.Minutes*base3/baseM*rf), .92, 1.08)
				}
			}
			if s == data.Rebounds && n.ReboundEnvironment.Available {
				bf = n.ReboundEnvironment.Factor
				reason = n.ReboundEnvironment.Reason
			}
			old := p.Rate[k]
			p.Rate[k] *= rf * bf
			applied := math.Abs(p.Rate[k]-old) > 1e-10
			if applied && math.Abs(bf-1) > 1e-8 && (s == data.Points || s == data.Threes) {
				reason += "; joint covered shot-budget normalization"
			}
			n.Rates = append(n.Rates, RateEvidence{string(s), old, p.Rate[k], rf, bf, applied, reason})
		}

		p,n.HeadToHead=applyHeadToHead(p,e.Earlier[f.PlayerID],f.PlayerID,r.Row.G.TeamID,opponent,f.Date,at,e.HeadToHead)
        if validCorrelation(e.Correlation, f.Date) {
			c := e.Correlation
			n.Correlation = &c
		}
		if e.Production != nil && e.Fresh != nil && e.m != nil {
			// The earlier V3 and refreshed V3 use the same line, market,
			// rotation and correlation. Capture the prior probability before
			// changing either the rate model or the calibration.
			f.Next = n
			prior, err := forecastPrice(f, p)
			if err != nil || !finite(prior) {
				rejectProbability(f, "pre-repair probability invalid", err)
				continue rowLoop
			}
			p, n.Production = e.productionRepair(f, p, e.m.Predict(r.Row.Features()), e.Fresh.Predict(r.Row.Features()))
			if n.Production != nil {
				n.Production.BeforeRepair = &RepairComparison{Over: prior, Calibration: n.Calibration}
			}
			if c, ok := historicalChoice(e.Production, f.Stat, f.Date); ok && (!n.Calibration.Active || n.Calibration.Source == TransferSource) {
				n.Calibration = c
			}
		}
		f.Next = n
		prepareVolatility(f,p,e.Earlier[f.PlayerID],r.Row.G.TeamID,at)
        prepareContextScript(f,p,e.GameScripts,at)
        n.ResidualContext=e.ResidualFit.evidence(f,p)
        p=applyContext(f,p,e.ContextGates)
        f.Distributions = copyPredictions(original.Distributions)
		f.Distributions["full"] = p
		f.Variants = map[string]float64{}
		n.RawOver, _ = forecastRaw(f, p)
		for name, pred := range f.Distributions {
			v, err := forecastPrice(f, pred)
			if err != nil || !finite(v) {
				rejectProbability(f, "joint-stage probability invalid ("+name+")", err)
				continue rowLoop
			}
			f.Variants[name] = v
		}
		f.Side = "OVER"
		f.Prob = f.Variants["full"]
		f.Odds = r.OverOdds
		if f.Prob < .5 {
			f.Side = "UNDER"
			f.Prob = 1 - f.Prob
			f.Odds = r.UnderOdds
		}
		f.ProbRaw = f.Prob
		f.ProjMean = statMean(p, data.Stat(f.Stat))
		f.ProjMin = p.Minutes
		f.Edge = f.Prob - bets.Implied(f.Odds)
		f.Tier = "LEAN"
		if (f.Variants["minutes"]-.5)*(f.Variants["full"]-.5) < 0 {
			f.Tier = "CHECK"
		}
		f.LoggedAt = at.UTC().Format(time.RFC3339Nano)
		f.Why = "V3 joint rotation, role-aware opportunities and independent calibration test; 0 units"
		// Copy display/training context before changing it: earlier frozen values
		// and other card variants must not share mutable pointers.
		if original.Upgrade != nil {
			u := *original.Upgrade
			u.Opportunities = append([]OpportunityEvidence(nil), u.Opportunities...)
			for k := range u.LineupBaseRate {
				if before.Rate[k] > 0 {
					u.LineupBaseRate[k] *= p.Rate[k] / before.Rate[k]
				}
			}
			for i := range u.Opportunities {
				a := &u.Opportunities[i]
				k := data.StatIndex(data.Stat(a.Stat))
				scale := 1.
				if before.Rate[k] > 0 {
					scale = p.Rate[k] / before.Rate[k]
				}
				a.ChanceRate *= scale
				a.ExpectedChances = p.Minutes * a.ChanceRate
			}
			f.Upgrade = &u
		}
		// Evaluate a separate workload challenger without changing production
		// distributions, probabilities, tiers or the 240-minute team budget.
		
 n.WorkloadShadow = buildWorkloadShadow(f, e.Earlier[f.PlayerID], r.Row.G.TeamID, at)
		n.StarterWorkload = buildStarterWorkload(f, e.Earlier[f.PlayerID], r.Row.G.TeamID, r.Rotation, at)
		n.OpportunityDistribution=opportunityDistribution(f)
 n.MinuteRisk = e.MinuteRisk.Forecast(f)
 n.GameScript = e.GameScripts.Forecast(f)
 if n.GameScript!=nil {team:=r.Row.G.TeamID;if !scriptProfileKnown[team]{profile,_:=teamScriptProfile(e.Earlier,team,f.Date,at);scriptProfiles[team]=profile;scriptProfileKnown[team]=true};n.UnifiedScript=unifiedScript(f,scriptProfiles[team])}
 n.Ensemble = e.Ensemble[f.Stat].Forecast(f)
 n.LearnedMinutes = learnedMinutesShadow(f,e.LearnedMinutes)
		selectionKey := [5]string{f.Date, fmt.Sprint(minutesRevision(f)), f.Stat, f.Side, fmt.Sprint(reliabilityBand(f.Prob))}
		history, cached := selectionCache[selectionKey]
		if !cached {
			history = collectOrderedHistory(f, orderedHistory, at,true)
			selectionCache[selectionKey] = history
		}
		n.SelectionEvidence = selectionEvidenceFromHistory(f, history)
 directionalKey:=[4]string{f.Date,fmt.Sprint(minutesRevision(f)),f.Stat,f.Side}
 directional,known:=directionalCache[directionalKey]
 if !known {directional=collectOrderedHistory(f,orderedHistory,at,false);directionalCache[directionalKey]=directional}
 applyMainGuard(f,n.SelectionEvidence,directional)
 if n.SelectionEvidence!=nil {idx,ok:=adaptiveByDate[f.Date];if !ok{idx=fitAdaptiveSelection(e.SelectionResults,f.Date,at);adaptiveByDate[f.Date]=idx};n.SelectionEvidence.Adaptive=idx.evidence(f)}
 guardUnverifiedWorkload(f,before.Minutes,e.Earlier[f.PlayerID],r.Row.G.TeamID,b.Reason=="Structural rotation could not reconcile independent workload bounds")
		if !Valid(f) {
			continue
		}
		out = append(out, f)
	}
	fmt.Printf("V3 selection history: %d cohorts reused across %d input forecasts\n", len(selectionCache), len(rows))
	if probabilityRejected > 0 {
		fmt.Printf("V3 joint probability exclusions: %d; first: %v\n", probabilityRejected, firstProbabilityError)
		if len(out) == 0 {
			return nil, fmt.Errorf("V3 joint stage produced no valid rows after %d probability exclusions: %w", probabilityRejected, firstProbabilityError)
		}
	}
	attachTeamWorkload(out)
 attachLearnedTeam(out)
	return out, nil
}
