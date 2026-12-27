package analysis

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestTimedSearchWithoutInfo(t *testing.T) {
	const history = "position startpos moves e2e4 e7e5 f2f4 d8h4 g2g3"
	for _, tc := range []struct {
		name, first, retry string
		calls              int
	}{
		{"bare move", "", "info depth 10 score mate -1 wdl 0 0 1000 pv h4g3", 2},
		{"still missing", "", "", 2},
		{"no WDL", "info depth 5 score cp 10 pv h4g3", "", 1},
		{"bound", "info depth 5 score cp 10 lowerbound wdl 100 850 50 pv h4g3", "", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			u := uciSession{exchange: func(command, end string, read func([]string)) error {
				calls++
				want, line := history+"\ngo movetime 150", tc.first
				if calls == 2 {
					want, line = history+"\ngo nodes 50000", tc.retry
				}
				if calls > tc.calls || command != want || end != "bestmove" {
					t.Fatalf("unexpected search %q", command)
				}
				if line != "" {
					read(strings.Fields(line))
				}
				read(strings.Fields("bestmove h4g3"))
				return nil
			}}
			e, err := searchPosition(u, 150, history, Position{FEN: "board b"}, false)
			if calls != tc.calls || (err == nil) != (tc.retry != "") {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
			if err == nil && (e.Best != "h4g3" || e.Value != 1 || e.WDL[0] != 1000) {
				t.Fatal(e)
			}
		})
	}
}

func TestInterruptedSearchDoesNotRetry(t *testing.T) {
	calls := 0
	u := uciSession{exchange: func(_, _ string, read func([]string)) error {
		calls++
		read(strings.Fields("bestmove d7b8"))
		return context.Canceled
	}}
	if err := u.search("position startpos", 150, func([]string) {}); !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal(err, calls)
	}
}

func TestReviewSessionPreservesHistory(t *testing.T) {
	for _, tc := range []struct{ fen, moves, reply string }{
		{"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", "g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1 f6g8", "e2e4"},
		{"7k/P7/8/8/8/8/4P3/7K w - - 0 1", "a7a8n h8g7", "e2e4"},
	} {
		history := []Position{{FEN: tc.fen}}
		for _, move := range strings.Fields(tc.moves) {
			history = append(history, Position{Move: move})
		}
		history[len(history)-1].FEN = "board w"
		session := uciReview{millis: 150, session: uciSession{exchange: func(command, end string, read func([]string)) error {
			if command != "position fen "+tc.fen+" moves "+tc.moves+"\ngo movetime 150" {
				t.Fatal(command)
			}
			read(strings.Fields("info depth 12 score cp 10 wdl 100 850 50 pv " + tc.reply))
			read(strings.Fields("bestmove " + tc.reply))
			return nil
		}}}
		line, pair, err := session.Evaluate(history)
		if err != nil || pair != nil || line.Move != tc.reply || line.Value != 10 {
			t.Fatal(err, line, pair)
		}
	}
}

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

func TestReviewResultContract(t *testing.T) {
	pos := Position{FEN: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"}
	line := Line{Move: "e2e4", Score: Score{Unit: "cp", Depth: 12, WDL: [3]int{30, 955, 15}}}
	other := line
	other.Move = "d2d4"
	if err := validateResult(pos, line, &Comparison{First: line, Second: other}); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Line){
		func(l *Line) { l.Move = "d2d6" },
		func(l *Line) { l.Move = line.Move },
		func(l *Line) { l.Depth-- },
		func(l *Line) { l.WDL = [3]int{} },
	} {
		bad := other
		change(&bad)
		if err := validateResult(pos, line, &Comparison{First: line, Second: bad}); err == nil {
			t.Fatal("accepted", bad)
		}
	}
}

func TestRoundedWDL(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want [3]int
	}{
		{"17 965 17", [3]int{17, 966, 17}},
		{"23 965 13", [3]int{13, 964, 23}},
		{"17 964 17", [3]int{}},
		{"17 968 17", [3]int{}},
		{"-1 1000 1", [3]int{}},
		{"600 0 401", [3]int{}},
		{"0 1001 0", [3]int{}},
	} {
		s, ok := score(strings.Fields("info depth 12 score cp 0 wdl "+tc.raw), true)
		if ok != (tc.want != [3]int{}) || s.WDL != tc.want {
			t.Errorf("wdl %s: got %v, ok=%t", tc.raw, s.WDL, ok)
		}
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
