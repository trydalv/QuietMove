package mobile

import (
	"context"
	"os"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"chessgif/analysis"

	"github.com/notnil/chess"
)

const searchTime = 150 * time.Millisecond

// fakeEngine takes searchTime per position and calls every position a draw.
type fakeEngine struct{}

type fakeSession struct {
	ctx     context.Context
	compare bool
}

func (fakeEngine) Fingerprint() string { return "fake" }
func (fakeEngine) Probe(context.Context, analysis.Settings) (string, error) {
	return "Fake", nil
}
func (fakeEngine) OpenReview(ctx context.Context, _ analysis.Settings, compare bool) (analysis.ReviewSession, error) {
	return fakeSession{ctx, compare}, nil
}
func (fakeEngine) Continuations(context.Context, analysis.Settings, *chess.Game) ([]analysis.Continuation, error) {
	return nil, nil
}

func (fakeSession) Name() string { return "Fake" }
func (fakeSession) Close()       {}
func (s fakeSession) Evaluate(history []analysis.Position) (analysis.Line, *analysis.Comparison, error) {
	select {
	case <-s.ctx.Done():
		return analysis.Line{}, nil, s.ctx.Err()
	case <-time.After(searchTime):
	}
	start, err := chess.FEN(history[len(history)-1].FEN)
	if err != nil {
		return analysis.Line{}, nil, err
	}
	moves := chess.NewGame(start).ValidMoves()
	line := func(i int) analysis.Line {
		return analysis.Line{Move: moves[i].String(), Score: analysis.Score{Unit: "cp", WDL: [3]int{0, 1000, 0}, Depth: 1}}
	}
	if !s.compare || len(moves) < 2 {
		return line(0), nil, nil
	}
	return line(0), &analysis.Comparison{First: line(0), Second: line(1)}, nil
}

func request(t *testing.T, cache string) Request {
	t.Helper()
	pgn, err := os.ReadFile("../examples/sample.pgn")
	if err != nil {
		t.Fatal(err)
	}
	return Request{PGN: string(pgn), Settings: analysis.Settings{Threads: 1, HashMB: 16, Millis: 150}, CacheDir: cache}
}

func TestRestSlowsReviewWithoutChangingIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		core, cache := New(fakeEngine{}), t.TempDir()
		normal, err := core.Review(request(t, ""))
		if err != nil {
			t.Fatal(err)
		}
		core.SetRest(300 * time.Millisecond)
		rested, err := core.Review(request(t, cache))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(normal.Report, rested.Report) {
			t.Fatal("resting changed the report")
		}
		// 33 searches in the first pass, each followed by a rest.
		if extra := rested.WallMS - normal.WallMS; extra < 32*300 {
			t.Fatalf("resting added only %d ms", extra)
		}
		core.SetRest(0)
		again, err := core.Review(request(t, cache))
		if err != nil || !again.Cached {
			t.Fatalf("a rested review was not reused: cached %v, %v", again.Cached, err)
		}
	})
}

func TestCancelDuringRest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		core, cache := New(fakeEngine{}), t.TempDir()
		core.SetRest(time.Hour) // Clamped to maxRest.
		go func() {
			time.Sleep(searchTime + time.Second)
			if p := core.Progress(); p.Done != 1 {
				t.Errorf("expected to be resting after one position, got %+v", p)
			}
			core.Cancel()
		}()
		r, err := core.Review(request(t, cache))
		if err != nil {
			t.Fatal(err)
		}
		if !r.Cancelled || r.CancelMS != 0 || r.WallMS != 1150 {
			t.Fatalf("cancelled %v after %d ms, taking %d ms", r.Cancelled, r.WallMS, r.CancelMS)
		}
		core.SetRest(0)
		full, err := core.Review(request(t, ""))
		if err != nil {
			t.Fatal(err)
		}
		resumed, err := core.Review(request(t, cache))
		if err != nil {
			t.Fatal(err)
		}
		if full.WallMS-resumed.WallMS != searchTime.Milliseconds() {
			t.Fatalf("resume took %d ms and a full review %d ms", resumed.WallMS, full.WallMS)
		}
	})
}

func TestBadgeArtwork(t *testing.T) {
	badges, err := Badges()
	if err != nil || len(badges) != 12 {
		t.Fatalf("%d badges, %v", len(badges), err)
	}
	for _, b := range badges {
		if b.Label == "" || len(b.Icon) == 0 || b.Fill == b.Text {
			t.Errorf("unusable badge %q", b.Label)
		}
	}
}
