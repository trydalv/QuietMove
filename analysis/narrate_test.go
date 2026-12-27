package analysis

import (
	"context"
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
	count(t, &r, true)
	narrate(&r)
	return r, r.Positions[1].Review.Reason
}

// count explains costly moves by material like a review does, with an engine
// that accepts or rejects every move it did not recommend itself.
func count(t *testing.T, r *Report, sound bool) {
	t.Helper()
	proven, open, _, err := r.claims(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sound {
		proven = append(proven, open...)
	}
	for _, c := range proven {
		r.Positions[c.ply].Review.Cause = c.cause
	}
}

const (
	start = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	// After 1. e4 c5 2. Nf3 Nc6 3. Bb5 g6 4. d4 Bg7, dxc5 drops the bishop.
	dropsBishop = "r1bqk1nr/pp1pppbp/2n3p1/1Bp5/3PP3/5N2/PPP2PPP/RNBQK2R w KQkq - 1 5"
)

// Costly moves are covered by testdata/causes.json.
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
		{"develops", start, "g1f3", 30, "g1f3 d7d5", 30, "d7d5", 0, []string{"Develops the knight."}, []string{"Nf3", "stronger", "0.30"}},
		{"no fact", start, "a2a3", 30, "a2a3 d7d5", 0, "d7d5", 0, []string{"The position is balanced."}, nil},
		{"illegal line", start, "g1f3", 30, "g1f3", 30, "e2e4 nonsense", 0, []string{"Develops the knight."}, nil},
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

// An only move is explained by what the next best one gives up.
func TestNarrationContrast(t *testing.T) {
	r, _ := explained(t, "rn2kb1r/p3qppp/5n2/1p2p1B1/2B1P3/1Q6/PPP2PPP/R3K2R w KQkq - 0 11", "c4b5", 578, "c4b5", 578, "b8d7", 0)
	r.Positions[0].Comparison = &Comparison{First: Line{Move: "c4b5", Score: Score{Unit: "cp", Value: 578}}, Second: Line{Move: "b3b5", Score: Score{Unit: "cp", Value: 47}}}
	r.Positions[1].Review.Label = "Only Move"
	narrate(&r)
	got := r.Positions[1].Review
	if got.Reason != "The only move that keeps White winning. Taking with the queen lets Black back into the game." {
		t.Error(got.Reason)
	}
	if !strings.Contains(got.Detail, "Next best: Qxb5+, +0.47.") {
		t.Error(got.Detail)
	}
}

func TestNarrationSacrifice(t *testing.T) {
	// The engine declines the knight, but the game went 10... cxb5 11. Bxb5+.
	r, _ := explained(t, "rn2kb1r/p3qppp/2p2n2/1p2p1B1/2B1P3/1QN5/PPP2PPP/R3K2R w KQkq - 0 10", "c3b5", 306, "c3b5", 306, "e7b4", 0)
	for _, m := range []string{"c6b5", "c4b5", "b8d7", "e1c1"} {
		r.Positions = append(r.Positions, Evaluation{Position: Position{Move: m}})
	}
	narrate(&r)
	if got := r.Positions[1].Review.Reason; got != "Sacrifices a knight for two pawns." {
		t.Error(got)
	}
	r.Positions = r.Positions[:3]
	narrate(&r)
	if got := r.Positions[1].Review.Reason; got != "Takes the pawn." {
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
	if len(played.Steps) != 7 || played.Steps[0].Label != "5. dxc5" || played.Steps[3].Label != "6... Qxb5" || played.Steps[3].Note != "Takes the bishop and attacks b2." {
		t.Errorf("played line: %+v", played.Steps)
	}
	if len(best.Steps) != 5 || best.Steps[0].Move != "c2c3" || !strings.HasPrefix(best.Steps[0].FEN, "r1bqk1nr/pp1pppbp/2n3p1/1Bp5/3PP3/2P2N2/") {
		t.Errorf("recommended line: %+v", best.Steps)
	}
	if !strings.Contains(played.Why, "Drops the bishop") || !strings.Contains(best.Why, "Keeps a small edge") {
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
