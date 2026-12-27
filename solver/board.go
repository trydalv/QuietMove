// Package solver looks for material the way a club player does: a few moves
// ahead, counting pieces and nothing else. It is deterministic, needs no chess
// engine and finds the simplest way to win something rather than the best move.
package solver

import (
	"errors"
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
	mat    int // White's material minus Black's.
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
			b.sq[s] = kind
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
	for s := 0; s < 128; s++ {
		if s&0x88 != 0 {
			s += 7
			continue
		}
		p := b.sq[s]
		if p == 0 || p > 0 != (b.side > 0) {
			continue
		}
		switch abs(p) {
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
	u := undo{b.sq[m.to], b.castle, b.ep, b.mat}
	p := b.sq[m.from]
	b.sq[m.from], b.sq[m.to] = 0, p
	b.ep = -1
	side := int(b.side)
	if u.captured != 0 {
		b.mat += side * worth[abs(u.captured)]
	}
	switch abs(p) {
	case pawn:
		if m.ep {
			b.sq[m.to-side*16] = 0
			b.mat += side
		}
		if m.promo != 0 {
			b.sq[m.to] = b.side * m.promo
			b.mat += side * (worth[m.promo] - 1)
		}
		if d := m.to - m.from; d == 32 || d == -32 {
			b.ep = m.from + d/2
		}
	case king:
		b.kings[index(b.side)] = m.to
		switch m.to - m.from {
		case 2:
			b.sq[m.to-1], b.sq[m.to+1] = b.sq[m.to+1], 0
		case -2:
			b.sq[m.to+1], b.sq[m.to-2] = b.sq[m.to-2], 0
		}
	}
	b.castle &^= rights(m.from) | rights(m.to)
	legal := !b.attacked(b.kings[index(b.side)], -b.side)
	b.side = -b.side
	return u, legal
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
	b.castle, b.ep, b.mat = u.castle, u.ep, u.mat
}

func (m move) String() string {
	name := func(s int) string { return string([]byte{'a' + byte(s&7), '1' + byte(s>>4)}) }
	out := name(m.from) + name(m.to)
	if m.promo != 0 {
		out += string("  nbrq"[m.promo])
	}
	return out
}
