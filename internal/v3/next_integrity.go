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
	if n.Calibration.Active && (n.Calibration.N < 200 || n.Calibration.Days < 14 || n.Calibration.ValidationN < 50 || n.Calibration.ValidationDays < 4 || n.Calibration.Gain <= 0) {
		return false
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
	raw, err := unblendedPrice(f.Distributions["full"], statOf(f), f.Line, f.GameID, f.PlayerID)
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
