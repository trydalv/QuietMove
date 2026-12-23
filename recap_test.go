package chessgif

import (
	"bytes"
	"chessgif/analysis"
	"image/png"
	"strings"
	"testing"
)

func TestSeparateRecap(t *testing.T) {
	const pgn = "1.e4 *"
	positions, game, err := GamePositions(pgn)
	if err != nil {
		t.Fatal(err)
	}
	report := analysis.Report{Positions: []analysis.Evaluation{{Position: positions[0]}, {Position: positions[1], Review: &analysis.Review{Side: "White", Label: "Best"}}}}
	o := DefaultOptions()
	o.BoardSize = 400
	o.Timing = Timing{"End": 2500}
	anim, err := RenderReviewed(strings.NewReader(pgn), o, Annotations{Badges: true}, report)
	if err != nil || len(anim.Image) != 2 || anim.Delay[1] != 250 {
		t.Fatal("unexpected replay length or delay", err)
	}
	var previous []byte
	for _, a := range []RecapOptions{{Summary: true}, {Graph: true}, {Summary: true, Graph: true}} {
		var out bytes.Buffer
		if err := WriteRecap(&out, game, report, analysis.Grading{}, a); err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(out.Bytes()))
		if err != nil || img.Bounds().Dx() != 1200 || img.Bounds().Dy() != 1350 || bytes.Equal(out.Bytes(), previous) {
			t.Fatalf("invalid recap %+v: %v", a, err)
		}
		previous = out.Bytes()
	}
}

func TestPGNRatings(t *testing.T) {
	_, game, err := GamePositions("[WhiteElo \"834\"]\n[BlackElo \"?\"]\n1.e4")
	if err != nil || game.WhiteElo != 834 || game.BlackElo != 0 {
		t.Fatal(game, err)
	}
}
