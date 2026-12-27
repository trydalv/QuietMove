package analysis

import "testing"

func TestRatingPolicy(t *testing.T) {
	g, err := (Grading{Mode: "rating", Black: 2400}).Resolve(900, 1500)
	if err != nil || g.White != 900 || g.Black != 2400 {
		t.Fatal(g, err)
	}
	r := Report{Positions: []Evaluation{
		{Review: &Review{Side: "White", Loss: .12, Label: "Mistake"}},
		{Review: &Review{Side: "Black", Loss: .09, Label: "Inaccuracy"}},
		{Review: &Review{Side: "Black", Loss: .4, Label: "Missed Chance"}},
		{Review: &Review{Side: "White", Label: "Brilliant"}},
	}}
	adjusted := r.WithGrading(g)
	for i, want := range []string{"Inaccuracy", "Mistake", "Missed Chance", "Brilliant"} {
		if adjusted.Positions[i].Review.Label != want {
			t.Fatal(i, adjusted.Positions[i].Review)
		}
	}
	if r.Positions[0].Review.Label != "Mistake" || adjusted.Positions[0].Review.Objective != "Mistake" {
		t.Fatal("objective grade lost")
	}
	if *adjusted.Summary().White.Accuracy != *r.Summary().White.Accuracy {
		t.Fatal("accuracy changed")
	}
	if adjusted.WithGrading(Grading{}).Positions[0].Review.Label != "Mistake" {
		t.Fatal("objective grade not restored")
	}
}

func TestRatingBands(t *testing.T) {
	for rating, want := range map[int]int{0: 100, 999: 150, 1000: 125, 1399: 125, 1400: 100, 1799: 100, 1800: 90, 2199: 90, 2200: 80} {
		if thresholdPercent(rating) != want {
			t.Fatal(rating)
		}
	}
	for _, g := range []Grading{{Mode: "bad"}, {Mode: "rating", White: -2}, {Mode: "rating", Black: 4001}} {
		if _, err := g.Resolve(0, 0); err == nil {
			t.Fatal(g)
		}
	}
}
