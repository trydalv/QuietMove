package analysis

import (
	"fmt"
	"strings"

	"github.com/notnil/chess"
)

// Review belongs to the move just played, unlike Evaluation.Best which is
// the engine's reply in the resulting position.
type Review struct {
	Side        string  `json:"side"`
	Label       string  `json:"label"`
	Objective   string  `json:"objectiveLabel,omitempty"`
	Recommended string  `json:"recommendedSAN"`
	Loss        float64 `json:"expectedPointsLost"`
	Reason      string  `json:"reason,omitempty"`
	Detail      string  `json:"detail,omitempty"`
	Cause       *Cause  `json:"cause,omitempty"`
	Tactic      *Tactic `json:"tactic,omitempty"`
}

// Classify returns an annotated copy, keeping the disk cache independent
// of classification policy. The first position has no preceding move.
func (r Report) Classify() (Report, error) {
	r.Positions = append([]Evaluation(nil), r.Positions...)
	for i := 1; i < len(r.Positions); i++ {
		before, after := r.Positions[i-1], &r.Positions[i]
		start, err := chess.FEN(before.FEN)
		if err != nil {
			return Report{}, err
		}
		pos := chess.NewGame(start).Position()
		legal := pos.ValidMoves()
		var san string
		var pick *chess.Move
		for _, m := range legal {
			if m.String() == before.Best {
				pick = m
				san = chess.AlgebraicNotation{}.Encode(pos, m)
				break
			}
		}
		if san == "" {
			return Report{}, fmt.Errorf("illegal engine move %q before %s", before.Best, after.Label)
		}
		review := classify(before, *after, len(legal) == 1)
		review.Recommended = san
		for _, played := range legal {
			if played.String() == after.Move {
				review.Tactic = explain(pos.Update(played), played, before.Best, san, after.Best)
				if t := review.Tactic; t != nil && t.Name == "Unanswered capture" && evenTrade(pos.Board(), played, after.Best) {
					review.Tactic = nil
				}
				if review.Tactic == nil && review.Loss >= 0.05 && after.Terminal == "" {
					if idea := movePattern(pos.Update(pick), pick); idea != nil {
						review.Tactic = &Tactic{"Missed opportunity", san + " · " + idea.Name + ". " + idea.Detail, ""}
					}
				}
				break
			}
		}
		after.Review = &review
	}
	return r, nil
}

// evenTrade reports that the reply only takes back on the same square, where
// the played move already won at least as much.
func evenTrade(b *chess.Board, played *chess.Move, reply string) bool {
	return len(reply) >= 4 && reply[2:4] == played.S2().String() && worth[b.Piece(played.S2()).Type()] >= worth[b.Piece(played.S1()).Type()]
}

// Each WDL entry is per thousand. Count half-points to keep comparisons
// exact at the 2%, 5%, 10% and 20% boundaries.
func classify(before, after Evaluation, forced bool) Review {
	side := "White"
	loss := 2*(before.WDL[0]-after.WDL[0]) + before.WDL[1] - after.WDL[1]
	if strings.Fields(before.FEN)[1] == "b" {
		side = "Black"
		loss = -loss
	}
	// Independent searches can disagree. Never penalize the engine's own
	// recommendation, a forced reply, or an alternative immediate mate.
	label := lossGrade(loss, 100)
	black := side == "Black"
	switch {
	case forced:
		label = "Forced"
		loss = 0
	case before.Best == after.Move || after.Terminal == "checkmate":
		label = "Best"
		loss = 0
	case loss >= 200 && before.mate(black) > 0 && after.mate(black) == 0:
		// Only a forced checkmate is a win for certain. Letting go of any other
		// lead is a missed chance (see refine).
		label = "Missed Win"
	}
	return Review{Side: side, Label: label, Loss: float64(max(0, loss)) / 2000}
}
