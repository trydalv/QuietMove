package analysis

import (
	"strings"

	"chessgif/solver"

	"github.com/notnil/chess"
)

// motif names the tactic that won a piece in a counted line. It is only named
// when it did the work: the piece it points at is the one that falls.
type motif struct {
	name string
	at   string // Square of the move that sets it up.
}

// Names are stored with reviews. Add new ones instead of changing a meaning.
const (
	Fork       = "Fork"
	Skewer     = "Skewer"
	Discovery  = "Discovered attack"
	Pin        = "Pin"
	Trapped    = "Trapped piece"
	Hanging    = "Hanging piece"       // It could simply be taken.
	Undermined = "Removed defender"    // Its defender was taken or drawn away.
	Overloaded = "Overloaded defender" // Its defender had to guard something else.
	Paralysed  = "Pinned defender"     // Its defender was pinned.
)

// tactic finds how the side that moves at i wins the named piece.
func tactic(start *chess.Position, line []step, i int, piece string) motif {
	shown := len(line)
	line = answered(line, i)
	for j := i; j < shown; j += 2 {
		before := start
		if j > 0 {
			before = line[j-1].next
		}
		if name := motifAt(before, line, j, j == i, piece); name != "" {
			return motif{name, line[j].move.S2().String()}
		}
	}
	return motif{}
}

// answered adds what happens if the last piece taken is taken back. The solver
// stops before a recapture that gains nothing, but that shows why it fails.
func answered(line []step, i int) []step {
	last := len(line) - 1
	if last < i || (last-i)%2 != 0 || !line[last].capture() {
		return line
	}
	pos, at := line[last].next, line[last].move.S2()
	var back *chess.Move
	for _, m := range pos.ValidMoves() {
		if m.S2() == at && (back == nil || worth[pos.Board().Piece(m.S1()).Type()] < worth[pos.Board().Piece(back.S1()).Type()]) {
			back = m
		}
	}
	if back == nil {
		return line
	}
	replies, err := solver.After(pos.String(), back.String(), 1)
	if err != nil || len(replies) == 0 {
		return line
	}
	return append(line[:last+1:last+1], follow(pos, back.String()+" "+strings.Join(replies[0].Line, " "))...)
}

func motifAt(before *chess.Position, line []step, j int, first bool, piece string) string {
	was, now, to := before.Board(), line[j].next.Board(), line[j].move.S2()
	mover, check := now.Piece(to), line[j].move.HasTag(chess.Check)
	// Bishops and knights count the same, and an exchange may swap them.
	is := func(p chess.Piece) bool {
		for kind, value := range worth {
			if kindName(kind) == piece {
				return worth[p.Type()] == value
			}
		}
		return false
	}
	// Names that describe the piece itself must match it exactly.
	exact := func(p chess.Piece) bool { return kindName(p.Type()) == piece }
	more := len(line) >= j+3 && line[j+2].capture()

	if victim := was.Piece(to); first && line[j].capture() && is(victim) {
		switch {
		case !recapture(line[j].next, to):
			if exact(victim) && pinnedDefender(was, to) {
				return Paralysed
			}
			return Hanging
		case worth[mover.Type()] < worth[victim.Type()]:
			return Hanging
		case exact(victim) && more && line[j+1].move.S2() == to && line[j+2].move.S2() != to && attacks(now, line[j+1].move.S1(), line[j+2].move.S2()):
			return Overloaded
		case more && line[j+1].move.S2() == to && line[j+2].move.S2() == to:
			return Hanging // Attacked more often than defended.
		}
	}
	if !more {
		return ""
	}
	reply, win := line[j+1].move, line[j+2].move
	at := win.S2()
	// A piece that ran away and was still caught counts where it stood.
	stood := at
	if reply.S2() == at {
		stood = reply.S1()
	}
	victim, stayed := now.Piece(stood), stood == at
	// The attacker may also be taken by a better piece, which is then taken back.
	same := win.S1() == to || at == to && worth[mover.Type()] < worth[victim.Type()]
	if !is(victim) || victim.Color() == mover.Color() {
		return ""
	}
	// It could be taken before, and a move in between changed nothing.
	if stayed && !same && attacks(was, win.S1(), at) && loose(was, was.Piece(win.S1()).Type(), at) {
		if first {
			return Hanging
		}
		return ""
	}
	switch {
	case stayed && !same && slides(now.Piece(win.S1()).Type()) && between(line[j].move.S1(), win.S1(), at):
		return Discovery
	case same && check && !attacks(now, to, king(now, victim.Color())):
		return Discovery // The check came from behind the piece that moved.
	case same && attacks(now, to, stood) && second(now, to, stood):
		return Fork
	case same && stayed && skewered(now, to, reply.S1()) == at && (!check || now.Piece(reply.S1()).Type() == chess.King):
		return Skewer
	case stayed && line[j].capture() && attacks(was, to, at) && !defended(now, at):
		return Undermined
	case stayed && (check || reply.S2() == to) && attacks(now, reply.S1(), at) && !attacks(line[j+1].next.Board(), reply.S2(), at):
		return Undermined
	case check || !exact(victim):
		return ""
	case hit(now, stood) && pinned(now, stood):
		return Pin
	case !recapture(line[j+2].next, at) && pinnedDefender(line[j+1].next.Board(), at):
		return Paralysed
	case worth[victim.Type()] >= 3 && trapped(line[j].next, stood):
		return Trapped
	}
	return ""
}

func king(b *chess.Board, side chess.Color) chess.Square {
	for sq, p := range b.SquareMap() {
		if p.Type() == chess.King && p.Color() == side {
			return sq
		}
	}
	return chess.NoSquare
}

func slides(kind chess.PieceType) bool {
	return kind == chess.Bishop || kind == chess.Rook || kind == chess.Queen
}

func recapture(pos *chess.Position, at chess.Square) bool {
	for _, m := range pos.ValidMoves() {
		if m.S2() == at {
			return true
		}
	}
	return false
}

// loose reports that taking a piece with this attacker wins something.
func loose(b *chess.Board, attacker chess.PieceType, at chess.Square) bool {
	return worth[b.Piece(at).Type()] > worth[attacker] || !defended(b, at)
}

// second reports that the attacker also threatens the king or something else.
func second(b *chess.Board, from, target chess.Square) bool {
	piece := b.Piece(from)
	for sq, p := range b.SquareMap() {
		if sq != target && p.Color() != piece.Color() && attacks(b, from, sq) && (p.Type() == chess.King || worth[p.Type()] >= 3 && loose(b, piece.Type(), sq)) {
			return true
		}
	}
	return false
}

// ray returns the direction from one square to another, if they share a line.
func ray(from, to chess.Square) (dx, dy int, ok bool) {
	dx, dy = int(to.File())-int(from.File()), int(to.Rank())-int(from.Rank())
	n := max(dx, -dx, dy, -dy)
	if n == 0 || dx != 0 && dy != 0 && dx != dy && dx != -dy {
		return 0, 0, false
	}
	return dx / n, dy / n, true
}

// beyond returns the first piece after a square, going in a direction.
func beyond(b *chess.Board, s chess.Square, dx, dy int) chess.Square {
	for x, y := int(s.File())+dx, int(s.Rank())+dy; x >= 0 && x < 8 && y >= 0 && y < 8; x, y = x+dx, y+dy {
		if at := chess.NewSquare(chess.File(x), chess.Rank(y)); b.Piece(at) != chess.NoPiece {
			return at
		}
	}
	return chess.NoSquare
}

// behind returns the piece in line behind the one that a slider attacks.
func behind(b *chess.Board, from, front chess.Square) chess.Square {
	dx, dy, ok := ray(from, front)
	if !ok || !slides(b.Piece(from).Type()) || !attacks(b, from, front) {
		return chess.NoSquare
	}
	return beyond(b, front, dx, dy)
}

// skewered returns the lesser piece behind the one that has to move.
func skewered(b *chess.Board, from, front chess.Square) chess.Square {
	back := behind(b, from, front)
	if back == chess.NoSquare || b.Piece(front).Type() != chess.King && worth[b.Piece(front).Type()] < worth[b.Piece(back).Type()] {
		return chess.NoSquare
	}
	return back
}

func between(s, a, b chess.Square) bool {
	dx, dy, ok := ray(a, b)
	ex, ey, on := ray(a, s)
	fx, fy, off := ray(s, b)
	return ok && on && off && dx == ex && dy == ey && dx == fx && dy == fy
}

// pinnedTo returns the more valuable piece that would be exposed if the piece
// at s left its line.
func pinnedTo(b *chess.Board, s chess.Square) chess.Square {
	piece := b.Piece(s)
	for sq, p := range b.SquareMap() {
		if p.Color() == piece.Color() {
			continue
		}
		if back := behind(b, sq, s); back != chess.NoSquare {
			q := b.Piece(back)
			if q.Color() == piece.Color() && (q.Type() == chess.King || worth[q.Type()] > worth[piece.Type()] && worth[q.Type()] > worth[p.Type()]) {
				return back
			}
		}
	}
	return chess.NoSquare
}

func pinned(b *chess.Board, s chess.Square) bool { return pinnedTo(b, s) != chess.NoSquare }

// pinnedDefender reports that a piece guards a square but is pinned to its king.
func pinnedDefender(b *chess.Board, s chess.Square) bool {
	for sq, p := range b.SquareMap() {
		if sq == s || p.Color() != b.Piece(s).Color() || p.Type() == chess.King || !attacks(b, sq, s) {
			continue
		}
		if back := pinnedTo(b, sq); back != chess.NoSquare && b.Piece(back).Type() == chess.King {
			return true
		}
	}
	return false
}

// trapped reports that the piece at s is attacked and lost wherever it goes.
func trapped(pos *chess.Position, s chess.Square) bool {
	if !hit(pos.Board(), s) {
		return false
	}
	for _, m := range pos.ValidMoves() {
		if m.S1() != s {
			continue
		}
		next := pos.Update(m)
		if m.HasTag(chess.Capture) && worth[pos.Board().Piece(m.S2()).Type()] >= worth[pos.Board().Piece(s).Type()] || !hit(next.Board(), m.S2()) {
			return false
		}
	}
	return true
}

// hit reports that the enemy can win the piece at s.
func hit(b *chess.Board, s chess.Square) bool {
	piece := b.Piece(s)
	for sq, p := range b.SquareMap() {
		if p.Color() != piece.Color() && attacks(b, sq, s) && (p.Type() == chess.King && !defended(b, s) || p.Type() != chess.King && loose(b, p.Type(), s)) {
			return true
		}
	}
	return false
}
