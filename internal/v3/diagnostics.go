package v3

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/gameboard"
	"propsmodel/internal/gamepace"
	"propsmodel/internal/opportunity"
	"sort"
	"time"
)

const DiagnosticsFile = "v3_diagnostics.json"

type LossReview struct {
	Key                                                       string `json:"key"`
	Date                                                      string `json:"date"`
	Player                                                    string `json:"player"`
	Stat                                                      string `json:"stat"`
	Side                                                      string `json:"side"`
	Revision                                                  string `json:"revision"`
	Result                                                    string `json:"result"`
	Line, Projection, Actual, ProjectedMinutes, ActualMinutes float64
	MinutesDelta                                              float64  `json:"minutesDelta"`
	VolumeDelta                                               float64  `json:"volumeDelta"`
	ConversionDelta                                           float64  `json:"conversionDelta"`
	RateDelta                                                 float64  `json:"rateDelta"`
	TrackingComponents                                        int      `json:"trackingComponents"`
	Cause                                                     string   `json:"cause"`
	Flags                                                     []string `json:"flags"`
}
type DiagnosticGroup struct {
	Name            string  `json:"name"`
	N               int     `json:"n"`
	Wins            int     `json:"wins"`
	Losses          int     `json:"losses"`
	MinutesBias     float64 `json:"minutesBias"`
	StatBias        float64 `json:"statBias"`
	VolumeN         int     `json:"volumeN"`
	VolumeDelta     float64 `json:"volumeDelta"`
	ConversionDelta float64 `json:"conversionDelta"`
}
type GameReview struct {
	Game            int      `json:"game"`
	Date            string   `json:"date"`
	Market          string   `json:"market"`
	Revision        string   `json:"revision"`
	Reasons         []string `json:"reasons"`
	ScoreError      float64  `json:"scoreError"`
	PaceDelta       *float64 `json:"paceDelta,omitempty"`
	EfficiencyDelta *float64 `json:"efficiencyDelta,omitempty"`
	OtherDelta      *float64 `json:"otherDelta,omitempty"`
}
type Diagnostics struct {
	Revision  string            `json:"revision"`
	Date      string            `json:"date"`
	AsOf      string            `json:"asOf"`
	Decisions int               `json:"decisions"`
	Excluded  int               `json:"excluded"`
	Reviews   []LossReview      `json:"reviews"`
	Groups    []DiagnosticGroup `json:"groups"`
	Games     []GameReview      `json:"games"`
	Note      string            `json:"note"`
}

func reviewLoss(f Forecast, g data.PlayerGame, ix *opportunity.Index, result string) LossReview {
	revision := "v3-initial"
	if f.Upgrade != nil {
		revision = f.Upgrade.Revision
	}
	if f.Next != nil {
		revision = f.Next.Policy
		if f.Next.Production != nil {
			revision = f.Next.Production.Revision
		}
	}
	p := f.Distributions["full"]
	out := LossReview{Key: key(f), Date: f.Date, Player: f.Player, Stat: f.Stat, Side: f.Side, Revision: revision, Result: result, Line: f.Line, Projection: f.ProjMean, Actual: g.Value(data.Stat(f.Stat)), ProjectedMinutes: f.ProjMin, ActualMinutes: g.Minutes, Flags: []string{}}
	rate := 0.
	for _, s := range parts(data.Stat(f.Stat)) {
		rate += p.Rate[data.StatIndex(s)]
	}
	out.MinutesDelta = (g.Minutes - f.ProjMin) * rate
	for _, s := range parts(data.Stat(f.Stat)) {
		k := data.StatIndex(s)
		known := false
		evidence := []OpportunityEvidence{}
		if f.Upgrade != nil {
			evidence = append(evidence, f.Upgrade.Opportunities...)
		}
		if f.Next != nil && f.Next.PointsOpportunity != nil {
			evidence = append(evidence, *f.Next.PointsOpportunity)
		}
		if len(evidence) > 0 {
			for _, e := range evidence {
				if e.Stat != string(s) || !e.Available {
					continue
				}
				volume, _, _, ok := ix.OutcomeVolume(g, s)
				if ok {
					out.TrackingComponents++
					out.VolumeDelta += (volume - g.Minutes*e.ChanceRate) * e.Conversion
					out.ConversionDelta += g.Value(s) - volume*e.Conversion
					out.RateDelta += g.Minutes * (e.ChanceRate*e.Conversion - p.Rate[k])
					known = true
				}
				break
			}
		}
		if !known {
			out.RateDelta += g.Value(s) - g.Minutes*p.Rate[k]
		}
	}
	out.Cause = "distribution_or_line"
	badDirection := -1.
	if f.Side == "UNDER" {
		badDirection = 1
	}
	best := 0.
	for _, x := range []struct {
		name  string
		value float64
	}{{"rate_or_unmeasured_conversion", out.RateDelta}, {"minutes", out.MinutesDelta}, {"opportunity_volume", out.VolumeDelta}, {"conversion", out.ConversionDelta}} {
		if x.value*badDirection > best+1e-8 {
			best = x.value * badDirection
			out.Cause = x.name
		}
	}
	if (f.Side == "OVER" && f.ProjMean < f.Line) || (f.Side == "UNDER" && f.ProjMean > f.Line) {
		out.Flags = append(out.Flags, "mean_on_opposite_side_of_line")
	}
	if math.Abs(out.Actual-f.Line) <= 1 {
		out.Flags = append(out.Flags, "close_to_line")
	}
	if g.Minutes < f.ProjMin-3 && math.Abs(g.FinalHomeScore-g.FinalAwayScore) >= 15 {
		out.Flags = append(out.Flags, "reduced_minutes_in_lopsided_final")
	}
	if out.TrackingComponents < len(parts(data.Stat(f.Stat))) {
		out.Flags = append(out.Flags, "some_opportunity_inputs_unavailable")
	}
	return out
}
func BuildDiagnostics(dir, date string, at time.Time) (Diagnostics, error) {
	out := Diagnostics{Revision: Revision, Date: date, AsOf: at.UTC().Format(time.RFC3339Nano), Reviews: []LossReview{}, Groups: []DiagnosticGroup{}, Games: []GameReview{}, Note: "Error contributions describe verified outcomes; they do not establish causal injury, foul or matchup effects. Missing tracking stays unknown. Groups include wins and losses; compare samples and dates before changing a model."}
	finals, e := Read[Result](filepath.Join(dir, SettledFile))
	if e != nil {
		return out, e
	}

	joint, e := Read[Result](filepath.Join(dir, JointSettledFile))
	if e != nil {
		return out, e
	}
	finals = append(finals, joint...)
	production, e := Read[Result](filepath.Join(dir, ProductionSettledFile))
	if e != nil {
		return out, e
	}
	finals = append(finals, production...)
	rows := []data.PlayerGame{}
	files, _ := filepath.Glob(filepath.Join(dir, "stats_*.jsonl"))
	if len(files) > 0 {
		rows, e = data.LoadStatsResearchDir(dir)
		if e != nil {
			return out, e
		}
	}
	observed := []data.PlayerGame{}
	boxes := map[[2]int]data.PlayerGame{}
	for _, g := range rows {
		stamp, err := time.Parse(time.RFC3339Nano, g.SourceFetchedAt)
		if err == nil && !stamp.After(at) && g.Date <= date && g.SourceFinal && g.AnalyticsReady && g.BoxScoreComplete {
			observed = append(observed, g)
			boxes[[2]int{g.GameID, g.PlayerID}] = g
		}
	}
	ix, e := opportunity.LoadAt(dir, observed, at)
	if e != nil {
		return out, e
	}
	ix.AsOf = at
	groups := map[string]*DiagnosticGroup{}
	seen := map[string]bool{}
	for _, r := range finals {
		f := r.Forecast
		k := key(f)
		if seen[k] {
			continue
		}
		seen[k] = true
		stamp, er := time.Parse(time.RFC3339Nano, r.Grade.SourceFetchedAt)
		g, ok := boxes[[2]int{f.GameID, f.PlayerID}]
		if !Valid(f) || !r.Grade.Verified() || (r.Grade.Result != "WIN" && r.Grade.Result != "LOSS") || er != nil || stamp.After(at) || !ok || g.Date != f.Date || g.Value(data.Stat(f.Stat)) != r.Grade.Actual || r.Grade.Entry.LoggedAt != f.LoggedAt || r.Grade.Entry.PlayerID != f.PlayerID || r.Grade.Entry.GameID != f.GameID || r.Grade.Entry.Date != f.Date || r.Grade.Entry.Stat != f.Stat || r.Grade.Entry.Line != f.Line || r.Grade.Entry.Side != f.Side || r.ActualMinutes == nil || math.Abs(*r.ActualMinutes-g.Minutes) > 1e-8 {
			out.Excluded++
			continue
		}
		win := g.Value(data.Stat(f.Stat)) > f.Line
		if f.Side == "UNDER" {
			win = g.Value(data.Stat(f.Stat)) < f.Line
		}
		if win != (r.Grade.Result == "WIN") {
			out.Excluded++
			continue
		}
		review := reviewLoss(f, g, ix, r.Grade.Result)
		out.Decisions++
		if r.Grade.Result == "LOSS" {
			out.Reviews = append(out.Reviews, review)
		}
		roleName := f.Context.Role
		if roleName == "" {
			roleName = "unknown"
		}
		names := []string{"stat/" + f.Stat, "side/" + f.Side, "revision/" + review.Revision, "role/" + roleName}
		bucket := "32+"
		if f.ProjMin < 26 {
			bucket = "under26"
		} else if f.ProjMin < 32 {
			bucket = "26to32"
		}
		names = append(names, "workload/"+bucket)
		if len(f.Context.Features) > 23 {
			if f.Context.Features[2] > 0 {
				names = append(names, "lineup/teammate_missing")
			}
			if f.Context.Features[3] > 0 {
				names = append(names, "lineup/opponent_missing")
			}
		}
		for _, name := range names {
			v := groups[name]
			if v == nil {
				v = &DiagnosticGroup{Name: name}
				groups[name] = v
			}
			v.N++
			if win {
				v.Wins++
			} else {
				v.Losses++
			}
			v.MinutesBias += g.Minutes - f.ProjMin
			v.StatBias += review.Actual - f.ProjMean
			if review.TrackingComponents > 0 {
				v.VolumeN++
				v.VolumeDelta += review.VolumeDelta
				v.ConversionDelta += review.ConversionDelta
			}
		}
	}
	keys := []string{}
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := *groups[k]
		v.MinutesBias /= float64(v.N)
		v.StatBias /= float64(v.N)
		if v.VolumeN > 0 {
			v.VolumeDelta /= float64(v.VolumeN)
			v.ConversionDelta /= float64(v.VolumeN)
		}
		out.Groups = append(out.Groups, v)
	}
	gameRows, e := gameboard.LoadPolicyResults(dir, GamePolicy)
	if e != nil {
		return out, e
	}
	actualGames, _ := gamepace.Build(observed)
	actuals := map[int]gamepace.Game{}
	for _, g := range actualGames {
		actuals[g.ID] = g
	}
	for _, r := range gameRows {
		if r.Result != "LOSS" || !verifiedGameResult(r, at) {
			continue
		}
		review := GameReview{Game: r.GameID, Date: r.Date, Market: r.Market, Revision: "v3-initial", Reasons: gameLossReasons(r)}
		if f := r.ForecastModel; f != nil {
			review.Revision = f.Revision
			review.ScoreError = float64(r.HomeScore-r.AwayScore) - f.Margin
			if r.Market == "total" {
				review.ScoreError = float64(r.HomeScore+r.AwayScore) - f.Total
				if a, ok := actuals[r.GameID]; ok && f.Pace > 0 {
					pace := (a.Pace - f.Pace) * (f.HomeEfficiency + f.AwayEfficiency)
					eff := a.Pace * (a.HomeEff + a.AwayEff - f.HomeEfficiency - f.AwayEfficiency)
					other := review.ScoreError - pace - eff
					review.PaceDelta = &pace
					review.EfficiencyDelta = &eff
					review.OtherDelta = &other
				}
			}
		}
		out.Games = append(out.Games, review)
	}
	return out, nil
}
func WriteDiagnostics(dir, date string, at time.Time) error {
	r, e := BuildDiagnostics(dir, date, at)
	if e != nil {
		return e
	}
	b, e := json.MarshalIndent(r, "", "  ")
	if e != nil {
		return e
	}
	path := filepath.Join(dir, DiagnosticsFile)
	if e = os.WriteFile(path+".tmp", b, 0644); e != nil {
		return e
	}
	return os.Rename(path+".tmp", path)
}
func verifiedGameResult(r gameboard.Result, at time.Time) bool {
	stamp, e := time.Parse(time.RFC3339Nano, r.SourceAt)
	tip, et := time.Parse(time.RFC3339Nano, r.Tip)
	if e != nil || et != nil || stamp.Before(tip) || stamp.After(at) || !gameboard.ValidDecision(r.Decision) || r.HomeScore <= 0 || r.AwayScore <= 0 {
		return false
	}
	value := float64(r.HomeScore - r.AwayScore)
	if r.Market == "total" {
		value = float64(r.HomeScore+r.AwayScore) - r.Line
		if r.Side == "Under" {
			value = -value
		}
	} else {
		if r.Market == "spread" {
			value += r.Line
		}
		if r.Side == r.Away {
			value = -value
		}
	}
	want := "PUSH"
	if value > 0 {
		want = "WIN"
	} else if value < 0 {
		want = "LOSS"
	}
	return want == r.Result
}

func ReadDiagnostics(dir string) (*Diagnostics, error) {
	b, e := os.ReadFile(filepath.Join(dir, DiagnosticsFile))
	if e != nil {
		return nil, e
	}
	var d Diagnostics
	e = json.Unmarshal(b, &d)
	if e != nil {
		return nil, e
	}
	stamp, se := time.Parse(time.RFC3339Nano, d.AsOf)
	if d.Revision != Revision || se != nil || stamp.After(time.Now().UTC()) {
		return nil, fmt.Errorf("invalid diagnostics provenance")
	}
	return &d, nil
}
