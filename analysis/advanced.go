package analysis

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/notnil/chess"
)

type Line struct {
	Score
	Move string `json:"move"`
	// PV is the start of the engine's line in UCI notation, Move included.
	// Reviews cached before it was recorded leave it empty.
	PV string `json:"pv,omitempty"`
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
	line := Line{s, f[k+1], principal(f)}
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

// mate returns the moves until the side mates, negative if it gets mated. It is
// zero without a forced mate.
func (s Score) mate(black bool) int {
	switch {
	case s.Unit != "mate":
		return 0
	case black:
		return -s.Value
	}
	return s.Value
}

// Bump when the rules for grading a saved review change. Raw searches
// can still be reused since grades are computed after loading the cache.
const gradingVersion = 3

// Analyze grades a game in rounds. Each one spends more on fewer positions.
func (a *Analyzer) Analyze(ctx context.Context, positions []Position) (Report, bool, error) {
	r, hit, err := a.Run(ctx, positions)
	if err != nil {
		return Report{}, false, err
	}
	if r, err = r.Classify(); err != nil {
		return Report{}, false, err
	}
	for _, round := range []func(context.Context, *Report, []Position) (bool, error){a.closer, a.compare, a.confirm, a.timing} {
		cached, err := round(ctx, &r, positions)
		if err != nil {
			return Report{}, false, err
		}
		hit = hit && cached
	}
	r.GradingVersion, r.ReasonVersion = gradingVersion, reasonVersion
	narrate(&r)
	return r, hit, nil
}

// suspicion is the expected-point loss that earns a closer look.
const suspicion = .03

// closer searches again around every move that looks costly. A fixed budget
// can then stay small for the quiet majority. Timed searches are already long.
func (a *Analyzer) closer(ctx context.Context, r *Report, positions []Position) (bool, error) {
	if a.cfg.Nodes == 0 {
		return true, nil
	}
	pick := make([]bool, len(positions))
	for i := 1; i < len(positions); i++ {
		if r.Positions[i].Review.Loss >= suspicion {
			pick[i-1], pick[i] = true, positions[i].Terminal == ""
		}
	}
	deep, hit, err := a.pick(ctx, positions, pass{name: "closer", scale: 4, pick: pick})
	if err != nil {
		return false, err
	}
	for i, p := range pick {
		if p {
			e := &r.Positions[i]
			e.Score, e.Best, e.PV = deep.Positions[i].Score, deep.Positions[i].Best, deep.Positions[i].PV
		}
	}
	*r, err = r.Classify()
	return hit, err
}

// compare weighs the best move against the second best where that could change
// the grade.
func (a *Analyzer) compare(ctx context.Context, r *Report, positions []Position) (bool, error) {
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
	deep, hit, err := a.pick(ctx, positions, pass{name: "comparisons", scale: 3, pair: true, pick: check})
	if err != nil {
		return false, err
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
	return hit, nil
}

// pick runs a pass over selected positions of the game, if there are any.
func (a *Analyzer) pick(ctx context.Context, positions []Position, p pass) (Report, bool, error) {
	if !slices.Contains(p.pick, true) {
		return Report{}, true, nil
	}
	mask, _ := json.Marshal(p.pick)
	p.key, p.targets = string(mask), positions
	return a.cached(ctx, positions, p)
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
		if review.Label != "Missed Win" && review.Loss >= .2 && first >= 1800 && after.points(black) <= 1200 && (after.Terminal == "stalemate" || verified.Depth > 0 && verified.points(black) <= 1200) {
			review.Label = "Missed Chance"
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
		return
	}
	if gap >= 600 && (second <= 400 || first >= 1800 && second <= 1200) {
		review.Label = "Only Move"
	} else if gap >= 300 {
		review.Label = "Great"
	} else {
		return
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
