package analysis

import (
	"strings"
	"testing"

	"github.com/notnil/chess"
)

// The first move of each line is the mistake. Positions come from Lichess
// puzzles (CC0).
func TestSlips(t *testing.T) {
	for _, tt := range []struct{ slip, piece, at, fen, line string }{
		{Exposed, "rook", "c5", "8/2R5/3k4/p5P1/6K1/6P1/PP1b4/8 w - - 1 52", "c7c5 d6c5"},
		{Exposed, "pawn", "d3", "5rk1/p2p2pp/bpp5/5q2/1Q6/4P3/PP1P2PP/R1B1R1K1 w - - 3 18", "d2d3 a6d3"},
		{Abandoned, "knight", "d2", "8/4kp1p/1nn1p1p1/p3P3/3PNP1P/R1PK2P1/1r1N4/8 w - - 1 32", "e4c5 b2d2 d3d2 b6c4 d2e2 c4a3"},
		{Abandoned, "pawn", "c7", "rnb2b1r/ppp2Qpp/1k1p1q2/3Pp3/8/3PB3/PPP2PPP/RN2K2R b KQ - 2 11", "b6a6 f7c7"}, // In check, so there was no time to see a threat.
		{Opened, "bishop", "c5", "1r6/1P6/P1kp4/2b2p1R/7P/8/7K/8 b - - 2 46", "f5f4 h5c5"},
		{Opened, "pawn", "h7", "rnbq1rk1/ppp2ppp/3bp3/3p4/3Pn3/2PBPNB1/PPQ2PPP/RN2K2R b KQ - 6 8", "e4g3 d3h7 g8h8 f2g3"},
		{Overlooked, "bishop", "d6", "7k/6p1/p2B1p1p/2p2P2/2Pq3P/1P3Q2/5PK1/8 w - - 3 39", "h4h5 d4d6"},
		{Overlooked, "pawn", "c4", "8/6p1/4k2p/8/2p2P2/2K3P1/7P/8 b - - 0 42", "g7g5 c3c4"},
		{"", "pawn", "c6", "2N5/1r3k2/p2R1p1p/PbP1p3/1P4P1/8/5KP1/8 w - - 4 47", "c5c6 b7c7 d6d7 c7d7 c6d7 b5d7"}, // It moved on before it fell.
	} {
		fen, err := chess.FEN(tt.fen)
		if err != nil {
			t.Fatal(err)
		}
		n := narrator{pos: chess.NewGame(fen).Position()}
		n.before.FEN = tt.fen
		line := follow(n.pos, tt.line)
		if len(line) != len(strings.Fields(tt.line)) {
			t.Errorf("illegal move in %s", numbered(line))
			continue
		}
		at, by := fallen(line[0].next.Board(), line, 1, tt.piece)
		if by == nil || at.String() != tt.at {
			t.Errorf("%s: %s fell on %s, want %s", numbered(line), tt.piece, at, tt.at)
			continue
		}
		net := material(n.pos.Board(), line[len(line)-1].next.Board(), n.pos.Turn()).net
		if got := n.slip(line, net, at, by); got != tt.slip {
			t.Errorf("%s: %q, want %q", numbered(line), got, tt.slip)
		}
	}
}
