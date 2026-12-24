package main

import (
	"chessgif/analysis"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestBroadcastScores(t *testing.T) {
	g, err := liveGame("1. e4 { [%eval 0.35] } (1. d4 { [%eval -9.00] }) 1... c5 { [%eval #-4] } *")
	if err != nil || g.Evaluations[1] != "0.35" || g.Evaluations[2] != "#-4" {
		t.Fatalf("%v: %v", err, g.Evaluations)
	}
	w := httptest.NewRecorder()
	newSource().analyzeBroadcast(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"id":"unknown","millis":200}`)), nil, make(chan struct{}, 1))
	if w.Code != 404 {
		t.Fatal(w.Code)
	}
}

func TestBroadcastStream(t *testing.T) {
	path := os.Getenv("STOCKFISH_TEST")
	if path == "" {
		t.Skip("set STOCKFISH_TEST")
	}
	a, err := analysis.New(path, t.TempDir(), analysis.Balanced())
	if err != nil {
		t.Fatal(err)
	}
	s := newSource()
	run := func(pgn string, ms int) []analysis.LiveUpdate {
		id := s.games.add(pgn)
		w := httptest.NewRecorder()
		s.analyzeBroadcast(w, httptest.NewRequest("POST", "/", strings.NewReader(fmt.Sprintf(`{"id":%q,"millis":%d}`, id, ms))), a, make(chan struct{}, 1))
		if !w.Flushed || w.Code != 200 {
			t.Fatal(w.Body.String())
		}
		d := json.NewDecoder(w.Body)
		var out []analysis.LiveUpdate
		for d.More() {
			var u analysis.LiveUpdate
			if err := d.Decode(&u); err != nil {
				t.Fatal(err)
			}
			out = append(out, u)
		}
		return out
	}
	if len(run("1. e4 e5 *", 80)) != 3 {
		t.Fatal("missing updates")
	}
	updates := run("1. e4 e5 2. Nf3 *", 80)
	if len(updates) != 4 {
		t.Fatal(updates)
	}
	for i, u := range updates {
		if u.Index != 3-i || u.Cached != (i > 0) || u.SAN == "" || (i > 0 && u.NextGrade == "") {
			t.Fatal(u)
		}
	}
	if run("1. e4 e5 *", 200)[0].Cached {
		t.Fatal("reused wrong budget")
	}
}
