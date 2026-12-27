package solver

import (
	"errors"
	"sort"
)

// Mate outweighs any material. Quicker mates score higher.
const (
	Mate   = 1000
	maxPly = 32
)

// Result is what a side can force, in pawns, compared with the material when
// the search began. Line holds the moves in UCI notation.
type Result struct {
	Gain  int
	Line  []string
	Nodes int
}

type search struct {
	b     *board
	start int // Material at the root, from White's side.
	nodes int
	pv    [maxPly + 1][]move
}

// Best finds the most material the side to move can force within depth plies.
func Best(fen string, depth int) (Result, error) { return run(fen, "", depth) }

// After does the same for the opponent once move is played. The gain is still
// counted from the position before the move and from the opponent's side.
func After(fen, played string, depth int) (Result, error) { return run(fen, played, depth) }

func run(fen, played string, depth int) (Result, error) {
	b, err := parse(fen)
	if err != nil {
		return Result{}, err
	}
	s := &search{b: b, start: b.mat}
	if played != "" {
		found := false
		for _, m := range b.moves(nil, false) {
			if m.String() != played {
				continue
			}
			u, legal := b.play(m)
			if found = legal; legal {
				break
			}
			b.back(m, u)
		}
		if !found {
			return Result{}, errors.New("illegal move " + played)
		}
	}
	gain := 0
	// Shallow searches first, so that a simple line wins over an equal deep one.
	for d := 1; d <= depth; d++ {
		gain = s.full(d, 0, -2*Mate, 2*Mate)
	}
	r := Result{Gain: gain, Nodes: s.nodes}
	for _, m := range s.pv[0] {
		r.Line = append(r.Line, m.String())
	}
	return r, nil
}

func (s *search) balance() int { return int(s.b.side) * (s.b.mat - s.start) }

// order puts the previous best move first, then captures of the most valuable
// piece by the cheapest one. The sort is stable so that results repeat.
func (s *search) order(moves []move, first move) {
	key := func(m move) int {
		if m == first {
			return 1000
		}
		k := 0
		if c := s.b.sq[m.to]; c != 0 {
			k = 20*worth[abs(c)] - worth[abs(s.b.sq[m.from])] + 10
		}
		return k + 20*worth[m.promo]
	}
	sort.SliceStable(moves, func(i, j int) bool { return key(moves[i]) > key(moves[j]) })
}

func (s *search) full(depth, ply, alpha, beta int) int {
	s.nodes++
	var first move
	if ply < len(s.pv[0]) {
		first = s.pv[0][ply]
	}
	check := s.b.inCheck()
	if depth <= 0 && !check || ply >= maxPly {
		return s.quiet(ply, alpha, beta)
	}
	s.pv[ply] = nil
	moves := s.b.moves(make([]move, 0, 48), false)
	s.order(moves, first)
	any := false
	for _, m := range moves {
		u, legal := s.b.play(m)
		if !legal {
			s.b.back(m, u)
			continue
		}
		any = true
		v := -s.full(depth-1, ply+1, -beta, -alpha)
		s.b.back(m, u)
		if v > alpha {
			alpha = v
			if v >= beta {
				return v
			}
			s.pv[ply] = append([]move{m}, s.pv[ply+1]...)
		}
	}
	if !any {
		if check {
			return ply - Mate
		}
		return 0 // Stalemate gives nothing to either side.
	}
	return alpha
}

// quiet plays out captures, so that a search never stops in the middle of one.
func (s *search) quiet(ply, alpha, beta int) int {
	s.nodes++
	s.pv[min(ply, maxPly)] = nil
	v := s.balance()
	if v > alpha {
		alpha = v
	}
	if alpha >= beta || ply >= maxPly {
		return alpha
	}
	moves := s.b.moves(make([]move, 0, 16), true)
	s.order(moves, move{})
	for _, m := range moves {
		u, legal := s.b.play(m)
		if !legal {
			s.b.back(m, u)
			continue
		}
		v := -s.quiet(ply+1, -beta, -alpha)
		s.b.back(m, u)
		if v > alpha {
			alpha = v
			if v >= beta {
				return v
			}
			s.pv[ply] = append([]move{m}, s.pv[ply+1]...)
		}
	}
	return alpha
}
