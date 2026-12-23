package chessgif

import "testing"

func TestOpeningEP(t *testing.T) {
	ps, err := Positions("1. e4 a6 2. e5 d5")
	if err != nil || ps[1].EP != "" || ps[4].EP != "d6" {
		t.Fatal(err, ps)
	}
}

func TestAutomaticDraw(t *testing.T) {
	ps, err := Positions("[FEN \"7k/8/8/8/8/8/p7/7K b - - 0 42\"]\n42... a1=N")
	if err != nil || ps[1].Terminal != "draw" {
		t.Fatal(err, ps)
	}
	ps, err = Positions("1. e4 e5 1/2-1/2")
	if err != nil || ps[2].Terminal != "" {
		t.Fatal("agreed draw treated as automatic", err)
	}
}

func TestDottedPGNTokens(t *testing.T) {
	for _, pgn := range []string{"1. e4 e5 2. Nf3. *", "1.e4 e5 bogus.", "1.e4 1..e5", "1.e4 1....e5"} {
		if _, err := parse(pgn); err == nil {
			t.Errorf("accepted %q", pgn)
		}
	}
	for _, pgn := range []string{"1.e4 1...e5 2.Nf3", "1. e4 1. ... e5 2. Nf3 *"} {
		r, err := parse(pgn)
		if err != nil || len(r.moves) != 3 {
			t.Errorf("failed to retain three moves in %q: %v", pgn, err)
		}
	}
}
