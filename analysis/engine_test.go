package analysis

import (
	"strings"
	"testing"
)

func TestScore(t *testing.T) {
	f := strings.Fields("info depth 14 seldepth 19 score cp -125 wdl 10 90 900 nodes 1000")
	s, ok := score(f, true)
	if !ok || s.Value != 125 || s.WDL != [3]int{900, 90, 10} || s.Depth != 14 {
		t.Fatal(s)
	}
	if _, ok = score(f[:9], false); ok {
		t.Fatal("accepted incomplete WDL")
	}
}

func TestCompleteSearch(t *testing.T) {
	for _, compare := range []bool{false, true} {
		u := uciSession{exchange: func(_, _ string, read func([]string)) error {
			read(strings.Fields("info depth 13 multipv 1 score cp -35 wdl 5 908 87 pv e7e6"))
			read(strings.Fields("info depth 13 multipv 2 score cp -39 wdl 3 900 97 pv c7c5"))
			read(strings.Fields("info depth 14 multipv 1 score cp -40 lowerbound wdl 4 900 96 pv e7e5"))
			read(strings.Fields("info depth 15 multipv 1 score cp -30 upperbound wdl 9 910 81 pv e7e5"))
			read(strings.Fields("info depth 16 multipv 1 score cp -31 wdl 8 910 82"))
			read(strings.Fields("bestmove e7e5"))
			return nil
		}}
		e, err := searchPosition(u, 200, "position startpos moves e2e4", Position{FEN: "board b"}, compare)
		if err != nil || e.Best != "e7e6" || e.Value != 35 || e.Depth != 13 || e.WDL != [3]int{87, 908, 5} {
			t.Fatalf("compare=%v: %+v, %v", compare, e, err)
		}
		if compare && (e.Comparison == nil || e.Comparison.Second.Move != "c7c5") {
			t.Fatalf("missing pair: %+v", e)
		}
	}
}
