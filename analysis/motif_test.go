package analysis

import (
	"strings"
	"testing"

	"github.com/notnil/chess"
)

// The first move of each line is the mistake and the rest shows how the piece
// falls. Most positions come from Lichess puzzles (CC0). The unnamed ones and
// those with a comment look like another tactic at first sight.
func TestCountedTactics(t *testing.T) {
	for _, tt := range []struct{ name, piece, fen, line string }{
		{Fork, "bishop", "2k5/8/1PP1p3/6r1/8/K5P1/P5B1/8 w - - 0 40", "g2h3 g5g3 a3a4 g3h3"},
		{Fork, "rook", "6k1/1p5p/p4pp1/4p2q/1P2P2N/P2r2P1/5PK1/2Q5 b - - 1 37", "h5g4 c1c4 d3d5 c4d5"},         // The attacked rook blocks the check.
		{Fork, "queen", "rnb4r/pp2qpk1/2p1n2p/4PP2/8/2p1P2Q/PPP1B3/1K1R2NR b - - 0 20", "e6g5 f5f6 e7f6 e5f6"}, // The queen takes the pawn that forks.
		{Skewer, "bishop", "8/7p/1b1p2p1/2kPpp2/1p2P3/1P3KPP/5P2/2B5 b - - 5 38", "c5d4 c1e3 d4d3 e3b6"},
		{"", "bishop", "r3kb1r/pp3ppp/1qn1p3/3pP3/3P2b1/5N2/PP1N1PPP/R1BQ1RK1 b kq - 2 11", "c6d4 d1a4 d4c6 a4g4"}, // A knight in front of a bishop is no skewer.
		{Discovery, "queen", "6k1/5p2/4p3/2Q4p/q5p1/P6P/5PP1/6K1 w - - 0 42", "c5h5 a4d1 g1h2 g4g3 h2g3 d1h5"},
		{Discovery, "knight", "r4r1k/1pp2pp1/3q2np/3np3/P7/1B1PPN1P/2PQ2P1/R4RK1 w - - 1 20", "g1h2 e5e4 g2g3 e4f3"}, // The pawn uncovers a check and takes the knight itself.
		{Pin, "rook", "r1r3k1/2P2p1p/6p1/pR6/1p6/4PP2/4K2P/2R5 b - - 8 35", "a8a7 b5b8 a7c7 b8c8"},
		{Pin, "queen", "r4r2/ppp2p1k/2npb2p/4p3/2P1P2q/P5P1/2PQBP1P/R4RK1 b - - 0 15", "h4e4 e2d3 e4d3 c2d3"}, // Not trapped: it may only move along the line.
		{Paralysed, "rook", "1k6/r1r1q3/1Q1n1pp1/2pPp2p/2P1P3/4B1N1/R5PP/6K1 b - - 0 34", "c7b7 a2a7"},
		{"", "rook", "6k1/5pp1/6pp/8/4B3/5QPb/1q3P1P/rR4K1 w - - 6 35", "f3d3 b2c1 b1c1 a1c1"}, // The queen gives herself up, so it is no fork.
		{Trapped, "queen", "2kr1bnr/pppbpppp/2nq4/3N4/2PP1NP1/1P2B3/P3BP1P/R2QK2R b KQ - 0 14", "e7e6 c4c5 d6d5 f4d5 e6d5"},
		{Hanging, "queen", "r3k1nr/1pq2ppp/p2bp1b1/8/2N3P1/3B1Q1P/PP3P2/R1B2RK1 w kq - 1 15", "f3b7 d6h2 g1h1 c7b7"}, // Not trapped: it could be taken at once.
		{Hanging, "rook", "2kr1r2/pp2q2p/2b4P/8/3R4/4P3/PP1Q2P1/K2R4 b - - 6 28", "c8b8 d4d8 f8d8 d2d8"},
		{Undermined, "rook", "4r3/p5k1/1pp3p1/3nP3/2BQ4/2r5/P1P4P/7K b - - 2 37", "e8e6 c4d5 c6d5 d4c3"},
		{Undermined, "bishop", "4k3/5p2/2p1p1p1/1p1p3r/rP1Q4/4PP2/2q1BK2/1R4R1 w - - 0 28", "b1c1 h5h2 f2g3 c2e2"}, // Not a pin: the king was drawn away.
		{Overloaded, "knight", "3rr3/1k3p2/ppp1nNpp/n7/2pPP1R1/P4P2/1PK4P/3R1B2 b - - 1 25", "e6d4 d1d4 d8d4 f6e8"},
		{"", "rook", "8/8/1r6/8/8/8/k6p/2K4R w - - 0 1", "c1d2 b6h6"}, // Nothing has been taken.
	} {
		fen, err := chess.FEN(tt.fen)
		if err != nil {
			t.Fatal(err)
		}
		start := chess.NewGame(fen).Position()
		line := follow(start, tt.line)
		if len(line) != len(strings.Fields(tt.line)) {
			t.Errorf("illegal move in %s", numbered(line))
			continue
		}
		if got := tactic(start, line, 1, tt.piece); got.name != tt.name {
			t.Errorf("%s: %q, want %q", numbered(line), got.name, tt.name)
		}
		// Every other piece fell for another reason, or did not fall.
		if got := tactic(start, line, 1, "pawn"); got.name != "" {
			t.Errorf("%s: %q for a pawn", numbered(line), got.name)
		}
	}
}

// The king steps off g5 and a rook that blocks there later is taken.
func TestDoubleNeverTakesTheKing(t *testing.T) {
	fen, err := chess.FEN("8/7R/p3p1r1/4P1k1/1pR5/7K/r7/8 b - - 2 38")
	if err != nil {
		t.Fatal(err)
	}
	line := follow(chess.NewGame(fen).Position(), "a6a5 c4g4 g5f5 h7h5 g6g5 g4g5")
	if len(line) != 6 {
		t.Fatal("illegal move in ", numbered(line))
	}
	if at := double(line, 1); at != chess.NoSquare {
		t.Errorf("target on %s", at)
	}
}
