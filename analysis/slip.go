package analysis

import (
	"strings"

	"chessgif/solver"

	"github.com/notnil/chess"
)

// A slip is what the played move did to let a piece fall. It says more about a
// player's habits than the piece itself. Names are stored with reviews. Add new
// ones instead of changing a meaning.
const (
	Exposed    = "exposed"    // The moved piece went where it can be taken.
	Abandoned  = "abandoned"  // The moved piece had guarded it.
	Opened     = "opened"     // The moved piece had shielded it.
	Overlooked = "overlooked" // The same reply already won it before the move.
)

// fallen returns where the piece stood that the side moving at i wins, and the
// move that takes it. It returns nothing if more than one could be meant.
func fallen(board *chess.Board, line []step, i int, piece string) (chess.Square, *chess.Move) {
	stood := map[chess.Square]chess.Square{} // Where moved pieces came from.
	origin := func(s chess.Square) chess.Square {
		if from, ok := stood[s]; ok {
			return from
		}
		return s
	}
	found, by := chess.NoSquare, (*chess.Move)(nil)
	for j := i; j < len(line); j++ {
		m, at := line[j].move, line[j].move.S2()
		if m.HasTag(chess.EnPassant) {
			at = chess.NewSquare(m.S2().File(), m.S1().Rank())
		}
		if from := origin(at); (j-i)%2 == 0 && line[j].capture() && kindName(board.Piece(from).Type()) == piece {
			if by != nil {
				return chess.NoSquare, nil
			}
			found, by = from, m
		}
		from := origin(m.S1())
		delete(stood, m.S1())
		stood[m.S2()] = from
	}
	return found, by
}

// slip tells what the played move did to lose the piece at a square.
func (n narrator) slip(line []step, net int, at chess.Square, by *chess.Move) string {
	played, was, now := line[0].move, n.pos.Board(), line[0].next.Board()
	if by.S2() != at && !by.HasTag(chess.EnPassant) {
		return "" // It moved on and fell somewhere else.
	}
	if played.S2() == at {
		return Exposed
	}
	// Let the opponent move twice to see whether the threat was there before.
	if !attacked(was, king(was, n.pos.Turn())) && threatened(n.before.FEN, line[1].move.String(), min(len(line)-1, 3)) >= -net {
		return Overlooked
	}
	if attacks(was, played.S1(), at) && !attacks(now, played.S2(), at) {
		return Abandoned
	}
	if slides(now.Piece(by.S1()).Type()) && between(played.S1(), by.S1(), at) {
		return Opened
	}
	return ""
}

// threatened returns what a reply would win if the player passed.
func threatened(fen, reply string, depth int) int {
	results, err := solver.After(turned(fen), reply, depth)
	if err != nil || len(results) == 0 {
		return 0 // The reply was not possible yet.
	}
	return -results[len(results)-1].Gain
}

// turned gives the move to the other side, as if the player had passed.
func turned(fen string) string {
	f := strings.Fields(fen)
	if len(f) < 4 {
		return ""
	}
	f[1], f[3] = map[string]string{"w": "b", "b": "w"}[f[1]], "-"
	return strings.Join(f, " ")
}

func attacked(b *chess.Board, s chess.Square) bool {
	for sq, p := range b.SquareMap() {
		if p.Color() != b.Piece(s).Color() && attacks(b, sq, s) {
			return true
		}
	}
	return false
}
