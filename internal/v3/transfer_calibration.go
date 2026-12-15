package v3

import (
	"fmt"
	"math"
	"path/filepath"
	"propsmodel/internal/bets"
	"propsmodel/internal/picklog"
	"propsmodel/internal/rotation"
	"propsmodel/internal/settlement"
	"sort"
	"strings"
	"time"
)

const TransferSource = "verified-rotation-v5-transfer-v1"

type transferRow struct {
	calObservation
	at, final time.Time
}
type CalibrationCheck struct {
	Stat            string  `json:"stat"`
	TrainingN       int     `json:"trainingN"`
	ValidationN     int     `json:"validationN"`
	ValidationDates int     `json:"validationDates"`
	BaselineLoss    float64 `json:"baselineLoss"`
	CandidateLoss   float64 `json:"candidateLoss"`
	BaselineBrier   float64 `json:"baselineBrier"`
	CandidateBrier  float64 `json:"candidateBrier"`
	BaselineHits    int     `json:"baselineHits"`
	CandidateHits   int     `json:"candidateHits"`
	Active          bool    `json:"active"`
}

func transferObservation(r picklog.Settled, date string, at time.Time, ix *settlement.Index) (transferRow, bool) {
	if r.Rotation == nil || r.Rotation.Policy != rotation.GuardedPolicy || !r.Verified() || !r.Entry.Verified() || r.Date >= date || (r.Result != "WIN" && r.Result != "LOSS") || !finite(r.ProbRaw) || r.ProbRaw <= 0 || r.ProbRaw >= 1 {
		return transferRow{}, false
	}
	captured, ec := time.Parse(time.RFC3339Nano, r.LoggedAt)
	final, ef := time.Parse(time.RFC3339Nano, r.SourceFetchedAt)
	tip, et := time.Parse(time.RFC3339Nano, r.Tip)
	quote, eq := time.Parse(time.RFC3339Nano, r.QuoteAt)
	updated, eu := time.Parse(time.RFC3339Nano, r.SourceUpdatedAt)
	if et != nil || eq != nil || eu != nil || !captured.Before(tip) || quote.After(captured) || updated.After(captured) || captured.Sub(quote) > 30*time.Minute || captured.Sub(updated) > 6*time.Hour {
		return transferRow{}, false
	}
	if ec != nil || ef != nil || !final.Before(at) || !captured.Before(final) {
		return transferRow{}, false
	}
	g := ix.Grade(r.Entry, 0)
	gf, eg := time.Parse(time.RFC3339Nano, g.SourceFetchedAt)
	if !g.Verified() || g.Actual != r.Actual || g.Result != r.Result || eg != nil || !gf.Before(at) {
		return transferRow{}, false
	}
	if gf.After(final) {
		final = gf
	}
	// Resolve the exact posted book, line, two prices and timestamps. A median
	// quote or another feed's copy is not a substitute for the frozen ticket.
	market := math.NaN()
	for _, q := range r.BookQuotes {
		book := strings.ToLower(r.Book)
		sgo := strings.HasPrefix(book, "sgo/")
		book = strings.TrimPrefix(book, "sgo/")
		if strings.ToLower(q.Book) != book || q.Line != r.Line || q.CapturedAt != r.QuoteAt || q.UpdatedAt != r.SourceUpdatedAt || q.OverOdds == 0 || q.UnderOdds == 0 {
			continue
		}
		if sgo != strings.EqualFold(q.Source, "SportsGameOdds") {
			continue
		}
		odds := q.OverOdds
		if r.Side == "UNDER" {
			odds = q.UnderOdds
		}
		if odds != r.Odds {
			continue
		}
		market = bets.MarketOver(q.OverOdds, q.UnderOdds)
		break
	}
	if !finite(market) || market <= 0 || market >= 1 {
		return transferRow{}, false
	}
	raw, posted := r.ProbRaw, r.Prob
	if r.Side == "UNDER" {
		raw = 1 - raw
		posted = 1 - posted
	} else if r.Side != "OVER" {
		return transferRow{}, false
	}
	// This transfer is only for the identical documented 50/50 linear policy.
	// Older four-decimal raw scores get a rounding tolerance, not a new blend.
	if math.Abs(posted-(.5*raw+.5*market)) > .00015 {
		return transferRow{}, false
	}
	y := 0.
	if r.Actual > r.Line {
		y = 1
	}
	return transferRow{calObservation{r.Date, fmt.Sprintf("%s/%d/%d/%s", r.Date, r.GameID, r.PlayerID, r.Stat), raw, market, .5, y}, captured, final}, true
}

// TransferCalibrations reuses verified frozen V2 raw/book questions as a labeled
// calibration prior, never as V3 wins. Every validation date is predicted using
// only earlier labels actually available before that date's first capture.
func TransferCalibrations(dir, date string, at time.Time, ix *settlement.Index) (map[string]PropCalibration, []CalibrationCheck, error) {
	rows, err := picklog.LoadSettled(filepath.Join(dir, "v2_guardedsettled.jsonl"))
	if err != nil {
		return nil, nil, err
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].LoggedAt < rows[j].LoggedAt })
	groups := map[string][]transferRow{}
	seen := map[string]bool{}
	for _, r := range rows {
		v, ok := transferObservation(r, date, at, ix)
		if !ok || seen[v.key] {
			continue
		}
		seen[v.key] = true
		groups[r.Stat] = append(groups[r.Stat], v)
	}
	out := map[string]PropCalibration{}
	checks := []CalibrationCheck{}
	stats := []string{}
	for s := range groups {
		stats = append(stats, s)
	}
	sort.Strings(stats)
	for _, stat := range stats {
		rs := groups[stat]
		sort.SliceStable(rs, func(i, j int) bool {
			if rs[i].date != rs[j].date {
				return rs[i].date < rs[j].date
			}
			return rs[i].key < rs[j].key
		})
		days := map[string]bool{}
		obs := []calObservation{}
		for _, r := range rs {
			days[r.date] = true
			obs = append(obs, r.calObservation)
		}
		identities := []struct {
			Key            string
			Raw, Market, Y float64
		}{}
		for _, r := range rs {
			identities = append(identities, struct {
				Key            string
				Raw, Market, Y float64
			}{r.key, r.raw, r.market, r.y})
		}
		c := PropCalibration{SourceID: idOf(identities), Source: TransferSource, Stat: stat, N: len(rs), Days: len(days), Through: rs[len(rs)-1].date, Reason: "Verified V2 transfer prior has not cleared chronological validation; inherited blend retained"}
		check := CalibrationCheck{Stat: stat, TrainingN: len(rs)}
		dates := []string{}
		for d := range days {
			dates = append(dates, d)
		}
		sort.Strings(dates)
		cutDate := dates[len(dates)*3/4]
		cut := 0
		for cut < len(rs) && rs[cut].date < cutDate {
			cut++
		}
		byDate := map[string][]transferRow{}
		for _, r := range rs[cut:] {
			byDate[r.date] = append(byDate[r.date], r)
		}
		evalDates := []string{}
		for d := range byDate {
			evalDates = append(evalDates, d)
		}
		sort.Strings(evalDates)
		positiveDates := 0
		for _, d := range evalDates {
			batch := byDate[d]
			first := batch[0].at
			for _, r := range batch {
				if r.at.Before(first) {
					first = r.at
				}
			}
			train := []calObservation{}
			td := map[string]bool{}
			for _, r := range rs {
				if r.date < d && r.final.Before(first) {
					train = append(train, r.calObservation)
					td[r.date] = true
				}
			}
			if len(train) < 80 || len(td) < 7 {
				continue
			}
			fit := calibrationFit(train)
			daily := 0.
			for _, r := range batch {
				base := clamp(.5*r.raw+.5*r.market, .01, .99)
				p := fit.probability(r.raw, r.market)
				loss := func(p float64) float64 { return -r.y*math.Log(p) - (1-r.y)*math.Log1p(-p) }
				bl, cl := loss(base), loss(p)
				check.BaselineLoss += bl
				check.CandidateLoss += cl
				daily += bl - cl
				check.BaselineBrier += (base - r.y) * (base - r.y)
				check.CandidateBrier += (p - r.y) * (p - r.y)
				if (base >= .5) == (r.y == 1) {
					check.BaselineHits++
				}
				if (p >= .5) == (r.y == 1) {
					check.CandidateHits++
				}
				check.ValidationN++
			}
			check.ValidationDates++
			if daily > 0 {
				positiveDates++
			}
		}
		if check.ValidationN > 0 {
			n := float64(check.ValidationN)
			check.BaselineLoss /= n
			check.CandidateLoss /= n
			check.BaselineBrier /= n
			check.CandidateBrier /= n
		}
		c.ValidationN = check.ValidationN
		c.ValidationDays = check.ValidationDates
		c.Gain = check.BaselineLoss - check.CandidateLoss
		c.Active = c.N >= 200 && c.Days >= 14 && c.ValidationN >= 50 && c.ValidationDays >= 4 && c.Gain > 0 && check.CandidateBrier < check.BaselineBrier && positiveDates*2 > c.ValidationDays
		if c.Active {
			fit := calibrationFit(obs)
			c.Intercept = fit.Intercept
			c.Model = fit.Model
			c.Market = fit.Market
			c.Reason = "Transferred V2 raw/book calibration improved later-date log loss and Brier; V3 record remains independent"
		}
		check.Active = c.Active
		out[stat] = c
		checks = append(checks, check)
	}
	return out, checks, nil
}
