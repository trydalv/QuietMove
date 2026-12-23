package analysis

import (
	"fmt"
	"strings"

	"github.com/notnil/chess"
)

// Tactic describes a board fact, independent of the grade and rating policy.
type Tactic struct {
	Name   string `json:"name"`
	Detail string `json:"detail"`
	Reply  string `json:"replySAN,omitempty"`
}

// ContinuationTactic checks the last move against the searched reply.
func ContinuationTactic(g *chess.Game, reply string) *Tactic {
	moves := g.Moves()
	if len(moves) == 0 {
		return nil
	}
	last := moves[len(moves)-1]
	return explain(g.Position(), last, last.String(), "", reply)
}

func pieceAt(b *chess.Board, s chess.Square) string {
	names := map[chess.PieceType]string{chess.King: "king", chess.Queen: "queen", chess.Rook: "rook", chess.Bishop: "bishop", chess.Knight: "knight", chess.Pawn: "pawn"}
	return names[b.Piece(s).Type()] + " on " + s.String()
}

func explain(pos *chess.Position, played *chess.Move, best, san, reply string) *Tactic {
	legal := pos.ValidMoves()
	if len(legal) == 0 {
		return nil
	}
	if best != played.String() && strings.HasSuffix(san, "#") {
		return &Tactic{"Missed mate", san + " would have ended the game immediately.", ""}
	}
	for _, m := range legal {
		if m.String() != reply {
			continue
		}
		answer := chess.AlgebraicNotation{}.Encode(pos, m)
		next := pos.Update(m)
		if next.Status() == chess.Checkmate {
			return &Tactic{"Mate in one", answer + " delivers checkmate. The king has no legal escape.", answer}
		}
		if len(legal) == 1 {
			for _, finish := range next.ValidMoves() {
				if finish.HasTag(chess.Check) && next.Update(finish).Status() == chess.Checkmate {
					mate := chess.AlgebraicNotation{}.Encode(next, finish)
					return &Tactic{"Forced mate", answer + " is the only reply. Then " + mate + " ends the game.", answer}
				}
			}
		}
		target := pos.Board().Piece(m.S2())
		if target != chess.NoPiece && target.Type() != chess.Pawn {
			recapture := false
			for _, back := range next.ValidMoves() {
				if back.S2() == m.S2() {
					recapture = true
					break
				}
			}
			if !recapture {
				return &Tactic{"Unanswered capture", answer + " takes the " + pieceAt(pos.Board(), m.S2()) + " with no immediate legal recapture.", answer}
			}
		}
		break
	}
	return movePattern(pos, played)
}

func movePattern(pos *chess.Position, m *chess.Move) *Tactic {
	if t := discovered(pos.Board(), m); t != nil {
		return t
	}
	return pattern(pos.Board(), m.S2())
}

// A discovered attack must cross the square the mover just vacated.
func discovered(b *chess.Board, m *chess.Move) *Tactic {
	from := m.S1()
	side := b.Piece(m.S2()).Color()
	first := func(dx, dy int) chess.Square {
		for x, y := int(from.File())+dx, int(from.Rank())+dy; x >= 0 && x < 8 && y >= 0 && y < 8; x, y = x+dx, y+dy {
			s := chess.NewSquare(chess.File(x), chess.Rank(y))
			if b.Piece(s) != chess.NoPiece {
				return s
			}
		}
		return chess.NoSquare
	}
	var result *Tactic
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
		a, t := first(d[0], d[1]), first(-d[0], -d[1])
		if a == chess.NoSquare || a == m.S2() || t == chess.NoSquare {
			continue
		}
		p, target := b.Piece(a), b.Piece(t)
		if p.Color() != side || target.Color() == side || target.Type() == chess.Pawn {
			continue
		}
		slider := chess.Rook
		if d[0]*d[1] != 0 {
			slider = chess.Bishop
		}
		if p.Type() != slider && p.Type() != chess.Queen {
			continue
		}
		result = &Tactic{"Discovered attack", fmt.Sprintf("Moving off %s opens the line from the %s to the %s.", from, pieceAt(b, a), pieceAt(b, t)), ""}
		if target.Type() == chess.King {
			result.Name = "Discovered check"
			return result
		}
	}
	return result
}

// Trace attacks from the moved piece. Stop at the first occupied square
// except when looking for a pin or skewer along the same ray.
func pattern(b *chess.Board, from chess.Square) *Tactic {
	piece := b.Piece(from)
	var directions [][2]int
	switch piece.Type() {
	case chess.Knight:
		directions = [][2]int{{1, 2}, {2, 1}, {-1, 2}, {-2, 1}, {1, -2}, {2, -1}, {-1, -2}, {-2, -1}}
	case chess.Pawn:
		step := 1
		if piece.Color() == chess.Black {
			step = -1
		}
		directions = [][2]int{{1, step}, {-1, step}}
	case chess.Bishop, chess.Rook, chess.Queen:
		if piece.Type() != chess.Rook {
			directions = append(directions, [2]int{1, 1}, [2]int{1, -1}, [2]int{-1, 1}, [2]int{-1, -1})
		}
		if piece.Type() != chess.Bishop {
			directions = append(directions, [2]int{1, 0}, [2]int{-1, 0}, [2]int{0, 1}, [2]int{0, -1})
		}
	default:
		return nil
	}
	var targets []string
	for _, d := range directions {
		var first chess.Square
		blocked := false
		for n := 1; n <= 7; n++ {
			x, y := int(from.File())+n*d[0], int(from.Rank())+n*d[1]
			if x < 0 || x > 7 || y < 0 || y > 7 {
				break
			}
			sq := chess.NewSquare(chess.File(x), chess.Rank(y))
			p := b.Piece(sq)
			if p == chess.NoPiece {
				if piece.Type() == chess.Knight || piece.Type() == chess.Pawn {
					break
				}
				continue
			}
			if p.Color() == piece.Color() {
				break
			}
			if blocked {
				front := b.Piece(first).Type()
				if p.Type() != chess.Pawn && p.Type() != chess.King && (front == chess.King || front == chess.Queen && p.Type() != chess.Queen) {
					return &Tactic{"Skewer", fmt.Sprintf("The %s attacks the %s. Moving it off the line would expose the %s behind it.", pieceAt(b, from), pieceAt(b, first), pieceAt(b, sq)), ""}
				}
				if p.Type() == chess.King {
					return &Tactic{"Absolute pin", fmt.Sprintf("The %s pins the %s to the king on %s.", pieceAt(b, from), pieceAt(b, first), sq), ""}
				}
				break
			}
			if p.Type() != chess.Pawn {
				targets = append(targets, pieceAt(b, sq))
			}
			if piece.Type() == chess.Knight || piece.Type() == chess.Pawn {
				break
			}
			first, blocked = sq, true
		}
	}
	if len(targets) >= 2 {
		return &Tactic{"Fork", fmt.Sprintf("The %s attacks both the %s and the %s.", pieceAt(b, from), targets[0], targets[1]), ""}
	}
	return nil
}
