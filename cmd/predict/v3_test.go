package main

import (
	"propsmodel/internal/data"
	"propsmodel/internal/props"
	"propsmodel/internal/replay"
	"testing"
)

func TestV3CombosRequirePlayerFeaturesAndRealPairedQuotes(t *testing.T) {
	rs := []replay.Record{{Stat: data.Points, Row: replay.Row{G: data.PlayerGame{GameID: 7, PlayerID: 1}}}}
	lines := []props.Line{{GameID: 7, PlayerID: 1, Stat: data.PR, Line: 20.5, OverOdds: -110, UnderOdds: -110, Vendor: "a"}, {GameID: 7, PlayerID: 1, Stat: data.PR, Line: 21.5, OverOdds: -110, UnderOdds: -110, Vendor: "b"}, {GameID: 7, PlayerID: 1, Stat: data.PR, Line: 22.5, OverOdds: -110, UnderOdds: -110, Vendor: "c"}, {GameID: 7, PlayerID: 2, Stat: data.PR, Line: 20.5, OverOdds: -110, UnderOdds: -110, Vendor: "a"}, {GameID: 7, PlayerID: 1, Stat: data.PA, Line: 20.5, OverOdds: -110, Vendor: "a"}}
	out := v3Sources(rs, lines)
	if len(out) != 2 || out[1].Stat != data.PR || out[1].Line != 21.5 || out[1].BookCount != 3 {
		t.Fatal(out)
	}
}
