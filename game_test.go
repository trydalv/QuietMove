package chessgif

import "testing"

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
