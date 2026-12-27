package analysis

import (
	"context"
	"encoding/json"

	"github.com/notnil/chess"
)

// untimely is the smallest cost, in half points per thousand, that timing may
// explain. Any free move is worth something, so small costs prove nothing.
const untimely = 200

// timing explains costly moves that only failed because castling or developing
// a piece was more urgent. It makes the better move, lets the opponent pass and
// then makes the costly one. If that repairs the damage, the move itself was
// not at fault. It runs last, for moves without another reason.
func (a *Analyzer) timing(ctx context.Context, r *Report, positions []Position) (bool, error) {
	var early []narrator
	var causes []*Cause
	var targets []Position
	for i := range r.Positions {
		if n, ok := r.narrator(i); ok {
			if c, fen := n.postponed(); c != nil {
				early, causes, targets = append(early, n), append(causes, c), append(targets, Position{FEN: fen})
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
	for i, n := range early {
		if n.repaired(both.Positions[i].Score) {
			n.review.Cause = causes[i]
		}
	}
	return hit, nil
}

// postponed returns the reason to give if the move came too early, and the
// position with both moves made that decides it.
func (n narrator) postponed() (*Cause, string) {
	if !n.costly() || n.review.Cause != nil || n.after.Terminal != "" || n.before.Unit == "mate" || n.after.Unit == "mate" || n.lost(n.after.Score) < untimely {
		return nil, ""
	}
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
