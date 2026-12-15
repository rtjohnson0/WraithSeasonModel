package v3

import (
	"propsmodel/internal/data"
	"propsmodel/internal/props"
	"propsmodel/internal/rotation"
	"propsmodel/internal/settlement"
	"testing"
	"time"
)

func TestTransferUsesExactFrozenQuoteAndAvailableFinal(t *testing.T) {
	dir := t.TempDir()
	final(t, dir, false)
	ix, err := settlement.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	f := fixture(t, data.Assists, 4.5)
	f.Side = "OVER"
	f.Odds = -110
	f.ProbRaw = .6
	f.Prob = .55
	f.Rotation = &rotation.Context{Policy: rotation.GuardedPolicy}
	f.BookQuotes = []props.BookQuote{{Book: f.Book, Line: f.Line, OverOdds: -110, UnderOdds: -110, CapturedAt: f.QuoteAt, UpdatedAt: f.SourceUpdatedAt}}
	r := ix.Grade(f.Entry, 0)
	at, _ := time.Parse(time.RFC3339, "2026-12-12T12:00:00Z")
	if _, ok := transferObservation(r, "2026-12-12", at, ix); !ok {
		t.Fatal("verified exact ticket rejected", r)
	}
	changed := r
	changed.Line = 5.5
	if _, ok := transferObservation(changed, "2026-12-12", at, ix); ok {
		t.Fatal("different quoted line accepted")
	}
	changed = r
	changed.Prob = .7
	if _, ok := transferObservation(changed, "2026-12-12", at, ix); ok {
		t.Fatal("different blend accepted")
	}
	changed = r
	changed.SourceFetchedAt = "2026-12-13T04:00:00Z"
	if _, ok := transferObservation(changed, "2026-12-12", at, ix); ok {
		t.Fatal("future final accepted")
	}
	changed = r
	changed.Book = "sgo/test"
	if _, ok := transferObservation(changed, "2026-12-12", at, ix); ok {
		t.Fatal("different source copy accepted")
	}
}
func TestAvailableHistoryExcludesFutureAndIncompleteSources(t *testing.T) {
	at, _ := time.Parse(time.RFC3339, "2026-12-10T18:00:00Z")
	g := data.PlayerGame{Date: "2026-12-09", SourceFetchedAt: "2026-12-10T06:00:00Z", SourceFinal: true, BoxScoreComplete: true, AnalyticsReady: true}
	future := g
	future.SourceFetchedAt = "2026-12-11T06:00:00Z"
	today := g
	today.Date = "2026-12-10"
	incomplete := g
	incomplete.BoxScoreComplete = false
	if got := availableBefore([]data.PlayerGame{g, future, today, incomplete}, "2026-12-10", at.UnixNano()); len(got) != 1 {
		t.Fatal(got)
	}
}
