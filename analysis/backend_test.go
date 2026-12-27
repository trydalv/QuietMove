package analysis_test

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"chessgif/analysis"
	"chessgif/replay"
	"github.com/notnil/chess"
)

func TestForcedReplyAndMate(t *testing.T) {
	path := os.Getenv("STOCKFISH_TEST")
	if path == "" {
		t.Skip("set STOCKFISH_TEST to a local UCI executable")
	}
	a, err := analysis.New(path, "", analysis.Settings{Threads: 1, HashMB: 32, Millis: 150})
	if err != nil {
		t.Fatal(err)
	}
	// The last three half-moves of the Opera Game.
	const pgn = `[FEN "4kb1r/p2n1ppp/4q3/4p1B1/4P3/1Q6/PPP2PPP/2KR4 w k - 0 16"]
16. Qb8+ Nxb8 17. Rd8# 1-0`
	ps, err := replay.Positions(pgn)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	r, _, err := a.Run(ctx, ps)
	if err != nil {
		t.Fatal(err)
	}
	for i, move := range []string{"d7b8", "d1d8"} {
		got := r.Positions[i+1]
		if got.Best != move || got.Unit != "mate" || got.Value != 1 || got.WDL[0] != 1000 {
			t.Errorf("position %d: %+v", i+1, got)
		}
	}
}

type scriptedEngine struct {
	id     string
	opened []int
	closed int
	plies  []int
	stop   context.CancelFunc
}

func (e *scriptedEngine) Fingerprint() string { return e.id }
func (e *scriptedEngine) Probe(context.Context, analysis.Settings) (string, error) {
	return "Scripted", nil
}
func (e *scriptedEngine) Continuations(context.Context, analysis.Settings, *chess.Game) ([]analysis.Continuation, error) {
	return nil, errors.New("unexpected variation")
}
func (e *scriptedEngine) OpenReview(_ context.Context, cfg analysis.Settings, compare bool) (analysis.ReviewSession, error) {
	e.opened = append(e.opened, cfg.Millis)
	return scriptedPass{e, compare}, nil
}

type scriptedPass struct {
	engine  *scriptedEngine
	compare bool
}

func (s scriptedPass) Name() string { return "Scripted" }
func (s scriptedPass) Close()       { s.engine.closed++ }
func (s scriptedPass) Evaluate(history []analysis.Position) (analysis.Line, *analysis.Comparison, error) {
	s.engine.plies = append(s.engine.plies, len(history)-1)
	if s.engine.stop != nil {
		s.engine.stop()
	}
	top := analysis.Line{Move: "e2e4", Score: analysis.Score{Depth: 12, Unit: "cp", WDL: [3]int{0, 1000, 0}}}
	if len(history) == 2 && history[1].Move == "e2e4" {
		top.Move = "e7e5"
	}
	if !s.compare {
		return top, nil, nil
	}
	other := top
	other.Move = "d2d4"
	return top, &analysis.Comparison{First: top, Second: other}, nil
}

func TestSharedReviewer(t *testing.T) {
	ps, err := replay.Positions("1. e4")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	engine := &scriptedEngine{id: "engine/model-1"}
	dir := t.TempDir()
	a, err := analysis.NewWithEngine(engine, dir, analysis.Balanced())
	if err != nil {
		t.Fatal(err)
	}
	report, hit, err := a.Analyze(ctx, ps)
	if err != nil || hit {
		t.Fatal(hit, err)
	}
	if report.Engine != "Scripted" || report.Positions[1].Review.Label != "Best" || report.Positions[0].Comparison == nil {
		t.Fatal(report)
	}
	if report.EngineFingerprint != engine.id || report.GradingVersion == 0 {
		t.Fatal("missing review provenance")
	}
	if !slices.Equal(engine.opened, []int{200, 600}) || !slices.Equal(engine.plies, []int{0, 1, 0}) || engine.closed != 2 {
		t.Fatal(engine)
	}
	if _, hit, err = a.Lookup(ctx, ps); err != nil || !hit || len(engine.opened) != 2 {
		t.Fatal(err, hit)
	}
	other, err := analysis.NewWithEngine(&scriptedEngine{id: "engine/model-2"}, dir, analysis.Balanced())
	if err != nil {
		t.Fatal(err)
	}
	if _, hit, err = other.Lookup(ctx, ps); err != nil || hit {
		t.Fatal("different model reused cache", err)
	}
}

func TestSessionCancellation(t *testing.T) {
	ps, err := replay.Positions("1. e4")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine := &scriptedEngine{id: "offline", stop: cancel}
	a, err := analysis.NewWithEngine(engine, "", analysis.Balanced())
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = a.Run(ctx, ps); !errors.Is(err, context.Canceled) || engine.closed != 1 || len(engine.plies) != 1 {
		t.Fatal(err, engine)
	}
}
