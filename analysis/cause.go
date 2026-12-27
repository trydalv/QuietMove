package analysis

import (
	"fmt"
	"strings"
)

// Cause is the proven reason why a move was costly. It holds facts rather than
// text, so that the same reason can be worded, counted across games or turned
// into a hint. A move without a proven reason has no Cause.
type Cause struct {
	Kind string `json:"kind"`
	// Theme names the tactic that decided it, such as Fork (see motif.go).
	Theme string `json:"theme,omitempty"`
	At    string `json:"at,omitempty"` // Square where the tactic was played.
	// Slip tells what the played move did to let it happen (see slip.go).
	Slip string `json:"slip,omitempty"`
	// Move is the stronger move for a missed chance, otherwise the reply that
	// punishes the played one.
	Move     string `json:"move,omitempty"`
	From     string `json:"from,omitempty"`     // Square that Move leads to.
	Piece    string `json:"piece,omitempty"`    // Most valuable piece lost or missed.
	Square   string `json:"square,omitempty"`   // Where that piece stood, if known.
	Material string `json:"material,omitempty"` // Such as "a bishop for a pawn".
	Mate     int    `json:"mate,omitempty"`     // Moves to mate.
	Line     string `json:"line,omitempty"`     // Counted moves that prove it.
	// Ending is the pawn ending after a trade: won, drawn or lost for the player.
	Ending string `json:"ending,omitempty"`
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

	AllowedPromotion = "allowed-promotion"
	MissedPromotion  = "missed-promotion"

	// The move came too early (see timing.go).
	NeededCastling    = "needed-castling"
	NeededDevelopment = "needed-development"

	// Pawn endings (see ending.go).
	AllowedTrade    = "allowed-trade"
	MissedTrade     = "missed-trade"
	AllowedZugzwang = "allowed-zugzwang"
	MissedZugzwang  = "missed-zugzwang"
)

// chance tells whether the badge may speak of a missed chance. It may not if the
// played move itself lost something. Without a proven reason nothing says so.
func (c *Cause) chance() bool {
	if c == nil {
		return true
	}
	switch c.Kind {
	case MissedMate, MissedCheck, MissedMaterial, MissedPromotion, WonLess, RecapturedLess, MissedTrade, MissedZugzwang:
		return true
	}
	return false
}

// cause returns a forced mate, or else the counted reason that the engine
// confirmed (see claim.go). Engine lines alone prove nothing: they change with
// the engine and its budget, and two engines rarely agree on one.
func (n narrator) cause(played, best []step) *Cause {
	was, now := n.mate(n.before.Score), n.mate(n.after.Score)
	switch {
	case now < 0 && was >= 0:
		return punished(Cause{Kind: AllowedMate, Mate: -now}, played)
	case was > 0 && now <= 0:
		return missed(Cause{Kind: MissedMate, Mate: was}, best)
	}
	return n.review.Cause
}

// punished adds the reply that proves the reason.
func punished(c Cause, played []step) *Cause {
	if len(played) > 1 {
		c.Move, c.From = played[1].san, played[1].move.S2().String()
	}
	return &c
}

// missed adds the move that was overlooked.
func missed(c Cause, best []step) *Cause {
	c.Move, c.From = best[0].san, best[0].move.S2().String()
	return &c
}

// described adds which pawn it was, or what was wrong with the lost piece, to
// the counted material.
func (c Cause) described() string {
	if c.Material == "a pawn" && c.Square != "" && c.Square != c.From {
		return "the pawn on " + c.Square
	}
	how := map[string]string{Pin: "a pinned ", Trapped: "a trapped "}[c.Theme]
	if rest, ok := strings.CutPrefix(c.Material, "a "+c.Piece); ok && how != "" {
		return how + c.Piece + rest
	}
	return c.Material
}

// defender tells why a guarded piece could still be taken.
func (c Cause) defender() string {
	return map[string]string{Paralysed: " Its defender is pinned.", Overloaded: " Its defender is needed elsewhere."}[c.Theme]
}

// text words the reason. The flag reports that it already names the stronger
// move or needs none.
func (c Cause) text(side string) (string, bool) {
	if text, complete := c.forced(side); text != "" {
		return text, complete
	}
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
		if c.Material == "" {
			return "Loses a piece.", false
		}
		verb, allows := "Drops ", "Allows"
		if c.Slip == Overlooked {
			allows = "Overlooks"
		}
		if strings.Contains(c.Material, " for ") {
			verb = "Loses "
		}
		switch c.Theme {
		case Fork:
			return fmt.Sprintf("%s a fork on %s that wins %s.", allows, c.At, c.described()), false
		case Skewer, Discovery:
			return fmt.Sprintf("%s a %s that wins %s.", allows, strings.ToLower(c.Theme), c.described()), false
		case Undermined:
			return fmt.Sprintf("Lets %s remove a defender and win %s.", opponent(side), c.described()), false
		}
		if c.defender() != "" {
			return verb + c.described() + "." + c.defender(), true
		}
		if (c.Theme == "" || c.Theme == Hanging) && !strings.Contains(c.Material, " for ") {
			switch c.Slip {
			case Exposed:
				return fmt.Sprintf("Puts a %s where it can be taken.", c.Piece), false
			case Abandoned:
				return fmt.Sprintf("Takes a defender away from the %s on %s.", c.Piece, c.Square), false
			case Opened:
				return fmt.Sprintf("Opens the line to the %s on %s.", c.Piece, c.Square), false
			case Overlooked:
				return fmt.Sprintf("Overlooks the threat to the %s on %s.", c.Piece, c.Square), false
			}
		}
		return verb + c.described() + ".", false
	case MissedMaterial:
		switch c.Theme {
		case Fork, Skewer, Discovery:
			return fmt.Sprintf("Misses %s, which wins %s with a %s.", c.Move, c.described(), strings.ToLower(c.Theme)), true
		case Undermined:
			return fmt.Sprintf("Misses %s, which wins %s by removing a defender.", c.Move, c.described()), true
		}
		return fmt.Sprintf("Misses %s, which wins %s.%s", c.Move, c.described(), c.defender()), true
	case WonLess:
		return fmt.Sprintf("Wins %s, but %s wins more.", c.Material, c.Move), true
	case RecapturedLess:
		return fmt.Sprintf("Recaptures, but %s wins more.", c.Move), true
	case AllowedPromotion:
		return fmt.Sprintf("Lets %s promote a pawn on %s.", opponent(side), c.Square), false
	case MissedPromotion:
		if c.From == c.Square && strings.Contains(c.Move, "=") {
			return fmt.Sprintf("Misses %s.", c.Move), true
		}
		return fmt.Sprintf("Misses %s, after which a pawn promotes on %s.", c.Move, c.Square), true
	case NeededCastling:
		if c.Move == "O-O-O" {
			return "Comes too early. The king needed to castle queenside first.", true
		}
		return "Comes too early. The king needed to castle first.", true
	case NeededDevelopment:
		return fmt.Sprintf("Comes too early. The %s was needed on %s first.", c.Piece, c.From), true
	}
	return "", false
}
