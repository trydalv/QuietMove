package analysis

import (
	"context"
	"encoding/json"
	"strings"

	"chessgif/solver"

	"github.com/notnil/chess"
)

// reach is how many half-moves the solver looks ahead, the played one included.
// Captures are always played out, so the result is settled material.
const reach = 4

// allowance is how much worse than the best move a claimed one may be, in half
// points per thousand. A line that wins a pawn and loses the game proves nothing.
const allowance = 100

// claim explains a costly move by material that a player can count on the board.
// The solver finds it without an engine, so it is the same on every run. The
// engine only confirms that the move behind it is sound.
type claim struct {
	ply   int // Index of the position after the costly move.
	base  int // Index of the position where the line starts to win material.
	move  string
	cause *Cause
}

// claims covers every costly move that material can explain. The second result
// lists those that still need a search, each with the position to search.
func (r Report) claims(ctx context.Context) (proven, open []claim, after []Position, err error) {
	for i := range r.Positions {
		if err := ctx.Err(); err != nil {
			return nil, nil, nil, err
		}
		n, ok := r.narrator(i)
		// A forced mate is always the better explanation.
		if !ok || !n.costly() || n.after.Terminal != "" || n.before.Unit == "mate" || n.after.Unit == "mate" {
			continue
		}
		played, best := n.count()
		if len(played) == 0 || len(best) == 0 {
			continue
		}
		c := claim{ply: i, base: i - 1, move: best[0].move.String(), cause: n.blame(played, best)}
		if c.cause == nil {
			continue
		}
		next := best[0].next
		if c.cause.lost() {
			c.base, c.move, next = i, played[1].move.String(), played[1].next
		}
		if c.move == r.Positions[c.base].Best {
			proven = append(proven, c)
			continue
		}
		p := Position{FEN: next.String(), Move: c.move}
		switch next.Status() {
		case chess.NoMethod:
		case chess.Checkmate:
			p.Terminal = "checkmate"
		default:
			p.Terminal = "draw"
		}
		open, after = append(open, c), append(after, p)
	}
	return proven, open, after, nil
}

// confirm explains the costly moves whose claims hold.
func (a *Analyzer) confirm(ctx context.Context, r *Report, positions []Position) (bool, error) {
	proven, open, after, err := r.claims(ctx)
	if err != nil {
		return false, err
	}
	hit := true
	if len(open) > 0 {
		key, _ := json.Marshal(after)
		checked, cached, err := a.cached(ctx, positions, pass{name: "claims", key: string(key), targets: after, history: func(i int) []Position {
			end := open[i].base + 1
			return append(positions[:end:end], after[i])
		}})
		if err != nil {
			return false, err
		}
		hit = cached
		for i, c := range open {
			base := r.Positions[c.base]
			black := strings.Fields(base.FEN)[1] == "b"
			if base.points(black)-checked.Positions[i].points(black) <= allowance {
				proven = append(proven, c)
			}
		}
	}
	for _, c := range proven {
		r.Positions[c.ply].Review.Cause = c.cause
	}
	return hit, nil
}

// count returns the lines that decide the material after the played move and
// after the best one, or nothing if the played move does not fall short.
func (n narrator) count() (played, best []step) {
	type result struct {
		gain int
		line string
	}
	var lost, won [reach]result
	for d := 1; d < reach; d++ {
		reply, err := solver.After(n.before.FEN, n.after.Move, d)
		if err != nil {
			return nil, nil
		}
		top, err := solver.Best(n.before.FEN, d+1)
		if err != nil {
			return nil, nil
		}
		lost[d] = result{-reply.Gain, n.after.Move + " " + strings.Join(reply.Line, " ")}
		won[d] = result{top.Gain, strings.Join(top.Line, " ")}
		// Prefer the engine's own move if it wins as much.
		if same, err := solver.After(n.before.FEN, n.before.Best, d); err == nil && -same.Gain >= top.Gain {
			won[d] = result{-same.Gain, n.before.Best + " " + strings.Join(same.Line, " ")}
		}
	}
	// Looking further must not change the verdict.
	first := reach
	for d := reach - 1; d > 0 && won[d].gain > lost[d].gain; d-- {
		first = d
	}
	if first == reach || max(-lost[first].gain, won[first].gain) >= solver.Mate/2 {
		return nil, nil
	}
	// The shortest line is the clearest, unless it misses part of the damage.
	last := reach - 1
	for d := first; d <= last; d++ {
		if won[d].gain == won[last].gain && lost[d].gain == lost[last].gain {
			first = d
			break
		}
	}
	return follow(n.pos, lost[first].line), follow(n.pos, won[first].line)
}

// blame words what the counted lines show.
func (n narrator) blame(played, best []step) *Cause {
	for _, line := range [][]step{played, best} {
		for _, s := range line {
			if s.move.Promo() != chess.NoPieceType {
				return nil
			}
		}
	}
	result := func(line []step) swing {
		return material(n.pos.Board(), line[len(line)-1].next.Board(), n.pos.Turn())
	}
	lost, won := result(played), result(best)
	var c *Cause
	line := best
	switch {
	case won.net <= lost.net:
		return nil
	case won.net-lost.net > 1 && n.dropped() < 100:
		return nil // The score hardly moves, so the piece is compensated.
	case lost.net < 0:
		// Something was falling anyway. Only a clearly larger loss counts.
		if won.net < 0 && won.net-lost.net < 2 || len(played) < 2 {
			return nil
		}
		line = played
		c = punished(Cause{Kind: LostMaterial, Theme: theme(played, 1), Piece: lost.piece, Material: lost.what}, played)
		if target := double(played, 1); target != chess.NoSquare {
			c.Kind, c.Theme, c.Square, c.Material = LostToCheck, "Fork", target.String(), ""
			c.Piece = kindName(played[1].next.Board().Piece(target).Type())
		}
	case lost.net > 0:
		kind := WonLess
		if played[0].move.S2().String() == n.taken {
			kind = RecapturedLess
		}
		c = missed(Cause{Kind: kind, Theme: theme(best, 0), Piece: won.piece, Material: lost.what}, best)
	default:
		c = missed(Cause{Kind: MissedMaterial, Theme: theme(best, 0), Piece: won.piece, Material: won.what}, best)
		// The opponent may lose something else to save the attacked piece.
		if board := best[0].next.Board(); best[0].direct() && !best[0].capture() && won.net > 1 {
			if target := threat(board, best[0].move.S2()); target != chess.NoSquare {
				c.Kind, c.Theme, c.Square, c.Material = MissedCheck, "Fork", target.String(), ""
				c.Piece = kindName(board.Piece(target).Type())
			}
		}
	}
	c.Line = numbered(line)
	return c
}

// dropped is the fall in centipawns for the player who moved.
func (n narrator) dropped() int {
	if n.review.Side == "Black" {
		return n.after.Value - n.before.Value
	}
	return n.before.Value - n.after.Value
}

// double finds a quiet check at i whose piece also attacks something it takes
// later in the line, and returns the square of that second target.
func double(line []step, i int) chess.Square {
	if len(line) < i+3 || line[i].capture() || !line[i].direct() {
		return chess.NoSquare
	}
	board, from := line[i].next.Board(), line[i].move.S2()
	for j := i + 2; j < len(line); j += 2 {
		at := line[j].move.S2()
		if line[j].capture() && line[j].move.S1() == from && board.Piece(at) != chess.NoPiece && attacks(board, from, at) {
			return at
		}
		if line[j].move.S1() == from {
			break
		}
	}
	return chess.NoSquare
}

// lost reports that the opponent's reply proves the reason.
func (c Cause) lost() bool { return c.Kind == LostMaterial || c.Kind == LostToCheck }
