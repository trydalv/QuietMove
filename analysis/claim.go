package analysis

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"chessgif/solver"

	"github.com/notnil/chess"
)

// reach is how many half-moves the solver looks ahead, the played one included.
// Captures are always played out, so the result is settled material. Endgames
// have fewer moves to try and need more of them to promote a pawn.
func reach(pieces int) int {
	switch {
	case pieces == 0:
		return 16
	case pieces <= 2:
		return 8
	}
	return 4
}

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
		lost, won := n.count()
		played, best := lost.line, won.line
		var cause *Cause
		if len(played) > 0 && len(best) > 0 {
			cause = n.blame(lost, won)
		}
		// Pawns that fall in the pawn ending fall because of the trade.
		if cause == nil || !cause.lost() || lost.net > -3 || cause.Kind == AllowedPromotion {
			if c := n.trade(); c != nil && (cause == nil || c.Kind == AllowedTrade) {
				proven = append(proven, claim{ply: i, cause: c})
				continue
			}
		}
		if cause == nil {
			continue
		}
		c := claim{ply: i, base: i - 1, move: best[0].move.String(), cause: cause}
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
func (n narrator) count() (played, best tally) {
	type result struct {
		gain         int
		line, runner string
	}
	from, err := solver.New(n.before.FEN)
	if err != nil {
		return tally{}, tally{}
	}
	reach := reach(solver.Pieces(n.before.FEN))
	tops := from.Best(reach)
	replies, err := from.After(n.after.Move, reach-1)
	if err != nil {
		return tally{}, tally{}
	}
	same, _ := from.After(n.before.Best, reach-1)
	answer, _ := from.After(n.after.Move+" "+n.after.Best, reach-2)
	reach = min(len(replies)+1, len(tops))
	if same != nil {
		reach = min(reach, len(same)+1)
	}
	lost, won := make([]result, reach), make([]result, reach)
	for d := 1; d < reach; d++ {
		reply, top := replies[d-1], tops[d]
		lost[d] = result{-reply.Gain, n.after.Move + " " + strings.Join(reply.Line, " "), reply.Runner}
		won[d] = result{top.Gain, strings.Join(top.Line, " "), top.Runner}
		// Prefer the engine's own moves if they win as much.
		if same != nil && -same[d-1].Gain >= top.Gain {
			won[d] = result{-same[d-1].Gain, n.before.Best + " " + strings.Join(same[d-1].Line, " "), same[d-1].Runner}
		}
		if n.after.Best != "" && d > 1 && d-2 < len(answer) && answer[d-2].Gain <= lost[d].gain {
			lost[d] = result{answer[d-2].Gain, n.after.Move + " " + n.after.Best + " " + strings.Join(answer[d-2].Line, " "), answer[d-2].Runner}
		}
	}
	// Looking further must not change the verdict.
	first := reach
	for d := reach - 1; d > 0 && won[d].gain > lost[d].gain; d-- {
		first = d
	}
	if first == reach || max(-lost[first].gain, won[first].gain) >= solver.Mate/2 {
		return tally{}, tally{}
	}
	// The shortest line is the clearest, unless it misses part of the damage. A
	// pawn that falls much later is not worth a longer line once a piece is lost,
	// as long as the moves that decide it stay the same.
	last := reach - 1
	for d := first; d <= last; d++ {
		later, more := won[last].gain-won[d].gain, lost[d].gain-lost[last].gain
		same := begins(lost[d].line, lost[last].line, 2) && begins(won[d].line, won[last].line, 1)
		if later == 0 && more == 0 || same && later >= 0 && more >= 0 && later+more <= (won[last].gain-lost[last].gain)/4 {
			first = d
			break
		}
	}
	settle := func(r result, i int) tally {
		t := tally{line: follow(n.pos, r.line), runner: r.runner}
		result := func(line []step) swing {
			return material(n.pos.Board(), line[len(line)-1].next.Board(), n.pos.Turn())
		}
		if len(t.line) > 0 {
			t.swing = result(t.line)
			// Show why the last piece cannot be taken back.
			if more := answered(t.line, i); result(more).net == t.net {
				t.line = more
			}
		}
		if t.runner != "" {
			t.net = r.gain
		}
		return t
	}
	return settle(lost[first], 1), settle(won[first], 0)
}

// begins reports that two lines share their first moves.
func begins(a, b string, moves int) bool {
	x, y := strings.Fields(a), strings.Fields(b)
	return len(x) >= moves && len(y) >= moves && slices.Equal(x[:moves], y[:moves])
}

// tally is a counted line and what it leaves, seen by the player who moved.
type tally struct {
	swing
	line   []step
	runner string // Where a pawn promotes that nobody can catch.
}

// blame words what the counted lines show.
func (n narrator) blame(lost, won tally) *Cause {
	played, best := lost.line, won.line
	var c *Cause
	line := best
	switch {
	case won.net <= lost.net:
		return nil
	case won.net-lost.net > 1 && n.dropped() < 100:
		return nil // The score hardly moves, so the piece is compensated.
	case lost.net < 0 && (won.promotes(0) == "" || won.net <= -lost.net):
		// Something was falling anyway. Only a clearly larger loss counts.
		if won.net < 0 && won.net-lost.net < 2 || len(played) < 2 {
			return nil
		}
		line = played
		c = punished(Cause{Kind: LostMaterial, Piece: lost.piece, Material: lost.what}, played)
		n.name(c, played, 1)
		if at := lost.promotes(1); at != "" {
			c = punished(Cause{Kind: AllowedPromotion, Piece: "pawn", Square: at}, played)
		} else if target := double(played, 1); target != chess.NoSquare {
			c.Kind, c.Theme, c.At, c.Square, c.Material = LostToCheck, Fork, c.From, target.String(), ""
			c.Piece = kindName(played[1].next.Board().Piece(target).Type())
		}
		if c.lost() && c.Kind != AllowedPromotion {
			if at, by := fallen(played[0].next.Board(), played, 1, c.Piece); by != nil {
				c.Square, c.Slip = at.String(), n.slip(played, lost.net, at, by)
			}
		}
		if c.Piece == "pawn" {
			if theme := n.squeezed(played, 1, won.net); theme != "" {
				c.Theme, c.At, c.Slip = theme, c.From, ""
			}
		}
	case won.promotes(0) != "":
		c = missed(Cause{Kind: MissedPromotion, Piece: "pawn", Square: won.promotes(0)}, best)
	case lost.net > 0:
		kind := WonLess
		if played[0].move.S2().String() == n.taken {
			kind = RecapturedLess
		}
		c = missed(Cause{Kind: kind, Piece: won.piece, Material: lost.what}, best)
		n.name(c, best, 0)
	default:
		c = missed(Cause{Kind: MissedMaterial, Piece: won.piece, Material: won.what}, best)
		n.name(c, best, 0)
		if at, by := fallen(n.pos.Board(), best, 0, c.Piece); by != nil {
			c.Square = at.String()
		}
		// The opponent may lose something else to save the attacked piece.
		if board := best[0].next.Board(); best[0].direct() && !best[0].capture() && won.net > 1 {
			if target := threat(board, best[0].move.S2()); target != chess.NoSquare {
				c.Kind, c.Theme, c.At, c.Square, c.Material = MissedCheck, Fork, c.From, target.String(), ""
				c.Piece = kindName(board.Piece(target).Type())
			}
		}
	}
	if c.Kind == MissedPromotion || c.Kind == MissedMaterial && c.Piece == "pawn" {
		if theme := n.squeezed(best, 0, lost.net); theme != "" {
			c.Theme, c.At = theme, c.From
		}
	}
	c.Line = numbered(line)
	return c
}

// name adds the tactic that wins the piece for the side that moves at i.
func (n narrator) name(c *Cause, line []step, i int) {
	if m := tactic(n.pos, line, i, c.Piece); m.name != "" {
		c.Theme, c.At = m.name, m.at
	}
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
		target := board.Piece(at).Type()
		// Something else may be taken later on the square that the king left.
		if line[j].capture() && line[j].move.S1() == from && target != chess.NoPieceType && target != chess.King && attacks(board, from, at) {
			return at
		}
		if line[j].move.S1() == from {
			break
		}
	}
	return chess.NoSquare
}

// promoted returns the square where the side that moves at i gets a new piece
// and keeps it until the end of the line.
// It also counts a pawn that nobody can catch any more.
func (t tally) promotes(i int) string {
	made, now := chess.NoSquare, chess.NoSquare
	for j, s := range t.line {
		from, to, own := s.move.S1(), s.move.S2(), (j-i)%2 == 0
		switch {
		case own && s.move.Promo() != chess.NoPieceType:
			made, now = to, to
		case own && from == now:
			now = to
		case !own && to == now:
			made, now = chess.NoSquare, chess.NoSquare
		}
	}
	if made != chess.NoSquare {
		return made.String()
	}
	if (i == 0) == (t.net > 0) {
		return t.runner
	}
	return ""
}

// lost reports that the opponent's reply proves the reason.
func (c Cause) lost() bool {
	return c.Kind == LostMaterial || c.Kind == LostToCheck || c.Kind == AllowedPromotion
}
