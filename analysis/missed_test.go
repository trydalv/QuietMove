package analysis

import "testing"

func TestMissedWinNeedsMate(t *testing.T) {
	lead := Score{Unit: "cp", Value: 900, WDL: [3]int{1000, 0, 0}}
	even := Score{Unit: "cp", WDL: [3]int{0, 1000, 0}}
	small := Score{Unit: "cp", Value: 150, WDL: [3]int{880, 120, 0}}
	most := Score{Unit: "cp", Value: 300, WDL: [3]int{980, 20, 0}}
	mate := func(n int) Score {
		wdl := [3]int{1000, 0, 0}
		if n < 0 {
			wdl = [3]int{0, 0, 1000}
		}
		return Score{Unit: "mate", Value: n, WDL: wdl}
	}
	flip := func(s Score) Score {
		s.Value, s.WDL[0], s.WDL[2] = -s.Value, s.WDL[2], s.WDL[0]
		return s
	}
	for _, tt := range []struct {
		name          string
		before, after Score
		want          string
	}{
		{"mate to equality", mate(3), even, "Missed Win"},
		{"a lead of nine pawns to equality", lead, even, "Blunder"},
		{"mate to a win", mate(3), lead, "Excellent"},
		{"mate to a likely win", mate(3), most, "Excellent"},
		{"mate to a slower mate", mate(2), mate(5), "Excellent"},
		{"mate to being mated", mate(3), mate(-2), "Blunder"},
		{"mate to a small edge", mate(3), Score{Unit: "cp", Value: 120, WDL: [3]int{700, 300, 0}}, "Missed Win"},
		{"mate to an edge", mate(3), small, "Inaccuracy"},
		{"no mate", even, flip(small), "Blunder"},
	} {
		for _, black := range []bool{false, true} {
			before, after, side := tt.before, tt.after, "w"
			if black {
				before, after, side = flip(before), flip(after), "b"
			}
			got := classify(Evaluation{Position: Position{FEN: "8/8/8/8/8/8/8/8 " + side + " - - 0 1"}, Score: before, Best: "a1a2"},
				Evaluation{Position: Position{Move: "a1a3"}, Score: after}, false)
			if got.Label != tt.want {
				t.Errorf("%s, black %v: %s, want %s", tt.name, black, got.Label, tt.want)
			}
		}
	}
}

// The badge must not speak of a chance when the text says what the move lost.
func TestMissedChanceAgreesWithReason(t *testing.T) {
	for _, tt := range []struct {
		cause *Cause
		want  string
	}{
		{nil, "Missed Chance"},
		{&Cause{Kind: MissedMaterial, Piece: "knight", Material: "a knight"}, "Missed Chance"},
		{&Cause{Kind: WonLess, Piece: "knight", Material: "a pawn"}, "Missed Chance"},
		{&Cause{Kind: LostMaterial, Piece: "rook", Material: "a rook"}, "Blunder"},
		{&Cause{Kind: NeededCastling, Move: "O-O"}, "Blunder"},
		{&Cause{Kind: AllowedTrade, Ending: "drawn"}, "Blunder"},
		{&Cause{Kind: MissedTrade, Move: "Rxe5", Ending: "won"}, "Missed Chance"},
		{&Cause{Kind: MissedZugzwang, Move: "Kd6", Theme: Opposition}, "Missed Chance"},
	} {
		start := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
		r := Report{Positions: []Evaluation{
			{Position: Position{FEN: start}, Best: "e2e4", Score: Score{Unit: "cp", Value: 300, WDL: [3]int{1000, 0, 0}}},
			{Position: Position{FEN: "rnbqkbnr/pppppppp/8/8/8/7P/PPPPPPP1/RNBQKBNR b KQkq - 0 1", Move: "h2h3"}, Best: "e7e5",
				Score: Score{Unit: "cp", WDL: [3]int{0, 1000, 0}}, Review: &Review{Side: "White", Label: "Missed Chance", Loss: .5, Cause: tt.cause}},
		}}
		narrate(&r)
		if got := r.Positions[1].Review.Label; got != tt.want {
			t.Errorf("%+v: %s, want %s", tt.cause, got, tt.want)
		}
	}
}
