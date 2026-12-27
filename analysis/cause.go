package analysis

import (
	"fmt"
	"strings"

	"github.com/notnil/chess"
)

// Cause is the proven reason why a move was costly. It holds facts rather than
// text, so that the same reason can be worded, counted across games or turned
// into a hint. A move without a proven reason has no Cause.
type Cause struct {
	Kind string `json:"kind"`
	// Theme names the pattern that decided it, such as "Fork".
	Theme string `json:"theme,omitempty"`
	// Move is the stronger move for a missed chance, otherwise the reply that
	// punishes the played one.
	Move     string `json:"move,omitempty"`
	From     string `json:"from,omitempty"`     // Square that Move leads to.
	Piece    string `json:"piece,omitempty"`    // Most valuable piece lost or missed.
	Square   string `json:"square,omitempty"`   // Where that piece stood, if known.
	Material string `json:"material,omitempty"` // Such as "a bishop for a pawn".
	Mate     int    `json:"mate,omitempty"`     // Moves to mate.
}

// Kinds are stored with reviews. Add new ones instead of changing a meaning.
const (
	AllowedMate    = "allowed-mate"
	MissedMate     = "missed-mate"
	LostToCheck    = "lost-to-check"
	MissedCheck    = "missed-check"
	LostMaterial   = "lost-material"
	MissedMaterial = "missed-material"
	WonLess        = "won-less"
	RecapturedLess = "recaptured-less"
	MissedChase    = "missed-chase"
	AllowedChase   = "allowed-chase"
)

// evidence is everything a rule may use as proof.
type evidence struct {
	narrator
	played, best     []step
	lost, won        swing // Settled material after the played and best line.
	lostEnd, wonEnd  int   // Index of the deciding capture, or -1 if unsettled.
	matedIn, matesIn int   // Forced mate against and missed by the player.
}

// rules run in order of importance. The first proven one explains the move.
var rules = []func(evidence) *Cause{
	allowedMate, missedMate, pieceLostToCheck, pieceMissedByCheck, lostMaterial, wonLess, missedMaterial, lostPiece,
	// Positional reasons come last, since a tactic is always the better one.
	missedChase, allowedChase,
}

// cause returns nil when no rule can prove a reason.
func (n narrator) cause(played, best []step) *Cause {
	e := evidence{narrator: n, played: played, best: best}
	e.lost, e.lostEnd = exchange(n.pos, played)
	e.won, e.wonEnd = exchange(n.pos, best)
	was, now := n.mate(n.before.Score), n.mate(n.after.Score)
	if now < 0 && was >= 0 {
		e.matedIn = -now
	}
	if was > 0 && now <= 0 {
		e.matesIn = was
	}
	for _, rule := range rules {
		if c := rule(e); c != nil {
			return c
		}
	}
	return nil
}

func allowedMate(e evidence) *Cause {
	if e.matedIn == 0 {
		return nil
	}
	return e.punished(Cause{Kind: AllowedMate, Mate: e.matedIn})
}

func missedMate(e evidence) *Cause {
	if e.matesIn == 0 {
		return nil
	}
	return e.missed(Cause{Kind: MissedMate, Mate: e.matesIn})
}

// A check that wins a loose piece needs no quiet moves as proof, provided that
// the score agrees.
func pieceLostToCheck(e evidence) *Cause {
	if e.dropped() < 200 || !forks(e.played, 1) || e.after(e.played, 3).net > -2 {
		return nil
	}
	if c := e.lostToCheck(); worth[kindOf(c.Piece)] >= 3 {
		return c
	}
	return nil
}

// The same pattern for the player, who did not see it.
func pieceMissedByCheck(e evidence) *Cause {
	if e.dropped() < 200 || !forks(e.best, 0) || e.after(e.best, 2).net < 2 {
		return nil
	}
	board, target := e.best[0].next.Board(), e.best[2].move.S2()
	if worth[board.Piece(target).Type()] < 3 {
		return nil
	}
	return e.missed(Cause{Kind: MissedCheck, Theme: "Fork", Piece: kindName(board.Piece(target).Type()), Square: target.String()})
}

func lostMaterial(e evidence) *Cause {
	// The score must agree before blaming a lost piece on this move alone.
	alone := e.lostEnd > 0 && e.wonEnd < 0 && e.lost.net <= -2 && e.dropped() >= 200
	if !alone && !(e.lostEnd > 0 && e.wonEnd >= 0 && e.lost.net < 0 && e.won.net >= 0) {
		return nil
	}
	if e.lost.net == -1 && !e.pawn(e.played, e.lostEnd) {
		return nil
	}
	if forks(e.played, 1) {
		if c := e.lostToCheck(); e.lost.what == "a "+c.Piece {
			return c
		}
	}
	return e.punished(Cause{Kind: LostMaterial, Theme: theme(e.played, 1), Piece: e.lost.piece, Material: e.lost.what})
}

func wonLess(e evidence) *Cause {
	if e.lostEnd < 0 || e.wonEnd < 0 || e.lost.net <= 0 || e.won.net <= e.lost.net {
		return nil
	}
	kind := WonLess
	if e.played[0].move.S2().String() == e.taken {
		kind = RecapturedLess
	}
	return e.missed(Cause{Kind: kind, Theme: theme(e.best, 0), Piece: e.won.piece, Material: e.lost.what})
}

func missedMaterial(e evidence) *Cause {
	better := e.lostEnd >= 0 && e.won.net > e.lost.net || e.lostEnd < 0 && e.won.net >= 2 && e.dropped() >= 200
	if e.wonEnd < 0 || e.won.net <= 0 || !better {
		return nil
	}
	if e.won.net-max(e.lost.net, 0) == 1 && !e.pawn(e.best, e.wonEnd) {
		return nil
	}
	board := e.best[0].next.Board()
	if target := threat(board, e.best[0].move.S2()); target != chess.NoSquare && e.best[0].direct() {
		return e.missed(Cause{Kind: MissedCheck, Theme: "Fork", Piece: kindName(board.Piece(target).Type()), Square: target.String()})
	}
	return e.missed(Cause{Kind: MissedMaterial, Theme: theme(e.best, 0), Piece: e.won.piece, Material: e.won.what})
}

// lostPiece accepts a line that is still tense, so it stays vague about which
// piece is lost and needs the score to confirm it.
func lostPiece(e evidence) *Cause {
	last := len(e.played) - 1
	if last < 2 || e.played[last].capture() || e.dropped() < 200 || e.standing(e.narrator.after.Score) > bitWorse {
		return nil
	}
	if net := e.after(e.played, last).net; net != -3 && net != -4 {
		return nil
	}
	return e.punished(Cause{Kind: LostMaterial, Theme: theme(e.played, 1)})
}

// pawn confirms a claim about a single pawn. It must fall soon, or something
// else is to blame. Engine lines also leave pawns hanging that could simply be
// taken back, so those do not count.
func (e evidence) pawn(line []step, end int) bool {
	quiet := 0
	for _, s := range line[:end] {
		if !s.capture() {
			quiet++
		}
	}
	if quiet > 4 || e.dropped() < 50 {
		return false
	}
	for _, back := range line[end].next.ValidMoves() {
		if back.S2() == line[end].move.S2() {
			return false
		}
	}
	return true
}

// missedChase finds a quiet move that would have driven a piece away.
func missedChase(e evidence) *Cause {
	target := chased(e.best, 0)
	if target == chess.NoSquare || e.review.Loss < .1 || !e.peaceful(e.best) {
		return nil
	}
	// The chance is not missed if the same move still comes.
	for _, s := range e.played {
		if s.move.String() == e.best[0].move.String() {
			return nil
		}
	}
	return e.missed(Cause{Kind: MissedChase, Piece: kindName(e.pos.Board().Piece(target).Type()), Square: target.String()})
}

// allowedChase finds a piece that is driven away because it just moved there,
// or because it did not leave in time.
func allowedChase(e evidence) *Cause {
	target := chased(e.played, 1)
	if target == chess.NoSquare || e.review.Loss < .1 || !e.peaceful(e.played) {
		return nil
	}
	if target != e.played[0].move.S2() && target != e.best[0].move.S1() || chased(e.best, 1) != chess.NoSquare {
		return nil
	}
	return e.punished(Cause{Kind: AllowedChase, Piece: kindName(e.played[0].next.Board().Piece(target).Type()), Square: target.String()})
}

// peaceful reports that a line is long enough to judge and never wins or loses
// more than a pawn. Otherwise a tactic is the better explanation.
func (e evidence) peaceful(line []step) bool {
	if len(line) < 5 {
		return false
	}
	for i := range line[:len(line)-1] {
		if !line[i+1].capture() && e.after(line, i).big() {
			return false
		}
	}
	return true
}

// chased returns the square of a piece that the quiet move at i attacks with a
// cheaper one, if that piece moves at once without taking the attacker.
func chased(line []step, i int) chess.Square {
	if len(line) < i+2 || line[i].capture() || line[i].move.HasTag(chess.Check) {
		return chess.NoSquare
	}
	board, from, target := line[i].next.Board(), line[i].move.S2(), line[i+1].move.S1()
	piece := board.Piece(target).Type()
	if piece == chess.King || worth[board.Piece(from).Type()] >= worth[piece] || board.Piece(from).Type() == chess.King {
		return chess.NoSquare
	}
	if !attacks(board, from, target) || line[i+1].move.S2() == from {
		return chess.NoSquare
	}
	return target
}

func (e evidence) after(line []step, i int) swing {
	return material(e.pos.Board(), line[i].next.Board(), e.pos.Turn())
}

func (e evidence) lostToCheck() *Cause {
	board, target := e.played[2].next.Board(), e.played[3].move.S2()
	return e.punished(Cause{Kind: LostToCheck, Theme: "Fork", Piece: kindName(board.Piece(target).Type()), Square: target.String()})
}

func (e evidence) punished(c Cause) *Cause {
	if len(e.played) > 1 {
		c.Move, c.From = e.played[1].san, e.played[1].move.S2().String()
	}
	return &c
}

func (e evidence) missed(c Cause) *Cause {
	c.Move, c.From = e.best[0].san, e.best[0].move.S2().String()
	return &c
}

// takes reports that the piece moved at i captures something it attacked on its
// next move. Taking the piece that just blocked does not count.
func takes(line []step, i int) bool {
	if len(line) < i+3 || !line[i+2].capture() {
		return false
	}
	from, to := line[i].move.S2(), line[i+2].move.S2()
	return line[i+2].move.S1() == from && to != line[i+1].move.S2() && attacks(line[i].next.Board(), from, to)
}

// forks reports a quiet check at i that also wins something.
func forks(line []step, i int) bool {
	return takes(line, i) && line[i].direct() && !line[i].capture()
}

// theme names the pattern at i, but only if that piece went on to profit.
func theme(line []step, i int) string {
	if !takes(line, i) {
		return ""
	}
	if t := pattern(line[i].next.Board(), line[i].move.S2()); t != nil {
		return t.Name
	}
	return ""
}

func kindOf(name string) chess.PieceType {
	for kind := range worth {
		if kindName(kind) == name {
			return kind
		}
	}
	return chess.NoPieceType
}

// text words the reason. The flag reports that it already names the stronger
// move or needs none.
func (c Cause) text(side string) (string, bool) {
	piece, other := "the "+c.Piece, c.Piece
	if c.Piece == "pawn" {
		piece += " on " + c.Square
		other = piece
	}
	switch c.Kind {
	case AllowedMate:
		return fmt.Sprintf("Allows mate in %d.", c.Mate), false
	case MissedMate:
		return fmt.Sprintf("Misses mate in %d with %s.", c.Mate, c.Move), true
	case LostToCheck:
		return fmt.Sprintf("Drops %s. %s checks on %s and takes it next.", piece, opponent(side), c.From), true
	case MissedCheck:
		return fmt.Sprintf("Misses %s, which attacks the king and %s at once.", c.Move, other), true
	case LostMaterial:
		switch {
		case c.Material == "":
			return "Loses a piece.", false
		case strings.Contains(c.Material, " for "):
			return "Loses " + c.Material + ".", false
		}
		return "Drops " + c.Material + ".", false
	case MissedMaterial:
		return fmt.Sprintf("Misses %s, which wins %s.", c.Move, c.Material), true
	case WonLess:
		return fmt.Sprintf("Wins %s, but %s wins more.", c.Material, c.Move), true
	case RecapturedLess:
		return fmt.Sprintf("Recaptures, but %s wins more.", c.Move), true
	case MissedChase:
		return fmt.Sprintf("Misses %s, which chases the %s.", c.Move, c.Piece), true
	case AllowedChase:
		return fmt.Sprintf("Lets %s chase the %s with %s.", opponent(side), c.Piece, c.Move), false
	}
	return "", false
}
