package analysis

import (
	"fmt"
	"math"
)

// Grading selects a review policy. Zero ratings use the PGN tags, if present.
type Grading struct {
	Mode  string `json:"mode"`
	White int    `json:"white,omitempty"`
	Black int    `json:"black,omitempty"`
}

func (g Grading) Resolve(whitePGN, blackPGN int) (Grading, error) {
	switch g.Mode {
	case "", "objective":
		return Grading{Mode: "objective"}, nil
	case "rating":
	default:
		return Grading{}, fmt.Errorf("unknown grading mode %q", g.Mode)
	}
	if g.White == 0 {
		g.White = whitePGN
	}
	if g.Black == 0 {
		g.Black = blackPGN
	}
	for _, v := range []int{g.White, g.Black} {
		if v < 0 || v > 4000 {
			return Grading{}, fmt.Errorf("ratings must be between 1 and 4000 or left blank")
		}
	}
	return g, nil
}

// Threshold percentages are a local coaching heuristic. They do not
// change Stockfish's probabilities, search, or the accuracy calculation.
func thresholdPercent(rating int) int {
	switch {
	case rating == 0:
		return 100
	case rating < 1000:
		return 150
	case rating < 1400:
		return 125
	case rating < 1800:
		return 100
	case rating < 2200:
		return 90
	default:
		return 80
	}
}

func lossGrade(halfPoints, percent int) string {
	switch {
	case halfPoints*100 >= 400*percent:
		return "Blunder"
	case halfPoints*100 >= 200*percent:
		return "Mistake"
	case halfPoints*100 >= 100*percent:
		return "Inaccuracy"
	case halfPoints*100 >= 40*percent:
		return "Good"
	default:
		return "Excellent"
	}
}

// WithGrading reuses the objective report, including its tactical checks.
// Copy each changed review so the caller can compare both modes.
func (r Report) WithGrading(g Grading) Report {
	r.Positions = append([]Evaluation(nil), r.Positions...)
	for i, e := range r.Positions {
		if e.Review == nil {
			continue
		}
		v := *e.Review
		if v.Objective != "" {
			v.Label = v.Objective
			v.Objective = ""
		}
		switch v.Label {
		case "Excellent", "Good", "Inaccuracy", "Mistake", "Blunder":
		default:
			continue
		}
		if g.Mode == "rating" {
			rating := g.White
			if v.Side == "Black" {
				rating = g.Black
			}
			grade := lossGrade(int(math.Round(v.Loss*2000)), thresholdPercent(rating))
			if grade != v.Label {
				v.Objective = v.Label
				v.Label = grade
			}
		}
		r.Positions[i].Review = &v
	}
	return r
}
