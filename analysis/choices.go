package analysis

import "github.com/notnil/chess"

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
		if !ok || n.after.Move == n.before.Best || n.review.Loss < .05 || n.review.Label == "Forced" {
			continue
		}
		played, best := n.lines()
		if len(played) == 0 || len(best) == 0 {
			continue
		}
		wrong, _ := n.problem(played, best)
		out = append(out, Alternative{
			Ply: i, Before: n.before.Score,
			Played: Choice{n.after.Score, joined(wrong, n.change()), n.steps(played)},
			// The search before the move already scores its best line.
			Best: Choice{n.before.Score, n.reason(best), n.steps(best)},
		})
	}
	return out
}

// reason explains the recommended move without comparing it.
func (n narrator) reason(best []step) string {
	text := sentence(best[0].san, describe(n.pos, best[0], n.taken))
	if m := n.mate(n.before.Score); m > 0 {
		return joined(text, n.review.Side+" can force mate from here.")
	}
	if gain, end := exchange(n.pos, best); end > 0 && gain.net > 0 {
		text = joined(text, n.review.Side+" wins "+gain.what+" by "+numbered(best[end:end+1])+".")
	}
	if text == "" {
		text = best[0].san + " is the engine’s first choice."
	}
	standing := n.standing(n.before.Score)
	if standing == "about equal" {
		return joined(text, "It keeps the position about equal ("+displayScore(n.before.Score)+").")
	}
	return joined(text, n.review.Side+" stays "+standing+" ("+displayScore(n.before.Score)+").")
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
		out = append(out, Step{p, sentence(s.san, describe(pos, s, taken))})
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
