package analysis

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/notnil/chess"
)

// judge is an engine that dislikes 5. dxc5 but recommends another reply than
// the check that wins the bishop. Trusts decides what it thinks of that check.
type judge struct {
	trusts   bool
	searches []string
}

func (*judge) Fingerprint() string                             { return "judge" }
func (*judge) Probe(context.Context, Settings) (string, error) { return "Judge", nil }
func (*judge) Continuations(context.Context, Settings, *chess.Game) ([]Continuation, error) {
	return nil, errors.New("unexpected variation")
}
func (j *judge) OpenReview(context.Context, Settings, bool) (ReviewSession, error) { return j, nil }
func (*judge) Name() string                                                        { return "Judge" }
func (*judge) Close()                                                              {}
func (j *judge) Evaluate(history []Position) (Line, *Comparison, error) {
	last := history[len(history)-1]
	j.searches = append(j.searches, last.Move)
	line := Line{Score: Score{Unit: "cp", Value: 20, Depth: 9, WDL: [3]int{300, 500, 200}}, Move: "c2c3"}
	if last.Move == "d4c5" || last.Move == "d8a5" && j.trusts {
		line.Score = Score{Unit: "cp", Value: -290, Depth: 9, WDL: [3]int{20, 180, 800}}
	}
	if last.Move == "d4c5" {
		line.Move = "g8f6"
	}
	return line, nil, nil
}

func droppedBishop(t *testing.T) []Position {
	t.Helper()
	start, err := chess.FEN(dropsBishop)
	if err != nil {
		t.Fatal(err)
	}
	steps := follow(chess.NewGame(start).Position(), "d4c5")
	return []Position{{FEN: dropsBishop}, {FEN: steps[0].next.String(), Move: "d4c5", Label: "5. dxc5"}}
}

func TestEngineConfirmsClaims(t *testing.T) {
	for _, trusts := range []bool{true, false} {
		engine, dir := &judge{trusts: trusts}, t.TempDir()
		a, err := NewWithEngine(engine, dir, Settings{Threads: 1, HashMB: 1, Nodes: 1})
		if err != nil {
			t.Fatal(err)
		}
		var phases []string
		r, hit, err := a.WithProgress(func(p Progress) {
			if p.Done == p.Total {
				phases = append(phases, p.Phase)
			}
		}).Analyze(context.Background(), droppedBishop(t))
		if err != nil || hit {
			t.Fatal(hit, err)
		}
		if got := strings.Join(phases, " "); got != "positions closer claims" {
			t.Error(got)
		}
		cause := r.Positions[1].Review.Cause
		if trusts && (cause == nil || cause.Kind != LostToCheck || cause.Line != "5. dxc5 Qa5+ 6. Nc3 Bxc3+ 7. bxc3 Qxb5") {
			t.Errorf("confirmed claim is missing: %+v", cause)
		}
		if !trusts && cause != nil {
			t.Errorf("rejected claim was used: %+v", cause)
		}
		// Every pass is saved and known to the cache cleanup.
		count := len(engine.searches)
		again, hit, err := a.Lookup(context.Background(), droppedBishop(t))
		if err != nil || !hit || len(engine.searches) != count || !reflect.DeepEqual(r, again) {
			t.Error("the saved review differs", hit, err)
		}
		files, _ := filepath.Glob(filepath.Join(dir, "*", "*.json"))
		for _, f := range files {
			if !cacheReport.MatchString(filepath.Base(f)) {
				t.Error("cleanup would miss", f)
			}
		}
		if len(files) != 3 {
			t.Error(files)
		}
	}
}

// A fixed budget must give the same review on every run, also when the first
// one was interrupted.
func TestFixedBudgetRepeats(t *testing.T) {
	path := os.Getenv("STOCKFISH_TEST")
	if path == "" {
		t.Skip("set STOCKFISH_TEST")
	}
	engine, err := NewUCI(path)
	if err != nil {
		t.Fatal(err)
	}
	pos, positions := chess.StartingPosition(), []Position{{FEN: chess.StartingPosition().String()}}
	for _, s := range follow(pos, "e2e4 c7c5 g1f3 b8c6 f1b5 g7g6 d2d4 f8g7 d4c5 a7a6 b5a4 d8a5") {
		positions = append(positions, Position{FEN: s.next.String(), Move: s.move.String(), Label: s.san})
	}
	cfg := Balanced()
	cfg.Nodes = 4000
	var reports []Report
	for _, stop := range []int{0, 5} {
		a, err := NewWithEngine(engine, t.TempDir(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		if stop > 0 {
			ctx, cancel := context.WithCancel(context.Background())
			_, _, err := a.WithProgress(func(p Progress) {
				if p.Done == stop {
					cancel()
				}
			}).Analyze(ctx, positions)
			cancel()
			if !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		}
		r, _, err := a.Analyze(context.Background(), positions)
		if err != nil {
			t.Fatal(err)
		}
		reports = append(reports, r)
	}
	if !reflect.DeepEqual(reports[0], reports[1]) {
		t.Error("an interrupted review ended differently")
	}
	found := false
	for _, e := range reports[0].Positions[1:] {
		found = found || e.Review.Cause != nil && e.Review.Cause.Line != ""
	}
	if !found {
		t.Error("no reason was counted")
	}
}
