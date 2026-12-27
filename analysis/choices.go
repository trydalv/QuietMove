package analysis

import (
	"fmt"

	"github.com/notnil/chess"
)

// Step is one move of a line that can be replayed on the board.
type Step struct {
	Position
	Note string `json:"note,omitempty"`
}

// Choice is a move and the engine's expected continuation. Score belongs to
// the position after the move, from White's side.
type Choice struct {
	Score Score  `json:"score"`
	Why   string `json:"why"`
	Steps []Step `json:"steps"`
}

// Alternative compares a costly move with the engine's pick. Both start from
// the position before Ply.
type Alternative struct {
	Ply    int    `json:"ply"`
	Before Score  `json:"before"`
	Played Choice `json:"played"`
	Best   Choice `json:"best"`
}

// Alternatives returns every move that cost at least an Inaccuracy.
func (r Report) Alternatives() []Alternative {
	var out []Alternative
	for i := 1; i < len(r.Positions); i++ {
		n, ok := r.narrator(i)
		if !ok || !n.costly() {
			continue
		}
		played, best := n.lines()
		if len(played) == 0 || len(best) == 0 {
			continue
		}
		wrong, _ := n.cost(played, best)
		out = append(out, Alternative{
			Ply: i, Before: n.before.Score,
			Played: Choice{n.after.Score, wrong, n.steps(played)},
			// The search before the move already scores its best line.
			Best: Choice{n.before.Score, n.reason(best), n.steps(best)},
		})
	}
	return out
}

// reason explains the recommended move without comparing it.
func (n narrator) reason(best []step) string {
	if m := n.mate(n.before.Score); m > 0 {
		return fmt.Sprintf("Forces mate in %d.", m)
	}
	fact := sentence(describe(n.pos, best[0], n.taken))
	if gain, end := exchange(n.pos, best); end >= 0 && gain.net > 0 {
		if end == 0 {
			return fact
		}
		return joined(fact, "Wins "+gain.what+".")
	}
	side, other := n.review.Side, opponent(n.review.Side)
	keeps := map[int]string{
		winning: "Keeps " + side + " winning.", muchBetter: "Keeps the advantage.", bitBetter: "Keeps a small edge.",
		equal: "Keeps the balance.", bitWorse: "Holds " + other + " to a small edge.",
	}[n.standing(n.before.Score)]
	if keeps == "" {
		keeps = "Limits the damage."
	}
	return joined(fact, keeps)
}

// steps keeps enough of a line to show its last capture and one reply.
func (n narrator) steps(line []step) []Step {
	keep := 5
	if _, end := exchange(n.pos, line); end >= 0 {
		keep = max(keep, end+2)
	}
	var out []Step
	pos, taken := n.pos, n.taken
	for i, s := range line[:min(len(line), keep)] {
		p := Position{FEN: s.next.String(), Label: numbered(line[i : i+1]), Move: s.move.String()}
		switch s.next.Status() {
		case chess.Checkmate:
			p.Terminal = "checkmate"
		case chess.Stalemate:
			p.Terminal = "stalemate"
		}
		out = append(out, Step{p, sentence(describe(pos, s, taken))})
		pos, taken = s.next, ""
		if s.capture() {
			taken = s.move.S2().String()
		}
	}
	return out
}

func joined(a, b string) string {
	if a == "" {
		return b
	}
	return a + " " + b
}
