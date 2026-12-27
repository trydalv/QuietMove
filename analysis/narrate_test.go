package analysis

import (
	"strings"
	"testing"
)

// explained builds one reviewed move. Scores are centipawns for White.
func explained(t *testing.T, fen, move string, was int, best string, now int, reply string, loss float64) (Report, string) {
	t.Helper()
	first := func(line string) string { return strings.Fields(line + " -")[0] }
	r := Report{Positions: []Evaluation{
		{Position: Position{FEN: fen}, Score: Score{Unit: "cp", Value: was}, Best: first(best), PV: best},
		{Position: Position{Move: move}, Score: Score{Unit: "cp", Value: now}, Best: first(reply), PV: reply,
			Review: &Review{Side: "White", Label: "Good", Loss: loss, Recommended: "a3"}},
	}}
	if strings.Fields(fen)[1] == "b" {
		r.Positions[1].Review.Side = "Black"
	}
	narrate(&r)
	return r, r.Positions[1].Review.Reason
}

const (
	start = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	// After 1. e4 c5 2. Nf3 Nc6 3. Bb5 g6 4. d4 Bg7, dxc5 drops the bishop.
	dropsBishop = "r1bqk1nr/pp1pppbp/2n3p1/1Bp5/3PP3/5N2/PPP2PPP/RNBQK2R w KQkq - 1 5"
)

func TestNarration(t *testing.T) {
	for _, tt := range []struct {
		name, fen, move string
		was             int
		best            string
		now             int
		reply           string
		loss            float64
		want, never     []string
	}{
		{"material", dropsBishop, "d4c5", 41, "c2c3 c5d4 c3d4 g8f6 b1c3 e8g8 e1g1", -292, "d8a5 c1d2 a5b5 b1c3 b5c5 c3d5 c5d6", .5,
			[]string{"This loses a bishop after 5... Qa5+ 6. Bd2 Qxb5 7. Nc3 Qxc5.", "White goes from slightly better to clearly worse (+0.41 to -2.92)", "The engine prefers 5. c3 cxd4 6. cxd4."}, nil},
		// The line stops right after a capture, so it proves nothing.
		{"unsettled", dropsBishop, "d4c5", 41, "c2c3 c5d4 c3d4 g8f6 b1c3 e8g8 e1g1", -292, "d8a5 c1d2 a5b5", .5,
			[]string{"Black’s best reply is Qa5+, which gives check and attacks the bishop on b5."}, []string{"loses"}},
		// A new exchange at the end does not hide a piece lost earlier.
		{"later exchange", dropsBishop, "d4c5", 41, "c2c3 d8a5 b5c6", -292, "d8a5 c1d2 a5b5 b1c3 b5a6 a1b1 g7c3 d2c3", .5,
			[]string{"This loses a bishop for a pawn after 5... Qa5+ 6. Bd2 Qxb5."}, nil},
		{"score disagrees", dropsBishop, "d4c5", 41, "c2c3 d8a5 b5c6", 20, "d8a5 c1d2 a5b5 b1c3 b5a6 a1b1 g8f6", .06,
			nil, []string{"loses"}},
		// Reviews saved before lines were recorded still get an explanation.
		{"old cache", dropsBishop, "d4c5", 41, "c2c3", -292, "d8a5", .5, []string{"Qa5+", "c3 was better."}, []string{"loses", "expects"}},
		{"develops", start, "g1f3", 30, "g1f3 d7d5", 30, "d7d5", 0, []string{"Nf3 develops the knight.", "White is slightly better (+0.30)."}, []string{"better was", "prefers"}},
		{"no fact", start, "a2a3", 30, "a2a3 d7d5", 0, "d7d5", 0, []string{"a3 is the engine’s first choice. The position is about equal"}, nil},
		{"illegal line", start, "g1f3", 30, "g1f3", 30, "e2e4 nonsense", 0, []string{"Nf3 develops the knight."}, nil},
	} {
		_, got := explained(t, tt.fen, tt.move, tt.was, tt.best, tt.now, tt.reply, tt.loss)
		for _, w := range tt.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: missing %q in %q", tt.name, w, got)
			}
		}
		for _, w := range tt.never {
			if strings.Contains(got, w) {
				t.Errorf("%s: unsupported %q in %q", tt.name, w, got)
			}
		}
	}
}

func TestNarrationMates(t *testing.T) {
	// White can mate on the back rank. Any king move lets it slip.
	fen := "6k1/5ppp/8/8/8/8/5PPP/3R2K1 w - - 0 1"
	r, _ := explained(t, fen, "g1f1", 0, "d1d8", 500, "g7g6", .2)
	r.Positions[0].Score = Score{Unit: "mate", Value: 1}
	narrate(&r)
	if got := r.Positions[1].Review.Reason; !strings.Contains(got, "lets a forced mate slip. Rd8# mates in 1.") {
		t.Error(got)
	}
	r.Positions[0].Score = Score{Unit: "cp", Value: 0}
	r.Positions[1].Score = Score{Unit: "mate", Value: -3}
	narrate(&r)
	if got := r.Positions[1].Review.Reason; !strings.Contains(got, "allows a forced mate in 3, starting with 1... g6.") {
		t.Error(got)
	}
}

func TestAlternatives(t *testing.T) {
	r, _ := explained(t, dropsBishop, "d4c5", 41, "c2c3 c5d4 c3d4 g8f6 b1c3 e8g8 e1g1", -292, "d8a5 c1d2 a5b5 b1c3 b5c5 c3d5 c5d6", .5)
	all := r.Alternatives()
	if len(all) != 1 || all[0].Ply != 1 {
		t.Fatalf("%+v", all)
	}
	played, best := all[0].Played, all[0].Best
	if len(played.Steps) != 7 || played.Steps[0].Label != "5. dxc5" || played.Steps[3].Label != "6... Qxb5" || played.Steps[3].Note != "Qxb5 takes the bishop on b5 and attacks the pawn on b2." {
		t.Errorf("played line: %+v", played.Steps)
	}
	if len(best.Steps) != 5 || best.Steps[0].Move != "c2c3" || !strings.HasPrefix(best.Steps[0].FEN, "r1bqk1nr/pp1pppbp/2n3p1/1Bp5/3PP3/2P2N2/") {
		t.Errorf("recommended line: %+v", best.Steps)
	}
	if !strings.Contains(played.Why, "loses a bishop") || !strings.Contains(best.Why, "stays slightly better") {
		t.Errorf("%q / %q", played.Why, best.Why)
	}
	r.Positions[1].Review.Loss = .01
	if len(r.Alternatives()) != 0 {
		t.Error("a sound move needs no comparison")
	}
}

func TestEvenTradeIsNotUnanswered(t *testing.T) {
	r := Report{Positions: []Evaluation{
		{Position: Position{FEN: "3qk3/8/8/8/8/8/8/3QK3 w - - 0 1"}, Best: "d1d8", Score: Score{WDL: [3]int{0, 1000, 0}}},
		{Position: Position{Move: "d1d8"}, Best: "e8d8", Score: Score{WDL: [3]int{0, 1000, 0}}},
	}}
	got, err := r.Classify()
	if err != nil {
		t.Fatal(err)
	}
	if note := got.Positions[1].Review.Tactic; note != nil && note.Name == "Unanswered capture" {
		t.Error("an even queen trade was called an unanswered capture")
	}
}
