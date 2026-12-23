package analysis

import (
	"github.com/notnil/chess"
	"testing"
)

func TestTactics(t *testing.T) {
	for _, tc := range []struct{ fen, move, best, reply, want string }{
		{"4q3/8/4k3/8/8/8/8/R6K w - - 0 1", "a1e1", "a1e1", "", "Skewer"},
		{"4q3/4p3/4k3/8/8/8/8/R6K w - - 0 1", "a1e1", "a1e1", "", ""},
		{"4k3/8/8/8/4B3/8/8/4R2K w - - 0 1", "e4d3", "e4d3", "", "Discovered check"},
		{"4q2k/8/8/8/4B3/8/8/4R2K w - - 0 1", "e4d3", "e4d3", "", "Discovered attack"},
		{"4q2k/8/8/8/4R3/8/8/4R2K w - - 0 1", "e4e3", "e4e3", "", ""},
		{"4k3/8/2n5/1B6/8/8/8/4K3 w - - 0 1", "b5a4", "b5a4", "", "Absolute pin"},
		{"4k2r/8/8/5N2/8/8/8/4K3 w - - 0 1", "f5g7", "f5g7", "", ""},
		{"3k3r/8/8/4N3/8/8/8/4K3 w - - 0 1", "e5f7", "e5f7", "", "Fork"},
		{"4k3/8/8/8/8/8/7r/3QK3 w - - 0 1", "d1d2", "d1d2", "h2d2", ""},
		{"4k3/8/8/8/8/8/7r/2Q1K3 w - - 0 1", "c1c2", "c1c2", "h2c2", "Unanswered capture"},
	} {
		start, err := chess.FEN(tc.fen)
		if err != nil {
			t.Fatal(err)
		}
		g := chess.NewGame(start, chess.UseNotation(chess.UCINotation{}))
		if err := g.MoveStr(tc.move); err != nil {
			t.Fatal(err)
		}
		result := explain(g.Position(), g.Moves()[0], tc.best, "", tc.reply)
		if result == nil && tc.want != "" || result != nil && result.Name != tc.want {
			t.Errorf("%s got %+v want %s", tc.move, result, tc.want)
		}
	}
}

func TestMissedFork(t *testing.T) {
	r := Report{Positions: []Evaluation{
		{Position: Position{FEN: "3k3r/8/8/4N3/8/8/8/4K3 w - - 0 1"}, Best: "e5f7", Score: Score{WDL: [3]int{700, 0, 300}}},
		{Position: Position{Move: "e5c4"}, Score: Score{WDL: [3]int{400, 0, 600}}},
	}}
	got, err := r.Classify()
	if err != nil {
		t.Fatal(err)
	}
	if note := got.Positions[1].Review.Tactic; note == nil || note.Name != "Missed opportunity" {
		t.Fatal(note)
	}
}
