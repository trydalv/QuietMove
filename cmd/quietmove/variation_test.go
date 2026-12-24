package main

import (
	"chessgif/analysis"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
)

func explore(h http.Handler, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/variation", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestVariation(t *testing.T) {
	h := handler(nil)
	for _, tc := range []struct{ body, label, prefix string }{
		{`{"pgn":"1. e4 e5 2. Nf3","ply":1,"moves":["c7c5","g1f3"]}`, "2. Nf3", "rnbqkbnr/pp1ppppp/8/2p5/4P3/5N2/PPPP1PPP/RNBQKB1R b"},
		{`{"pgn":"1.e4 a6 2.e5 d5 3.Nf3","ply":4,"moves":["e5d6"]}`, "3. exd6", "rnbqkbnr/1pp1pppp/p2P4/8/8"},
		{`{"pgn":"1.e4 e5 2.Nf3 Nc6 3.Bc4 Nf6","ply":6,"moves":["e1g1"]}`, "4. O-O", "r1bqkb1r/pppp1ppp/2n2n2/4p3/2B1P3/5N2/PPPP1PPP/RNBQ1RK1 b"},
		{`{"pgn":"[FEN \"7k/8/8/8/8/8/p7/7K b - - 0 42\"]\n42... a1=Q+","ply":0,"moves":["a2a1n"]}`, "42... a1=N", "7k/8/8/8/8/8/8/n6K w"},
	} {
		w := explore(h, tc.body)
		var state branchPosition
		if err := json.NewDecoder(w.Body).Decode(&state); err != nil || state.Label != tc.label || !strings.HasPrefix(state.FEN, tc.prefix) {
			t.Errorf("%s: %+v %v", tc.label, state, err)
		}
	}
	for _, body := range []string{`{"pgn":"1.e4","ply":-1}`, `{"pgn":"1.e4","ply":2}`, `{"pgn":"1.e4","ply":0,"moves":["e2e5"]}`, `{"pgn":"1.e4","ply":1,"moves":["e2e4"]}`} {
		if w := explore(h, body); w.Code != 400 {
			t.Errorf("invalid branch accepted: %s", body)
		}
	}
	w := explore(h, `{"pgn":"1.f3 e5 2.g4","ply":3,"moves":["d8h4"]}`)
	var state branchPosition
	if err := json.Unmarshal(w.Body.Bytes(), &state); err != nil || state.Terminal != "checkmate" || len(state.Legal) > 0 {
		t.Fatal(state, err)
	}
}

func TestVariationStockfish(t *testing.T) {
	path := os.Getenv("STOCKFISH_TEST")
	if path == "" {
		t.Skip("set STOCKFISH_TEST for engine integration")
	}
	a, err := analysis.New(path, t.TempDir(), analysis.Balanced())
	if err != nil {
		t.Fatal(err)
	}
	h := handler(a)
	w := explore(h, `{"pgn":"1.f3 e5 2.e4","ply":2,"moves":["g2g4"]}`)
	d := json.NewDecoder(w.Body)
	var pos branchPosition
	var result struct {
		Lines     []analysis.Continuation
		Advantage float64
		Error     string
	}
	if !w.Flushed || d.Decode(&pos) != nil || d.Decode(&result) != nil || d.Decode(&pos) != io.EOF {
		t.Fatal("incomplete response", w.Body)
	}
	if len(result.Lines) != 3 || result.Advantage != -1 || result.Lines[0].Value != -1 || len(result.Lines[0].SAN) == 0 || result.Lines[0].SAN[0] != "Qh4#" {
		t.Fatalf("%+v", result)
	}
	for _, line := range result.Lines {
		if !slices.Contains(pos.Legal, line.Move) || line.Depth != result.Lines[0].Depth {
			t.Fatal(line)
		}
	}
}
