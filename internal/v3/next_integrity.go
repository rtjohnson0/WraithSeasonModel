package v3

import (
	"math"
	"time"
)

func validNext(f Forecast) bool {
	n := f.Next
	if n == nil {
		return true
	}
	at, e := time.Parse(time.RFC3339Nano, n.AsOf)
	logged, el := time.Parse(time.RFC3339Nano, f.LoggedAt)
	tip, et := time.Parse(time.RFC3339Nano, f.Tip)
	if n.Policy != NextPolicy || e != nil || el != nil || et != nil || at.After(logged) || !at.Before(tip) || n.Calibration.Through >= f.Date || n.Calibration.Stat != f.Stat {
		return false
	}
	for _, x := range []float64{n.RawOver, n.PreviousOver, n.Calibration.Intercept, n.Calibration.Model, n.Calibration.Market, n.Calibration.Gain} {
		if !finite(x) {
			return false
		}
	}
	if n.Calibration.Active {
		c := n.Calibration
		if c.Source == HistoricalSource {
			if n.Production == nil || c.FittedThrough == "" || c.FittedThrough >= f.Date || len(c.SourceID) != 64 || c.N < 100 || c.Days < 3 || c.ValidationN < 100 || c.ValidationDays < 3 || c.Gain <= 0 {
				return false
			}
		} else if c.Source != "" && c.Source != TransferSource {
			return false
		} else if c.N < 200 || c.Days < 14 || c.ValidationN < 50 || c.ValidationDays < 4 || c.Gain <= 0 {
			return false
		}
	}
	if !validWorkloadShadow(f) || !validStarterWorkload(f) || !validTeamWorkload(f) || !validMinuteRisk(f) || !validLearnedMinutes(f) || !validLearnedTeam(f) || !validGameScript(f) || !validEnsemble(f) {
		return false
	}
	if e:=n.ResidualContext;e!=nil{
  if e.Policy!=ResidualContextPolicy||e.Through==""||e.Through>=f.Date||e.PlayerGames<0||e.UsagePairs<0||e.MinuteGames<0||!finite(e.PlayerFactor)||!finite(e.UsageFactor)||e.PlayerFactor<.9||e.PlayerFactor>1.1||e.UsageFactor<.9||e.UsageFactor>1.1||!finite(e.MinuteBias)||math.Abs(e.MinuteBias)>12||!finite(e.SuggestedMinutes)||e.SuggestedMinutes<0||e.SuggestedMinutes>48{return false}
 }
 if !validResidualMinuteBudget(n.Team){return false}
 if !validContextActivation(f) || !validProduction(f) || (n.Correlation != nil && !validCorrelation(*n.Correlation, f.Date)) {
		return false
	}
	if p := n.PointsOpportunity; p != nil {
		if p.Stat != "points" || p.Through == "" || p.Through >= f.Date || p.Games < 5 || !finite(p.ChanceRate) || !finite(p.Conversion) || !finite(p.ExpectedChances) || p.ChanceRate < 0 || p.Conversion < 0 || p.ExpectedChances < 0 {
			return false
		}
	}
	if n.Team.Available {
		sum := 0.
		seen := map[int]bool{}
		for _, p := range n.Team.Players {
			if p.PlayerID <= 0 || seen[p.PlayerID] || !finite(p.Minutes) || p.Minutes < 0 || p.Minutes > 48 {
				return false
			}
			seen[p.PlayerID] = true
			sum += p.Minutes
		}
		if len(seen) < 8 || math.Abs(sum-240) > 1e-7 || math.Abs(n.Team.Minutes-240) > 1e-7 {
			return false
		}
	}
	raw, err := forecastRaw(f, f.Distributions["full"])
	if err != nil || math.Abs(raw-n.RawOver) > 1e-8 {
		return false
	}
	for _, r := range n.Rates {
		if !finite(r.Before) || !finite(r.After) || !finite(r.RoleFactor) || !finite(r.BudgetFactor) || r.RoleFactor < .94-1e-8 || r.RoleFactor > 1.06+1e-8 || r.BudgetFactor < .92-1e-8 || r.BudgetFactor > 1.08+1e-8 || math.Abs(r.After-r.Before*r.RoleFactor*r.BudgetFactor) > 1e-8 {
			return false
		}
	}
	return true
}
