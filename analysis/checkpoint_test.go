package analysis_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"chessgif/analysis"
	"chessgif/replay"
	"github.com/notnil/chess"
)

// countingEngine scores each board from its ply alone, so any two complete
// runs match. It cancels the review during search number stopAt.
type countingEngine struct {
	id             string
	searches, stop int
	cancel         context.CancelFunc
}

func (e *countingEngine) Fingerprint() string { return e.id }
func (e *countingEngine) Probe(context.Context, analysis.Settings) (string, error) {
	return "Counting", nil
}
func (e *countingEngine) Continuations(context.Context, analysis.Settings, *chess.Game) ([]analysis.Continuation, error) {
	return nil, errors.New("unexpected variation")
}
func (e *countingEngine) OpenReview(_ context.Context, _ analysis.Settings, compare bool) (analysis.ReviewSession, error) {
	return countingPass{e, compare}, nil
}

type countingPass struct {
	engine  *countingEngine
	compare bool
}

func (countingPass) Name() string { return "Counting" }
func (countingPass) Close()       {}
func (s countingPass) Evaluate(history []analysis.Position) (analysis.Line, *analysis.Comparison, error) {
	s.engine.searches++
	if s.engine.searches == s.engine.stop {
		s.engine.cancel()
	}
	start, err := chess.FEN(history[len(history)-1].FEN)
	if err != nil {
		return analysis.Line{}, nil, err
	}
	moves := chess.NewGame(start).ValidMoves()
	ply := len(history)
	top := analysis.Line{Move: moves[0].String(), Score: analysis.Score{Unit: "cp", Value: ply, Depth: 9 + ply, WDL: [3]int{100 + ply, 800, 100 - ply}}}
	if ply < len(openingLine) {
		top.Move = openingLine[ply]
	}
	if !s.compare || len(moves) < 2 {
		return top, nil, nil
	}
	other := top
	for _, m := range moves {
		if m.String() != top.Move {
			other.Move = m.String()
			break
		}
	}
	return top, &analysis.Comparison{First: top, Second: other}, nil
}

// Indexed by history length. Matching the played moves grades them Best,
// which sends their positions to the comparison pass.
var openingLine = []string{"", "e2e4", "e7e5", "g1f3", "b8c6"}

const interruptedGame = "1. e4 e5 2. Nf3 Nc6 3. Bb5 a6"

func partials(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*", "*.partial.json"))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestResumeInterruptedReview(t *testing.T) {
	ps, err := replay.Positions(interruptedGame)
	if err != nil {
		t.Fatal(err)
	}
	baseline := &countingEngine{id: "engine/model"}
	a, err := analysis.NewWithEngine(baseline, "", analysis.Balanced())
	if err != nil {
		t.Fatal(err)
	}
	want, _, err := a.Analyze(context.Background(), ps)
	if err != nil {
		t.Fatal(err)
	}
	if baseline.searches < len(ps)+2 {
		t.Fatalf("only %d searches, the comparison pass needs at least two", baseline.searches)
	}
	for stop := 1; stop <= baseline.searches; stop++ {
		dir := t.TempDir()
		ctx, cancel := context.WithCancel(context.Background())
		first := &countingEngine{id: "engine/model", stop: stop, cancel: cancel}
		a, _ := analysis.NewWithEngine(first, dir, analysis.Balanced())
		_, _, err := a.Analyze(ctx, ps)
		cancel()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("stop %d: %v", stop, err)
		}
		if _, hit, err := a.Lookup(context.Background(), ps); hit || err != nil {
			t.Fatalf("stop %d: partial review served as complete, %v", stop, err)
		}
		// A new analyzer stands in for a restarted app.
		second := &countingEngine{id: "engine/model"}
		a, _ = analysis.NewWithEngine(second, dir, analysis.Balanced())
		var updates []analysis.Progress
		got, hit, err := a.WithProgress(func(p analysis.Progress) { updates = append(updates, p) }).Analyze(context.Background(), ps)
		if err != nil || hit {
			t.Fatalf("stop %d: hit=%t %v", stop, hit, err)
		}
		if !reflect.DeepEqual(got, withFingerprint(want)) {
			t.Fatalf("stop %d: resumed review differs\n got %+v\nwant %+v", stop, got, want)
		}
		// Only the search that was cut off may run again.
		if second.searches != baseline.searches-stop+1 {
			t.Fatalf("stop %d: resumed with %d searches", stop, second.searches)
		}
		if done := (stop - 1) % len(ps); updates[0].Done != done {
			t.Fatalf("stop %d: progress resumed at %+v", stop, updates[0])
		}
		if last := updates[len(updates)-1]; last.Done != last.Total {
			t.Fatalf("stop %d: progress ended at %+v", stop, last)
		}
		if left := partials(t, dir); len(left) != 0 {
			t.Fatal("checkpoint outlived the finished review", left)
		}
		if _, hit, err := a.Lookup(context.Background(), ps); !hit || err != nil {
			t.Fatal(hit, err)
		}
	}
}

func withFingerprint(r analysis.Report) analysis.Report {
	r.EngineFingerprint = "engine/model"
	return r
}

func TestResumeRejectsUntrustedCheckpoint(t *testing.T) {
	ps, err := replay.Positions(interruptedGame)
	if err != nil {
		t.Fatal(err)
	}
	edit := func(change func(*analysis.Report)) func([]byte) []byte {
		return func(data []byte) []byte {
			var r analysis.Report
			if err := json.Unmarshal(data, &r); err != nil {
				t.Fatal(err)
			}
			change(&r)
			data, _ = json.Marshal(r)
			return data
		}
	}
	for name, damage := range map[string]func([]byte) []byte{
		"truncated": func(b []byte) []byte { return b[:len(b)/2] },
		"empty":     func([]byte) []byte { return nil },
		"wrong type": func(b []byte) []byte {
			return bytes.Replace(b, []byte(`"positions": [`), []byte(`"positions": 1, "x": [`), 1)
		},
		"engine":       edit(func(r *analysis.Report) { r.Engine = "Other" }),
		"model":        edit(func(r *analysis.Report) { r.EngineFingerprint = "engine/other" }),
		"settings":     edit(func(r *analysis.Report) { r.Settings.Millis++ }),
		"board":        edit(func(r *analysis.Report) { r.Positions[1].FEN = r.Positions[0].FEN }),
		"illegal move": edit(func(r *analysis.Report) { r.Positions[2].Best = "a1a8" }),
		"no score":     edit(func(r *analysis.Report) { r.Positions[0].Depth = 0 }),
		"too long": edit(func(r *analysis.Report) {
			for len(r.Positions) <= len(ps) {
				r.Positions = append(r.Positions, r.Positions[0])
			}
		}),
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			a, _ := analysis.NewWithEngine(&countingEngine{id: "engine/model", stop: 4, cancel: cancel}, dir, analysis.Balanced())
			if _, _, err := a.Run(ctx, ps); !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			files := partials(t, dir)
			if len(files) != 1 {
				t.Fatal(files)
			}
			data, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(files[0], damage(data), 0600); err != nil {
				t.Fatal(err)
			}
			engine := &countingEngine{id: "engine/model"}
			a, _ = analysis.NewWithEngine(engine, dir, analysis.Balanced())
			if _, _, err := a.Run(context.Background(), ps); err != nil || engine.searches != len(ps) {
				t.Fatalf("%d searches instead of a fresh pass, %v", engine.searches, err)
			}
		})
	}
}

func TestReviewSurvivesUnwritableCache(t *testing.T) {
	ps, err := replay.Positions(interruptedGame)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a, _ := analysis.NewWithEngine(&countingEngine{id: "engine/model"}, file, analysis.Balanced())
	if r, _, err := a.Run(context.Background(), ps); err != nil || len(r.Positions) != len(ps) {
		t.Fatal(err)
	}
}
