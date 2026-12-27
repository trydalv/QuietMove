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
	// Runner is the square where a pawn promotes after Line because nobody can
	// catch it. Gain already counts the new queen.
	Runner string
}

// memory holds what is known about positions already searched. It only guides
// the order and skips lines that cannot matter, so full lines are kept.
type memory struct {
	key   uint64
	best  move
	value int16
	depth int8
	bound int8 // 1 if the value is at least, -1 if at most, 0 if exact.
}

const memories = 1 << 14

type search struct {
	seen  [memories]memory
	b     *board
	start int // Material at the root, from White's side.
	nodes int
	pv    [maxPly + 1][]move
}

// enough ends a search early in the rare position that is too wide for its
// depth. Counting nodes instead of time keeps results the same everywhere.
const enough = 200000

// Best finds the most material the side to move can force. The result at index
// i looks i+1 half-moves ahead, up to depth or until the search grows too large.
func Best(fen string, depth int) ([]Result, error) { return run(fen, "", depth) }

// After does the same for the opponent once move is played. The gain is still
// counted from the position before the move and from the opponent's side.
func After(fen, played string, depth int) ([]Result, error) { return run(fen, played, depth) }

func run(fen, played string, depth int) ([]Result, error) {
	b, err := parse(fen)
	if err != nil {
		return nil, err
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
			return nil, errors.New("illegal move " + played)
		}
	}
	var all []Result
	// Shallow searches first, so that a simple line wins over an equal deep one.
	for d := 1; d <= depth && s.nodes < enough; d++ {
		r := Result{Gain: s.full(d, 0, -2*Mate, 2*Mate), Nodes: s.nodes}
		for _, m := range s.pv[0] {
			r.Line = append(r.Line, m.String())
		}
		end := *b
		for _, m := range s.pv[0] {
			end.play(m)
		}
		if side, at := end.runner(); side != 0 && r.Gain < Mate/2 && r.Gain > -Mate/2 {
			r.Runner = name(at)
		}
		all = append(all, r)
	}
	return all, nil
}

func (s *search) balance() int {
	v := s.b.mat - s.start
	if s.b.men[0] == 0 || s.b.men[1] == 0 {
		side, _ := s.b.runner()
		v += int(side) * (worth[queen] - worth[pawn])
	}
	return int(s.b.side) * v
}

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
	key := s.b.hash ^ s.b.state()
	known := &s.seen[key%memories]
	if known.key == key {
		if int(known.depth) >= depth && ply > 0 && (known.bound > 0 && int(known.value) >= beta || known.bound < 0 && int(known.value) <= alpha) {
			return int(known.value)
		}
		if first == (move{}) {
			first = known.best
		}
	}
	keep := func(best move, value, bound int) {
		// The distance to a mate depends on where the search began.
		if value < Mate/2 && value > -Mate/2 {
			*known = memory{key, best, int16(value), int8(depth), int8(bound)}
		}
	}
	moves := s.b.moves(make([]move, 0, 48), false)
	s.order(moves, first)
	any, best, bound := false, move{}, -1
	for _, m := range moves {
		u, legal := s.b.play(m)
		if !legal {
			s.b.back(m, u)
			continue
		}
		any = true
		// A pawn one step from promotion decides more than the depth shows.
		next := depth - 1
		if s.b.near(m) {
			next++
		}
		v := -s.full(next, ply+1, -beta, -alpha)
		s.b.back(m, u)
		if v > alpha {
			alpha, best, bound = v, m, 0
			if v >= beta {
				keep(m, v, 1)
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
	keep(best, alpha, bound)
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
