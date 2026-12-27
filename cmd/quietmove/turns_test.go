package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"chessgif/analysis"
)

func TestTurns(t *testing.T) {
	turns, ctx := newTurns(), context.Background()
	borrowed, giveBack, err := turns.borrow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := turns.borrow(ctx); err != errBusy {
		t.Error("two background reviews at once", err)
	}
	// The user interrupts the background review and gets the engine once it stops.
	go func() {
		<-borrowed.Done()
		if _, _, err := turns.borrow(ctx); err != errBusy {
			t.Error("the background review jumped the queue", err)
		}
		giveBack()
	}()
	release, err := turns.take(ctx, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := turns.borrow(ctx); err != errBusy {
		t.Error("the background review took the engine from the user", err)
	}
	if _, err := turns.take(ctx, time.Millisecond); err != errBusy {
		t.Error(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := turns.take(canceled, time.Minute); err != context.Canceled {
		t.Error(err)
	}
	release()
	if _, giveBack, err = turns.borrow(ctx); err != nil {
		t.Fatal("the engine was not returned", err)
	}
	giveBack()
}

func TestBackgroundReview(t *testing.T) {
	path := os.Getenv("STOCKFISH_TEST")
	if path == "" {
		t.Skip("set STOCKFISH_TEST for engine integration")
	}
	a, err := analysis.New(path, t.TempDir(), analysis.Balanced())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler(a))
	defer server.Close()
	// read passes on every line of the answer.
	read := func(path, body string, line func(string)) {
		r, err := http.NewRequest("POST", server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Error(err)
			return
		}
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/x-ndjson")
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Error(err)
			return
		}
		defer res.Body.Close()
		lines := bufio.NewScanner(res.Body)
		lines.Buffer(nil, 1<<20)
		for lines.Scan() {
			line(lines.Text())
		}
		if lines.Err() != nil {
			t.Error(lines.Err())
		}
	}
	done := func(line string) int {
		var p analysis.Progress
		if json.Unmarshal([]byte(line), &p) != nil || p.Phase != "positions" {
			return -1
		}
		return p.Done
	}
	const review = `{"background":true,"pgn":"1. e4 e5 2. Nf3 Nc6 3. Bb5 a6 4. Ba4 Nf6 5. O-O Be7 6. Re1 b5 7. Bb3 d6 8. c3 O-O 9. h3 Nb8 10. d4 Nbd7"}`
	reached, last := 0, ""
	variation := make(chan string, 1)
	read("/analyze", review, func(line string) {
		if last = line; done(line) == 3 {
			go func() {
				lines := ""
				read("/variation", `{"pgn":"1. e4 e5","ply":2}`, func(line string) { lines += line })
				variation <- lines
			}()
		}
		reached = max(reached, done(line))
	})
	if !strings.Contains(<-variation, `"lines"`) {
		t.Error("the user did not get the engine")
	}
	if last != `{"paused":true}` {
		t.Errorf("not interrupted: %.300s", last)
	}
	// The second attempt continues where the first one stopped.
	first := ""
	read("/analyze", review, func(line string) {
		if last = line; first == "" {
			first = line
		}
	})
	if done(first) < reached || reached < 3 {
		t.Errorf("stopped at %d and continued with %.200s", reached, first)
	}
	if !strings.HasPrefix(last, `{"hit":`) {
		t.Errorf("no report: %.200s", last)
	}
}
