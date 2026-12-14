package v3

import (
	"fmt"
	"math"
	"propsmodel/internal/data"
	"propsmodel/internal/gameboard"
	"propsmodel/internal/gamepace"
	"testing"
	"time"
)

func TestOpponentAdjustedRatingsUseOnlyAvailableEarlierGames(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, "2026-12-10T18:00:00Z")
	games := map[int]gamepace.Game{}
	for i := 0; i < 240; i++ {
		d := fmt.Sprintf("2026-11-%02d", 1+i%24)
		home, away := 1+i%4, 1+(i+1)%4
		players := map[int]data.PlayerGame{}
		for p := 1; p <= 10; p++ {
			players[p] = data.PlayerGame{SourceFetchedAt: d + "T23:59:00Z", SourceFinal: true, AnalyticsReady: true, BoxScoreComplete: true}
		}
		games[i+1] = gamepace.Game{ID: i + 1, Date: d, Home: home, Away: away, Pace: 100, HomeEff: 1.12 + .01*float64(home), AwayEff: 1.10 + .01*float64(away), Players: players}
	}
	s := strengthFor(games, "2026-12-10", at, 1, 2, 100)
	if !s.Available || s.Games != 240 || s.Home.Games < 8 || !finite(s.RatingMargin) || s.Through >= "2026-12-10" {
		t.Fatal(s)
	}
	future := games[1]
	future.ID = 999
	future.Date = "2026-12-10"
	future.HomeEff = 5
	games[999] = future
	same := strengthFor(games, "2026-12-10", at, 1, 2, 100)
	if math.Abs(same.RatingMargin-s.RatingMargin) > 1e-8 || same.Games != s.Games {
		t.Fatal("same-day rating leaked")
	}
}
func TestConditionalMarginNeedsCoveredBandsAndExactSpreadValidation(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, "2026-12-10T18:00:00Z")
	rows, actual := scoreRows()
	m := conditionalMargin(rows, "2026-12-10", at, 5, 100, 13)
	if !m.Active || m.Games != 100 || m.Dates != 20 || m.CandidateSigma < 11 {
		t.Fatal(m)
	}
	thin := conditionalMargin(rows[:5], "2026-12-10", at, 5, 100, 13)
	if thin.Active || thin.CandidateSigma != 13 {
		t.Fatal(thin)
	}
	for i := range rows {
		rows[i].Market = "spread"
		rows[i].Line = -5.5
	}
	c := studyNextSpreads(rows, actual, at)
	if c.Ready {
		t.Fatal("thin/worse cover validation promoted", c)
	}
	f := GameFit{MarginSigma: 13, TotalSigma: 18}.Evidence(gameboard.Game{Margin: 5, Total: 220})
	f.Strength = &gameboard.StrengthEvidence{Applied: true}
	if f.Valid("2026-12-10") {
		t.Fatal("unvalidated applied rating accepted")
	}
}
