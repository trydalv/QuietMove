package chessgif

import (
	"bytes"
	"chessgif/analysis"
	"image"
	"image/gif"
	"strings"
	"testing"

	"github.com/notnil/chess"
)

func TestKnightArrows(t *testing.T) {
	for _, to := range []string{"b3", "b5", "c2", "c6", "e2", "e6", "f3", "f5"} {
		m, err := (chess.UCINotation{}).Decode(nil, "d4"+to)
		if err != nil {
			t.Fatal(err)
		}
		img := image.NewPaletted(image.Rect(0, 0, 800, 900), annotationPalette(palette()))
		drawArrow(img, m, 100, 0)
		x, y := int(m.S2().File())*100+50, (8-int(m.S2().Rank()))*100+50
		cx, cy := 350, y
		if x == 150 || x == 550 {
			cx, cy = x, 550
		}
		if img.ColorIndexAt(cx, cy) == 0 || img.ColorIndexAt((cx+x)/2, (cy+y)/2) == 0 || img.ColorIndexAt((350+x)/2, (550+y)/2) != 0 {
			t.Errorf("incorrect bend for %s", to)
		}
	}
}

func TestIndependentAnnotations(t *testing.T) {
	const pgn = "1. e4 e5"
	positions, err := Positions(pgn)
	if err != nil {
		t.Fatal(err)
	}
	report := analysis.Report{}
	for i, p := range positions {
		e := analysis.Evaluation{Position: p, Score: analysis.Score{Unit: "cp", Value: 100}, Best: "d2d4"}
		if i > 0 {
			e.Review = &analysis.Review{Label: "Mistake", Recommended: "d4"}
		}
		if i == 2 {
			e.Review.Label = "Best"
			e.Value = -100
		}
		report.Positions = append(report.Positions, e)
	}
	opts := DefaultOptions()
	opts.BoardSize = 400
	render := func(a Annotations) *gif.GIF {
		t.Helper()
		var buf bytes.Buffer
		if err := ConvertReviewed(&buf, strings.NewReader(pgn), opts, a, report); err != nil {
			t.Fatal(err)
		}
		g, err := gif.DecodeAll(&buf)
		if err != nil {
			t.Fatal(err)
		}
		if len(g.Image) != 3 || g.Config.Height != 450 || g.Delay[1] != 100 {
			t.Fatal("animation changed")
		}
		return g
	}
	plain := render(Annotations{})
	for _, a := range []Annotations{{Bar: true}, {Score: true}, {Badges: true}, {Arrows: true}} {
		g := render(a)
		if a.Bar {
			if g.Config.Width != 412 || g.Image[1].At(3, 245) != ivory || g.Image[2].At(3, 255) != ink {
				t.Fatal("bar perspective")
			}
			continue
		}
		if g.Config.Width != 400 {
			t.Fatal("unexpected bar")
		}
		if a.Score {
			if bytes.Equal(plain.Image[0].Pix[:20000], g.Image[0].Pix[:20000]) || !bytes.Equal(plain.Image[1].Pix[20000:], g.Image[1].Pix[20000:]) {
				t.Fatal("score should only change header")
			}
			continue
		}
		if !bytes.Equal(plain.Image[0].Pix, g.Image[0].Pix) {
			t.Fatal("initial frame annotated as a move")
		}
		if bytes.Equal(plain.Image[1].Pix[20000:], g.Image[1].Pix[20000:]) {
			t.Errorf("missing overlay %+v", a)
		}
		if a.Arrows && !bytes.Equal(plain.Image[2].Pix, g.Image[2].Pix) {
			t.Error("unexpected arrow on best move")
		}
		if a.Badges && g.Image[1].At(233, 260) != badges[4].fill {
			t.Error("missing badge on e4")
		}
	}
	report.Positions[1].Move = "d2d4"
	if ConvertReviewed(&bytes.Buffer{}, strings.NewReader(pgn), opts, Annotations{Score: true}, report) == nil {
		t.Fatal("accepted mismatched analysis")
	}
}
