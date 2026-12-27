package analysis

import (
	"strings"
	"testing"
)

func TestComparison(t *testing.T) {
	var p Comparison
	update := func(depth int, info string) bool { return p.update(strings.Fields(info), Score{Depth: depth}) }
	if update(12, "multipv 1 pv d2d4") || update(11, "multipv 2 pv e2e4") || update(12, "multipv 2 lowerbound pv e2e4") {
		t.Fatal("accepted incomplete pair")
	}
	if !update(12, "multipv 2 pv e2e4") || p.Second.Move != "e2e4" {
		t.Fatal("missing completed pair")
	}
}

func TestAdvancedGrades(t *testing.T) {
	for _, tt := range []struct {
		side, base, want     string
		first, second, after int
	}{
		{"White", "Best", "Only Move", 500, 100, 500},
		{"Black", "Best", "Only Move", 950, 510, 950},
		{"Black", "Best", "Great", 950, 750, 950},
		{"White", "Best", "Best", 950, 900, 950},
		{"White", "Forced", "Forced", 950, 100, 950},
		{"Black", "Blunder", "Missed Chance", 980, 500, 480},
		{"White", "Blunder", "Blunder", 850, 500, 480},
		{"White", "Missed Win", "Missed Win", 980, 500, 480},
	} {
		scoreFor := func(n int) Score {
			if tt.side == "Black" {
				n = 1000 - n
			}
			return Score{Depth: 15, WDL: [3]int{n, 0, 1000 - n}, Unit: "cp"}
		}
		b := Evaluation{Best: "e2e4", Comparison: &Comparison{First: Line{Score: scoreFor(tt.first), Move: "e2e4"}, Second: Line{Score: scoreFor(tt.second), Move: "d2d4"}}}
		a := Evaluation{Position: Position{Move: b.Best}, Score: scoreFor(tt.after), Review: &Review{Side: tt.side, Label: tt.base}}
		if tt.base == "Blunder" || tt.base == "Missed Win" {
			a.Move = "d2d4"
			a.Review.Loss = .45
		}
		refine(b, &a, a)
		if a.Review.Label != tt.want {
			t.Errorf("%+v got %+v", tt, a.Review)
		}
	}
}

func TestEqualExchangeNotSacrifice(t *testing.T) {
	b := Evaluation{Position: Position{FEN: "4k3/8/2p5/3n4/8/2N5/8/4K3 w - - 0 1"}}
	a := Evaluation{Position: Position{Move: "c3d5"}, Best: "c6d5"}
	if sacrifice(b, a) {
		t.Fatal("equal exchange marked as a sacrifice")
	}
}
