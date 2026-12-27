package analysis

import (
	"context"
	"encoding/json"

	"github.com/notnil/chess"
)

// untimely is the smallest cost, in half points per thousand, that timing may
// explain. Any free move is worth something, so small costs prove nothing.
const untimely = 200

// trial is a position that shows what one free move would have changed.
type trial struct {
	n      narrator
	cause  *Cause
	fen    string
	proves func(Score) bool // Whether the score there proves the cause.
}

// timing explains costly moves by letting one side pass. That shows whether a
// move only came too early, and whether a side in a pawn ending would be fine if
// it did not have to move. It runs last, for moves without another reason.
func (a *Analyzer) timing(ctx context.Context, r *Report, positions []Position) (bool, error) {
	var trials []trial
	var targets []Position
	for i := range r.Positions {
		if n, ok := r.narrator(i); ok {
			for _, t := range n.trials() {
				trials, targets = append(trials, t), append(targets, Position{FEN: t.fen})
			}
		}
	}
	if len(targets) == 0 {
		return true, nil
	}
	key, _ := json.Marshal(targets)
	both, hit, err := a.cached(ctx, positions, pass{name: "timing", scale: 4, key: string(key), targets: targets, history: func(i int) []Position {
		return targets[i : i+1]
	}})
	if err != nil {
		return false, err
	}
	for i, t := range trials {
		if t.n.review.Cause == nil && t.proves(both.Positions[i].Score) {
			t.n.review.Cause = t.cause
		}
	}
	return hit, nil
}

func (n narrator) trials() []trial {
	if !n.costly() || n.review.Cause != nil || n.after.Terminal != "" || n.before.Unit == "mate" || n.after.Unit == "mate" || n.lost(n.after.Score) < untimely {
		return nil
	}
	if c, fen := n.postponed(); c != nil {
		return []trial{{n, c, fen, n.repaired}}
	}
	return n.cornered()
}

// postponed returns the reason to give if the move came too early, and the
// position that decides it: the better move is made, the opponent passes and
// then the costly move is made. If that repairs the damage, the move itself was
// not at fault.
func (n narrator) postponed() (*Cause, string) {
	best := follow(n.pos, n.before.Best)
	if len(best) == 0 || best[0].capture() || best[0].move.HasTag(chess.Check) {
		return nil, "" // A missed chance, and nobody can pass while in check.
	}
	m := best[0].move
	c := Cause{Kind: NeededDevelopment, Piece: kindName(n.pos.Board().Piece(m.S1()).Type())}
	switch {
	case m.HasTag(chess.KingSideCastle) || m.HasTag(chess.QueenSideCastle):
		c.Kind = NeededCastling
	case !atHome(n.pos.Board(), m.S1()):
		return nil, ""
	}
	passed, err := chess.FEN(turned(best[0].next.String()))
	if err != nil {
		return nil, ""
	}
	both := follow(chess.NewGame(passed).Position(), n.after.Move)
	if len(both) == 0 || both[0].next.Status() != chess.NoMethod {
		return nil, ""
	}
	return missed(c, best), both[0].next.String()
}

// lost returns how many half points per thousand the player is below the best move.
func (n narrator) lost(s Score) int {
	black := n.review.Side == "Black"
	return n.before.points(black) - s.points(black)
}

// repaired reports that hardly any damage is left with both moves made. If the
// free move gains more than the mistake cost, it could have hidden any fault.
func (n narrator) repaired(both Score) bool {
	cost, left := n.lost(n.after.Score), n.lost(both)
	return cost >= untimely && 10*left <= cost && -left < cost
}

// atHome reports a knight or bishop that has not been developed.
func atHome(b *chess.Board, s chess.Square) bool {
	p, rank := b.Piece(s), chess.Rank1
	if p.Color() == chess.Black {
		rank = chess.Rank8
	}
	return s.Rank() == rank && undeveloped(p.Type(), s.File())
}
