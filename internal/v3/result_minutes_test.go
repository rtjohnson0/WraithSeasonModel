package v3

import (
	"encoding/json"
	"os"
	"path/filepath"
	"propsmodel/internal/data"
	"propsmodel/internal/picklog"
	"testing"
)

func TestPublicResultKeepsActualMinutesAndWithholdsReview(t *testing.T) {
	dir := t.TempDir()
	f := fixture(t, data.Points, 17.5)
	if _, err := Append(dir, []Forecast{f}); err != nil {
		t.Fatal(err)
	}
	minutes := 31.5
	grade := picklog.Settled{Entry: f.Entry, Result: "WIN", Actual: 24, SettlementVersion: 1, SourceHash: "matching-final", SourceFetchedAt: "2026-12-11T04:00:00Z", SourceGameID: f.GameID, SourcePlayerID: f.PlayerID, SourceDate: f.Date}
	if f.Side == "UNDER" {
		grade.Result = "LOSS"
	}
	write := func() {
		b, err := json.Marshal(Result{Forecast: f, Grade: grade, ActualMinutes: &minutes})
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, SettledFile), append(b, '\n'), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write()
	r, err := ReportFor(dir, f.Date)
	if err != nil || len(r.Props) != 1 || r.Props[0].ActualMinutes == nil || *r.Props[0].ActualMinutes != 31.5 {
		t.Fatal(r, err)
	}
	grade.Result = "REVIEW"
	write()
	r, err = ReportFor(dir, f.Date)
	if err != nil || r.Props[0].ActualMinutes != nil || r.Props[0].Actual != nil {
		t.Fatal("unverified actual leaked", r, err)
	}
}
