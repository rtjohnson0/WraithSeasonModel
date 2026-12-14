package v3

import (
	"math"
	"propsmodel/internal/data"
	"testing"
)

func TestScoreThresholdRejectsDisagreementRatherThanThirdPlay(t *testing.T) {
	rows := []Forecast{}
	for i := 0; i < 6; i++ {
		f := fixture(t, data.Points, 17.5)
		f.PlayerID = i + 1
		f.Prob = .60
		f.Variants = map[string]float64{"minutes": .58, "context": .59, "opportunity": .60, "full": .60}
		rows = append(rows, f)
	}
	fragile := rows[0]
	fragile.PlayerID = 10
	fragile.Prob = .60
	fragile.Variants = map[string]float64{"minutes": .45, "context": .55, "opportunity": .58, "full": .60}
	rows = append(rows, fragile)
	check := rows[0]
	check.PlayerID = 11
	check.Tier = "CHECK"
	rows = append(rows, check)
	Rank(rows)
	main, lean, checks := 0, 0, 0
	for _, f := range rows {
		switch f.Tier {
		case "PAPER":
			main++
		case "LEAN":
			lean++
		case "CHECK":
			checks++
		}
		if f.Selection != SelectionPolicy {
			t.Fatal("new selection was not versioned")
		}
	}
	if main != 6 || lean != 1 || checks != 1 {
		t.Fatal(main, lean, checks)
	}
	if math.Abs(ModelScore(rows[0])-59) > 1e-8 {
		t.Fatal("score differs from UI formula")
	}
}
func TestMissingScoreNeverQualifiesAndEarlierForecastStaysValid(t *testing.T) {
	old := fixture(t, data.Points, 17.5)
	if !Valid(old) {
		t.Fatal("old forecast rejected")
	}
	bad := old
	bad.Variants = map[string]float64{"full": .7}
	rows := []Forecast{bad}
	Rank(rows)
	if rows[0].Tier == "PAPER" || finite(ModelScore(rows[0])) {
		t.Fatal("unknown agreement treated as strong")
	}
}
