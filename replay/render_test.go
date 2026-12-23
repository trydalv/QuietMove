package replay

import (
	"bytes"
	"chessgif/analysis"
	"image/gif"
	"os"
	"strings"
	"testing"

	"github.com/notnil/chess"
)

func TestIllegalBishopCapture(t *testing.T) {
	const pgn = "1. e4 e5 2. Nf3 Nc6 3. Bb5 Nd4 4. d3 Nxb5 5. c3 a6"
	if _, err := Positions(pgn + " *"); err != nil {
		t.Fatal(err)
	}
	if _, err := Positions(pgn + " 6. Bxc4 *"); err == nil {
		t.Fatal("accepted a capture by a bishop already taken on b5")
	}
}

func TestSample(t *testing.T) {
	src, err := os.Open("../examples/sample.pgn")
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	opts := DefaultOptions()
	opts.BoardSize = 320
	opts.FrameDuration = 375
	var buf bytes.Buffer
	if err := Convert(&buf, src, opts); err != nil {
		t.Fatal(err)
	}
	anim, err := gif.DecodeAll(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(anim.Image) != 34 || anim.LoopCount != 0 || anim.Config.Width != 320 || anim.Config.Height != 400 {
		t.Fatal("unexpected animation dimensions, length or loop count")
	}
	for i, delay := range anim.Delay {
		if delay != 38 {
			t.Fatalf("frame %d delay = %d", i, delay)
		}
	}
	// Empty squares are solid even when the last move is highlighted.
	occupied := func(frame, file, rank int) bool {
		img := anim.Image[frame]
		x, y := file*40, (9-rank)*40
		for dy := 0; dy < 40; dy++ {
			for dx := 0; dx < 40; dx++ {
				if img.ColorIndexAt(x+dx, y+dy) != img.ColorIndexAt(x, y) {
					return true
				}
			}
		}
		return false
	}
	if !occupied(0, 4, 2) || occupied(0, 4, 4) || occupied(1, 4, 2) || !occupied(1, 4, 4) {
		t.Error("expected pawn to move from e2 to e4")
	}
	if !occupied(33, 3, 8) || occupied(33, 3, 1) {
		t.Error("expected final rook on d8")
	}
}

func TestPlayerStrips(t *testing.T) {
	o := DefaultOptions()
	o.BoardSize = 400
	render := func(white, black string) []byte {
		pgn := "[White \"" + white + "\"]\n[Black \"" + black + "\"]\n1.e4 e5"
		g, err := RenderReviewed(strings.NewReader(pgn), o, Annotations{}, analysis.Report{})
		if err != nil {
			t.Fatal(err)
		}
		return g.Image[1].Pix
	}
	base := render("Alice", "Bob")
	white := render("Carol", "Bob")
	black := render("Alice", "David")
	const strip = 400 * 50
	if len(base) != 10*strip || !bytes.Equal(base[:9*strip], white[:9*strip]) || bytes.Equal(base[9*strip:], white[9*strip:]) {
		t.Fatal("White must appear only below the board")
	}
	if !bytes.Equal(base[strip:], black[strip:]) || bytes.Equal(base[:strip], black[:strip]) {
		t.Fatal("Black must appear only above the board")
	}
	o.ShowPlayerNames = false
	if len(render("Alice", "Bob")) != 9*strip {
		t.Fatal("hidden names should use compact layout")
	}
}

func TestPlayerCaptionsPersist(t *testing.T) {
	const pgn = `[White "Alice"]
[Black "Bob"]

1.e4 e5 2.Nf3 Nc6 *`
	positions, err := Positions(pgn)
	if err != nil {
		t.Fatal(err)
	}
	var report analysis.Report
	for i, p := range positions {
		e := analysis.Evaluation{Position: p, Score: analysis.Score{Unit: "cp", Value: i * 20}}
		if i > 0 {
			e.Review = &analysis.Review{Label: "Best"}
		}
		report.Positions = append(report.Positions, e)
	}
	o := DefaultOptions()
	o.BoardSize = 400
	g, err := RenderReviewed(strings.NewReader(pgn), o, Annotations{Badges: true, Score: true}, report)
	if err != nil {
		t.Fatal(err)
	}
	const strip = 400 * 50
	for i := 2; i <= 4; i++ {
		prev, next := g.Image[i-1].Pix, g.Image[i].Pix
		blackChanged := !bytes.Equal(prev[:strip], next[:strip])
		whiteChanged := !bytes.Equal(prev[9*strip:], next[9*strip:])
		if blackChanged != (i%2 == 0) || whiteChanged != (i%2 == 1) {
			t.Errorf("frame %d should update only the moving player's caption", i)
		}
	}
}

func TestReplay(t *testing.T) {
	for _, tc := range []struct {
		pgn, label string
		square     chess.Square
		piece      chess.Piece
	}{
		{"{start} 1.e4! (1.d4 (1.c4)) e5 $1 ; a6\n2.Nf3 Nc6 3.Bc4 Nf6 4.O-O *", "4. O-O", chess.F1, chess.WhiteRook},
		{"1.e4 a6 2.e5 d5 3.exd6", "3. exd6", chess.D5, chess.NoPiece},
		{`[FEN "7k/8/8/8/8/8/p7/7K b - - 0 42"]
42... a1=Q+`, "42... a1=Q+", chess.A1, chess.BlackQueen},
	} {
		r, err := parse(tc.pgn)
		if err != nil {
			t.Fatal(err)
		}
		if r.labels[len(r.labels)-1] != tc.label || r.positions[len(r.moves)].Board().Piece(tc.square) != tc.piece {
			t.Errorf("incorrect replay for %s", tc.pgn)
		}
	}
}

func TestInvalidInput(t *testing.T) {
	for _, s := range []string{"", "1. e5", "1.e4 BAD", "1.e4 (1.d4", "1.e4 * 1.d4 *"} {
		var dst bytes.Buffer
		if Convert(&dst, strings.NewReader(s), DefaultOptions()) == nil || dst.Len() != 0 {
			t.Errorf("accepted %q", s)
		}
	}
}
