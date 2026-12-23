package chessgif

import (
	"fmt"

	"github.com/notnil/chess"
)

// Variation rebuilds the game up to ply and plays legal coordinate moves
// from there. Retain the full history for repetition and en passant.
func Variation(pgn string, ply int, moves []string) (*chess.Game, error) {
	r, err := parse(pgn)
	if err != nil {
		return nil, err
	}
	if ply < 0 || ply > len(r.moves) {
		return nil, fmt.Errorf("position outside the game")
	}
	start, err := chess.FEN(r.positions[0].String())
	if err != nil {
		return nil, err
	}
	g := chess.NewGame(start, chess.UseNotation(chess.UCINotation{}))
	for _, m := range r.moves[:ply] {
		if err := g.Move(m); err != nil {
			return nil, err
		}
	}
	for _, move := range moves {
		if g.Outcome() != chess.NoOutcome {
			return nil, fmt.Errorf("this position ends the game")
		}
		var legal *chess.Move
		for _, m := range g.ValidMoves() {
			if m.String() == move {
				legal = m
				break
			}
		}
		if legal == nil || g.Move(legal) != nil {
			return nil, fmt.Errorf("illegal variation move %q", move)
		}
	}
	return g, nil
}
