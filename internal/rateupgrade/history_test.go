package rateupgrade

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"propsmodel/internal/picklog"
	"propsmodel/internal/rotation"
	"testing"
)

func TestHistoryRejectsMismatchedGradesAndUnmatchedFinals(t *testing.T) {
	dir := t.TempDir()
	raw := []byte(`{"_stats_fetched_at":"2026-11-02T04:00:00Z","min":"30:00","pts":20,"reb":5,"ast":4,"fg3m":2,"game":{"id":1,"date":"2026-11-01","status":"Final"},"player":{"id":2}}`)
	h := sha256.Sum256(raw)
	hash := hex.EncodeToString(h[:])
	if e := os.WriteFile(filepath.Join(dir, "stats_2026.jsonl"), append(raw, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
	s := picklog.Settled{Entry: picklog.Entry{Date: "2026-11-01", GameID: 1, PlayerID: 2, LoggedAt: "2026-11-01T18:00:00Z", Tip: "2026-11-01T23:00:00Z", QuoteAt: "2026-11-01T17:59:00Z", SourceUpdatedAt: "2026-11-01T17:59:00Z", Period: "game", Stat: "points", Side: "OVER", Line: 18.5, Prob: .6, ProjMin: 29, AuditVersion: 2, Rotation: &rotation.Context{Policy: rotation.GuardedPolicy}}, SourceFetchedAt: "2026-11-02T04:00:00Z", SettlementVersion: 1, SourceHash: hash, SourceGameID: 1, SourcePlayerID: 2, SourceDate: "2026-11-01", Result: "WIN", Actual: 20}
	write := func() {
		b, e := json.Marshal(s)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(filepath.Join(dir, "v2_guardedsettled.jsonl"), append(b, '\n'), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write()
	rows, _, e := LoadHistory(dir)
	if e != nil || len(rows) != 1 || rows[0].ActualMinutes != 30 {
		t.Fatal(rows, e)
	}
	s.Actual = 21
	write()
	rows, _, e = LoadHistory(dir)
	if e != nil || len(rows) != 0 {
		t.Fatal("accepted incorrect actual", rows, e)
	}
	s.Actual = 20
	s.Result = "LOSS"
	write()
	rows, _, _ = LoadHistory(dir)
	if len(rows) != 0 {
		t.Fatal("accepted wrong grade")
	}
	s.Result = "WIN"
	s.SourceHash = "wrong"
	write()
	rows, _, _ = LoadHistory(dir)
	if len(rows) != 0 {
		t.Fatal("accepted missing exact final")
	}
}
