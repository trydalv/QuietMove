// Package solver looks for material the way a club player does: a few moves
// ahead, counting pieces and nothing else. It is deterministic, needs no chess
// engine and finds the simplest way to win something rather than the best move.
package solver

import (
	"errors"
	"math/bits"
	"strings"
)

// Pieces are positive for White and negative for Black.
const (
	pawn = iota + 1
	knight
	bishop
	rook
	queen
	king
)

var worth = [7]int{0, 1, 3, 3, 5, 9, 0}

// board uses the 0x88 layout: a square is on the board if s&0x88 == 0.
type board struct {
	sq     [128]int8
	side   int8 // 1 for White, -1 for Black.
	castle uint8
	ep     int // Square behind a pawn that just moved two steps, or -1.
	kings  [2]int
	mat    int       // White's material minus Black's.
	men    [2]int    // Pieces other than kings and pawns.
	all    [2]uint64 // Squares of each side, one bit per square.
	hash   uint64
}

type move struct {
	from, to int
	promo    int8
	ep       bool
}

type undo struct {
	captured int8
	castle   uint8
	ep, mat  int
	men      [2]int
	all      [2]uint64
	hash     uint64
}

const (
	whiteShort = 1 << iota
	whiteLong
	blackShort
	blackLong
)

var (
	knightSteps = []int{33, 31, 18, 14, -33, -31, -18, -14}
	kingSteps   = []int{1, -1, 16, -16, 17, 15, -17, -15}
	bishopSteps = kingSteps[4:]
	rookSteps   = kingSteps[:4]
)

// Fixed keys, so that every run is the same.
var (
	pieceKeys [13][128]uint64 // Indexed by piece plus king.
	stateKeys [16 + 128 + 1]uint64
)

func init() {
	seed := uint64(0x9e3779b97f4a7c15)
	next := func() uint64 {
		seed ^= seed << 13
		seed ^= seed >> 7
		seed ^= seed << 17
		return seed
	}
	for p := range pieceKeys {
		for s := range pieceKeys[p] {
			pieceKeys[p][s] = next()
		}
	}
	for i := range stateKeys {
		stateKeys[i] = next()
	}
}

// state covers what the pieces do not show.
func (b *board) state() uint64 {
	k := stateKeys[b.castle]
	if b.ep >= 0 {
		k ^= stateKeys[16+b.ep]
	}
	if b.side < 0 {
		k ^= stateKeys[16+128]
	}
	return k
}

// put changes a square and keeps the hash in step.
func (b *board) put(s int, p int8) {
	bit := uint64(1) << ((s + s&7) >> 1)
	if old := b.sq[s]; old != 0 {
		b.hash ^= pieceKeys[old+king][s]
		b.all[index(old)] &^= bit
	}
	if p != 0 {
		b.hash ^= pieceKeys[p+king][s]
		b.all[index(p)] |= bit
	}
	b.sq[s] = p
}

// lowest returns the first square of a set.
func lowest(set uint64) int {
	n := bits.TrailingZeros64(set)
	return n + n&^7
}

func index(side int8) int {
	if side > 0 {
		return 0
	}
	return 1
}

func abs(p int8) int8 {
	if p < 0 {
		return -p
	}
	return p
}

func parse(fen string) (*board, error) {
	f := strings.Fields(fen)
	if len(f) < 4 {
		return nil, errors.New("incomplete FEN")
	}
	b := &board{side: 1, ep: -1, kings: [2]int{-1, -1}}
	rank, file := 7, 0
	for _, c := range f[0] {
		switch {
		case c == '/':
			rank, file = rank-1, 0
		case c >= '1' && c <= '8':
			file += int(c - '0')
		default:
			kind := int8(strings.IndexRune("pnbrqk", c|0x20) + 1)
			if kind == 0 || file > 7 || rank < 0 {
				return nil, errors.New("invalid FEN")
			}
			s := rank*16 + file
			if c >= 'a' {
				kind = -kind
			}
			b.put(s, kind)
			if k := abs(kind); k > pawn && k < king {
				b.men[index(kind)]++
			}
			if abs(kind) == king {
				b.kings[index(kind)] = s
			}
			if kind > 0 {
				b.mat += worth[kind]
			} else {
				b.mat -= worth[-kind]
			}
			file++
		}
	}
	if b.kings[0] < 0 || b.kings[1] < 0 {
		return nil, errors.New("missing king")
	}
	if f[1] == "b" {
		b.side = -1
	}
	for i, c := range "KQkq" {
		if strings.ContainsRune(f[2], c) {
			b.castle |= 1 << i
		}
	}
	if len(f[3]) == 2 {
		b.ep = int(f[3][1]-'1')*16 + int(f[3][0]-'a')
	}
	return b, nil
}

func (b *board) attacked(s int, by int8) bool {
	for _, d := range []int{15, 17} {
		if t := s - int(by)*d; t&0x88 == 0 && b.sq[t] == by*pawn {
			return true
		}
	}
	if b.men[index(by)] == 0 {
		k := b.kings[index(by)]
		return max(s>>4-k>>4, k>>4-s>>4, s&7-k&7, k&7-s&7) == 1
	}
	for _, d := range knightSteps {
		if t := s + d; t&0x88 == 0 && b.sq[t] == by*knight {
			return true
		}
	}
	for i, d := range kingSteps {
		slider := int8(rook)
		if i >= 4 {
			slider = bishop
		}
		for t, n := s+d, 1; t&0x88 == 0; t, n = t+d, n+1 {
			p := b.sq[t]
			if p == 0 {
				continue
			}
			if p == by*slider || p == by*queen || n == 1 && p == by*king {
				return true
			}
			break
		}
	}
	return false
}

func (b *board) inCheck() bool { return b.attacked(b.kings[index(b.side)], -b.side) }

// moves appends pseudolegal moves. With loud set it skips quiet ones.
func (b *board) moves(out []move, loud bool) []move {
	for rest := b.all[index(b.side)]; rest != 0; rest &= rest - 1 {
		s := lowest(rest)
		switch abs(b.sq[s]) {
		case pawn:
			out = b.pawnMoves(out, s, loud)
		case knight:
			out = b.steps(out, s, knightSteps, false, loud)
		case bishop:
			out = b.steps(out, s, bishopSteps, true, loud)
		case rook:
			out = b.steps(out, s, rookSteps, true, loud)
		case queen:
			out = b.steps(out, s, kingSteps, true, loud)
		case king:
			out = b.steps(out, s, kingSteps, false, loud)
			if !loud {
				out = b.castling(out, s)
			}
		}
	}
	return out
}

func (b *board) steps(out []move, s int, steps []int, slide, loud bool) []move {
	for _, d := range steps {
		for t := s + d; t&0x88 == 0; t += d {
			p := b.sq[t]
			if p != 0 {
				if p > 0 != (b.side > 0) {
					out = append(out, move{from: s, to: t})
				}
				break
			}
			if !loud {
				out = append(out, move{from: s, to: t})
			}
			if !slide {
				break
			}
		}
	}
	return out
}

func (b *board) pawnMoves(out []move, s int, loud bool) []move {
	up, home, last := int(b.side)*16, 1, 7
	if b.side < 0 {
		home, last = 6, 0
	}
	add := func(t int, ep bool) {
		if t>>4 != last {
			out = append(out, move{from: s, to: t, ep: ep})
			return
		}
		for _, p := range []int8{queen, knight, rook, bishop} {
			out = append(out, move{from: s, to: t, promo: p})
		}
	}
	if t := s + up; t&0x88 == 0 && b.sq[t] == 0 {
		if !loud || t>>4 == last {
			add(t, false)
		}
		if u := t + up; !loud && s>>4 == home && b.sq[u] == 0 {
			add(u, false)
		}
	}
	for _, d := range []int{up - 1, up + 1} {
		t := s + d
		if t&0x88 != 0 {
			continue
		}
		if p := b.sq[t]; p != 0 && p > 0 != (b.side > 0) {
			add(t, false)
		} else if t == b.ep && p == 0 {
			add(t, true)
		}
	}
	return out
}

func (b *board) castling(out []move, s int) []move {
	short, long := uint8(whiteShort), uint8(whiteLong)
	if b.side < 0 {
		short, long = blackShort, blackLong
	}
	if b.castle&(short|long) == 0 || b.attacked(s, -b.side) {
		return out
	}
	if b.castle&short != 0 && b.sq[s+1] == 0 && b.sq[s+2] == 0 && !b.attacked(s+1, -b.side) {
		out = append(out, move{from: s, to: s + 2})
	}
	if b.castle&long != 0 && b.sq[s-1] == 0 && b.sq[s-2] == 0 && b.sq[s-3] == 0 && !b.attacked(s-1, -b.side) {
		out = append(out, move{from: s, to: s - 2})
	}
	return out
}

// play makes a pseudolegal move and reports whether it was legal. The caller
// must take it back either way.
func (b *board) play(m move) (undo, bool) {
	u := undo{b.sq[m.to], b.castle, b.ep, b.mat, b.men, b.all, b.hash}
	p := b.sq[m.from]
	b.put(m.from, 0)
	b.put(m.to, p)
	b.ep = -1
	side := int(b.side)
	if u.captured != 0 {
		b.mat += side * worth[abs(u.captured)]
		if abs(u.captured) > pawn {
			b.men[index(-b.side)]--
		}
	}
	switch abs(p) {
	case pawn:
		if m.ep {
			b.put(m.to-side*16, 0)
			b.mat += side
		}
		if m.promo != 0 {
			b.put(m.to, b.side*m.promo)
			b.mat += side * (worth[m.promo] - 1)
			b.men[index(b.side)]++
		}
		if d := m.to - m.from; d == 32 || d == -32 {
			b.ep = m.from + d/2
		}
	case king:
		b.kings[index(b.side)] = m.to
		switch m.to - m.from {
		case 2:
			b.put(m.to-1, b.sq[m.to+1])
			b.put(m.to+1, 0)
		case -2:
			b.put(m.to+1, b.sq[m.to-2])
			b.put(m.to-2, 0)
		}
	}
	b.castle &^= rights(m.from) | rights(m.to)
	legal := !b.attacked(b.kings[index(b.side)], -b.side)
	b.side = -b.side
	return u, legal
}

// make plays a move in UCI notation if it is legal.
func (b *board) make(played string) bool {
	for _, m := range b.moves(nil, false) {
		if m.String() != played {
			continue
		}
		u, legal := b.play(m)
		if !legal {
			b.back(m, u)
		}
		return legal
	}
	return false
}

func rights(s int) uint8 {
	switch s {
	case 0:
		return whiteLong
	case 4:
		return whiteShort | whiteLong
	case 7:
		return whiteShort
	case 0x70:
		return blackLong
	case 0x74:
		return blackShort | blackLong
	case 0x77:
		return blackShort
	}
	return 0
}

func (b *board) back(m move, u undo) {
	b.side = -b.side
	p := b.sq[m.to]
	if m.promo != 0 {
		p = b.side * pawn
	}
	b.sq[m.from], b.sq[m.to] = p, u.captured
	if m.ep {
		b.sq[m.to-int(b.side)*16] = -b.side * pawn
	}
	if abs(p) == king {
		b.kings[index(b.side)] = m.from
		switch m.to - m.from {
		case 2:
			b.sq[m.to+1], b.sq[m.to-1] = b.sq[m.to-1], 0
		case -2:
			b.sq[m.to-2], b.sq[m.to+1] = b.sq[m.to+1], 0
		}
	}
	b.castle, b.ep, b.mat, b.men, b.all, b.hash = u.castle, u.ep, u.mat, u.men, u.all, u.hash
}

func name(s int) string { return string([]byte{'a' + byte(s&7), '1' + byte(s>>4)}) }

func (m move) String() string {
	out := name(m.from) + name(m.to)
	if m.promo != 0 {
		out += string("  nbrq"[m.promo])
	}
	return out
}

// near reports that the move just played put a pawn one step from promotion.
func (b *board) near(m move) bool {
	rank := m.to >> 4
	return b.sq[m.to] == pawn && rank == 6 || b.sq[m.to] == -pawn && rank == 1
}

// runner finds a passed pawn that promotes because the enemy has only a king,
// which is too far away to catch it. It returns the side and the square where
// the pawn promotes, or side zero if neither or both have one.
func (b *board) runner() (int8, int) {
	var found int8
	square := 0
	for _, side := range []int8{1, -1} {
		if b.men[index(-side)] > 0 {
			continue
		}
		up, last, home := 16, 7, 1
		if side < 0 {
			up, last, home = -16, 0, 6
		}
		target, king := -1, b.kings[index(-side)]
		for rest := b.all[index(side)]; rest != 0; rest &= rest - 1 {
			s := lowest(rest)
			if b.sq[s] != side*pawn {
				continue
			}
			end := last*16 + s&7
			steps := max(end>>4-s>>4, s>>4-end>>4)
			if s>>4 == home {
				steps--
			}
			away := max(king>>4-end>>4, end>>4-king>>4, king&7-end&7, end&7-king&7)
			if b.side != side {
				away--
			}
			if away > steps && b.free(s, up, side) {
				target = end
				break
			}
		}
		if target < 0 {
			continue
		}
		if found != 0 {
			return 0, 0
		}
		found, square = side, target
	}
	return found, square
}

// free reports that nothing stands in front of a pawn and that no enemy pawn
// can stop or take it on the way.
func (b *board) free(s, up int, side int8) bool {
	for t := s + up; t&0x88 == 0; t += up {
		if b.sq[t] != 0 {
			return false
		}
		for _, d := range []int{-1, 1} {
			if u := t + d; u&0x88 == 0 && b.sq[u] == -side*pawn {
				return false
			}
		}
	}
	return true
}

// Pieces counts everything but kings and pawns, or returns -1 for a bad FEN.
func Pieces(fen string) int {
	b, err := parse(fen)
	if err != nil {
		return -1
	}
	return b.men[0] + b.men[1]
}
