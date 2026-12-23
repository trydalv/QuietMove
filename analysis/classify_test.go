package analysis

import "testing"

func TestClassifyBoundaries(t *testing.T) {
	for _, tc := range []struct {
		loss int
		want string
	}{
		{-1, "Excellent"}, {0, "Excellent"}, {39, "Excellent"}, {40, "Good"},
		{99, "Good"}, {100, "Inaccuracy"}, {199, "Inaccuracy"}, {200, "Mistake"},
		{399, "Mistake"}, {400, "Blunder"},
	} {
		for _, turn := range []string{"w", "b"} {
			d := tc.loss
			if turn == "b" {
				d = -d
			}
			before := Evaluation{Position: Position{FEN: "board " + turn}, Best: "a2a4", Score: Score{WDL: [3]int{500, 0, 500}}}
			after := Evaluation{Position: Position{Move: "b2b4"}, Score: Score{WDL: [3]int{(1000 - d) / 2, d & 1, (1000 + d) / 2}}}
			got := classify(before, after, false)
			if got.Label != tc.want || got.Loss != float64(max(0, tc.loss))/2000 {
				t.Errorf("%s loss %d: %+v", turn, tc.loss, got)
			}
		}
	}
}

func TestForcedBlackStart(t *testing.T) {
	// The king can only escape the rook check by moving to h7.
	r := Report{Positions: []Evaluation{
		{Position: Position{FEN: "R6k/8/5K2/8/8/8/8/8 b - - 0 42"}, Best: "h8h7"},
		{Position: Position{Move: "h8h7"}},
	}}

	got, err := r.Classify()
	if err != nil {
		t.Fatal(err)
	}
	review := got.Positions[1].Review
	if review == nil || review.Label != "Forced" || review.Recommended != "Kh7" || review.Side != "Black" {
		t.Fatal(review)
	}
	if got.Positions[0].Review != nil || r.Positions[1].Review != nil {
		t.Fatal("unexpected review")
	}
}

func TestBestAndMate(t *testing.T) {
	before := Evaluation{Position: Position{FEN: "board w"}, Best: "a2a4", Score: Score{WDL: [3]int{1000, 0, 0}}}
	for _, p := range []Position{{Move: "a2a4"}, {Move: "b2b4", Terminal: "checkmate"}} {
		got := classify(before, Evaluation{Position: p, Score: Score{WDL: [3]int{0, 1000, 0}}}, false)
		if got.Label != "Best" || got.Loss != 0 {
			t.Fatal(got)
		}
	}
}
