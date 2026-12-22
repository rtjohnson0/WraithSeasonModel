package v3

import (
	"math"
	"propsmodel/internal/combo"
	"propsmodel/internal/data"
	"propsmodel/internal/opportunity"
	"propsmodel/internal/predictor"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"sort"
 "strings"
	"time"
)

const NextPolicy = "v3-joint-role-v1"

type BudgetPlayer struct {
	RoleFGA       float64 `json:"roleFga"`
	RoleThree     float64 `json:"roleThree"`
	PlayerID      int     `json:"playerId"`
	Player        string  `json:"player"`
	Before        float64 `json:"before"`
	Minutes       float64 `json:"minutes"`
	FGA           float64 `json:"fga"`
	ThreeAttempts float64 `json:"threeAttempts"`
	FgaKnown      bool    `json:"fgaKnown"`
	ThreesKnown   bool    `json:"threesKnown"`
}
type TeamBudget struct {
 ResidualMinuteTrials []ResidualMinuteTrial `json:"residualMinuteTrials,omitempty"`
 ResidualMinutesApplied bool `json:"residualMinutesApplied,omitempty"`
	Team          int            `json:"team"`
	Available     bool           `json:"available"`
	Reason        string         `json:"reason"`
	BeforeMinutes float64        `json:"beforeMinutes"`
	Minutes       float64        `json:"minutes"`
	FGATarget     float64        `json:"fgaTarget"`
	ThreeTarget   float64        `json:"threeTarget"`
	FGACoverage   float64        `json:"fgaCoverage"`
	ThreeCoverage float64        `json:"threeCoverage"`
	Players       []BudgetPlayer `json:"players"`
}
type RoleEvidence struct {
	Changed        bool    `json:"changed"`
	RecentMinutes  float64 `json:"recentMinutes"`
	EarlierMinutes float64 `json:"earlierMinutes"`
	MatchingGames  int     `json:"matchingGames"`
	Label          string  `json:"label"`
	Reason         string  `json:"reason"`
}
type RateEvidence struct {
	Stat         string  `json:"stat"`
	Before       float64 `json:"before"`
	After        float64 `json:"after"`
	RoleFactor   float64 `json:"roleFactor"`
	BudgetFactor float64 `json:"budgetFactor"`
	Applied      bool    `json:"applied"`
	Reason       string  `json:"reason"`
}
type NextEvidence struct {
 ResidualContext *ResidualContextEvidence `json:"residualContext,omitempty"`
 ContextTrials map[string]ContextTrial `json:"contextTrials,omitempty"`
 ContextActivation *ContextActivation `json:"contextActivation,omitempty"`
 SelectionEvidence *SelectionEvidence `json:"selectionEvidence,omitempty"`
 OpportunityDistribution *OpportunityDistribution `json:"opportunityDistribution,omitempty"`
 ShotProfile *ShotOpportunityProfile `json:"shotProfile,omitempty"`
 SimilarOpponents *SimilarOpponentHistory `json:"similarOpponents,omitempty"`
 PlayerVolatility *PlayerVolatility `json:"playerVolatility,omitempty"`
 SimilarLineup *LineupSimilarity `json:"similarLineup,omitempty"`
 HeadToHead *HeadToHeadEvidence `json:"headToHead,omitempty"`
 Ensemble *EnsembleEvidence `json:"ensemble,omitempty"`
 UnifiedScript *UnifiedScript `json:"unifiedScript,omitempty"`
 GameScript *ScriptEvidence `json:"gameScript,omitempty"`
 LearnedTeam *LearnedTeamShadow `json:"learnedTeam,omitempty"`
 LearnedMinutes *LearnedMinutesEvidence `json:"learnedMinutes,omitempty"`
	MinuteRisk *MinuteRiskEvidence `json:"minuteRisk,omitempty"`
	TeamWorkload *TeamWorkloadShadow `json:"teamWorkload,omitempty"`
	StarterWorkload *StarterWorkload `json:"starterWorkload,omitempty"`
	WorkloadShadow *WorkloadShadow `json:"workloadShadow,omitempty"`
	PointsOpportunity  *OpportunityEvidence `json:"pointsOpportunity,omitempty"`
	Production         *ProductionEvidence  `json:"production,omitempty"`
	Correlation        *combo.Corr          `json:"correlation,omitempty"`
	ReboundEnvironment MissEnvironment      `json:"reboundEnvironment"`
	Policy             string               `json:"policy"`
	AsOf               string               `json:"asOf"`
	Team               TeamBudget           `json:"team"`
	Role               RoleEvidence         `json:"role"`
	Rates              []RateEvidence       `json:"rates"`
	Styles             []opportunity.Metric `json:"styles"`
	StyleNote          string               `json:"styleNote"`
	OpponentStyles     []opportunity.Metric `json:"opponentStyles"`
	Calibration        PropCalibration      `json:"calibration"`
	RawOver            float64              `json:"rawOver"`
	PreviousOver       float64              `json:"previousOver"`
	Before             predictor.Pred       `json:"before"`
}

// Keep the current team's contiguous, verified role history separate from a
// previous club. New arrivals without enough games retain inherited rates.
func currentRoleHistory(hist []data.PlayerGame, team int, date string) []data.PlayerGame {
 if team<=0{return hist}
 // Callers usually provide chronological history, but restored ledgers can
 // be out of order. Do not allow order or duplicate rows to cross a trade.
 less:=func(i,j int)bool{if hist[i].Date!=hist[j].Date{return hist[i].Date<hist[j].Date};return hist[i].GameID<hist[j].GameID}
 if !sort.SliceIsSorted(hist,less){hist=append([]data.PlayerGame(nil),hist...);sort.SliceStable(hist,less)}
 out:=make([]data.PlayerGame,0,len(hist))
 seen:=map[int]bool{}
 for i:=len(hist)-1;i>=0;i--{
  g:=hist[i]
  if g.Date>=date||!g.SourceFinal||!g.BoxScoreComplete||!finite(g.Minutes)||g.Minutes<=0||g.GameID<=0{continue}
  if g.TeamID!=team{break}
  if seen[g.GameID]{continue};seen[g.GameID]=true
  out=append(out,g)
 }
 for i,j:=0,len(out)-1;i<j;i,j=i+1,j-1{out[i],out[j]=out[j],out[i]}
 return out
}

func earlierProfile(hist []data.PlayerGame, date string) (minutes, fga, threes float64, n int) {
	seen := map[int]bool{}
	for i := len(hist) - 1; i >= 0 && n < 20; i-- {
		g := hist[i]
		if g.Date >= date || g.Minutes <= 0 || !g.ShootingComplete || !g.SourceFinal || !g.BoxScoreComplete || !finite(g.Fga) || !finite(g.Fg3a) || g.Fga < 0 || g.Fg3a < 0 || g.Fg3a > g.Fga || seen[g.GameID] || data.DayNumber(date)-data.DayNumber(g.Date) > 120 {
			continue
		}
		seen[g.GameID] = true
		minutes += g.Minutes
		fga += g.Fga
		threes += g.Fg3a
		n++
	}
	return
}
func normalizeMinutes(players []BudgetPlayer) bool {
	if len(players) < 8 {
		return false
	}
	sum := 0.
	for _, p := range players {
		if !finite(p.Minutes) || p.Minutes < 0 || p.Minutes > 48 {
			return false
		}
		sum += p.Minutes
	}
	if sum < 210 || sum > 270 {
		return false
	}
	for it := 0; it < 100; it++ {
		sum = 0
		for _, p := range players {
			sum += p.Minutes
		}
		delta := 240 - sum
		if math.Abs(delta) < 1e-8 {
			return true
		}
		room := 0.
		for _, p := range players {
			if p.Before > 0 {
				if delta > 0 {
					room += 48 - p.Minutes
				} else {
					room += p.Minutes
				}
			}
		}
		if room <= 0 {
			return false
		}
		for i := range players {
			p := &players[i]
			if p.Before <= 0 {
				continue
			}
			r := p.Minutes
			if delta > 0 {
				r = 48 - p.Minutes
			}
			p.Minutes = clamp(p.Minutes+delta*r/room, 0, 48)
		}
	}
	return false
}
func teamTargets(hist map[int][]data.PlayerGame, team int, date string) (fga, three float64, games int) {
	type totals struct {
		date        string
		min, fg, tp float64
		n           int
	}
	by := map[int]*totals{}
	seen := map[[2]int]bool{}
	for _, rows := range hist {
		for _, g := range rows {
			if g.TeamID != team || g.Date >= date || data.DayNumber(date)-data.DayNumber(g.Date) > 90 || !g.ShootingComplete || !g.SourceFinal || !g.BoxScoreComplete || g.Minutes <= 0 || seen[[2]int{g.GameID, g.PlayerID}] {
				continue
			}
			seen[[2]int{g.GameID, g.PlayerID}] = true
			v := by[g.GameID]
			if v == nil {
				v = &totals{date: g.Date}
				by[g.GameID] = v
			}
			v.min += g.Minutes
			v.fg += g.Fga
			v.tp += g.Fg3a
			v.n++
		}
	}
	ids := []int{}
	for id, v := range by {
		if v.min >= 238 && v.n >= 8 {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool {
		if by[ids[i]].date != by[ids[j]].date {
			return by[ids[i]].date > by[ids[j]].date
		}
		return ids[i] < ids[j]
	})
	if len(ids) > 10 {
		ids = ids[:10]
	}
	for _, id := range ids {
		v := by[id]
		fga += v.fg * 240 / v.min
		three += v.tp * 240 / v.min
	}
	games = len(ids)
	if games > 0 {
		fga /= float64(games)
		three /= float64(games)
	}
	return
}
func makeBudget(team int, date string, roster []rotation.Replacement, hist map[int][]data.PlayerGame, wants map[int]float64) TeamBudget {
	b := TeamBudget{Team: team, Reason: "A complete, consistent projected roster is unavailable", Players: []BudgetPlayer{}}
	seen := map[int]bool{}
	baseSum := 0.
	for _, r := range roster {
		if r.PlayerID <= 0 || seen[r.PlayerID] || !finite(r.Projected) || r.Projected < 0 || r.Projected > 48 {
			return b
		}
		seen[r.PlayerID] = true
		baseSum += r.Projected
		target := r.Projected
		if w, ok := wants[r.PlayerID]; ok && target > 0 {
			target = clamp(w, 0, 48)
		}
		b.Players = append(b.Players, BudgetPlayer{PlayerID: r.PlayerID, Player: r.Player, Before: r.Projected, Minutes: target})
		b.BeforeMinutes += target
	}
	if len(b.Players) < 8 || math.Abs(baseSum-240) > 2 || !normalizeMinutes(b.Players) {
		return b
	}
	sort.Slice(b.Players, func(i, j int) bool { return b.Players[i].PlayerID < b.Players[j].PlayerID })
	rawF, rawT := 0., 0.
	for i := range b.Players {
		p := &b.Players[i]
		b.Minutes += p.Minutes
		roleHist := currentRoleHistory(hist[p.PlayerID], team, date)
		m, fg, tp, n := earlierProfile(roleHist, date)
		if n >= 5 && m >= 60 {
			p.RoleFGA = 1
			p.RoleThree = 1
			role, matching := roleEvidence(roleHist, date, p.Minutes)
			mm, mf, mt, mn := earlierProfile(matching, date)
			if role.Changed && mn >= 5 && mm > 0 {
				p.RoleFGA = ratioFactor(mf/mm, fg/m)
				p.RoleThree = ratioFactor(mt/mm, tp/m)
			}
			p.FgaKnown = true
			p.ThreesKnown = true
			p.FGA = p.Minutes * fg / m * p.RoleFGA
			p.ThreeAttempts = p.Minutes * tp / m * p.RoleThree
			b.FGACoverage += p.Minutes
			b.ThreeCoverage += p.Minutes
			rawF += p.FGA
			rawT += p.ThreeAttempts
		}
	}
	b.FGACoverage /= 240
	b.ThreeCoverage /= 240
	tf, tt, n := teamTargets(hist, team, date)
	ff, ft := 1., 1.
	if n >= 5 && b.FGACoverage >= .95 && rawF > 0 {
		ff = clamp((.75*rawF+.25*tf)/rawF, .92, 1.08)
	}
	if n >= 5 && b.ThreeCoverage >= .95 && rawT > 0 {
		ft = clamp((.75*rawT+.25*tt)/rawT, .92, 1.08)
	}
	for i := range b.Players {
		p := &b.Players[i]
		p.FGA *= ff
		p.ThreeAttempts *= ft
		b.FGATarget += p.FGA
		b.ThreeTarget += p.ThreeAttempts
	}
	b.Available = true
	b.Reason = "One 240-minute regulation rotation; covered shot budgets share bounded earlier team totals. Unknown players are not assigned invented rates."
	return b
}
func roleEvidence(hist []data.PlayerGame, date string, target float64) (RoleEvidence, []data.PlayerGame) {
	e := RoleEvidence{Label: "Stable workload", Reason: "Recent and earlier median workloads use only verified earlier games"}
	rows := []data.PlayerGame{}
	seen := map[int]bool{}
	for i := len(hist) - 1; i >= 0 && len(rows) < 30; i-- {
		g := hist[i]
		if g.Date >= date || !g.SourceFinal || !g.BoxScoreComplete || !finite(g.Minutes) || g.Minutes <= 0 || g.GameID<=0 || seen[g.GameID] || data.DayNumber(date)-data.DayNumber(g.Date) > 120 {
			continue
		}
		seen[g.GameID] = true
		rows = append(rows, g)
	}
	if len(rows) < 8 {
		e.Label = "Role history limited"
		e.Reason = "Need at least eight earlier games to compare recent and previous workloads"
		return e, nil
	}
	// Medians avoid misclassifying one injury-shortened appearance as a
 // role change and then applying an unsupported per-minute rate adjustment.
 recent,earlier:=[]float64{},[]float64{}
 for _,g:=range rows[:3]{recent=append(recent,g.Minutes)}
 for _,g:=range rows[3:8]{earlier=append(earlier,g.Minutes)}
 sort.Float64s(recent);sort.Float64s(earlier)
 e.RecentMinutes=recent[1];e.EarlierMinutes=earlier[2]
	e.Changed = math.Abs(e.RecentMinutes-e.EarlierMinutes) >= 4
	if e.Changed {
		if e.RecentMinutes > e.EarlierMinutes {
			e.Label = "Expanded recent role"
		} else {
			e.Label = "Reduced recent role"
		}
	}
	matching := []data.PlayerGame{}
	for _, g := range rows {
		if math.Abs(g.Minutes-target) <= 4 {
			matching = append(matching, g)
		}
	}
	sort.Slice(matching, func(i, j int) bool {
		if matching[i].Date != matching[j].Date {
			return matching[i].Date < matching[j].Date
		}
		return matching[i].GameID < matching[j].GameID
	})
	e.MatchingGames = len(matching)
	if e.Changed && len(matching) < 5 {
		e.Reason = "Role change detected, but too few comparable-workload games to alter production per minute"
	}
	return e, matching
}
func (e *Engine) jointBudgets(rows []Forecast, records []replay.Record) map[[2]int]TeamBudget {
	wants := map[[2]int]map[int]float64{}
	rosters := map[[2]int][]rotation.Replacement{}
	teams := map[[2]int]int{}
	bad := map[[2]int]bool{}
 structural:=map[[2]int]bool{}
 opponents:=map[[2]int]int{}
	for _, r := range records {
		at, er := time.Parse(time.RFC3339Nano, r.At)
		if er != nil || at.After(e.at) || r.Rotation == nil || r.Rotation.Policy != rotation.GuardedPolicy {
			continue
		}
		k := [2]int{r.Row.G.GameID, r.Row.G.TeamID}
		teams[[2]int{r.Row.G.GameID, r.Row.G.PlayerID}] = r.Row.G.TeamID
        opp:=opponentID(r.Row.G);if old:=opponents[k];old!=0&&old!=opp{bad[k]=true};opponents[k]=opp
		if strings.Contains(r.Rotation.Reason,"current roster departure redistribution") || strings.Contains(r.Rotation.Reason,"confirmed returning starter redistribution") || (r.Rotation.AllocationApplied&&len(r.Rotation.RelevantOut)>0){structural[k]=true}
 roster := r.Rotation.TeamRotation
		if len(roster) == 0 {
			roster = r.Rotation.OwnReplacements
		}
		if old, ok := rosters[k]; !ok {
			rosters[k] = roster
		} else {
			if !sameRoster(old, roster) {
				bad[k] = true
			}
		}
	}
	for _, f := range rows {
		team := teams[[2]int{f.GameID, f.PlayerID}]
		k := [2]int{f.GameID, team}
		if wants[k] == nil {
			wants[k] = map[int]float64{}
		}
		if old, ok := wants[k][f.PlayerID]; ok && math.Abs(old-f.ProjMin) > .25 {
			bad[k] = true
		}
		wants[k][f.PlayerID] = f.ProjMin
	}
	out := map[[2]int]TeamBudget{}
	for k, rs := range rosters {
		if bad[k] {
			out[k] = TeamBudget{Team: k[1], Reason: "Conflicting pregame roster or workload snapshots; no joint adjustment applied"}
			continue
		}
		targets:=wants[k]
 guarded:=false
 if structural[k]{
  var feasible bool
  rs,guarded,feasible=guardStructuralRoster(rs,targets,e.Earlier,k[1],e.Learned.Before)
  if !feasible{
   out[k]=TeamBudget{Team:k[1],Reason:"Structural rotation could not reconcile independent workload bounds"}
   continue
  }
  targets=nil
 }
 b:=makeBudget(k[1], e.Learned.Before, rs, e.Earlier, targets)
        if !structural[k] && (e.RotationGate.Active || (e.Competitive.Active && e.Competitive.Through<e.Learned.Before)) {
            eligible,found:=true,false
            for _,f:=range rows{
                if f.GameID==k[0]&&teams[[2]int{f.GameID,f.PlayerID}]==k[1]{found=true;if !competitiveClose(f){eligible=false;break}}
            }
            if found&&eligible {
                applied:=false
                if e.RotationGate.Active {if profile,ok:=rotationProfile(e.RotationSamples,k[1],e.Learned.Before,e.at);ok{if adjusted,ok:=teamRotationBudget(b,profile,true);ok{b=adjusted;applied=true}}}
                if !applied&&e.Competitive.Active&&e.Competitive.Through<e.Learned.Before {if adjusted,ok:=competitiveBudget(b);ok{b=adjusted}}
            }
        }
        if !structural[k] && e.MatchupMinutes.Active && opponents[k]>0 && !strings.Contains(b.Reason,"competitive workload transfer") {
            if adjusted,ok:=matchupMinutesBudget(b,matchupDeltas(b,e.Earlier,opponents[k],e.Learned.Before,e.at));ok{b=adjusted}
        }
        if structural[k] && b.Available { b.Reason += "; structural roster rotation preserved"; if guarded {b.Reason+="; independent active-workload bounds reconciled"} }
        if !structural[k] && !strings.Contains(b.Reason,"workload transfer") {b=residualMinuteBudget(b,e.ResidualFit,e.ResidualMinutesGate,e.Learned.Before)}
        out[k]=b
	}
	return out
}
func sameRoster(a, b []rotation.Replacement) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[int]float64{}
	for _, p := range a {
		m[p.PlayerID] = p.Projected
	}
	for _, p := range b {
		v, ok := m[p.PlayerID]
		if !ok || math.Abs(v-p.Projected) > .01 {
			return false
		}
	}
	return true
}

type MissEnvironment struct {
	Available              bool    `json:"available"`
	OpponentExpectedMisses float64 `json:"opponentExpectedMisses"`
	EarlierOpponentMisses  float64 `json:"earlierOpponentMisses"`
	Games                  int     `json:"games"`
	Factor                 float64 `json:"factor"`
	Reason                 string  `json:"reason"`
}

func reboundEnvironment(hist map[int][]data.PlayerGame, own, opponent int, date string, budget TeamBudget) MissEnvironment {
	e := MissEnvironment{Factor: 1, Reason: "Need covered opponent shots and complete earlier opponent-miss context"}
	type teamLine struct {
		date              string
		minutes, fga, fgm float64
		n                 int
	}
	games := map[int]map[int]*teamLine{}
	seen := map[[2]int]bool{}
	for _, rows := range hist {
		for _, g := range rows {
			if g.Date >= date || data.DayNumber(date)-data.DayNumber(g.Date) > 90 || g.Minutes <= 0 || !g.SourceFinal || !g.BoxScoreComplete || !g.ShootingComplete || !g.ShootingMakesComplete || !finite(g.Fga) || !finite(g.Fgm) || g.Fga < 0 || g.Fgm < 0 || g.Fgm > g.Fga || seen[[2]int{g.GameID, g.PlayerID}] {
				continue
			}
			seen[[2]int{g.GameID, g.PlayerID}] = true
			if games[g.GameID] == nil {
				games[g.GameID] = map[int]*teamLine{}
			}
			v := games[g.GameID][g.TeamID]
			if v == nil {
				v = &teamLine{date: g.Date}
				games[g.GameID][g.TeamID] = v
			}
			v.minutes += g.Minutes
			v.fga += g.Fga
			v.fgm += g.Fgm
			v.n++
		}
	}
	type sample struct {
		date     string
		misses   float64
		fga, fgm float64
	}
	prior := []sample{}
	opp := []sample{}
	for _, teams := range games {
		for team, v := range teams {
			if v.minutes < 238 || v.n < 8 || v.fga <= 0 || v.fgm <= 0 || v.fgm > v.fga {
				continue
			}
			if team == opponent {
				opp = append(opp, sample{v.date, 0, v.fga * 240 / v.minutes, v.fgm * 240 / v.minutes})
			}
			if team != own && teams[own] != nil {
				prior = append(prior, sample{v.date, (v.fga - v.fgm) * 240 / v.minutes, 0, 0})
			}
		}
	}
	sort.Slice(prior, func(i, j int) bool { return prior[i].date > prior[j].date })
	sort.Slice(opp, func(i, j int) bool { return opp[i].date > opp[j].date })
	if len(prior) > 10 {
		prior = prior[:10]
	}
	if len(opp) > 10 {
		opp = opp[:10]
	}
	if len(prior) < 5 || len(opp) < 5 || !budget.Available || budget.FGACoverage < .95 {
		return e
	}
	fg, fa := 0., 0.
	for _, p := range prior {
		e.EarlierOpponentMisses += p.misses / float64(len(prior))
	}
	for _, p := range opp {
		fg += p.fgm
		fa += p.fga
	}
	if fa <= 0 || e.EarlierOpponentMisses <= 0 {
		return e
	}
	e.Available = true
	e.Games = len(prior)
	e.OpponentExpectedMisses = budget.FGATarget * (1 - fg/fa)
	e.Factor = clamp(1+.25*(e.OpponentExpectedMisses/e.EarlierOpponentMisses-1), .95, 1.05)
	e.Reason = "Opponent projected field-goal misses relative to earlier opponents; 75% shrunk and capped at 5%. Missed free throws and contested-rebound shares are not inferred."
	return e
}
