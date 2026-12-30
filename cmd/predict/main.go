// Command predict scores a day's player props and posts the picks that clear 55% / 45%.
//
//	go run ./cmd/predict                    (today, US Eastern)
//	go run ./cmd/predict -date 2026-10-21
//
// Needs, in data/: stats_*.jsonl (history), model.json (go run ./cmd/train), calibration.json
// (go run ./cmd/backtest) and snapshots/props_DATE.jsonl (go run ./cmd/pull snapshot).
// Optional and used when present: snapshots/injuries_DATE.jsonl (who is out) and
// snapshots/sgo_DATE.jsonl (more sportsbooks, from go run ./cmd/sgo snapshot).
//
// Refresh recent stats first so projections include last night's games:
// go run ./cmd/pull stats -seasons 2026
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"propsmodel/internal/accuracy"
	"propsmodel/internal/availability"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	_ "time/tzdata"

	"propsmodel/internal/bets"
	"propsmodel/internal/boardstate"
	"propsmodel/internal/combo"
	"propsmodel/internal/data"
	"propsmodel/internal/eval"
	"propsmodel/internal/feat"
	"propsmodel/internal/lineslog"
	"propsmodel/internal/lineup"
	"propsmodel/internal/model"
	"propsmodel/internal/picklog"
	"propsmodel/internal/pipeline"
	"propsmodel/internal/predictor"
	"propsmodel/internal/projlog"
	"propsmodel/internal/props"
	"propsmodel/internal/replay"
	"propsmodel/internal/rotation"
	"propsmodel/internal/sgo"
	"propsmodel/internal/team"
)

type marketKey struct {
	player, stat, game int
}

type scored struct {
	Rotation             *rotation.Context
	Availability         *availability.Context
	MarketMedian         float64
	BookCount            int
	BookQuotes           []props.BookQuote
	CaptureMaxAgeSeconds int
	PriceMaxAgeSeconds   int
	QuoteAt              string
	SourceUpdatedAt      string
	AuditVersion         int
	PlayerID             int
	GameID               int
	Player               string
	Team                 string // his team, e.g. CHI, so the prop is easy to find in the app
	Matchup              string // e.g. "CHI @ MIL" (visitor @ home)
	Stat                 data.Stat
	Side                 string
	Line                 float64
	Prob                 float64 // calibrated probability for the chosen side
	ProbRaw              float64
	Edge                 float64 // Prob minus the break-even probability at the offered odds
	Units                float64
	Vendor               string
	Odds                 int
	ProjMean             float64
	ProjMin              float64
	Why                  string
	Tier                 string    // "PICK" cleared the thresholds; "CHECK" cleared them but the minutes need a look; "LEAN" fills a game
	Shift                float64   // projected minutes minus his recent (15-game) average
	Far                  bool      // the line sits far from the projection: often a bad or alternate line, not an edge
	Tip                  string    // the game's scheduled tip-off, RFC3339 UTC
	Maybe                string    // his own injury status when it is uncertain (questionable, doubtful, day-to-day)
	Dist                 []float64 // the model's probability of 0, 1, 2... of the stat
	// Market context, used by V2's tiers: how many books list the player's stat, the spread between
	// the lowest and highest line, the real model's probability for V2's side (V1Prob), and the book's
	// devigged probability for the side (Mkt).
	Books  int
	Spread float64
	V1Prob float64
	Mkt    float64
}

func main() {
	date := flag.String("date", "", "game date YYYY-MM-DD (default: today, US Eastern)")
	dir := flag.String("data", "data", "data directory")
	hi := flag.Float64("hi", model.PostOver, "post OVER at or above this probability; UNDER at or below 1 minus it")
	minEdge := flag.Float64("minedge", 0.01, "also require the probability to beat the offered odds break-even by this much")
	showAll := flag.Bool("all", false, "print every scored line, not just posted picks")
	doubtful := flag.Bool("doubtful", false, "treat 'doubtful' players as out")
	maxUnits := flag.Float64("maxunits", 0.5, "largest stake in units (1 unit = 1% of bankroll); the backtest edge is small, so the default is small")
	maxGame := flag.Int("maxgame", 4, "most picks to post from any one game (picks in one game are correlated)")
	maxPlayer := flag.Int("maxplayer", 2, "most picks to post on any one player")
	perGame := flag.Int("pergame", 4, "target this many board rows per game when positive-edge leans are available; extras below the posting bar are marked LEAN, staked 0 units and not logged (0 turns this off)")
	maxGap := flag.Float64("maxgap", 1.0, "a line this far from the projection (as a share of max(projection, 2)) is marked CHECK, since it is more often a bad or alternate line than an edge; 0 turns the guard off")
	maxCut := flag.Float64("maxshift", 8, "a play whose projected minutes differ from his recent average by this many or more is marked CHECK (0 units) until you confirm the minutes; 0 turns the guard off")
	stakeStats := flag.String("stakestats", "rebounds", "stats that get a real stake; plays on other stats are tiered PAPER (0 units, still logged). Default follows the 2025 backtest: rebounds were profitable, assists lost money, points posted nothing")
	boardStats := flag.String("stats", "points,rebounds,assists,threes", "stats scored for the posted board and the log. Threes are included but never staked until a backtest supports them; -game always shows every stat")
	skewMax := flag.Float64("skew", 0.70, "if more than this share of the day's scored lines lean the same way (all unders, say), the model is probably biased that day, so plays on that side are marked CHECK, not staked (0 turns this off)")
	warmup := flag.Int("warmup", 8, "a team's first this-many games of a season are tiered PAPER (0 units): early-season inputs (last season's averages, empty rolling windows) are off the distribution the backtest was fitted on; 0 turns it off")
	also := flag.String("also", "", "stats to always show the strongest lines for, even when none clear the edge rule (shown as PAPER, 0 units); empty to turn off")
	alsoTop := flag.Int("alsotop", 8, "how many lines to show per -also stat")
	allowStale := flag.Bool("allowstale", false, "run even if calibration.json does not match the model's feature set (probabilities will be unreliable)")
	gameQ := flag.String("game", "", "look at one game only: team abbreviations such as \"ORL CHA\" or \"ORL@CHA\", or a game id. Prints that game's best lines (any tier), writes data/game_<teams>_<date>.csv, and logs nothing")
	topN := flag.Int("top", 20, "with -game: how many lines to show")
	anchor := flag.Bool("anchor", false, "rescale each stat's projections so the slate's average projection equals its average line (the books are unbiased on average); replaces the bias file")
	stakeBar := flag.Float64("stakebar", 0.60, "a play is posted at the -hi bar (55% by default) but only staked when its probability is at least this far from 50% (60% Over or 40% Under). Plays between the two bars are tiered PAPER with 0 units and graded separately, so the sweep can show whether that band earns its keep")
	bigCut := flag.Float64("bigcut", 0, "when projected minutes are 6 or more below a player's normal, move this share of the cut back toward normal. On this season's games the biggest cuts recovered about a quarter of the way (cmd/bias prints the table); 0 turns it off")
	noWo := flag.Bool("nowofix", true, "do not apply data/wofix.json (the with-and-without-teammate correction written by `go run ./cmd/bias -write`)")
	noMinFix := flag.Bool("nominfix", true, "do not apply data/minfix.json (the spread-based minutes correction written by `go run ./cmd/bias -write`)")
	minBlend := flag.Float64("minblend", 0, "pull projected minutes this share of the way to each player's normal minutes (0 to 1). `go run ./cmd/bias` recommends a value from all of this season's games")
	useBias := flag.Bool("bias", false, "apply data/biasfix.json. Off by default: on 2026-10-26 it pulled live projections to 14% under the lines while the lines themselves were accurate (cmd/linecheck)")
	useCombos := flag.Bool("combos", true, "also score the combined markets (points+rebounds+assists, points+rebounds, points+assists, rebounds+assists). They are tracked in data/combolog.jsonl and shown on the site apart from the picks, never staked, until `go run ./cmd/combos settle` shows they earn it")
	comboWeight := flag.Float64("comboweight", -1, "-1: use direct, time-valid combo calibration; 0 to 1: experimental model/book blend for comparisons only, never qualified combo picks")
	useV2 := flag.Bool("v2", true, "also run the V2 challenger beside the real model: a live correction fitted on earlier days plus a model-forward blend. Its plays are tracked in data/v2log.jsonl and shown on the site's V2 test page; they never change a real pick")
	rotationV2 := flag.Bool("v2rotation", true, "V2: use the separate rotation-v1 minutes experiment; -v2rotation=false restores legacy V2")
	v2ModelFile := flag.String("v2model", "model_v2.json", "V2: a second model file in the data directory (train it with `go run ./cmd/train -v2`: teammates-out and missed-shots features on). V2 uses the main model when the file is missing")
	v2Books := flag.Int("v2books", v2MinBooks, "V2: the fewest books that must list a player's stat for V2 to post it (a thin market is where the median line is least trustworthy)")
	v2Keep := flag.Bool("v2keep", true, "V2: a play the real model opposes at 53%+ is a Lean (never Strong) instead of being dropped. V2's level anchor lifts projections the real model leaves low, so dropping them removes the Overs the anchor creates; -v2keep=false drops them")
	v2Edge := flag.Float64("v2edge", 0.04, "V2: a play also qualifies on edge alone at this size when V2 gives its side 50%+, so a plus-money Over with a real edge is not shut out by the 55% bar (0 turns it off)")
	v2Juice := flag.Int("v2juice", 160, "V2: plays priced worse than -this are left out: a -190 favourite needs 65.5% to break even, so a 67% number there is almost all price (0 turns it off)")
	v2Weight := flag.Float64("v2weight", 0.5, "V2: explicit linear model/book blend; the primary model instead uses fitted logit calibration")
	comboBar := flag.Float64("combobar", 0.55, "minimum calibrated probability for a combo selection (55% by default; effective floor 55%); direct calibration and price checks are also required")
	comboPer := flag.Int("comboperplayer", 1, "most combo plays to track per player (PRA and PR on the same player are one idea, not two)")
	comboMax := flag.Int("combomax", 30, "most combo plays to track per run")
	noLog := flag.Bool("nolog", false, "do not append picks to data/picklog.jsonl")
	maxQuoteAge := flag.Duration("maxquoteage", 6*time.Hour, "reject prices older than this; capture freshness is checked separately")
	maxCaptureAge := flag.Duration("maxcaptureage", 30*time.Minute, "reject snapshots older than this")
	minMarketBooks := flag.Int("minmarketbooks", 3, "minimum distinct physical books for posting")
	maxMarketGap := flag.Float64("maxmarketgap", 0.5, "maximum distance from the market median in stat units; outliers require confirmation")
	selectionPolicy := flag.String("selectionpolicy", "confidence", "confidence (existing board) or value (paper-only research; compare both offered prices)")
	valueMinProb := flag.Float64("valueminprob", .40, "value research: minimum actual model probability; never inflated to 50 percent")
	valueMinROI := flag.Float64("valueminroi", .04, "value research: minimum forecast return conditional on no push")
	launchGate := flag.Bool("evidencegate", true, "require recent verified forward evidence for a staked PICK; unproven plays remain visible as PAPER")
	rotationPolicy := flag.String("rotationpolicy", rotation.Policy, "V2: rotation-v1/v2/v3/v4 or rotation-v5 (guarded minutes and 3PA-based threes; independently tracked)")
	fastDetails := flag.Bool("fastdetails", true, "skip only non-predictive V2 scenario simulations for pregame refresh; preserve forecast and audit inputs")
	flag.Parse()
	if !rotation.KnownPolicy(*rotationPolicy) {
		fatal(fmt.Errorf("unknown rotation policy %q", *rotationPolicy))
	}
	if *rotationV2 && (math.IsNaN(*v2Weight) || math.IsInf(*v2Weight, 0) || *v2Weight < 0 || *v2Weight > 1) {
		fatal(fmt.Errorf("V2 rotation blend weight must be between zero and one"))
	}
	if *selectionPolicy != "confidence" && *selectionPolicy != "value" {
		fatal(fmt.Errorf("unknown selection policy"))
	}
	boardRanking = *selectionPolicy
	runAt := time.Now().UTC()

	if *date == "" {
		loc, err := time.LoadLocation("America/New_York")
		if err != nil {
			loc = time.Local
		}
		*date = time.Now().In(loc).Format("2006-01-02")
	}

	d, err := pipeline.Load(*dir, false)
	if err != nil {
		fatal(err)
	}
	b := d.Builder
	ix := b.Index()

	m, err := predictor.Load(filepath.Join(*dir, "model.json"))
	if err != nil {
		fatal(fmt.Errorf("%w (run: go run ./cmd/train)", err))
	}
	config := pipeline.ConfigName(m.Disabled)
	if m.Version < 6 {
		fatal(fmt.Errorf("model version %d predates the three-point defense fix; retrain with cmd/train and refit calibration with cmd/backtest before live prediction", m.Version))
	}
	cal, calOK := eval.LoadCalibration(filepath.Join(*dir, "calibration.json"))
	if calOK && m.Version >= 4 && cal.ModelVersion != m.Version {
		fatal(fmt.Errorf("calibration was not fitted for model version %d; rerun cmd/backtest before prediction", m.Version))
	}
	switch {
	case !calOK:
		if m.Version >= predictor.CurrentVersion {
			fatal(fmt.Errorf("corrected model requires newly fitted calibration; run cmd/backtest before live prediction"))
		}
		fmt.Println("WARNING: no data/calibration.json, so these probabilities are RAW and overconfident.")
		fmt.Println("Run `go run ./cmd/backtest` first. Treat today's output as a dry run.")
		fmt.Println()
	case cal.Config != config:
		if *allowStale {
			fmt.Printf("WARNING: calibration.json was fitted for %q but model.json is %q; probabilities are NOT trustworthy.\n\n", cal.Config, config)
			break
		}
		fatal(fmt.Errorf("calibration.json was fitted for feature set %q but model.json is %q. The probabilities would be miscalibrated "+
			"(usually overconfident). Run: go run ./cmd/backtest -season 2025   then   go run ./cmd/train   (same -lineup setting for both)", cal.Config, config))
	}

	minFix, _ := eval.LoadMinFix(filepath.Join(*dir, "minfix.json"))
	if *noMinFix {
		minFix = eval.MinFix{}
	}
	if minFix.Active() {
		fmt.Printf("Spread-based minutes correction on (%.2f min per spread point at 30 min, centred on a %.1f-point spread; fitted on %d player-games, z %.1f).\n", minFix.Slope, minFix.Centre, minFix.Samples, minFix.Z)
	}
	woFix, _ := eval.LoadWoFix(filepath.Join(*dir, "wofix.json"))
	if *noWo {
		woFix = eval.WoFix{}
	}
	if woFix.Active() {
		fmt.Printf("With-and-without-teammate correction on (minutes x%.2f; points x%.2f, rebounds x%.2f, assists x%.2f, threes x%.2f; fitted on %d player-games).\n",
			woFix.Minutes, woFix.Rate["points"], woFix.Rate["rebounds"], woFix.Rate["assists"], woFix.Rate["threes"], woFix.Samples)
	}
	adjustMinutes := func(p predictor.Pred, row *feat.Row) predictor.Pred {
		shift := woFix.MinutesShift(row.WoMin())
		shift += minFix.Shift(row.AbsSpread(), p.Minutes+shift)
		return (predictor.Adjustments{MinutesShift: shift, BigCut: *bigCut, Blend: *minBlend, Typical: row.MinTypical}).Apply(p)
	}

	biasFix, _ := eval.LoadBiasFix(filepath.Join(*dir, "biasfix.json"))
	if !*useBias {
		biasFix = eval.BiasFix{}
	}
	if biasFix.Active() {
		fmt.Printf("Bias correction on (fitted %s from %d player-games):", biasFix.Updated, biasFix.Samples)
		for _, st := range data.Stats {
			if f := biasFix.For(st); f != 1 {
				fmt.Printf(" %s x%.3f", st, f)
			}
		}
		fmt.Println()
		fmt.Println()
	}

	snapDir := filepath.Join(*dir, "snapshots")
	propsPath := filepath.Join(snapDir, fmt.Sprintf("props_%s.jsonl", *date))
	lines, err := props.LoadPregameSnapshot(propsPath, false, runAt, *maxQuoteAge)
	if err != nil {
		fatal(fmt.Errorf("%w (run: go run ./cmd/pull snapshot)", err))
	}
	moves, _ := props.LineMoves(propsPath)
	games, scheduleComplete, scheduleCapturedAt, err := props.LoadSlateGames(propsPath, *date, runAt)
	if err != nil {
		fatal(err)
	}

	gid := 0
	if *gameQ != "" {
		var err error
		if gid, err = findGame(*gameQ, games); err != nil {
			fatal(err)
		}
		*noLog = true
	}

	out := map[int]string{}
	injPath := filepath.Join(snapDir, fmt.Sprintf("injuries_%s.jsonl", *date))
	// A completed same-capture league-wide report is mandatory. The old
	// append-only per-player status reader could preserve a stale "Out"
	// when that player disappeared from a newer report.
	statuses, _, injuryErr := props.LoadCapturedInjuries(snapDir, *date, runAt)
	if injuryErr != nil {
		fatal(fmt.Errorf("cannot issue new picks without current injuries for both teams: %w", injuryErr))
	}
	for pid, status := range statuses {
		st := strings.ToLower(status)
		if strings.Contains(st, "out") || (*doubtful && strings.Contains(st, "doubtful")) {
			out[pid] = status
		}
	}
	if inj := loadESPN(snapDir, *date); len(inj) > 0 {
		byName := map[string]int{}
		for _, pid := range b.PlayerIDs() {
			if n := ix.Name(pid); n != "" {
				byName[sgo.NormName(n)] = pid
			}
		}
		nowOut, nowMaybe := mergeESPN(inj, byName, out, statuses)
		printESPN(nowOut, nowMaybe)
	}

	consensus := map[int]team.Consensus{}
	// Today's spread and total are inputs to the model (blowout risk, pace). They have to be in
	// place before any row is built.
	if gl, err := team.LoadPregameOdds(filepath.Join(snapDir, fmt.Sprintf("odds_%s.jsonl", *date)), games, runAt, *maxQuoteAge); err == nil {
		var keep []team.Odds
		for _, o := range gl {
			if pipeline.IsSportsbook(o.Vendor) {
				keep = append(keep, o)
			}
		}
		today := data.DayNumber(*date)
		n := 0
		for id, c := range team.ConsensusOf(keep) {
			consensus[id] = c
			if g, ok := games[id]; ok && c.HasSpread && c.HasTotal {
				b.AddGameLine(today, g.Home, feat.GameLine{Spread: c.SpreadHome, Total: c.Total})
				b.AddGameLine(today, g.Visitor, feat.GameLine{Spread: -c.SpreadHome, Total: c.Total})
				n++
			}
		}
		fmt.Printf("game spread and total loaded for %d games\n", n)
	} else {
		fmt.Println("note: no game odds snapshot, so the spread and total features are empty today (run: go run ./cmd/pull snapshot)")
	}

	// A player's team today. Box scores only know his last team, which is wrong after a trade
	// or free agency, so prefer the current rosters from `pull players`.
	active, _ := props.LoadActiveTeams(filepath.Join(*dir, "players_active.jsonl"))
	if len(active) == 0 {
		fmt.Println("WARNING: no data/players_active.jsonl, so each player's team is taken from his last game.")
		fmt.Println("Anyone traded or signed since then may be matched to the wrong opponent. Run: go run ./cmd/pull players")
		fmt.Println()
	}
	b.SetRoster(active)
	teamOf := func(pid int) (int, bool) {
		if len(active) > 0 {
			t, ok := active[pid]
			return t, ok
		}
		return b.LastTeam(pid)
	}

	// Which game each player is in today, by his team.
	gameOf := map[int]props.GameInfo{}
	for _, g := range games {
		for _, pid := range b.PlayerIDs() {
			if t, ok := teamOf(pid); ok && (t == g.Home || t == g.Visitor) {
				gameOf[pid] = g
			}
		}
	}

	extra := sgoLines(*dir, *date, b, gameOf)
	if len(extra) > 0 {
		fmt.Printf("%d extra lines from SportsGameOdds merged in for line shopping\n", len(extra))
		lines = append(lines, extra...)
	}

	beforeFilter := len(lines)
	var freshQuotes []props.Line
	for _, line := range lines {
		if props.Executable(line, games[line.GameID], runAt, *maxQuoteAge, *maxCaptureAge) {
			freshQuotes = append(freshQuotes, line)
		}
	}
	unsafeOrDuplicate := beforeFilter - len(freshQuotes)
	lines, conflictingBooks := props.ReconcileBooks(freshQuotes)
	marketViews := props.MarketViews(lines)
	lines, offConsensus := props.FilterConsensus(lines, *minMarketBooks, *maxMarketGap)
	fmt.Printf("quote integrity: %d usable quotes; %d rejected or duplicate feed copies (pre-tip, paired prices, freshness)\n", len(lines), beforeFilter-len(lines))
	staked := map[data.Stat]bool{}
	for _, st := range strings.Split(*stakeStats, ",") {
		staked[data.Stat(strings.TrimSpace(st))] = true
	}
	// Where the books agree on a line, a book that is off it is either stale or shading: a
	// chance to take the better number that has nothing to do with the model.
	byMarket := map[marketKey][]float64{}
	for _, l := range lines {
		k := marketKey{l.PlayerID, data.StatIndex(l.Stat), l.GameID}
		byMarket[k] = append(byMarket[k], l.Line)
	}
	boardSet := map[data.Stat]bool{}
	for _, st := range strings.Split(*boardStats, ",") {
		boardSet[data.Stat(strings.TrimSpace(st))] = true
	}
	rowCache := map[int]*feat.Row{}
	rowFor := func(pid int, g props.GameInfo, team int) *feat.Row {
		if row, cached := rowCache[pid]; cached {
			return row
		}
		opp := g.Visitor
		if team == g.Visitor {
			opp = g.Home
		}
		outSet := map[int]bool{}
		for p := range out {
			outSet[p] = true
		}
		row := b.Live(pid, team, opp, team == g.Home, *date, outSet)
		rowCache[pid] = row
		return row
	}

	availabilityFor := availabilityView(availability.New(d.Games), availability.FreshStatuses(injPath, runAt, 30*time.Minute), *date, runAt.Format(time.RFC3339), teamOf, out)

	// -anchor: the books' lines are unbiased on average (see cmd/linecheck: the actual numbers sit
	// within a few hundredths of the line), so if the model's projections sit far below the lines
	// across the whole slate, the level is off, not the games. Rescale each stat so the slate's
	// average projection matches its average line. Only the model's level moves: which players it
	// likes more or less than the book still decides the picks. This replaces the bias file.
	anchorScale := map[data.Stat]float64{}
	if *anchor && gid == 0 {
		biasFix = eval.BiasFix{}
		sumP, sumL := map[data.Stat]float64{}, map[data.Stat]float64{}
		seenM := map[marketKey]bool{}
		for _, l := range lines {
			mk := marketKey{l.PlayerID, data.StatIndex(l.Stat), l.GameID}
			if seenM[mk] || !boardSet[l.Stat] || l.OverOdds == 0 || l.UnderOdds == 0 {
				continue
			}
			g, ok := games[l.GameID]
			if _, isOut := out[l.PlayerID]; !ok || isOut {
				continue
			}
			team, ok := teamOf(l.PlayerID)
			if !ok || (team != g.Home && team != g.Visitor) {
				continue
			}
			row := rowFor(l.PlayerID, g, team)
			if row == nil {
				continue
			}
			pred := adjustMinutes(m.Predict(row), row)
			if !model.Eligible(row.AvgMin15, pred.Minutes) {
				continue
			}
			seenM[mk] = true
			ls := append([]float64(nil), byMarket[mk]...)
			sort.Float64s(ls)
			sumP[l.Stat] += pred.Mean(l.Stat)
			sumL[l.Stat] += ls[len(ls)/2]
		}
		fmt.Print("Anchor to the market (-anchor):")
		for _, st := range data.Stats {
			f := 1.0
			if sumP[st] > 0 {
				f = math.Min(math.Max(sumL[st]/sumP[st], 0.8), 1.25)
			}
			anchorScale[st] = f
			fmt.Printf(" %s x%.3f", st, f)
		}
		fmt.Println("  (model average projection x this = average line)")
	}
	var all, picks []scored
	projLog := map[int]*projlog.Entry{}
	v2fix := newV2Fix()
	v2gates := map[string]V2Gate{}
	var v2all []scored
	m2, v2model := m, "the main model"
	var rotations *rotationForecast
	var rotationRecords []replay.Record
	var fallbackRecords []replay.Record
	var roleHistory []data.PlayerGame
	if *useV2 && *rotationV2 && gid == 0 {
		rotationRows := d.Games
		if rotation.ProductionPolicy(*rotationPolicy) {
			rotationRows, err = data.LoadStatsResearchDir(*dir)
			if err != nil {
				fatal(err)
			}
		}
		roleHistory = rotationRows
		rotations = newRotationForecast(rotationRows, active, freshRotationStatuses(injPath, snapDir, *date, runAt, b, active, games), statuses, games, *date, rotation.ProductionPolicy(*rotationPolicy))
		rotations.fallback = *rotationPolicy == rotation.FallbackPolicy || *rotationPolicy == rotation.ContextPolicy || *rotationPolicy == rotation.GuardedPolicy
		rotations.contextual = *rotationPolicy == rotation.ContextPolicy || *rotationPolicy == rotation.GuardedPolicy
		rotations.guarded = *rotationPolicy == rotation.GuardedPolicy
		rotations.fastDetails = *fastDetails
		rotations.configureRoles(rotationRows)
		if err := rotations.configureContext(*dir, rotationRows, games, runAt); err != nil {
			fatal(err)
		}
		rotations.configureProduction(m)
		v2model = rotations.policy() + " · joint team allocation; uncalibrated experiment"
		if rotations.strict {
			v2model += " + bounded teammate/opponent production associations"
		}
	}
	if *useV2 && !*rotationV2 && gid == 0 {
		prev, _ := projlog.Load(filepath.Join(*dir, "projlog.jsonl"))
		v2fix = fitV2(prev, *date, ix.Actual)
		// V2's gates: its own record on every graded line in the market log, from earlier days only.
		if logged, err := lineslog.LoadMarkets(*dir); err == nil {
			var earlier []lineslog.Market
			for _, mr := range logged {
				if mr.Date < *date && mr.AuditVersion >= props.QuoteVersion {
					earlier = append(earlier, mr)
				}
			}
			gm := lineslog.GradeMarkets(earlier, lineslog.Actualer(ix.Actual))
			v2gates = v2Gates(lineslog.LeanCells(gm, func(g lineslog.GradedMarket) float64 { return g.P2 }), v2GateMinN)
		}
		if mm, err := predictor.Load(filepath.Join(*dir, *v2ModelFile)); err == nil {
			if mm.Version < 6 {
				fatal(fmt.Errorf("V2 model predates the defense fix; retrain cmd/train -v2"))
			}
			m2, v2model = mm, *v2ModelFile+" (a second model with the teammates-out and missed-shots features)"
		}
		// Level anchor for V2: the slate's average line over V2's average projection, per stat.
		sumP, sumL := map[data.Stat]float64{}, map[data.Stat]float64{}
		seenM := map[marketKey]bool{}
		for _, l := range lines {
			mk := marketKey{l.PlayerID, data.StatIndex(l.Stat), l.GameID}
			if seenM[mk] || !boardSet[l.Stat] || l.OverOdds == 0 || l.UnderOdds == 0 {
				continue
			}
			g, ok := games[l.GameID]
			if _, isOut := out[l.PlayerID]; !ok || isOut {
				continue
			}
			team, ok := teamOf(l.PlayerID)
			if !ok || (team != g.Home && team != g.Visitor) {
				continue
			}
			row := rowFor(l.PlayerID, g, team)
			if row == nil {
				continue
			}
			p2 := v2fix.shiftMinutes(adjustMinutes(m2.Predict(row), row))
			if !model.Eligible(row.AvgMin15, p2.Minutes) {
				continue
			}
			seenM[mk] = true
			ls := append([]float64(nil), byMarket[mk]...)
			sort.Float64s(ls)
			sumP[l.Stat] += p2.Mean(l.Stat)
			sumL[l.Stat] += ls[len(ls)/2]
		}
		for _, st := range data.Stats {
			v2fix.Anchor[st] = v2Anchor(sumL[st], sumP[st])
		}
	}
	var offMarket []offRow
	marketRows := map[marketKey]lineslog.Market{}
	replayRows := map[marketKey]replay.Record{}
	skip := struct{ noGame, noTeam, noHistory, minutes, out, noPrice int }{}
	for _, l := range lines {
		if gid != 0 && l.GameID != gid {
			continue
		}
		if gid == 0 && !boardSet[l.Stat] {
			continue // not on the posted board (see -stats)
		}
		g, ok := games[l.GameID]
		if !ok {
			skip.noGame++
			continue
		}
		if _, isOut := out[l.PlayerID]; isOut {
			skip.out++
			continue
		}
		// A line with no price on one side cannot be devigged or priced: the calibration would
		// treat the missing side as a coin flip and produce a made-up edge.
		if l.OverOdds == 0 || l.UnderOdds == 0 {
			skip.noPrice++
			continue
		}
		team, ok := teamOf(l.PlayerID)
		if !ok || (team != g.Home && team != g.Visitor) {
			skip.noTeam++
			continue
		}
		row := rowFor(l.PlayerID, g, team)
		if row == nil {
			skip.noHistory++
			continue
		}
		teamAbbr, matchup := g.HomeAbbr, g.VisitorAbbr+" @ "+g.HomeAbbr
		if team == g.Visitor {
			teamAbbr = g.VisitorAbbr
		}
		if g.HomeAbbr == "" || g.VisitorAbbr == "" {
			teamAbbr, matchup = fmt.Sprintf("team %d", team), fmt.Sprintf("game %d", g.ID)
		}
		early := *warmup > 0 && b.SeasonGames(team, *date) < *warmup
		pred := adjustMinutes(m.Predict(row), row)
		if !model.Eligible(row.AvgMin15, pred.Minutes) {
			skip.minutes++
			continue
		}
		rawMean := pred.Mean(l.Stat)
		if f, ok := anchorScale[l.Stat]; ok {
			pred = pred.Scaled(l.Stat, f)
		} else {
			pred = pred.Scaled(l.Stat, biasFix.For(l.Stat))
		}
		pred = pred.Scaled(l.Stat, woFix.RateFactor(l.Stat, row.WoRate(l.Stat)))
		pr, pOver, err := predictor.Price(pred, l.Stat, l.Line, bets.MarketOver(l.OverOdds, l.UnderOdds), func(st data.Stat, raw, market float64) float64 {
			if calOK {
				return cal.Apply(st, raw, market)
			}
			return raw
		})
		if err != nil {
			continue
		}
		{
			e := projLog[l.PlayerID]
			if e == nil {
				oppTeam := map[bool]int{true: g.Home, false: g.Visitor}[team == g.Visitor]
				e = &projlog.Entry{AuditVersion: props.QuoteVersion, Date: *date, At: time.Now().UTC().Format(time.RFC3339), GameID: l.GameID, PlayerID: l.PlayerID,
					Player: ix.Name(l.PlayerID), Team: teamAbbr, ProjMin: pred.Minutes, AvgMin15: row.AvgMin15, TypMin: row.TypicalMinutes(),
					Stats: map[string]projlog.StatProj{}}
				if ci, _ := feat.FeatureIndex("b2b", l.Stat); ci >= 0 && row.X[ci] == 1 {
					e.B2B = true
				}
				for _, pid := range b.RotationOf(team, row.G.Day) {
					if _, isOut := out[pid]; isOut {
						e.TeamOut++
					}
				}
				for _, pid := range b.RotationOf(oppTeam, row.G.Day) {
					if _, isOut := out[pid]; isOut {
						e.OppOut++
					}
				}
				if st, ok := statuses[l.PlayerID]; ok && props.IsUncertain(st) {
					e.Maybe = st
				}
				if c, ok := consensus[l.GameID]; ok && c.HasSpread && c.HasTotal {
					e.Spread, e.Total = math.Abs(c.SpreadHome), c.Total
				}
				projLog[l.PlayerID] = e
			}
			sp := e.Stats[string(l.Stat)]
			sp.Raw, sp.Proj = rawMean, pred.Mean(l.Stat)
			if ls := byMarket[marketKey{l.PlayerID, data.StatIndex(l.Stat), l.GameID}]; len(ls) > 0 {
				sorted := append([]float64(nil), ls...)
				sort.Float64s(sorted)
				sp.Line = sorted[len(sorted)/2]
			}
			e.Stats[string(l.Stat)] = sp
		}
		name := ix.Name(l.PlayerID)
		if name == "" {
			name = fmt.Sprintf("player %d", l.PlayerID)
		}
		// The market log: one row per player and stat at the median line, scored at the book that
		// lists that line (see internal/lineslog).
		if mk := (marketKey{l.PlayerID, data.StatIndex(l.Stat), l.GameID}); gid == 0 {
			if ls := byMarket[mk]; len(ls) > 0 {
				sorted := append([]float64(nil), ls...)
				sort.Float64s(sorted)
				if _, done := marketRows[mk]; !done && l.Line == sorted[len(sorted)/2] {
					e := projLog[l.PlayerID]
					mr := lineslog.Market{
						RawOver: pr.Over, MarketOver: bets.MarketOver(l.OverOdds, l.UnderOdds), OverOdds: l.OverOdds, UnderOdds: l.UnderOdds, TrainedBefore: m.TrainedBefore, ModelVersion: m.Version, Config: config, QuoteAt: l.CapturedAt, UpdatedAt: l.UpdatedAt,
						AuditVersion: props.QuoteVersion,
						Date:         *date, At: time.Now().UTC().Format(time.RFC3339), GameID: l.GameID, PlayerID: l.PlayerID, Player: name,
						Team: teamAbbr, Stat: string(l.Stat), Tip: g.Start, Line: l.Line, Books: len(ls), Lo: sorted[0], Hi: sorted[len(sorted)-1],
						POver: pOver, Proj: pred.Mean(l.Stat), ProjMin: pred.Minutes, Shift: pred.Minutes - row.TypicalMinutes(),
					}
					if e != nil {
						mr.TeamOut, mr.OppOut, mr.B2B = e.TeamOut, e.OppOut, e.B2B
					}
					marketRows[mk] = mr
					base := m.Predict(row)
					shift := woFix.MinutesShift(row.WoMin())
					shift += minFix.Shift(row.AbsSpread(), base.Minutes+shift)
					policy := predictor.Adjustments{MinutesShift: shift, BigCut: *bigCut, Blend: *minBlend, Typical: row.MinTypical}
					if math.IsNaN(policy.Typical) {
						policy.Typical = 0
					}
					for k := range policy.Scale {
						if base.Rate[k] > 0 {
							policy.Scale[k] = pred.Rate[k] / base.Rate[k]
						}
					}
					rule := eval.IdentityCal
					if calOK {
						rule = cal.Global
						if c, ok := cal.ByStat[string(l.Stat)]; ok {
							rule = c
						}
					}
					replayRows[mk] = replay.Record{AuditContext: captureAuditContext(b, row, team, l.PlayerID, statuses, out, consensus[l.GameID]), SelectionPolicy: *selectionPolicy, Period: "game", BookCount: marketViews[props.MarketKey{Game: l.GameID, Player: l.PlayerID, Stat: string(l.Stat)}].Books, CalibrationBefore: cal.TrainedBefore, Date: *date, At: runAt.Format(time.RFC3339), Tip: g.Start,
						Row: decisionIdentity(row, l.GameID, *date, name, teamAbbr), Policy: policy, Cal: rule, Stat: l.Stat, Line: l.Line, Book: l.Vendor,
						QuoteAt: l.CapturedAt, UpdatedAt: l.UpdatedAt, OverOdds: l.OverOdds, UnderOdds: l.UnderOdds,
						Market: bets.MarketOver(l.OverOdds, l.UnderOdds), P1: pOver}

				}
			}
		}
		side, prob, raw, odds := "OVER", pOver, pr.Over, l.OverOdds
		if pOver < 0.5 {
			side, prob, raw, odds = "UNDER", 1-pOver, 1-pr.Over, l.UnderOdds
		}
		if *selectionPolicy == "value" {
			side, prob, odds = bets.ValueSide(pOver, l.OverOdds, l.UnderOdds)
			raw = pr.Over
			if side == "UNDER" {
				raw = 1 - pr.Over
			}
		}
		view := marketViews[props.MarketKey{Game: l.GameID, Player: l.PlayerID, Stat: string(l.Stat)}]
		s := scored{
			MarketMedian: view.Median, BookCount: view.Books, BookQuotes: view.Quotes, CaptureMaxAgeSeconds: int(maxCaptureAge.Seconds()), PriceMaxAgeSeconds: int(maxQuoteAge.Seconds()),
			QuoteAt: l.CapturedAt, SourceUpdatedAt: l.UpdatedAt, AuditVersion: props.QuoteVersion,
			PlayerID: l.PlayerID, GameID: l.GameID, Player: name, Team: teamAbbr, Matchup: matchup, Stat: l.Stat, Side: side, Line: l.Line,
			Prob: prob, ProbRaw: raw, Edge: bets.Edge(prob, odds), Units: bets.Units(prob, odds, *maxUnits),
			Vendor: l.Vendor, Odds: odds, ProjMean: pred.Mean(l.Stat), ProjMin: pred.Minutes,
			Why:   why(b, ix, row, l.PlayerID, l.Stat, pred, team, map[bool]int{true: g.Home, false: g.Visitor}[team == g.Visitor], out, *date),
			Shift: pred.Minutes - row.TypicalMinutes(), Tip: g.Start,
			Dist: pred.Dist(l.Stat, distMax(l.Stat, l.Line, pred.Mean(l.Stat))),
		}
		s.Availability = availabilityFor(s, pred, row, func(scenario predictor.Pred) (float64, error) {
			if !calOK {
				return 0, fmt.Errorf("calibration unavailable")
			}
			_, over, err := predictor.Price(scenario, l.Stat, l.Line, bets.MarketOver(l.OverOdds, l.UnderOdds), cal.Apply)
			return over, err
		})
		s.Why = addWhy(s.Why, m.ExplainContext(row, l.Stat))
		baseWhy := s.Why
		if ls := byMarket[marketKey{l.PlayerID, data.StatIndex(l.Stat), l.GameID}]; len(ls) > 0 {
			lo, hi := ls[0], ls[0]
			for _, x := range ls {
				lo, hi = math.Min(lo, x), math.Max(hi, x)
			}
			s.Books, s.Spread = len(ls), hi-lo
		}
		if st, ok := statuses[l.PlayerID]; ok && props.IsUncertain(st) {
			s.Maybe = st
			s.Why = addWhy(s.Why, "HIS STATUS: "+st)
		}
		if *maxGap > 0 && math.Abs(s.Line-s.ProjMean)/math.Max(s.ProjMean, 2) > *maxGap {
			s.Far = true
			s.Why = addWhy(s.Why, fmt.Sprintf("line %.1f is far from projection %.1f: confirm the line", s.Line, s.ProjMean))
		}
		if ls := byMarket[marketKey{l.PlayerID, data.StatIndex(l.Stat), l.GameID}]; len(ls) >= 4 {
			sorted := append([]float64(nil), ls...)
			sort.Float64s(sorted)
			med := sorted[len(sorted)/2]
			if d := s.Line - med; math.Abs(d) >= 1.0 {
				kind := "against"
				if (s.Side == "UNDER" && d > 0) || (s.Side == "OVER" && d < 0) {
					kind = "in your favor"
				}
				s.Why = addWhy(s.Why, fmt.Sprintf("line %.1f is %.1f %s the market median %.1f across %d books: off the market, %s", s.Line, math.Abs(d), map[bool]string{true: "above", false: "below"}[d > 0], med, len(ls), kind))
				// The side that benefits from an off-market line: Under at a high line, Over at a low one.
				side, odds, prob := "OVER", l.OverOdds, s.Prob
				if d > 0 {
					side, odds = "UNDER", l.UnderOdds
				}
				if s.Side != side {
					prob = 1 - s.Prob
				}
				offMarket = append(offMarket, offRow{Player: s.Player, Team: s.Team, Matchup: s.Matchup, Stat: s.Stat, Side: side, Line: s.Line,
					Median: med, Books: len(ls), Gap: math.Abs(d), Vendor: l.Vendor, Odds: odds, Prob: prob, Edge: bets.Edge(prob, odds), Proj: s.ProjMean, PlayerID: s.PlayerID})
			}
		}
		if mv, ok := moves[props.MoveKey{Game: l.GameID, Player: l.PlayerID, Stat: l.Stat}]; ok && mv.Moved() {
			s.Why = addWhy(s.Why, moveNote(mv, s.Side))
		}
		var shaky []string
		for _, pid := range b.RotationOf(team, row.G.Day) {
			if st, ok := statuses[pid]; ok && props.IsUncertain(st) && pid != l.PlayerID {
				shaky = append(shaky, ix.Name(pid)+" ("+strings.ToLower(st)+")")
			}
		}
		if len(shaky) > 0 {
			s.Why = addWhy(s.Why, "teammates uncertain: "+strings.Join(shaky, ", "))
		}
		s.Tier = "LEAN"
		all = append(all, s)
		if *useV2 && !*rotationV2 && gid == 0 && !s.Far {
			if v2s, ok := v2Score(s, baseWhy, adjustMinutes(m2.Predict(row), row), l, v2fix, *v2Weight); ok {
				v2all = append(v2all, v2s)
				// The market log also keeps V2's own P(over) at the median line, so the gates can be
				// graded on what V2 said, not on the real model's number.
				mk := marketKey{l.PlayerID, data.StatIndex(l.Stat), l.GameID}
				if mr, done := marketRows[mk]; done && mr.Line == l.Line && mr.P2 == 0 {
					mr.P2 = v2s.Prob
					if v2s.Side == "UNDER" {
						mr.P2 = 1 - v2s.Prob
					}
					marketRows[mk] = mr
				}
			}
		}
		qualifies := (pOver >= *hi || pOver <= 1-*hi) && s.Edge >= *minEdge
		if *selectionPolicy == "value" {
			qualifies = s.Prob >= *valueMinProb && s.Edge >= *minEdge && bets.ExpectedReturn(s.Prob, s.Odds) >= *valueMinROI
		}
		if qualifies {
			s.Tier = "PICK"
			if early {
				s.Tier, s.Units = "PAPER", 0
			} else if !staked[s.Stat] {
				s.Tier, s.Units = "PAPER", 0
			} else if s.Far {
				s.Tier, s.Units = "CHECK", 0
			} else if s.Maybe != "" {
				// He may not play, or may play fewer minutes: confirm his status at tip-off.
				s.Tier, s.Units = "CHECK", 0
			} else if *maxCut > 0 && math.Abs(s.Shift) >= *maxCut {
				// A big minutes change is where a wrong projection (a minutes limit, a role change,
				// a stale average) turns into a confident wrong pick. Verify before staking.
				s.Tier, s.Units = "CHECK", 0
			}
			if s.Tier == "PICK" && *stakeBar > 0 && s.Prob < *stakeBar {
				s.Tier, s.Units = "PAPER", 0
				s.Why = addWhy(s.Why, fmt.Sprintf("posted, not staked: under the %.0f%% staking bar", 100**stakeBar))
			}
			rule := eval.IdentityCal
			if calOK {
				rule = cal.Global
				if c, ok := cal.ByStat[string(l.Stat)]; ok {
					rule = c
				}
			}
			floor := probabilityFloor(pred, l.Stat, l.Line, bets.MarketOver(l.OverOdds, l.UnderOdds), rule, s.Side)
			if floor < .5 {
				s.Tier, s.Units = "CHECK", 0
				s.Why = addWhy(s.Why, fmt.Sprintf("Minutes-sensitive: the %s lean reverses within a ±4-minute scenario; confirm rotation before betting", strings.ToLower(s.Side)))
			}
			if *selectionPolicy == "value" {
				s.Tier, s.Units = "PAPER", 0
				s.Why = addWhy(s.Why, "price-based research: a lower hit probability can still have forecast value; not validated for staking")
			}
			picks = append(picks, s)
		}
	}

	// A board that leans the same way almost everywhere is a sign the model is off that day, not
	// that every game has the same edge. Plays on the crowded side are not staked until checked.
	if *skewMax > 0 && gid == 0 && len(all) >= 100 {
		unders := 0
		for _, s := range all {
			if s.Side == "UNDER" {
				unders++
			}
		}
		share := float64(unders) / float64(len(all))
		crowded := ""
		switch {
		case share >= *skewMax:
			crowded = "UNDER"
		case 1-share >= *skewMax:
			crowded = "OVER"
		}
		if crowded != "" {
			side := share
			if crowded == "OVER" {
				side = 1 - share
			}
			fmt.Printf("\nWARNING: %.0f%% of the %d scored lines lean %s. Books do not price a whole slate that one-sided, so the\n", 100*side, len(all), crowded)
			fmt.Println("model is probably biased that day (minutes or early-season inputs). Plays on that side are marked CHECK, not staked.")
			fmt.Println("Run `go run ./cmd/bias` to measure the bias.")
			fmt.Println()
			for i := range picks {
				if picks[i].Side == crowded && picks[i].Tier == "PICK" {
					picks[i].Tier, picks[i].Units = "CHECK", 0
					picks[i].Why = addWhy(picks[i].Why, fmt.Sprintf("%.0f%% of today's lines lean %s: model may be biased", 100*side, crowded))
				}
			}
		}
	}

	if rotations != nil {
		v2all, rotationRecords = scoreRotationSingles(rotations, m, b, lines, games, teamOf, rowFor, statuses, *date, *v2Weight, *maxGap, runAt)
		if rotations.policy() == rotation.StrictPolicy && !*noLog {
			shadow := rotations.cloneForRoles()
			shadow.fallback = true
			shadow.configureRoles(roleHistory)
			shadow.impactCache = map[int][]lineup.Impact{}
			_, fallbackRecords = scoreRotationSingles(shadow, m, b, lines, games, teamOf, rowFor, statuses, *date, *v2Weight, *maxGap, runAt)
		}
	}
	var v3ComboLines []props.Line
	var comboWatch []scored
	var comboPlays []scored
	var comboSummary comboStats
	var v2Combos []scored
	var v2ComboSummary comboStats
	var comboMarkets []lineslog.Market
	if *useCombos && gid == 0 {
		lookup := teamOf
		comboLines, _ := props.LoadPregameSnapshot(propsPath, true, runAt, *maxQuoteAge)
		comboLines = append(comboLines, sgoLinesFor(*dir, *date, b, gameOf, true)...)
		loadedCombos := len(comboLines)
		var freshCombos []props.Line
		for _, line := range comboLines {
			if props.Executable(line, games[line.GameID], runAt, *maxQuoteAge, *maxCaptureAge) {
				freshCombos = append(freshCombos, line)
			}
		}
		comboLines, _ = props.ReconcileBooks(freshCombos)
		comboLines, _ = props.FilterConsensus(comboLines, *minMarketBooks, *maxMarketGap)
		v3ComboLines = comboLines
		var cs comboStats
		direct, directOK := eval.LoadCalibration(filepath.Join(*dir, "combocalibration.json"))
		directOK = directOK && direct.EvidencePolicy == eval.ComboEvidencePolicy && direct.Config == config && direct.ModelVersion == m.Version && direct.TrainedBefore != "" && direct.TrainedBefore < *date
		cd := comboDeps{
			availability: availabilityFor, watch: &comboWatch, b: b, ix: ix, m: m, games: games, out: out, statuses: statuses, teamOf: lookup, rowFor: rowFor, adjust: adjustMinutes,
			scale: func(st data.Stat, row *feat.Row) float64 {
				f := biasFix.For(st)
				if a, ok := anchorScale[st]; ok {
					f = a
				}
				return f * woFix.RateFactor(st, row.WoRate(st))
			},
			corr: combo.Load(filepath.Join(*dir, "combocorr.json")), cal: direct, calOK: directOK, weight: *comboWeight, hi: *comboBar, minEdge: *minEdge, maxGap: *maxGap,
			maxTotal: *comboMax, perPlayer: *comboPer, date: *date,
			observe: func(row lineslog.Market) {
				row.ModelVersion = m.Version
				row.Config = config
				comboMarkets = append(comboMarkets, row)
			},
		}
		comboPlays, cs = scoreCombos(cd, comboLines)
		cs.Loaded, cs.Fresh, cs.Usable = loadedCombos, len(freshCombos), len(comboLines)
		comboSummary = cs
		if *useV2 {
			// The same combos, priced with V2's live correction and a model-forward blend.
			d2 := cd
			d2.watch = nil
			d2.observe = nil
			d2.weight = *v2Weight
			d2.research = true
			d2.m = m2
			d2.adjust = func(p predictor.Pred, row *feat.Row) predictor.Pred { return v2fix.shiftMinutes(adjustMinutes(p, row)) }
			d2.scale = func(st data.Stat, row *feat.Row) float64 { return v2fix.statFactor(st) }
			if rotations != nil {
				d2.availability = nil
				d2.adjust = rotations.adjust
				d2.scale = func(data.Stat, *feat.Row) float64 { return 1 }
			}
			v2Combos, v2ComboSummary = scoreCombos(d2, comboLines)
			v2ComboSummary.Loaded, v2ComboSummary.Fresh, v2ComboSummary.Usable = loadedCombos, len(freshCombos), len(comboLines)
			if rotations != nil {
				for i, s := range v2Combos {
					team, _ := teamOf(s.PlayerID)
					if row := rowFor(s.PlayerID, games[s.GameID], team); row != nil {
						// The two-sided price is retained by the source quote; find the exact quote.
						for _, l := range comboLines {
							if l.PlayerID == s.PlayerID && l.GameID == s.GameID && l.Stat == s.Stat && l.Line == s.Line && l.Vendor == s.Vendor {
								v2Combos[i] = rotations.decorate(s, m.Predict(row), row, bets.MarketOver(l.OverOdds, l.UnderOdds), *v2Weight, d2.corr)
								break
							}
						}
					}
				}
			}
		}
	}

	if *launchGate {
		evidence, _ := accuracy.Load(filepath.Join(*dir, "accuracy.json"))
		picks = evidenceGate(picks, evidence, *date, config, m.Version)
	}
	picks = oneDirection(bestLinePerPick(picks))
	// CHECK and PAPER plays are capped separately so they cannot crowd real picks out of a game.
	var firm, check []scored
	for _, s := range picks {
		if s.Tier == "CHECK" || s.Tier == "PAPER" {
			check = append(check, s)
		} else {
			firm = append(firm, s)
		}
	}
	picks = append(capCorrelated(firm, *maxGame, *maxPlayer), capCorrelated(check, *maxGame, *maxPlayer)...)
	picks = oneDirection(addWatchlist(picks, all, *also, *alsoTop, *maxPlayer))
	nReal := len(picks)
	if *perGame > 0 {
		picks = fillLeans(picks, all, games, *perGame, *maxPlayer)
	}
	picks = oneDirection(picks)
	sort.Slice(picks, func(i, j int) bool {
		if picks[i].GameID != picks[j].GameID {
			return picks[i].GameID < picks[j].GameID
		}
		if picks[i].Tier != picks[j].Tier {
			return tierRank(picks[i].Tier) < tierRank(picks[j].Tier)
		}
		return boardBefore(picks[i], picks[j])
	})

	if guarded, reason := guardSelectedSides(picks, *skewMax); reason != "" {
		picks = guarded
		fmt.Println("SELECTED-BOARD CHECK:", reason)
	}
	nFirm := 0
	for _, s := range picks {
		if s.Tier == "PICK" {
			nFirm++
		}
	}
	fmt.Printf("%s: %d lines read, %d scored; %d PICK, %d CHECK/PAPER (not staked), %d LEAN (positive-edge fill-ins; target %d rows per game)\n",
		*date, len(lines), len(all), nFirm, nReal-nFirm, len(picks)-nReal, *perGame)
	if gid != 0 {
		gameView(games[gid], consensus[gid], all, picks, staked, *topN, *hi, *minEdge, *date, *dir)
		return
	}
	statBreakdown(all, picks, *hi)
	centerCheck(all, *hi, cal, calOK)
	boardChecks(picks, all)
	overWatch(all, picks, *hi, *minEdge)
	printOffMarket(offMarket)
	printCombos(comboPlays, comboSummary, *comboBar)
	var v2Plays []scored
	var v2Overs []OverWatch
	var v2Meta *V2Info
	if *useV2 && gid == 0 {
		rules := v2Rules{ProbabilityFirst: rotations != nil && rotations.contextual, Hi: *hi, MinEdge: *minEdge, MaxGame: *maxGame, MaxPlayer: *maxPlayer, Gates: v2gates, MinBooks: *v2Books, KeepDisagree: *v2Keep, EdgeBar: *v2Edge, MaxJuice: *v2Juice}
		if rotations != nil {
			rules.EdgeBar = 0
		}
		if rotations != nil {
			_, settledFile := rotation.Files(rotations.policy())
			history, err := picklog.LoadSettled(filepath.Join(*dir, settledFile))
			if err != nil {
				fatal(fmt.Errorf("V2 evidence: %w", err))
			}
			v2gates = rotationConfidence(history, *date, time.Now().UTC())
			rules.Gates = v2gates
		}
		var drops V2Drops
		v2Plays, drops = v2Select(v2all, rules)
		captureSelection(rotationRecords, v2all, v2Plays, rules)
		v2Overs = v2OversWatch(v2all, v2Plays, rules, 12)
		v2Meta = v2Info(v2fix, *v2Weight, *hi, *comboBar, v2model, v2all, v2Plays, drops, v2gates)
		v2Meta.Funnel = v2SelectionFunnel(v2all,v2Plays,rules)
		v2Meta.Watch = len(v2Overs)
		v2Meta.Keep, v2Meta.EdgeBar, v2Meta.MaxJuice = *v2Keep, rules.EdgeBar, *v2Juice
		if rotations != nil {
			v2Meta.Policy = rotations.policy()
		}
		printV2(v2fix, v2Meta, v2Plays, v2Combos)
	}
	fmt.Printf("skipped: %d no game info, %d player not on a team playing today, %d too little history, %d not enough minutes, %d ruled out, %d with no price on one side\n\n",
		skip.noGame, skip.noTeam, skip.noHistory, skip.minutes, skip.out, skip.noPrice)

	show := picks
	if *showAll {
		show = append([]scored(nil), all...)
		for i := range show {
			// The all-lines view is for inspection: nothing in it is staked unless it is a posted pick.
			if show[i].Prob < *hi || show[i].Edge < *minEdge {
				show[i].Units = 0
			}
		}
		sort.Slice(show, func(i, j int) bool { return show[i].Prob > show[j].Prob })
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "game\ttier\tplayer\tteam\tstat\tpick\tline\tprob\tedge\tunits\tbook\todds\tproj\tmin\twhy")
	for _, s := range show {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%.1f\t%.1f%%\t%+.1f%%\t%.2f\t%s\t%s\t%.1f\t%.0f\t%s\n",
			s.Matchup, s.Tier, s.Player, s.Team, s.Stat, s.Side, s.Line, 100*s.Prob, 100*s.Edge, s.Units, s.Vendor, oddsStr(s.Odds), s.ProjMean, s.ProjMin, s.Why)
	}
	tw.Flush()

	csvPath := filepath.Join(*dir, fmt.Sprintf("picks_%s.csv", *date))
	if err := writeCSV(csvPath, picks); err != nil {
		fatal(err)
	}
	fmt.Printf("\nSaved %d picks to %s.\n", len(picks), csvPath)

	if !*noLog && gid == 0 && len(projLog) > 0 {
		var entries []projlog.Entry
		for _, e := range projLog {
			entries = append(entries, *e)
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].PlayerID < entries[j].PlayerID })
		if err := projlog.Save(filepath.Join(*dir, "projlog.jsonl"), entries); err != nil {
			fmt.Println("note: could not save data/projlog.jsonl:", err)
		} else {
			fmt.Printf("Saved the projections for all %d players scored to data/projlog.jsonl (go run ./cmd/livecheck compares them with what happened).\n", len(entries))
		}
	}

	if !*noLog && gid == 0 {
		if err := saveSideAudit(*dir, *date, all, picks, *hi, *minEdge); err != nil {
			fatal(err)
		}
		extra := moreCandidates(picks, all, 8, 2)
		var ctx []GameCtx
		for id, c := range consensus {
			if g, ok := games[id]; ok && c.HasSpread && c.HasTotal && g.HomeAbbr != "" {
				ctx = append(ctx, GameCtx{GameID: id, Home: g.HomeAbbr, Visitor: g.VisitorAbbr, SpreadHome: c.SpreadHome, Total: c.Total})
			}
		}
		sort.Slice(ctx, func(i, j int) bool { return ctx[i].GameID < ctx[j].GameID })
		series, _ := props.LineSeries(propsPath)
		moves := buildMoves(series, picks, extra)
		news := buildNews(b, ix.Name, games, out, statuses, *date)
		overs := overWatchRows(all, picks, offMarket, *hi, *minEdge, 12)
		if err := writeMore(*dir, *date, extra, ctx, moves, news, overs, comboEntries(*date, comboDisplay(comboPlays, comboWatch)), comboInfo(comboSummary, len(comboPlays), *comboBar), runAt.Format(time.RFC3339Nano)); err != nil {
			fmt.Println("note: could not save data/more.json:", err)
		} else {
			fmt.Printf("Saved %d more plays for the site's \"More plays\" button to %s.\n", len(extra), filepath.Join(*dir, "more.json"))
		}
	}

	if !*noLog && gid == 0 && len(comboMarkets) > 0 {
		if err := lineslog.SaveComboMarket(*dir, *date, comboMarkets); err != nil {
			fatal(err)
		}
	}
	if !*noLog && gid == 0 && len(replayRows) > 0 {
		checkpoint, err := replay.Checkpoint(*dir, m)
		if err != nil {
			fatal(err)
		}
		var records []replay.Record
		for key, r := range replayRows {
			r.ModelID = checkpoint
			r.P2 = marketRows[key].P2
			records = append(records, r)
		}
		sort.Slice(records, func(i, j int) bool {
			a, b := records[i], records[j]
			if a.Row.G.GameID != b.Row.G.GameID {
				return a.Row.G.GameID < b.Row.G.GameID
			}
			if a.Row.G.PlayerID != b.Row.G.PlayerID {
				return a.Row.G.PlayerID < b.Row.G.PlayerID
			}
			return a.Stat < b.Stat
		})
		if err := replay.Append(*dir, *date, records); err != nil {
			fatal(err)
		}
	}
	if !*noLog && gid == 0 && len(marketRows) > 0 {
		series, _ := props.LineSeries(propsPath)
		mkt, off := linesLogRows(*date, marketRows, series, offMarket, time.Now().UTC().Format(time.RFC3339), games)
		if err := lineslog.SaveMarket(*dir, *date, mkt); err != nil {
			fmt.Println("note: could not save the all-lines log:", err)
		} else if n, err := lineslog.AppendOff(*dir, off); err != nil {
			fmt.Println("note: could not save the off-market log:", err)
		} else {
			fmt.Printf("Logged %d lines at the market median to data/lines/market_%s.jsonl and %d new off-market lines to data/lines/offmarket.jsonl (graded by `go run ./cmd/lines`).\n", len(mkt), *date, n)
		}
	}

	if !*noLog && gid == 0 && *useV2 {
		pe, ce := v2Entries(*date, v2Plays, ""), v2Entries(*date, v2Combos, comboTier)
		f := V2File{Date: *date, At: runAt.Format(time.RFC3339Nano), Plays: pe, Combos: ce,
			ComboInfo: comboInfo(v2ComboSummary, len(v2Combos), *comboBar), Info: v2Meta, Overs: v2Overs}
		if err := writeV2(*dir, f); err != nil {
			fmt.Println("note: could not save data/v2.json:", err)
		}
		if len(pe)+len(ce) > 0 {
			logName := "v2log.jsonl"
			if rotations != nil {
				logName, _ = rotation.Files(rotations.policy())
			}
			n, err := picklog.Append(filepath.Join(*dir, logName), append(pe, ce...))
			if err != nil {
				fatal(err)
			}
			fmt.Printf("Logged %d new V2 plays to %s (graded by `go run ./cmd/v2 settle`; the V2 test page shows them).\n", n, filepath.Join(*dir, logName))
		}
		if rotations != nil {
			captureDir := filepath.Join(*dir, rotation.EvidenceDirectory(rotations.policy()))
			checkpoint, err := replay.Checkpoint(captureDir, m)
			if err != nil {
				fatal(err)
			}
			for i := range rotationRecords {
				rotationRecords[i].ModelID = checkpoint
			}
			if err = replay.Append(captureDir, *date, rotationRecords); err != nil {
				fatal(err)
			}
			if rotations.policy() == rotation.GuardedPolicy {
				n3, skipped3, e3 := captureV3(*dir, *date, m, rotationRecords, v3ComboLines)
				if e3 != nil {
					fmt.Println("note: V3 capture unavailable:", e3)
				} else {
					fmt.Printf("V3: %d new frozen questions, %d ineligible; V2 unchanged.\n", n3, skipped3)
				}
				if os.Getenv("WRAITH_FAST_SKIP_V22") != "1" {
                n, skipped, err := captureV22Shadow(*dir, m, rotationRecords, time.Now().UTC())
				if err != nil {
					fmt.Println("note: V2.2 shadow capture unavailable:", err)
				} else {
					fmt.Printf("V2.2 minutes shadow: %d frozen forecasts, %d ineligible; live picks unchanged.\n", n, skipped)
				}
                } else { fmt.Println("Fast: deferring V2.2 research simulation to full runs") }
			}
			if len(fallbackRecords) > 0 {
				shadowDir := filepath.Join(*dir, rotation.EvidenceDirectory(rotation.FallbackPolicy))
				id, err := replay.Checkpoint(shadowDir, m)
				if err != nil {
					fatal(err)
				}
				for i := range fallbackRecords {
					fallbackRecords[i].ModelID = id
				}
				if err := replay.Append(shadowDir, *date, fallbackRecords); err != nil {
					fatal(err)
				}
				fmt.Printf("Captured %d absence-fallback shadow questions; active board unchanged.\n", len(fallbackRecords))
			}
			if err = writeRotationEvidence(*dir, *date, runAt, rotations); err != nil {
				fatal(err)
			}
		}
	}

	if !*noLog && gid == 0 && len(comboPlays) > 0 {
		n, err := picklog.Append(filepath.Join(*dir, "combolog.jsonl"), comboEntries(*date, comboPlays))
		if err != nil {
			fatal(err)
		}
		fmt.Printf("Logged %d new combo plays to %s (graded by `go run ./cmd/combos settle`, kept apart from the pick record).\n", n, filepath.Join(*dir, "combolog.jsonl"))
	}

	if !*noLog && gid == 0 {
		now := time.Now().UTC()
		var current []picklog.Entry
		for _, s := range picks {
			if !props.BeforeTip(s.Tip, now) {
				continue
			}
			current = append(current, boardEntry(*date, s, now))
		}
		snapshot := boardstate.Snapshot{Date: *date, At: runAt.Format(time.RFC3339Nano), Plays: current,
			Status: boardstate.Status{ScheduleComplete: scheduleComplete, ScheduleCapturedAt: scheduleCapturedAt, ScheduleGames: len(games), ScoredAt: runAt.Format(time.RFC3339), QuotesRead: beforeFilter, UsableQuotes: len(lines), UnsafeOrDuplicate: unsafeOrDuplicate, ConflictingBooks: conflictingBooks, OffConsensus: offConsensus, CaptureMaxAgeSeconds: int(maxCaptureAge.Seconds()), PriceMaxAgeSeconds: int(maxQuoteAge.Seconds()), MinBooks: *minMarketBooks, MaxMarketGap: *maxMarketGap}}
		feedCount := map[string]int{}
		for _, l := range lines {
			source := "BALLDONTLIE"
			if strings.HasPrefix(l.Vendor, "sgo/") {
				source = "SportsGameOdds"
			}
			feedCount[source]++
		}
		for _, source := range []string{"BALLDONTLIE", "SportsGameOdds"} {
			snapshot.Status.Feeds = append(snapshot.Status.Feeds, boardstate.Feed{Name: source, Quotes: feedCount[source]})
		}
		snapshot.Games = slateGames(games)
		previous, loadErr := boardstate.Load(*dir)
		if loadErr == nil {
			snapshot = boardstate.PreserveStarted(snapshot, previous, now)
		}

		if err := boardstate.Save(*dir, snapshot); err != nil {
			fatal(err)
		}
	}
	if !*noLog && len(picks) > 0 {
		recordRun(*dir, *date, picks, all, out, *hi, *minEdge)
		var entries []picklog.Entry
		for _, s := range picks {
			if s.Tier == "LEAN" {
				continue
			}
			entries = append(entries, picklog.Entry{
				Date: *date, GameID: s.GameID, PlayerID: s.PlayerID, Player: s.Player, Stat: string(s.Stat),
				Team: s.Team, Matchup: s.Matchup, Edge: s.Edge, Side: s.Side, Line: s.Line, Odds: s.Odds, Book: s.Vendor, Prob: s.Prob, ProbRaw: s.ProbRaw,
				Availability: s.Availability, ProjMean: s.ProjMean, ProjMin: s.ProjMin, Units: s.Units, Tier: s.Tier, Why: s.Why, Tip: s.Tip, Dist: s.Dist, QuoteAt: s.QuoteAt, SourceUpdatedAt: s.SourceUpdatedAt, AuditVersion: s.AuditVersion, MarketMedian: s.MarketMedian, BookCount: s.BookCount, BookQuotes: s.BookQuotes, CaptureMaxAgeSeconds: s.CaptureMaxAgeSeconds, PriceMaxAgeSeconds: s.PriceMaxAgeSeconds,
			})
		}
		n, err := picklog.Append(filepath.Join(*dir, "picklog.jsonl"), entries)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("Logged %d new picks to %s (the permanent record; never edit it).\n", n, filepath.Join(*dir, "picklog.jsonl"))
	}
	fmt.Println("Re-run close to tip-off: lineups and injuries change, and the lines move.")
}

// statBreakdown shows, per stat, how many lines were scored and how many cleared each hurdle, so a
// missing stat can be traced to its cause: no lines pulled, probabilities hugging 50%, or the
// edge rule rejecting them.
func statBreakdown(all, picks []scored, hi float64) {
	fmt.Println("by stat:   lines scored | prob >= bar | + edge ok (posted before caps) | on board | strongest prob | avg (projection - line) | share of lines where projection is under the line")
	for _, st := range data.Stats {
		var n, bar, board int
		best := 0.0
		for _, s := range all {
			if s.Stat != st {
				continue
			}
			n++
			if s.Prob >= hi {
				bar++
			}
			if s.Prob > best {
				best = s.Prob
			}
		}
		for _, s := range picks {
			if s.Stat == st && s.Tier != "LEAN" {
				board++
			}
		}
		edgeOK := 0
		for _, s := range all {
			if s.Stat == st && s.Prob >= hi && s.Edge >= 0.01 {
				edgeOK++
			}
		}
		var gap float64
		var below, seen int
		pl := map[[2]int]bool{}
		for _, s := range all {
			k := [2]int{s.PlayerID, data.StatIndex(s.Stat)}
			if s.Stat != st || pl[k] {
				continue
			}
			pl[k] = true
			gap += s.ProjMean - s.Line
			seen++
			if s.ProjMean < s.Line {
				below++
			}
		}
		avgGap, shareBelow := 0.0, 0.0
		if seen > 0 {
			avgGap, shareBelow = gap/float64(seen), 100*float64(below)/float64(seen)
		}
		fmt.Printf("  %-9s %5d | %4d | %4d | %3d | %.1f%% | %+.2f | %.0f%%\n", st, n, bar, edgeOK, board, 100*best, avgGap, shareBelow)
	}
	fmt.Println()
}

// addWatchlist adds the strongest lines for stats that rarely clear the edge rule (points, in the
// backtest), so they can still be seen and tracked. They are PAPER: the price already reflects
// the lean, so they are not bets.
func addWatchlist(picks, all []scored, stats string, top, perPlayer int) []scored {
	if strings.TrimSpace(stats) == "" || top <= 0 {
		return picks
	}
	have := map[[3]int]bool{}
	perPlr := map[int]int{}
	for _, s := range picks {
		have[[3]int{s.PlayerID, data.StatIndex(s.Stat), 0}] = true
		perPlr[s.PlayerID]++
	}
	cands := bestLinePerPick(all)
	sort.Slice(cands, func(i, j int) bool { return cands[i].Prob > cands[j].Prob })
	for _, name := range strings.Split(stats, ",") {
		st := data.Stat(strings.TrimSpace(name))
		n := 0
		for _, c := range cands {
			if c.Stat != st || n >= top || have[[3]int{c.PlayerID, data.StatIndex(c.Stat), 0}] || perPlr[c.PlayerID] >= perPlayer {
				continue
			}
			have[[3]int{c.PlayerID, data.StatIndex(c.Stat), 0}] = true
			perPlr[c.PlayerID]++
			c.Tier, c.Units = "PAPER", 0
			picks = append(picks, c)
			n++
		}
	}
	return picks
}

// moveNote describes how the market line has moved since the first snapshot of the day, and whether
// that is toward or away from the pick. The feed has no bet counts, so the reason is not known:
// several books moving together is usually news, one book alone is usually stale or shaded.
func moveNote(mv props.Move, side string) string {
	t := "the first snapshot"
	if at, err := time.Parse(time.RFC3339, mv.FirstAt); err == nil {
		loc, lerr := time.LoadLocation("America/New_York")
		if lerr != nil {
			loc = time.Local
		}
		t = at.In(loc).Format("3:04 pm")
	}
	dir := "no net change"
	switch {
	case mv.To > mv.From:
		dir = "up"
	case mv.To < mv.From:
		dir = "down"
	}
	rel := "market line moved"
	if (side == "OVER" && mv.To > mv.From) || (side == "UNDER" && mv.To < mv.From) {
		rel = "market line moved with the pick"
	} else if mv.To != mv.From {
		rel = "market line moved against the pick"
	}
	return fmt.Sprintf("%s %.1f to %.1f since %s (%d of %d books changed, %d up %d down; %s)", rel, mv.From, mv.To, t, mv.Up+mv.Down, mv.Books, mv.Up, mv.Down, dir)
}

func addWhy(why, more string) string {
	if why == "" {
		return more
	}
	return why + "; " + more
}

func tierRank(t string) int {
	switch t {
	case "PICK":
		return 0
	case "CHECK":
		return 1
	case "PAPER":
		return 2
	}
	return 3
}

// boardChecks warns when the slate looks one-sided or the minutes projections look shifted as a
// whole. Neither is proof of a problem, but both are what a wrong shared input looks like (stale
// averages early in the season, say), and a board built on one wrong input loses together.
func boardChecks(picks, all []scored) {
	var under, firm int
	for _, s := range picks {
		if s.Tier == "LEAN" {
			continue
		}
		firm++
		if s.Side == "UNDER" {
			under++
		}
	}
	if firm >= 8 {
		share := float64(under) / float64(firm)
		if share >= 0.75 || share <= 0.25 {
			fmt.Printf("WARNING: %d of %d posted plays are on the same side (%s). A board this one-sided usually means one shared\n", max(under, firm-under), firm, map[bool]string{true: "UNDER", false: "OVER"}[share >= 0.5])
			fmt.Println("input is off (often minutes). Spot-check the biggest minutes cuts before posting, and stake smaller.")
		}
	}
	if len(all) >= 40 {
		seen := map[int]bool{}
		var sum float64
		var n int
		for _, s := range all {
			if seen[s.PlayerID] {
				continue
			}
			seen[s.PlayerID] = true
			sum += s.Shift
			n++
		}
		if mean := sum / float64(n); mean <= -2.5 || mean >= 2.5 {
			fmt.Printf("WARNING: projected minutes average %+.1f vs players' recent averages across %d players. Real games rarely shift\n", mean, n)
			fmt.Println("that much as a group (about -1 in a typical opening week), so the minutes model may be off today.")
		}
	}
	fmt.Println()
}

// sgoLines converts the SportsGameOdds snapshot, if any, into props.Line values by matching
// player names to players who have history and whose team plays today.
func sgoLines(dir, date string, b *feat.Builder, gameOf map[int]props.GameInfo) []props.Line {
	return sgoLinesFor(dir, date, b, gameOf, false)
}

// sgoLinesFor is sgoLines for the single stats (combos false) or for the combined stats (true).
func sgoLinesFor(dir, date string, b *feat.Builder, gameOf map[int]props.GameInfo, combos bool) []props.Line {
	path := filepath.Join(dir, "snapshots", fmt.Sprintf("sgo_%s.jsonl", date))
	load := sgo.LoadSnapshot
	if combos {
		load = sgo.LoadSnapshotCombos
	}
	pl, err := load(path)
	if err != nil || len(pl) == 0 {
		return nil
	}
	ix := b.Index()
	byName := map[string]int{}
	dup := map[string]bool{}
	for pid := range gameOf {
		n := sgo.NormName(ix.Name(pid))
		if _, seen := byName[n]; seen {
			dup[n] = true
		}
		byName[n] = pid
	}
	var out []props.Line
	for _, l := range pl {
		n := sgo.NormName(l.Name)
		pid, ok := byName[n]
		if !ok || dup[n] {
			continue
		}
		overAt, eo := time.Parse(time.RFC3339, l.OverUpdatedAt)
		underAt, eu := time.Parse(time.RFC3339, l.UnderUpdatedAt)
		captured, ec := time.Parse(time.RFC3339, l.CapturedAt)
		now := time.Now().UTC()
		if eo != nil || eu != nil || ec != nil || overAt.After(now) || underAt.After(now) || overAt.After(captured.Add(2*time.Minute)) || underAt.After(captured.Add(2*time.Minute)) {
			continue
		}
		eventStart, ee := time.Parse(time.RFC3339, l.EventStart)
		gameStart, eg := time.Parse(time.RFC3339, gameOf[pid].Start)
		if ee != nil || eg != nil || eventStart.Sub(gameStart) > 15*time.Minute || gameStart.Sub(eventStart) > 15*time.Minute {
			continue
		}
		out = append(out, props.Line{
			CapturedAt: l.CapturedAt, QuoteVerified: l.PairVerified, Period: l.Period,
			GameID: gameOf[pid].ID, PlayerID: pid, Vendor: "sgo/" + l.Book, Stat: l.Stat,
			Line: l.Line, OverOdds: l.OverOdds, UnderOdds: l.UnderOdds, UpdatedAt: l.UpdatedAt,
		})
	}
	return out
}

// why gives a short human reason for the projection.
func why(b *feat.Builder, ix interface{ Name(int) string }, row *feat.Row, pid int, stat data.Stat, pred predictor.Pred, team, oppTeam int, out map[int]string, date string) string {
	parts := whyContext(b, ix, row, stat, pred, team, oppTeam, out)
	if dr, ok := b.DefenseRank(pid, oppTeam, stat, date); ok {
		parts = append(parts, defenseNote(dr, stat))
	}
	return strings.Join(parts, "; ")
}

// whyContext is the part of the reason that does not depend on which single stat is meant: who is
// out on either side, a back-to-back, a minutes change. A combined stat (PRA and so on) uses it
// with a single stat for the back-to-back lookup, since it has no feature of its own.
func whyContext(b *feat.Builder, ix interface{ Name(int) string }, row *feat.Row, stat data.Stat, pred predictor.Pred, team, oppTeam int, out map[int]string) []string {
	var parts []string
	var names []string
	for _, pid := range b.RotationOf(team, row.G.Day) {
		if _, isOut := out[pid]; isOut {
			names = append(names, ix.Name(pid))
		}
	}
	if len(names) > 0 {
		parts = append(parts, "out: "+strings.Join(names, ", "))
	}
	var oppNames []string
	for _, pid := range b.RotationOf(oppTeam, row.G.Day) {
		if _, isOut := out[pid]; isOut {
			n := ix.Name(pid)
			if b.IsStarter(oppTeam, row.G.Day, pid) {
				n += " (starter)"
			}
			oppNames = append(oppNames, n)
		}
	}
	if len(oppNames) > 0 {
		parts = append(parts, "opponent out: "+strings.Join(oppNames, ", "))
	}
	ci, si := feat.FeatureIndex("b2b", stat)
	_ = si
	if ci >= 0 && row.X[ci] == 1 {
		parts = append(parts, "back-to-back")
	}
	if d := pred.Minutes - row.TypicalMinutes(); math.Abs(d) >= 3 {
		parts = append(parts, fmt.Sprintf("minutes %+.0f vs his normal", d))
	}
	return parts
}

// bestLinePerPick keeps, for each player, stat and side, the book offering the best price.
func bestLinePerPick(picks []scored) []scored {
	type key struct {
		player int
		stat   data.Stat
		side   string
	}
	best := map[key]scored{}
	var order []key
	for _, s := range picks {
		k := key{s.PlayerID, s.Stat, s.Side}
		cur, ok := best[k]
		if !ok {
			order = append(order, k)
		}
		if !ok || boardBefore(s, cur) {
			best[k] = s
		}
	}
	out := make([]scored, 0, len(order))
	for _, k := range order {
		out = append(out, best[k])
	}
	return out
}

// fillLeans tops up every game that has fewer than min plays with its best remaining lines
// (largest edge first, one line per player and stat, at most perPlayer per player). They are
// weaker than real picks, so they get 0 units and are labelled LEAN.
func fillLeans(picks, all []scored, games map[int]props.GameInfo, min, perPlayer int) []scored {
	cands := bestLinePerPick(all)
	sort.SliceStable(cands, func(i, j int) bool { return boardBefore(cands[i], cands[j]) })
	perGame, perPlr := map[int]int{}, map[int]int{}
	used := map[[2]int]bool{}
	for _, s := range picks {
		perGame[s.GameID]++
		perPlr[s.PlayerID]++
		used[[2]int{s.PlayerID, int(data.StatIndex(s.Stat))}] = true
	}
	for _, c := range cands {
		if perGame[c.GameID] >= min || perPlr[c.PlayerID] >= perPlayer {
			continue
		}
		k := [2]int{c.PlayerID, int(data.StatIndex(c.Stat))}
		if used[k] || c.Edge <= 0 || c.Far || c.Maybe != "" {
			continue // a fill-in play must at least beat the price; otherwise leave the game short
		}
		used[k] = true
		c.Tier, c.Units = "LEAN", 0
		perGame[c.GameID]++
		perPlr[c.PlayerID]++
		picks = append(picks, c)
	}
	for id := range games {
		if perGame[id] < min {
			fmt.Printf("note: game %d only has %d play(s); too few eligible lines for a player-prop market there yet\n", id, perGame[id])
		}
	}
	return picks
}

// capCorrelated limits picks per game and per player, keeping stronger estimated hit probabilities by default. Picks in the
// same game or on the same player tend to win and lose together, so posting everything
// concentrates risk.
func capCorrelated(picks []scored, perGame, perPlayer int) []scored {
	sort.SliceStable(picks, func(i, j int) bool { return boardBefore(picks[i], picks[j]) })
	games, players := map[int]int{}, map[int]int{}
	var out []scored
	for _, s := range picks {
		if games[s.GameID] >= perGame || players[s.PlayerID] >= perPlayer {
			continue
		}
		games[s.GameID]++
		players[s.PlayerID]++
		out = append(out, s)
	}
	return out
}

func oddsStr(o int) string {
	switch {
	case o == 0:
		return "-"
	case o > 0:
		return fmt.Sprintf("+%d", o)
	}
	return fmt.Sprintf("%d", o)
}

// writeCSV saves the board for a spreadsheet using the selected ranking policy, with percentages as
// plain numbers (62.3 means 62.3%) so Excel can sort and filter them.
func writeCSV(path string, in []scored) error {
	picks := append([]scored(nil), in...)
	sort.SliceStable(picks, func(i, j int) bool { return boardBefore(picks[i], picks[j]) })
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"rank", "prob_pct", "tier", "player", "team", "matchup", "stat", "pick", "line", "edge_pct", "units", "book", "odds", "proj_mean", "proj_minutes", "game", "why"})
	for i, s := range picks {
		w.Write([]string{
			fmt.Sprint(i + 1), fmt.Sprintf("%.1f", 100*s.Prob), s.Tier, s.Player, s.Team, s.Matchup, string(s.Stat), s.Side,
			fmt.Sprintf("%.1f", s.Line), fmt.Sprintf("%.1f", 100*s.Edge), fmt.Sprintf("%.2f", s.Units),
			s.Vendor, oddsStr(s.Odds),
			fmt.Sprintf("%.2f", s.ProjMean), fmt.Sprintf("%.1f", s.ProjMin), fmt.Sprint(s.GameID), s.Why,
		})
	}
	w.Flush()
	return w.Error()
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

// findGame resolves "-game" to one of today's games: a game id, or team abbreviations (any of
// "ORL", "ORL CHA", "ORL@CHA", "orl vs cha"). One abbreviation is enough if that team plays once.
func findGame(q string, games map[int]props.GameInfo) (int, error) {
	if id, err := strconv.Atoi(strings.TrimSpace(q)); err == nil {
		if _, ok := games[id]; ok {
			return id, nil
		}
		return 0, fmt.Errorf("game id %d is not on today's slate\n%s", id, slate(games))
	}
	tokens := strings.FieldsFunc(strings.ToUpper(q), func(r rune) bool {
		return !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
	})
	var hits []int
	for id, g := range games {
		ok := len(tokens) > 0
		for _, t := range tokens {
			if t == "VS" || t == "AT" {
				continue
			}
			if t != strings.ToUpper(g.HomeAbbr) && t != strings.ToUpper(g.VisitorAbbr) {
				ok = false
			}
		}
		if ok {
			hits = append(hits, id)
		}
	}
	sort.Ints(hits)
	switch len(hits) {
	case 1:
		return hits[0], nil
	case 0:
		return 0, fmt.Errorf("no game today matches %q\n%s", q, slate(games))
	}
	return 0, fmt.Errorf("%q matches more than one game; name both teams\n%s", q, slate(games))
}

func slate(games map[int]props.GameInfo) string {
	var ids []int
	for id := range games {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	var b strings.Builder
	b.WriteString("Today's games:\n")
	for _, id := range ids {
		g := games[id]
		v, h := g.VisitorAbbr, g.HomeAbbr
		if v == "" || h == "" {
			v, h = fmt.Sprintf("team %d", g.Visitor), fmt.Sprintf("team %d", g.Home)
		}
		fmt.Fprintf(&b, "  %s @ %s   (game id %d)\n", v, h, id)
	}
	return b.String()
}

// gameView prints one game's strongest lines: the best price for each player, stat and side,
// ranked by probability, with the tier it would get on the main board. Lines below the bar are
// marked LOOK: the model leans that way but not enough to post it.
func gameView(g props.GameInfo, c team.Consensus, all, picks []scored, staked map[data.Stat]bool, top int, hi, minEdge float64, date, dir string) {
	title := fmt.Sprintf("%s @ %s", g.VisitorAbbr, g.HomeAbbr)
	fmt.Printf("%s   %s   (game id %d)\n", title, date, g.ID)
	if c.HasSpread && c.HasTotal {
		fmt.Printf("market: %s %+.1f, total %.1f   (context only: the game-line model has no proven edge)\n", g.HomeAbbr, c.SpreadHome, c.Total)
	}
	type key struct {
		player int
		stat   data.Stat
		side   string
	}
	tier := map[key]string{}
	for _, p := range picks {
		tier[key{p.PlayerID, p.Stat, p.Side}] = p.Tier
	}
	cands := bestLinePerPick(all)
	sort.Slice(cands, func(i, j int) bool { return cands[i].Prob > cands[j].Prob })
	for i := range cands {
		if t, ok := tier[key{cands[i].PlayerID, cands[i].Stat, cands[i].Side}]; ok {
			cands[i].Tier = t
		} else {
			cands[i].Tier, cands[i].Units = "LOOK", 0
		}
	}
	posted := 0
	for _, s := range cands {
		if s.Tier != "LOOK" && s.Tier != "LEAN" {
			posted++
		}
	}
	fmt.Printf("%d lines scored; %d clear the %.0f%% bar and the %.0f%% edge rule (PICK/PAPER/CHECK); the rest are LOOK.\n",
		len(cands), posted, 100*hi, 100*minEdge)
	fmt.Println("Tiers: PICK staked | PAPER unproven stat or early-season team | CHECK confirm minutes/status/line | LOOK below the bar")
	fmt.Println()
	if len(cands) > top {
		cands = cands[:top]
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "tier\tplayer\tteam\tstat\tpick\tline\tprob\tedge\tunits\tbook\todds\tproj\tmin\twhy")
	for _, s := range cands {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%.1f\t%.1f%%\t%+.1f%%\t%.2f\t%s\t%s\t%.1f\t%.0f\t%s\n",
			s.Tier, s.Player, s.Team, s.Stat, s.Side, s.Line, 100*s.Prob, 100*s.Edge, s.Units, s.Vendor, oddsStr(s.Odds), s.ProjMean, s.ProjMin, s.Why)
	}
	tw.Flush()
	path := filepath.Join(dir, fmt.Sprintf("game_%s-%s_%s.csv", g.VisitorAbbr, g.HomeAbbr, date))
	if err := writeCSV(path, cands); err != nil {
		fatal(err)
	}
	fmt.Printf("\nSaved %s.\n", path)

	projectionTable(g, all, picks, staked, hi, minEdge, date, dir)
	fmt.Println("\nNothing from this view is logged; run the normal predict to log the day's plays.")
}

// projectionTable shows every player's projection against the market line with no gates: no
// 55% bar, no edge rule, no warm-up or stat restrictions. The probabilities are the same
// calibrated ones the board uses (pulled toward the book price), so a projection far above the
// line does not turn into a big number unless the history supports it. Each row says how much
// to trust it.
func projectionTable(g props.GameInfo, all, picks []scored, staked map[data.Stat]bool, hi, minEdge float64, date, dir string) {
	type key struct {
		player int
		stat   data.Stat
	}
	groups := map[key][]scored{}
	for _, s := range all {
		k := key{s.PlayerID, s.Stat}
		groups[k] = append(groups[k], s)
	}
	tier := map[key]string{}
	for _, p := range picks {
		if p.Tier == "LEAN" {
			continue
		}
		tier[key{p.PlayerID, p.Stat}] = p.Tier
	}
	var rows []scored
	for k, v := range groups {
		// Use the consensus line (the median across books) and the version of it closest to it.
		ls := make([]float64, len(v))
		for i, s := range v {
			ls[i] = s.Line
		}
		sort.Float64s(ls)
		med := ls[len(ls)/2]
		best := v[0]
		for _, s := range v[1:] {
			if math.Abs(s.Line-med) < math.Abs(best.Line-med) || (math.Abs(s.Line-med) == math.Abs(best.Line-med) && s.Edge > best.Edge) {
				best = s
			}
		}
		label := "coin flip: no lean"
		switch {
		case tier[k] != "":
			label = tier[k] + " (clears the bar)"
		case best.Prob >= hi && best.Edge >= minEdge:
			label = "clears the bar, left off the board by the per-game/per-player cap"
		case best.Prob >= hi:
			label = "clears the bar, but the price is not good enough"
		case best.Prob >= 0.52:
			label = "slight lean: inside the noise, not an edge"
		}
		if !staked[best.Stat] {
			label += "; stat unproven in backtest"
		}
		best.Tier = label
		rows = append(rows, best)
	}
	statRank := map[data.Stat]int{data.Points: 0, data.Rebounds: 1, data.Assists: 2, data.Threes: 3}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.ProjMin != b.ProjMin {
			return a.ProjMin > b.ProjMin
		}
		if a.Player != b.Player {
			return a.Player < b.Player
		}
		return statRank[a.Stat] < statRank[b.Stat]
	})
	fmt.Printf("\nPROJECTIONS, NO RESTRICTIONS: %s @ %s (one row per player and stat, at the consensus line, starters first)\n", g.VisitorAbbr, g.HomeAbbr)
	fmt.Println("prob is the calibrated chance of the leaning side. 'edge' compares it with the price you would pay.")
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "player\tteam\tstat\tproj\tline\tlean\tprob\tedge\tmin\tbook\todds\tread")
	for _, s := range rows {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%.1f\t%.1f\t%s\t%.1f%%\t%+.1f%%\t%.0f\t%s\t%s\t%s\n",
			s.Player, s.Team, s.Stat, s.ProjMean, s.Line, s.Side, 100*s.Prob, 100*s.Edge, s.ProjMin, s.Vendor, oddsStr(s.Odds), s.Tier)
	}
	tw.Flush()
	fmt.Println(`
HOW TO READ THIS HONESTLY
  - A projection above the line is not an edge. Books see the same stats, injuries and matchups; the
    backtest shows this model beats the book price by only a hair on average (about +0.0005 log loss
    per line), and its picks above 55% have not been proven profitable.
  - Only rebounds had a profitable backtest. Points and assists rows are shown for information; they
    are marked "stat unproven" and are never staked.
  - A 51-54% lean is inside the noise. Do not bet it because it is on this list.
  - Check minutes and status before betting anything: a wrong minutes projection is the most common cause of a miss.
  - Small stakes, and only on plays you would still like at the price you can actually get.`)
	path := filepath.Join(dir, fmt.Sprintf("game_%s-%s_%s_projections.csv", g.VisitorAbbr, g.HomeAbbr, date))
	if err := writeCSV(path, rows); err != nil {
		fatal(err)
	}
	fmt.Printf("\nSaved %s.\n", path)
}

// ordinal writes 1st, 2nd, 3rd, 4th and so on.
func ordinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("%d%s", n, suffix)
}

var statNoun = map[data.Stat]string{data.Points: "points", data.Rebounds: "rebounds", data.Assists: "assists", data.Threes: "3-pointers"}

// defenseNote says where the opponent's defense ranks against the player's position, for example
// "defense vs centers: 3rd-most rebounds allowed (+9%, of 30 teams)". The site reads this exact shape.
func defenseNote(dr feat.DefRank, stat data.Stat) string {
	kind, n := "most", dr.Rank
	if dr.Rank > dr.Of/2 {
		kind, n = "fewest", dr.Of-dr.Rank+1
	}
	note := fmt.Sprintf("defense vs %s: %s-%s %s allowed (%+.0f%%, of %d teams", feat.PosName(dr.Pos), ordinal(n), kind, statNoun[stat], 100*dr.Pct, dr.Of)
	if dr.Early {
		note += ", early season"
	}
	return note + ")"
}

// centerCheck explains a lopsided board. The posting bar is symmetric around 50% (Over at 55% or more,
// Under at 45% or less), but the calibrated probabilities are centred wherever the books and the
// calibration put them. When that centre sits below 50%, an Under needs a small move to qualify
// and an Over needs a large one, so Overs vanish even when the model is not biased at all.
func centerCheck(all []scored, hi float64, cal eval.Calibration, calOK bool) {
	if len(all) == 0 {
		return
	}
	var sum float64
	var overBar, underBar int
	for _, s := range all {
		pOver := s.Prob
		if s.Side == "UNDER" {
			pOver = 1 - s.Prob
		}
		sum += pOver
		if pOver >= hi {
			overBar++
		}
		if pOver <= 1-hi {
			underBar++
		}
	}
	mean := sum / float64(len(all))
	fmt.Printf("\ncentre check: the average final P(over) across %d lines is %.1f%%; %d lines reach the Over bar (%.0f%%), %d reach the Under bar (%.0f%%)\n",
		len(all), 100*mean, overBar, 100*hi, underBar, 100*(1-hi))
	if calOK {
		fmt.Println("  calibration (a negative intercept shifts every line toward Under before the model says anything):")
		for _, st := range data.Stats {
			c, ok := cal.ByStat[string(st)]
			if !ok {
				c = cal.Global
			}
			fmt.Printf("    %-9s intercept %+.3f, model weight %.2f, book weight %.2f\n", st, c.Intercept, c.Slope, c.Market)
		}
	}
	if mean < 0.48 {
		fmt.Printf("  the centre is %.1f points below 50%%: an Under needs a %.1f point move to post, an Over needs %.1f. That asymmetry, not a data fault, is what thins out the Overs.\n",
			100*(0.5-mean), 100*(mean-(1-hi)), 100*(hi-mean))
	}
}

// distMax is how far up the outcome curve goes: past the line and the usual range of the stat.
func distMax(st data.Stat, line, mean float64) int {
	hi := math.Max(line*2, mean*2.4) + 4
	if st == data.Threes {
		hi = math.Max(hi, 8)
	}
	return int(math.Ceil(hi))
}

// overWatch lists the strongest Overs of the day and says why each is or is not on the board, so a
// board with no Overs shows its reason: the probability, the price, or a cap.
func overWatch(all, picks []scored, hi, minEdge float64) {
	type key struct {
		pid  int
		stat data.Stat
	}
	on := map[key]bool{}
	for _, s := range picks {
		if s.Side == "OVER" {
			on[key{s.PlayerID, s.Stat}] = true
		}
	}
	var overs []scored
	for _, s := range bestLinePerPick(all) {
		if s.Side == "OVER" {
			overs = append(overs, s)
		}
	}
	if len(overs) == 0 {
		fmt.Println("OVERS: no line leans Over at all today.")
		fmt.Println()
		return
	}
	sort.Slice(overs, func(i, j int) bool { return overs[i].Edge > overs[j].Edge })
	reach, edgeOK := 0, 0
	for _, s := range overs {
		if s.Prob >= hi {
			reach++
			if s.Edge >= minEdge {
				edgeOK++
			}
		}
	}
	fmt.Printf("OVERS: %d lines lean Over; %d reach %.0f%%; %d of those also clear the %.1f%% edge rule. Strongest by edge:\n", len(overs), reach, 100*hi, edgeOK, 100*minEdge)
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "player\tteam\tstat\tline\tprob\tedge\todds\tproj\tmin\tstatus")
	n := 0
	for _, s := range overs {
		if n == 10 {
			break
		}
		status := "on the board"
		switch {
		case on[key{s.PlayerID, s.Stat}]:
		case s.Prob < hi:
			status = fmt.Sprintf("probability %.0f%% is under the %.0f%% bar", 100*s.Prob, 100*hi)
		case s.Edge < minEdge:
			status = fmt.Sprintf("price: edge %+.1f%% at %s is under the %.1f%% rule", 100*s.Edge, oddsStr(s.Odds), 100*minEdge)
		default:
			status = "cleared everything; lost its place to stronger plays or a per-game cap"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%.1f\t%.1f%%\t%+.1f%%\t%s\t%.1f\t%.0f\t%s\n", s.Player, s.Team, s.Stat, s.Line, 100*s.Prob, 100*s.Edge, oddsStr(s.Odds), s.ProjMean, s.ProjMin, status)
		n++
	}
	tw.Flush()
	fmt.Println()
}

// offRow is a book whose line sits a point or more away from the market median. Under at a high line
// and Over at a low line are the same kind of opportunity: the book is off the market, and the side
// the gap favours is cheaper than everywhere else.
type offRow struct {
	PlayerID              int
	Player, Team, Matchup string
	Stat                  data.Stat
	Side                  string
	Line, Median, Gap     float64
	Books                 int
	Vendor                string
	Odds                  int
	Prob, Edge, Proj      float64
}

func printOffMarket(rows []offRow) {
	// keep the best-priced row per player, stat and side
	type key struct {
		pid  int
		stat data.Stat
		side string
	}
	best := map[key]offRow{}
	for _, r := range rows {
		k := key{r.PlayerID, r.Stat, r.Side}
		if cur, ok := best[k]; !ok || r.Edge > cur.Edge {
			best[k] = r
		}
	}
	var out []offRow
	var nOver, nUnder int
	for _, r := range best {
		out = append(out, r)
		if r.Side == "OVER" {
			nOver++
		} else {
			nUnder++
		}
	}
	if len(out) == 0 {
		fmt.Println("OFF-MARKET LINES: no book is a point or more away from its market median today.")
		fmt.Println()
		return
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Gap != out[j].Gap {
			return out[i].Gap > out[j].Gap
		}
		return out[i].Edge > out[j].Edge
	})
	fmt.Printf("OFF-MARKET LINES: %d Over (a book's line is low) and %d Under (a book's line is high), a point or more from the market median across 4+ books.\n", nOver, nUnder)
	fmt.Println("On 10-26 plays priced off an outlier line hit 74% (26 of 35) against 55% for everything else, so they are the strongest signal on the board. One day is a small sample.")
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "side\tplayer\tteam\tstat\tbook line\tmedian\tbooks\tbook\todds\tmodel\tedge\tproj\tmodel agrees")
	n := 0
	for _, r := range out {
		if n == 25 {
			break
		}
		agree := "yes"
		if r.Prob < 0.5 {
			agree = "no"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%.1f\t%.1f\t%d\t%s\t%s\t%.0f%%\t%+.1f%%\t%.1f\t%s\n", r.Side, r.Player, r.Team, r.Stat, r.Line, r.Median, r.Books, r.Vendor, oddsStr(r.Odds), 100*r.Prob, 100*r.Edge, r.Proj, agree)
		n++
	}
	tw.Flush()
	fmt.Println()
}

func boardEntry(date string, s scored, at time.Time) picklog.Entry {
	return picklog.Entry{Date: date, LoggedAt: at.Format(time.RFC3339), GameID: s.GameID, PlayerID: s.PlayerID, Player: s.Player, Team: s.Team, Matchup: s.Matchup,
		Stat: string(s.Stat), Side: s.Side, Line: s.Line, Odds: s.Odds, Book: s.Vendor, Prob: s.Prob, ProbRaw: s.ProbRaw, Rotation: s.Rotation, Availability: s.Availability, ProjMean: s.ProjMean, ProjMin: s.ProjMin, Units: s.Units, Tier: s.Tier, Why: s.Why, Tip: s.Tip, Edge: s.Edge, Dist: s.Dist,
		Period: "game", QuoteAt: s.QuoteAt, SourceUpdatedAt: s.SourceUpdatedAt, AuditVersion: s.AuditVersion, MarketMedian: s.MarketMedian, BookCount: s.BookCount, BookQuotes: s.BookQuotes, CaptureMaxAgeSeconds: s.CaptureMaxAgeSeconds, PriceMaxAgeSeconds: s.PriceMaxAgeSeconds}
}
