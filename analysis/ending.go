package analysis

import (
	"strings"

	"chessgif/solver"

	"github.com/notnil/chess"
)

// Pawn endings are often decided by moves that take nothing. Two reasons cover
// most of them: a trade that leads to the wrong pawn ending, and zugzwang, where
// a side would be fine if it did not have to move.

// Names are stored with reviews. Add new ones instead of changing a meaning.
const (
	Zugzwang   = "Zugzwang"
	Opposition = "Opposition" // Zugzwang by a king that faces the other one.
)

// Offered is the slip of a player who started the trade.
const Offered = "offered"

// trade returns the reason if the last pieces go off evenly and the pawn ending
// that is left differs from what the player could have had. No further search is
// needed: the trade is the engine's own line, so its score is that of the ending.
func (n narrator) trade() *Cause {
	was, now := n.standing(n.before.Score), n.standing(n.after.Score)
	played, best := n.lines()
	if i := traded(n.pos, played, 4); i > 0 {
		c := Cause{Kind: AllowedTrade, Line: numbered(played[:i+1])}
		switch {
		case now == losing && was > muchWorse:
			c.Ending = "lost"
		case now == equal && was == winning:
			c.Ending = "drawn"
		default:
			return nil
		}
		if i == 1 || i == 2 && played[1].move.S2() == played[0].move.S2() {
			c.Slip = Offered
		}
		return punished(c, played)
	}
	if i := traded(n.pos, best, 3); i > 0 {
		c := Cause{Kind: MissedTrade, Line: numbered(best[:i+1])}
		switch {
		case was == winning && now < winning:
			c.Ending = "won"
		case was == equal && now == losing:
			c.Ending = "drawn"
		default:
			return nil
		}
		return missed(c, best)
	}
	return nil
}

// traded returns the index of the move that takes the last piece in an even
// trade on one square, or 0 if that does not happen within the first moves.
func traded(pos *chess.Position, line []step, within int) int {
	if solver.Pieces(pos.String()) < 2 {
		return 0
	}
	for i, s := range line[:min(within, len(line))] {
		if s.move.Promo() != chess.NoPieceType {
			return 0
		}
		if solver.Pieces(s.next.String()) > 0 {
			continue
		}
		if i > 0 && s.capture() && line[i-1].capture() && s.move.S2() == line[i-1].move.S2() && material(pos.Board(), s.next.Board(), pos.Turn()).net == 0 {
			return i
		}
		return 0
	}
	return 0
}

// waits reports a pawn ending in which a quiet move may have left the other side
// without a good answer. Nobody can pass while in check.
func waits(s step) bool {
	return !s.capture() && !s.move.HasTag(chess.Check) && s.move.Promo() == chess.NoPieceType &&
		s.next.Status() == chess.NoMethod && solver.Pieces(s.next.String()) == 0
}

// squeeze names a zugzwang after the move that caused it.
func squeeze(s step) string {
	board, at := s.next.Board(), s.move.S2()
	if board.Piece(at).Type() != chess.King {
		return Zugzwang
	}
	other := king(board, s.next.Turn())
	files, ranks := int(at.File())-int(other.File()), int(at.Rank())-int(other.Rank())
	if files == 0 && ranks*ranks == 4 || ranks == 0 && files*files == 4 {
		return Opposition
	}
	return Zugzwang
}

// squeezed names the zugzwang if the counted material only changes hands because
// the side to move after line[i] cannot pass. Kept is the material the player
// must be left with after such a pass to prove it.
func (n narrator) squeezed(line []step, i, kept int) string {
	if len(line) <= i || !waits(line[i]) {
		return ""
	}
	next := line[i].next
	from, err := solver.New(turned(next.String()))
	if err != nil {
		return ""
	}
	again := from.Best(reach(0) - i - 1)
	if len(again) < len(line)-i-1 {
		return "" // Too wide to look as far as the line does.
	}
	left, gain := material(n.pos.Board(), next.Board(), n.pos.Turn()).net, again[len(again)-1].Gain
	if i == 0 && left+gain <= kept || i == 1 && left-gain >= kept {
		return squeeze(line[i])
	}
	return ""
}

// cornered returns the trials that can prove a zugzwang nobody can count.
func (n narrator) cornered() []trial {
	var out []trial
	black := n.review.Side == "Black"
	add := func(line []step, i int, c Cause, proves func(Score) bool) {
		if len(line) <= i || !waits(line[i]) {
			return
		}
		passed, err := chess.FEN(turned(line[i].next.String()))
		if err != nil {
			return
		}
		if pos := chess.NewGame(passed).Position(); pos.Status() == chess.NoMethod {
			c.Theme = squeeze(line[i])
			c.Move, c.From = line[i].san, line[i].move.S2().String()
			out = append(out, trial{n, &c, pos.String(), proves})
		}
	}
	cost := n.lost(n.after.Score)
	if n.after.points(black) <= 500 {
		// The player would hold if allowed to pass after the reply.
		add(follow(n.pos, n.after.Move+" "+n.after.Best), 1, Cause{Kind: AllowedZugzwang}, func(s Score) bool { return 10*n.lost(s) <= cost })
	}
	if n.before.points(black) >= 1500 {
		// The better move wins nothing if the opponent may pass after it.
		add(follow(n.pos, n.before.Best), 0, Cause{Kind: MissedZugzwang}, func(s Score) bool { return 10*n.lost(s) >= 9*cost })
	}
	return out
}

// forced words the reasons of this file. The flag reports that the text names the
// stronger move already.
func (c Cause) forced(side string) (string, bool) {
	other := opponent(side)
	switch c.Kind {
	case AllowedTrade:
		if c.Slip == Offered {
			return "Trades into a " + c.Ending + " pawn ending.", false
		}
		return "Lets " + other + " trade into a " + strings.Replace(c.Ending, "lost", "won", 1) + " pawn ending.", false
	case MissedTrade:
		how := "offers a trade"
		if strings.Contains(c.Move, "x") {
			how = "trades"
		}
		return "Misses " + c.Move + ", which " + how + " into a " + c.Ending + " pawn ending.", true
	}
	if !c.squeezes() {
		return "", false
	}
	lost, won := "Runs out of good moves after "+other+"’s "+c.Move, "Misses "+c.Move+", which leaves "+other+" without a good move"
	if c.Theme == Opposition {
		lost, won = "Loses the opposition", "Misses "+c.Move+", which takes the opposition"
	}
	switch c.Kind {
	case AllowedZugzwang:
		if c.Theme == Opposition {
			lost = "Lets " + other + " take the opposition with " + c.Move
		}
		return lost + ".", false
	case MissedZugzwang:
		return won + ".", true
	case LostMaterial:
		return lost + " and drops " + c.described() + ".", false
	case AllowedPromotion:
		return lost + " and lets a pawn promote on " + c.Square + ".", false
	case MissedMaterial:
		return won + " and wins " + c.described() + ".", true
	case MissedPromotion:
		return won + ". A pawn then promotes on " + c.Square + ".", true
	}
	return "", false
}

func (c Cause) squeezes() bool { return c.Theme == Zugzwang || c.Theme == Opposition }
