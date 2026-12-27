package solver

import (
	"reflect"
	"testing"
)

func perft(b *board, depth int) int {
	if depth == 0 {
		return 1
	}
	n := 0
	for _, m := range b.moves(nil, false) {
		before := *b
		u, legal := b.play(m)
		if legal {
			n += perft(b, depth-1)
		}
		b.back(m, u)
		if *b != before {
			panic("move " + m.String() + " was not taken back")
		}
	}
	return n
}

// Published move counts cover castling, en passant, promotions and pins.
func TestMoveGeneration(t *testing.T) {
	for _, tt := range []struct {
		fen   string
		depth int
		want  int
	}{
		{"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", 4, 197281},
		{"r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", 3, 97862},
		{"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", 5, 674624},
		{"r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", 4, 422333},
		{"rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", 3, 62379},
	} {
		b, err := parse(tt.fen)
		if err != nil {
			t.Fatal(err)
		}
		if got := perft(b, tt.depth); got != tt.want {
			t.Errorf("%s: %d moves, want %d", tt.fen, got, tt.want)
		}
	}
}

func TestSolver(t *testing.T) {
	const dropsBishop = "r1bqk1nr/pp1pppbp/2n3p1/1Bp5/3PP3/5N2/PPP2PPP/RNBQK2R w KQkq - 1 5"
	for _, tt := range []struct {
		name, fen, played string
		depth, gain       int
		first             string
	}{
		{"free pawn", "rnbqkbnr/p1pppppp/8/1p6/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 2", "", 2, 1, "f1b5"},
		{"defended pawn", "rnbqkbnr/2pppppp/p7/1p6/4P3/8/PPPP1PPP/RNBQKBNR w KQkq - 0 3", "", 2, 0, ""},
		{"check wins the bishop", dropsBishop, "d4c5", 3, 2, "d8a5"},
		{"no loss after a sound move", dropsBishop, "c2c3", 1, 0, ""},
		{"mate in one", "6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1", "", 1, Mate - 1, "a1a8"},
		{"stalemate wins nothing", "7k/5Q2/8/8/8/8/8/K7 b - - 0 1", "", 2, 0, ""},
		{"promotion", "8/P6k/8/8/8/8/8/K7 w - - 0 1", "", 1, 8, "a7a8q"},
		{"en passant", "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 1", "", 1, 1, "e5d6"},
	} {
		r, err := run(tt.fen, tt.played, tt.depth)
		if err != nil {
			t.Fatal(tt.name, err)
		}
		if r.Gain != tt.gain || tt.first != "" && (len(r.Line) == 0 || r.Line[0] != tt.first) {
			t.Errorf("%s: gain %d by %v, want %d by %s", tt.name, r.Gain, r.Line, tt.gain, tt.first)
		}
		again, _ := run(tt.fen, tt.played, tt.depth)
		if !reflect.DeepEqual(r, again) {
			t.Errorf("%s: two runs differ", tt.name)
		}
	}
	for _, fen := range []string{"", "8/8/8/8/8/8/8/8 w - - 0 1", "9/8/8/8/8/8/8/8/8/8 w - - 0 1", "4k3/8/8/8/8/8/8/4K3x w - - 0 1", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNRQ w - - 0 1"} {
		if _, err := Best(fen, 2); err == nil {
			t.Errorf("accepted %q", fen)
		}
	}
	for _, m := range []string{"e2e5", "e7e5", "x"} {
		if _, err := After("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1", m, 2); err == nil {
			t.Errorf("accepted %s", m)
		}
	}
}
