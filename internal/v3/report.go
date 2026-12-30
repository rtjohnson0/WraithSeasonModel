package v3

import (
	"fmt"
	"math"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/gameboard"
	"propsmodel/internal/picklog"
	"sort"
	"time"
)

type Score struct {
	Name            string  `json:"name"`
	N               int     `json:"n"`
	Days            int     `json:"days"`
	Wins            int     `json:"wins"`
	Losses          int     `json:"losses"`
	Brier           float64 `json:"brier"`
	LogLoss         float64 `json:"logLoss"`
	BaselineLogLoss float64 `json:"baselineLogLoss"`
	Pending         int     `json:"pending"`
	Pushes          int     `json:"pushes"`
	days            map[string]bool
}
type PublicPick struct {
	ShortlistRank int `json:"shortlistRank,omitempty"`
	ShortlistPolicy string `json:"shortlistPolicy,omitempty"`
	ActualMinutes    *float64           `json:"actualMinutes,omitempty"`
	MarketOver       float64            `json:"marketOver"`
	Blend            float64            `json:"blend"`
	Next             *NextEvidence      `json:"next,omitempty"`
	Selection        string             `json:"selectionPolicy,omitempty"`
	Revision         string             `json:"revision,omitempty"`
	Upgrade          *Upgrade           `json:"upgrade,omitempty"`
	Analysis         *CardAnalysis      `json:"analysis,omitempty"`
	Entry            picklog.Entry      `json:"entry"`
	Result           string             `json:"result"`
	Actual           *float64           `json:"actual,omitempty"`
	Reason           string             `json:"reason,omitempty"`
	Variants         map[string]float64 `json:"variants"`
	MatchupGames     int                `json:"matchupGames"`
	OpportunityGames [data.NStats]int   `json:"opportunityGames"`
	TrainingN        int                `json:"trainingN"`
}
type Report struct {
 CaptureHealth *CaptureHealth `json:"captureHealth,omitempty"`
 LiveProps *[]PublicPick `json:"liveProps,omitempty"`
 LiveCombos *[]PublicPick `json:"liveCombos,omitempty"`
 SavedProps []PublicPick `json:"savedProps,omitempty"`
 SavedCombos []PublicPick `json:"savedCombos,omitempty"`
 LiveAt string `json:"liveAt,omitempty"`
 EnsembleScores []EnsembleScore `json:"ensembleScores,omitempty"`
 GameScriptComparison *WorkloadComparison `json:"gameScriptComparison,omitempty"`
 GameScriptControl *WorkloadComparison `json:"gameScriptControl,omitempty"`
 LearnedTeamComparison *WorkloadComparison `json:"learnedTeamComparison,omitempty"`
 LearnedMinutesComparison *WorkloadComparison `json:"learnedMinutesComparison,omitempty"`
	MinuteRiskScores []MinuteRiskScore `json:"minuteRiskScores,omitempty"`
	TeamWorkloadComparison *WorkloadComparison `json:"teamWorkloadComparison,omitempty"`
	MinutesAudit []MinutesAuditGroup `json:"minutesAudit,omitempty"`
	StarterComparison *WorkloadComparison `json:"starterComparison,omitempty"`
	MarketBenchmark []MarketBenchmark `json:"marketBenchmark,omitempty"`
	WorkloadComparison *WorkloadComparison `json:"workloadComparison,omitempty"`
	ForwardRepairs []RepairScore `json:"forwardRepairs,omitempty"`
	Revision    string              `json:"revision"`
	Archive     *Report             `json:"archive,omitempty"`
	Diagnostics *Diagnostics        `json:"diagnostics,omitempty"`
	Policy      string              `json:"policy"`
	Date        string              `json:"date"`
	GeneratedAt string              `json:"generatedAt"`
	Props       []PublicPick        `json:"props"`
	Combos      []PublicPick        `json:"combos"`
	Scores      []Score             `json:"scores"`
	Ablations   []Score             `json:"ablations"`
	Games       []gameboard.Result  `json:"games"`
	GameBoard   *gameboard.Snapshot `json:"gameBoard,omitempty"`
	Losses      map[string]int      `json:"losses"`
}

func addScore(s *Score, f Forecast, g picklog.Settled, p, base float64) {
	if s.days == nil {
		s.days = map[string]bool{}
	}
	if !g.Verified() || (g.Result != "WIN" && g.Result != "LOSS") {
		if g.Result == "PUSH" && g.Verified() {
			s.Pushes++
		} else {
			s.Pending++
		}
		return
	}
	s.N++
	s.days[f.Date] = true
	s.Days = len(s.days)
	y := 0.
	if g.Actual > f.Line {
		y = 1
	}
	if (p >= .5 && y == 1) || (p < .5 && y == 0) {
		s.Wins++
	} else {
		s.Losses++
	}
	p = clamp(p, .001, .999)
	base = clamp(base, .001, .999)
	s.Brier += (p - y) * (p - y)
	s.LogLoss += -y*math.Log(p) - (1-y)*math.Log1p(-p)
	s.BaselineLogLoss += -y*math.Log(base) - (1-y)*math.Log1p(-base)
}
func ReportFor(dir, date string) (Report, error) {
	old, e := reportRevision(dir, date, LogFile, SettledFile)
	if e != nil {
		return old, e
	}
	old.Revision = "earlier-v3"
	for _, cohort := range []struct{ log, settled, revision string }{{JointLogFile, JointSettledFile, NextPolicy}, {ProductionLogFile, ProductionSettledFile, ProductionRevision}} {
		rows, err := Read[Forecast](filepath.Join(dir, cohort.log))
		if err != nil {
			return old, err
		}
		if len(rows) == 0 {
			continue
		}
		next, err := reportFromRows(dir, date, rows, cohort.settled)
		if err != nil {
			return old, err
		}
		next.Revision = cohort.revision
		archive := old
		next.Archive = &archive
		old = next
	}
	if p,c,sp,sc,at,ok:=livePublicRowsWithSaved(dir,date,time.Now().UTC());ok{old.LiveProps=&p;old.LiveCombos=&c;old.SavedProps=sp;old.SavedCombos=sc;old.LiveAt=at}
 old.CaptureHealth=captureHealth(dir,date,time.Now().UTC())
 return old, nil
}
func reportRevision(dir, date, logName, settledName string) (Report, error) {
	rows, e := Read[Forecast](filepath.Join(dir, logName))
	if e != nil {
		return Report{}, e
	}
	return reportFromRows(dir, date, rows, settledName)
}

func reportFromRows(dir, date string, rows []Forecast, settledName string) (Report, error) {
	out := Report{Policy: Policy, Date: date, GeneratedAt: time.Now().UTC().Format(time.RFC3339Nano), Props: []PublicPick{}, Combos: []PublicPick{}, Losses: map[string]int{}}
	settled, e := Read[Result](filepath.Join(dir, settledName))
	if e != nil {
		return out, e
	}
	grades := map[string]picklog.Settled{}
	actualMinutes := map[string]*float64{}
	for _, r := range settled {
		grades[key(r.Forecast)] = r.Grade
		actualMinutes[key(r.Forecast)] = r.ActualMinutes
	}
	recovered := recoverSources(dir, rows)
	scores, abl := map[string]*Score{}, map[string]*Score{}
	pairs := map[string]*RepairScore{}
	seen := map[string]bool{}
	// Keep valid duplicates until each shadow has chosen its own earliest
	// available observation. The public board deduplicates separately.
	validRows := make([]Forecast,0,len(rows))
	for _, f := range rows {
		if !Valid(f) { continue }
		validRows = append(validRows,f)
		if seen[key(f)] {
			continue
		}
		seen[key(f)] = true
		g, ok := grades[key(f)]
		if !ok {
			g = picklog.Settled{Entry: f.Entry, Result: "PENDING"}
		}
		if g.Entry.LoggedAt != f.LoggedAt || g.Entry.Line != f.Line || g.Entry.Side != f.Side {
			g = picklog.Settled{Entry: f.Entry, Result: "REVIEW", SettlementReason: "Forecast/grade identity mismatch"}
		}
		display := f
		if display.Source == nil {
			display.Source = recovered[f.SourceID]
		}
		p := PublicPick{ShortlistRank: f.ShortlistRank, ShortlistPolicy: f.ShortlistPolicy, MarketOver: f.MarketOver, Blend: f.Blend, Next: f.Next, Selection: f.Selection, Upgrade: f.Upgrade, Revision: "v3-initial", Analysis: AnalysisFor(display), Entry: f.Entry, Result: g.Result, Reason: g.SettlementReason, Variants: f.Variants, MatchupGames: f.Context.MatchupGames, TrainingN: f.TrainingN}
		if f.Upgrade != nil {
			p.Revision = f.Upgrade.Revision
		}
		if f.Next != nil {
			p.Revision = f.Next.Policy
			if f.Next.Production != nil {
				p.Revision = f.Next.Production.Revision
			}
		}
		for k, c := range f.Context.Counts {
			p.OpportunityGames[k] = c.Games
		}
		if g.Verified() {
			a := g.Actual
			p.Actual = &a
			if m := actualMinutes[key(f)]; m != nil && finite(*m) && *m >= 0 {
				p.ActualMinutes = m
			}
		}
		category := "props"
		if data.Stat(f.Stat).IsCombo() {
			category = "combos"
			out.Combos = append(out.Combos, p)
		} else {
			out.Props = append(out.Props, p)
		}
		// Only contemporaneously saved comparisons count. Older records
		// without the before-repair probability are not reconstructed.
		if f.Date <= date {
			addRepairScores(pairs, f, g, category)
		}
		selection := f.Selection
		if selection == "" {
			selection = "v3-capped-v1"
		}
		names := []string{category + "/selection/" + selection, category + "/revision/" + p.Revision, category, category + "/" + f.Stat, category + "/" + f.Side, category + "/" + f.Tier, category + "/day/" + f.Date}
		if f.ShortlistRank > 0 {
			names = append(names, category+"/first-shortlist", category+"/first-shortlist/day/"+f.Date)
		}
		bin := "50-55"
		if f.Prob >= .7 {
			bin = "70+"
		} else if f.Prob >= .65 {
			bin = "65-70"
		} else if f.Prob >= .6 {
			bin = "60-65"
		} else if f.Prob >= .55 {
			bin = "55-60"
		}
		names = append(names, category+"/confidence/"+bin)
		age := data.DayNumber(date) - data.DayNumber(f.Date)
		for _, window := range []struct {
			n     int
			label string
		}{{7, "7d"}, {14, "14d"}, {30, "30d"}} {
			if age >= 0 && age < window.n {
				names = append(names, category+"/"+window.label)
			}
		}
		for _, name := range names {
			if scores[name] == nil {
				scores[name] = &Score{Name: name}
			}
			addScore(scores[name], f, g, f.Variants["full"], f.BaselineOver)
		}
		if u := f.Upgrade; u != nil {
			n := category + "/previous_v3"
			if abl[n] == nil {
				abl[n] = &Score{Name: n}
			}
			addScore(abl[n], f, g, u.LegacyOver, f.BaselineOver)
		}
		for variant, p := range f.Variants {
			name := category + "/" + variant
			if abl[name] == nil {
				abl[name] = &Score{Name: name}
			}
			addScore(abl[name], f, g, p, f.BaselineOver)
		}
		if g.Verified() && g.Result == "LOSS" {
			reason := "production_or_conversion"
			if math.Abs(g.Actual-f.Line) <= 1 {
				reason = "close_to_line"
			}
			if mins := actualMinutes[key(f)]; mins != nil && f.ProjMin > 0 {
				m := (*mins - f.ProjMin) * f.ProjMean / f.ProjMin
				rate := g.Actual - f.ProjMean - m
				if math.Abs(m) > math.Abs(rate) && math.Abs(*mins-f.ProjMin) >= 2 {
					reason = "minutes_contribution"
				}
			}
			if f.Tier == "CHECK" {
				reason = "direction_sensitive"
			}
			out.Losses[reason]++
		}
	}
	finish := func(m map[string]*Score) []Score {
		keys := []string{}
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		xs := []Score{}
		for _, k := range keys {
			s := *m[k]
			if s.N > 0 {
				s.Brier /= float64(s.N)
				s.LogLoss /= float64(s.N)
				s.BaselineLogLoss /= float64(s.N)
			}
			xs = append(xs, s)
		}
		return xs
	}
	out.Scores = finish(scores)
	out.Ablations = finish(abl)
	out.ForwardRepairs = finishRepairScores(pairs)
	ordered := orderedWorkloadRows(validRows)
	out.WorkloadComparison = ordered.score(grades, actualMinutes, date, func(f Forecast)*WorkloadShadow{if f.Next==nil{return nil};return f.Next.WorkloadShadow})
	out.StarterComparison = ordered.score( grades, actualMinutes, date, func(f Forecast)*WorkloadShadow {if f.Next==nil||f.Next.StarterWorkload==nil{return nil}; return &f.Next.StarterWorkload.WorkloadShadow})
	out.MarketBenchmark = marketBenchmark(rows, grades, date)
	out.MinutesAudit = auditMinutes(rows, grades, actualMinutes, date)
	out.MinuteRiskScores = scoreMinuteRisk(rows, grades, actualMinutes, date)
 out.EnsembleScores=scoreEnsembles(rows,grades,date)
 out.GameScriptComparison=ordered.score(grades,actualMinutes,date,func(f Forecast)*WorkloadShadow{if f.Next==nil||f.Next.GameScript==nil{return nil};s:=f.Next.GameScript;return &WorkloadShadow{TargetMinutes:s.Minutes,Over:s.Over}})
 out.GameScriptControl=ordered.score(grades,actualMinutes,date,func(f Forecast)*WorkloadShadow{if f.Next==nil||f.Next.GameScript==nil{return nil};s:=f.Next.GameScript;return &WorkloadShadow{TargetMinutes:s.ControlMinutes,Over:s.ControlOver}})
 out.LearnedTeamComparison=ordered.score(grades,actualMinutes,date,func(f Forecast)*WorkloadShadow{if f.Next==nil||f.Next.LearnedTeam==nil{return nil};return &WorkloadShadow{TargetMinutes:f.Next.LearnedTeam.Target,Over:f.Next.LearnedTeam.Over}})
 out.LearnedMinutesComparison=ordered.score(grades,actualMinutes,date,func(f Forecast)*WorkloadShadow{if f.Next==nil||f.Next.LearnedMinutes==nil{return nil};return &WorkloadShadow{TargetMinutes:f.Next.LearnedMinutes.Target,Over:f.Next.LearnedMinutes.Over}})
	out.TeamWorkloadComparison = ordered.score( grades, actualMinutes, date, func(f Forecast)*WorkloadShadow{if f.Next==nil||f.Next.TeamWorkload==nil{return nil};return &WorkloadShadow{TargetMinutes:f.Next.TeamWorkload.Target,Over:f.Next.TeamWorkload.Over}})
	sortRows := func(rows []PublicPick) {
		sort.Slice(rows, func(i, j int) bool {
			a, b := rows[i].Entry, rows[j].Entry
			if a.Date != b.Date {
				return a.Date > b.Date
			}
			if a.Tip != b.Tip {
				return a.Tip < b.Tip
			}
			if a.GameID != b.GameID {
				return a.GameID < b.GameID
			}
			return a.Prob > b.Prob
		})
	}
	sortRows(out.Props)
	sortRows(out.Combos)
	out.Games, e = gameboard.LoadPolicyResults(dir, GamePolicy)
	if e != nil {
		return out, e
	}
	// Newly captured game decisions may not have a settlement row until the next
	// refresh. Show them immediately as pending; never infer a win or a loss.
	logged, err := Read[gameboard.Decision](filepath.Join(dir, "v3_gamepicklog.jsonl"))
	if err != nil {
		return out, err
	}
	gameKeys := map[string]bool{}
	games := []gameboard.Result{}
	gameKey := func(d gameboard.Decision) string { return fmt.Sprintf("%s/%d/%s", d.Date, d.GameID, d.Market) }
	for _, r := range out.Games {
		if r.Policy == GamePolicy {
			if !gameboard.ValidDecision(r.Decision) {
				r.Result = "REVIEW"
				r.Units = 0
				r.Reason = "Invalid frozen game decision provenance"
			}
			games = append(games, r)
			gameKeys[gameKey(r.Decision)] = true
		}
	}
	for _, d := range logged {
		if d.Policy == GamePolicy && gameboard.ValidDecision(d) && !gameKeys[gameKey(d)] {
			games = append(games, gameboard.Result{Decision: d, Result: "PENDING", Reason: "Waiting for verified final game scores"})
			gameKeys[gameKey(d)] = true
		}
	}
	out.Games = games
	if ds, err := ReadDiagnostics(dir); err == nil && ds.Date <= date {
		out.Diagnostics = ds
	}
	out.GameBoard, e = gameboard.LoadNamed(dir, date, "v3_gameboard.json")
	return out, e
}
