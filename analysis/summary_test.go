package analysis

import "testing"

func TestSummary(t *testing.T) {
	r := Report{Positions: []Evaluation{
		{},
		{Review: &Review{Side: "Black", Label: "Forced"}},
		{Review: &Review{Side: "White", Label: "Best"}},
		{Review: &Review{Side: "White", Label: "Blunder", Loss: .2}, Score: Score{Unit: "mate", WDL: [3]int{0, 0, 1000}}},
	}}
	s := r.Summary()
	if s.White.Decisions != 2 || s.White.Accuracy == nil || *s.White.Accuracy != 68.4 || s.White.Counts["Blunder"] != 1 {
		t.Fatal(s.White)
	}
	if s.Black.Accuracy != nil || s.Black.Moves != 1 || s.Black.Decisions != 0 {
		t.Fatal(s.Black)
	}
	if len(s.Advantage) != 4 || s.Advantage[0] != 0 || s.Advantage[3] != -1 {
		t.Fatal(s.Advantage)
	}
}
