package analysis

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/notnil/chess"
)

type Line struct {
	Score
	Move string `json:"move"`
}
type Comparison struct {
	First  Line `json:"first"`
	Second Line `json:"second"`
}

// Stockfish can stop mid-iteration. Compare only complete, unbounded pairs
// at the same depth, with both scores already normalized to White.
func (p *Comparison) update(f []string, s Score) bool {
	j, k := slices.Index(f, "multipv"), slices.Index(f, "pv")
	if j < 0 || j+1 >= len(f) || k < 0 || k+1 >= len(f) || slices.Contains(f, "upperbound") || slices.Contains(f, "lowerbound") {
		return false
	}
	line := Line{s, f[k+1]}
	switch f[j+1] {
	case "1":
		p.First = line
		p.Second = Line{}
		return false
	case "2":
		p.Second = line
	default:
		return false
	}
	return p.First.Depth == p.Second.Depth && p.First.Move != p.Second.Move
}

// Values are expected half-points per thousand from the mover's perspective.
func (s Score) points(black bool) int {
	if black {
		return 2*s.WDL[2] + s.WDL[1]
	}
	return 2*s.WDL[0] + s.WDL[1]
}

// Bump when the rules for grading a saved review change. Raw searches
// can still be reused since grades are computed after loading the cache.
const gradingVersion = 1

func (a *Analyzer) Analyze(ctx context.Context, positions []Position) (Report, bool, error) {
	r, hit, err := a.Run(ctx, positions)
	if err != nil {
		return Report{}, false, err
	}
	r, err = r.Classify()
	if err != nil {
		return Report{}, false, err
	}
	r.GradingVersion = gradingVersion
	check := make([]bool, len(positions))
	for i := 1; i < len(positions); i++ {
		before, after := r.Positions[i-1], r.Positions[i]
		black := after.Review.Side == "Black"
		if after.Review.Label == "Best" && after.Terminal == "" && after.points(black) >= 900 {
			check[i-1] = true
		}
		if after.Review.Loss >= .2 && before.points(black) >= 1800 && after.points(black) <= 1200 {
			check[i-1] = true
			check[i] = after.Terminal == ""
		}
	}
	if !slices.Contains(check, true) {
		return r, hit, nil
	}
	deep, cached, err := a.cached(ctx, positions, check)
	if err != nil {
		return Report{}, false, err
	}
	for i := 1; i < len(positions); i++ {
		if !check[i-1] {
			continue
		}
		pair := deep.Positions[i-1].Comparison
		if pair == nil {
			continue
		}
		before, after := &r.Positions[i-1], &r.Positions[i]
		before.Comparison = pair
		refine(*before, after, deep.Positions[i])
	}
	return r, hit && cached, nil
}

func refine(before Evaluation, after *Evaluation, verified Evaluation) {
	review := after.Review
	pair := before.Comparison
	black := review.Side == "Black"
	first, second := pair.First.points(black), pair.Second.points(black)
	if pair.First.Move != before.Best || review.Label == "Forced" || after.Terminal == "checkmate" {
		return
	}
	if after.Move != pair.First.Move {
		if review.Loss >= .2 && first >= 1800 && after.points(black) <= 1200 && (after.Terminal == "stalemate" || verified.Depth > 0 && verified.points(black) <= 1200) {
			review.Label = "Missed Win"
			review.Reason = "The engine found a winning continuation, but the played move left at most a small edge."
		}
		return
	}
	if review.Label != "Best" || first < 900 || after.points(black) < 900 {
		return
	}
	gap := first - second
	// A unique short mating combination can be exceptional even if another
	// move still wins more slowly.
	mating := pair.First.Unit == "mate" && after.Unit == "mate" &&
		(pair.Second.Unit != "mate" || pair.First.Value*pair.First.Value < pair.Second.Value*pair.Second.Value)
	if (mating || gap >= 200 && second < 1700) && sacrifice(before, *after) {
		review.Label = "Brilliant"
		review.Reason = "The engine confirms a sound piece sacrifice against its best reply."
		if start, err := chess.FEN(after.FEN); err == nil {
			pos := chess.NewGame(start).Position()
			for _, reply := range pos.ValidMoves() {
				if reply.String() == after.Best {
					review.Reason = fmt.Sprintf("%s offers the %s. The engine still favors this move after %s accepts the sacrifice.", review.Side, pieceAt(pos.Board(), reply.S2()), chess.AlgebraicNotation{}.Encode(pos, reply))
					break
				}
			}
		}
		return
	}
	if gap >= 600 && (second <= 400 || first >= 1800 && second <= 1200) {
		review.Label = "Only Move"
	} else if gap >= 300 {
		review.Label = "Great"
	} else {
		return
	}
	if start, err := chess.FEN(before.FEN); err == nil {
		pos := chess.NewGame(start).Position()
		for _, m := range pos.ValidMoves() {
			if m.String() == pair.Second.Move {
				alternative := chess.AlgebraicNotation{}.Encode(pos, m)
				review.Reason = fmt.Sprintf("The engine evaluates %s at %s and %s at %s from White’s perspective.", review.Recommended, displayScore(pair.First.Score), alternative, displayScore(pair.Second.Score))
				break
			}
		}
	}
}

func displayScore(s Score) string {
	if s.Unit == "mate" {
		if s.Value < 0 {
			return fmt.Sprintf("−M%d", -s.Value)
		}
		return fmt.Sprintf("M%d", s.Value)
	}
	return fmt.Sprintf("%+.2f", float64(s.Value)/100)
}

// Require an immediate capture by the opponent's best reply. Discount
// material captured on the way in and any immediate legal recapture.
func sacrifice(before, after Evaluation) bool {
	start, err := chess.FEN(before.FEN)
	if err != nil {
		return false
	}
	pos := chess.NewGame(start).Position()
	move, err := (chess.UCINotation{}).Decode(pos, after.Move)
	if err != nil || move.Promo() != chess.NoPieceType {
		return false
	}
	value := func(p chess.Piece) int {
		switch p.Type() {
		case chess.Pawn:
			return 1
		case chess.Bishop, chess.Knight:
			return 3
		case chess.Rook:
			return 5
		case chess.Queen:
			return 9
		}
		return 0
	}
	target := move.S2()
	cost := value(pos.Board().Piece(move.S1())) - value(pos.Board().Piece(target))
	if cost < 2 {
		return false
	}
	if len(before.Move) >= 4 && strings.HasPrefix(before.Move[2:], target.String()) && pos.Board().Piece(target) != chess.NoPiece {
		return false
	}
	next := pos.Update(move)
	for _, reply := range next.ValidMoves() {
		if reply.String() != after.Best || reply.S2() != target {
			continue
		}
		taken := next.Update(reply)
		for _, recap := range taken.ValidMoves() {
			if recap.S2() == target {
				return cost-value(taken.Board().Piece(target)) >= 2
			}
		}
		return true
	}
	return false
}
