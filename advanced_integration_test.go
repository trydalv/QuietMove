package chessgif

import (
	"chessgif/analysis"
	"context"
	"os"
	"testing"
)

func TestOperaGameReview(t *testing.T) {
	path := os.Getenv("STOCKFISH_TEST")
	if path == "" {
		t.Skip("set STOCKFISH_TEST for engine integration")
	}
	a, err := analysis.New(path, t.TempDir(), analysis.Settings{Threads: 2, HashMB: 64, Millis: 200})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("sample.pgn")
	if err != nil {
		t.Fatal(err)
	}
	positions, err := Positions(string(data))
	if err != nil {
		t.Fatal(err)
	}
	r, _, err := a.Analyze(context.Background(), positions)
	if err != nil {
		t.Fatal(err)
	}
	if r.Positions[31].Review.Label != "Brilliant" {
		t.Errorf("queen sacrifice: %+v", r.Positions[31].Review)
	}
	if tactic := r.Positions[31].Review.Tactic; tactic == nil || tactic.Name != "Forced mate" || tactic.Reply != "Nxb8" {
		t.Errorf("missing forced mate: %+v", tactic)
	}
	if r.Positions[32].Review.Label != "Forced" {
		t.Error("expected forced capture")
	}
	if _, hit, err := a.Analyze(context.Background(), positions); err != nil || !hit {
		t.Fatal("analysis not reused", err)
	}
}
