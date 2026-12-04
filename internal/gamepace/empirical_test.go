package gamepace

import (
	"fmt"
	"testing"
)

func TestEmpiricalSpreadIsEarlierOnlyAndKeepsHandicapDirection(t *testing.T) {
	var rows []Replay
	for d := 1; d <= 25; d++ {
		for i := 0; i < 10; i++ {
			rows = append(rows, Replay{Date: fmt.Sprintf("2026-11-%02d", d), GameID: d*10 + i, Margin: 5, ActualMargin: 5})
		}
	}
	a := EmpiricalMargin(rows, "2026-11-26", 5, -4.5)
	b := EmpiricalMargin(rows, "2026-11-26", 5, -5.5)
	push := EmpiricalMargin(rows, "2026-11-26", 5, -5)
	if !a.Available || a.Over < .9 || b.Over > .1 || push.Available {
		t.Fatal(a, b, push)
	}
	rows = append(rows, Replay{Date: "2026-11-26", GameID: 999, Margin: 5, ActualMargin: -99})
	if EmpiricalMargin(rows, "2026-11-26", 5, -4.5) != a {
		t.Fatal("same-day result leakage")
	}
}
