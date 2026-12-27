package analysis

import (
	"context"
	"github.com/notnil/chess"
	"os"
	"testing"
	"time"
)

func TestWorkerRecovery(t *testing.T) {
	path := os.Getenv("STOCKFISH_TEST")
	if path == "" {
		t.Skip("set STOCKFISH_TEST")
	}
	a, err := New(path, t.TempDir(), Balanced())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err = a.Probe(ctx); err != nil {
		t.Fatal(err)
	}
	worker := &a.engine.(*uciEngine).worker
	defer func() {
		if u := worker.take(); u != nil {
			u.close()
		}
	}()
	var first *uciSession
	for i := 0; i < 3; i++ {
		start := time.Now()
		lines, err := a.Continuations(ctx, chess.NewGame())
		if err != nil || len(lines) != 3 {
			t.Fatal(err, lines)
		}
		t.Logf("search %d: %v", i, time.Since(start))
		u := worker.take()
		if u == nil {
			t.Fatal("no worker")
		}
		if i == 0 {
			first = u
		}
		if i == 1 {
			if first != u {
				t.Fatal("not reused")
			}
			u.interrupt()
			time.Sleep(75 * time.Millisecond)
		}
		if i == 2 && first == u {
			t.Fatal("did not replace crashed worker")
		}
		worker.put(u)
	}
	short, end := context.WithTimeout(ctx, 30*time.Millisecond)
	defer end()
	if _, err = a.Continuations(short, chess.NewGame()); err == nil {
		t.Fatal("ignored cancellation")
	}
}
