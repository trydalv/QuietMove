//go:build caissa

package caissa_test

import (
	"os"
	"testing"
	"time"

	"chessgif/analysis"
	"chessgif/mobile"
	"chessgif/mobile/caissa"
)

func newCore(t *testing.T) (*mobile.Core, string) {
	t.Helper()
	engine, err := caissa.New()
	if err != nil {
		t.Fatal(err)
	}
	pgn, err := os.ReadFile("../../examples/sample.pgn")
	if err != nil {
		t.Fatal(err)
	}
	return mobile.New(engine), string(pgn)
}

func TestEmbeddedReview(t *testing.T) {
	core, pgn := newCore(t)
	for _, s := range []analysis.Settings{
		{Threads: 1, HashMB: 16, Millis: 50},
		{Threads: 1, HashMB: 16, Millis: 50, Nodes: 20000},
	} {
		r, err := core.Review(mobile.Request{PGN: pgn, Settings: s, CacheDir: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		n := len(r.Report.Positions)
		if n != 34 || r.Cancelled || r.Report.EngineFingerprint != caissa.Fingerprint {
			t.Fatalf("%d positions from %s", n, r.Report.Engine)
		}
		// Mate in one before 17. Rd8#.
		if p := r.Report.Positions[n-2]; p.Best != "d1d8" || p.Unit != "mate" || p.Value != 1 {
			t.Fatalf("missed the mate: %+v", p)
		}
		t.Logf("%s %+v in %d ms", r.Report.Engine, s, r.WallMS)
	}
}

// Fixed-node searches start from the same empty tables, so they must repeat.
func TestFixedNodesRepeat(t *testing.T) {
	core, pgn := newCore(t)
	var first mobile.Review
	for i := range 2 {
		r, err := core.Review(mobile.Request{PGN: pgn, Settings: analysis.Settings{Threads: 1, HashMB: 16, Millis: 50, Nodes: 10000}})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = r
			continue
		}
		for j, p := range r.Report.Positions {
			if q := first.Report.Positions[j]; p.Score != q.Score || p.Best != q.Best {
				t.Errorf("position %d: %+v then %+v", j, q.Score, p.Score)
			}
		}
	}
}

func TestEmbeddedCancelAndResume(t *testing.T) {
	core, pgn := newCore(t)
	req := mobile.Request{PGN: pgn, Settings: analysis.Settings{Threads: 1, HashMB: 16, Millis: 60}, CacheDir: t.TempDir()}
	for i := range 8 {
		done := make(chan mobile.Review, 1)
		go func() {
			r, err := core.Review(req)
			if err != nil {
				t.Error(err)
			}
			done <- r
		}()
		time.Sleep(time.Duration(5+i*23) * time.Millisecond)
		// The review may not have started yet.
		var r mobile.Review
	wait:
		for {
			core.Cancel()
			select {
			case r = <-done:
				break wait
			case <-time.After(time.Millisecond):
			}
		}
		if !r.Cancelled || r.CancelMS > 500 {
			t.Fatalf("round %d: cancelled=%t after %d ms", i, r.Cancelled, r.CancelMS)
		}
	}
	r, err := core.Review(req)
	if err != nil || len(r.Report.Positions) != 34 {
		t.Fatal(err)
	}
	if r, err = core.Review(req); err != nil || !r.Cached {
		t.Fatal("finished review was not reused", err)
	}
}
