package solver

import (
	"reflect"
	"testing"
)

func run(fen, played string, depth int) ([]Result, error) {
	if played == "" {
		return Best(fen, depth)
	}
	return After(fen, played, depth)
}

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
		all, err := run(tt.fen, tt.played, tt.depth)
		if err != nil {
			t.Fatal(tt.name, err)
		}
		r := all[tt.depth-1]
		if r.Gain != tt.gain || tt.first != "" && (len(r.Line) == 0 || r.Line[0] != tt.first) {
			t.Errorf("%s: gain %d by %v, want %d by %s", tt.name, r.Gain, r.Line, tt.gain, tt.first)
		}
		again, _ := run(tt.fen, tt.played, tt.depth)
		if !reflect.DeepEqual(all, again) {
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

func TestRunner(t *testing.T) {
	for _, tt := range []struct{ name, fen, want string }{
		{"outside the square", "8/8/8/2k5/7P/8/8/K7 w - - 0 1", "h8"},
		{"the king steps into the square", "8/8/8/2k5/7P/8/8/K7 b - - 0 1", ""},
		{"inside the square", "8/8/8/3k4/7P/8/8/K7 w - - 0 1", ""},
		{"two steps from home", "8/8/8/1k6/8/8/7P/K7 w - - 0 1", "h8"},
		{"for Black", "k7/8/8/7p/2K5/8/8/8 b - - 0 1", "h1"},
		{"own king in the way", "7K/8/8/k6P/8/8/8/8 w - - 0 1", ""},
		{"an enemy pawn guards the path", "8/6p1/8/k6P/8/8/8/K7 w - - 0 1", ""},
		{"an enemy piece can stop it", "8/8/8/k6P/8/8/8/K6n w - - 0 1", ""},
		{"both sides have one", "8/8/8/7P/p7/8/8/5k1K w - - 0 1", ""},
	} {
		b, err := parse(tt.fen)
		if err != nil {
			t.Fatal(tt.name, err)
		}
		got := ""
		if side, at := b.runner(); side != 0 {
			got = name(at)
		}
		if got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
	all, err := After("8/8/p7/6K1/2k4P/1p6/1P6/8 b - - 1 46", "c4d3", 1)
	if err != nil || all[0].Runner != "h8" || all[0].Gain != 8 {
		t.Errorf("%+v %v", all, err)
	}
}

// Wide positions stop early instead of taking seconds.
func TestEffortIsBounded(t *testing.T) {
	const wide = "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1"
	all, err := Best(wide, 20)
	if err != nil || len(all) == 0 || len(all) == 20 {
		t.Fatal(len(all), err)
	}
	for _, r := range all[1:] {
		if r.Nodes >= enough {
			t.Error("kept a search that went over the limit")
		}
	}
	// The most moves that a legal position can have.
	if _, err := Best("R6R/3Q4/1Q4Q1/4Q3/2Q4Q/Q4Q2/pp1Q4/kBNN1KB1 w - - 0 1", 2); err != nil {
		t.Error(err)
	}
}

// Searches from one position share what they find but must not mislead each other.
func TestSharedSearches(t *testing.T) {
	const race = "8/8/p7/6K1/2k4P/1p6/1P6/8 b - - 1 46"
	p, err := New(race)
	if err != nil {
		t.Fatal(err)
	}
	p.Best(8)
	for _, m := range []string{"a6a5", "c4d3", "a6a5"} {
		shared, err := p.After(m, 7)
		if err != nil {
			t.Fatal(err)
		}
		alone, _ := After(race, m, 7)
		for i := range alone {
			if shared[i].Gain != alone[i].Gain {
				t.Errorf("%s at %d: %d after other searches, %d alone", m, i+1, shared[i].Gain, alone[i].Gain)
			}
		}
	}
}
