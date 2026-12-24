package main

import (
	"bufio"
	"chessgif/analysis"
	"encoding/json"
	"image/gif"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestReviewStream(t *testing.T) {
	path := os.Getenv("STOCKFISH_TEST")
	if path == "" {
		t.Skip("set STOCKFISH_TEST for engine integration")
	}
	a, err := analysis.New(path, t.TempDir(), analysis.Balanced())
	if err != nil {
		t.Fatal(err)
	}
	h := handler(a)
	for _, cached := range []bool{false, true} {
		req := httptest.NewRequest("POST", "/analyze", strings.NewReader(`{"pgn":"1. e4 e5 2. Nf3"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/x-ndjson")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 200 || w.Header().Get("Content-Type") != "application/x-ndjson" {
			t.Fatal(w.Code, w.Body)
		}
		done := -1
		complete := false
		lines := bufio.NewScanner(w.Body)
		for lines.Scan() {
			var item struct {
				analysis.Progress
				Report *analysis.Report
				Hit    bool
			}
			if err := json.Unmarshal(lines.Bytes(), &item); err != nil {
				t.Fatal(err)
			}
			if complete {
				t.Fatal("events after final report")
			}
			if item.Report != nil {
				if len(item.Report.Positions) != 4 || item.Hit != cached {
					t.Fatal("invalid report or cache status")
				}
				complete = true
			} else if item.Phase == "positions" {
				if item.Total != 4 || item.Done != done+1 {
					t.Fatal(item.Progress)
				}
				done = item.Done
			} else if item.Phase != "comparisons" || item.Done > item.Total || done != 4 {
				t.Fatal(lines.Text())
			}
		}
		if lines.Err() != nil || !complete || cached && done != -1 || !cached && (done != 4 || !w.Flushed) {
			t.Fatalf("stream complete=%v cached=%v done=%d err=%v", complete, cached, done, lines.Err())
		}
	}
}

func TestReplayAssets(t *testing.T) {
	data, err := studioPage()
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	for _, key := range "kqrbnpKQRBNP" {
		if !strings.Contains(html, `.man[data-piece="`+string(key)+`"]{background-image:url(data:image/png;base64,`) {
			t.Errorf("missing replay artwork for %c", key)
		}
	}
	if strings.Count(html, "#replay .tile") != 4 || !strings.Contains(html, "function setupReplay(") {
		t.Error("missing board palette or replay script")
	}
}

func post(h http.Handler, path, pgn string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", path, strings.NewReader(`{"size":320,"delay":500,"pgn":"`+pgn+`"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestSampleLookupDoesNotRunEngine(t *testing.T) {
	// A missing executable would cause analysis to fail if a search started.
	for _, engine := range []*analysis.Analyzer{nil, {}} {
		req := httptest.NewRequest("POST", "/analyze", strings.NewReader(`{"pgn":"1. e4 e5","cacheOnly":true}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler(engine).ServeHTTP(w, req)
		if w.Code != http.StatusNoContent || w.Body.Len() != 0 {
			t.Fatalf("expected empty cache miss, got %d %s", w.Code, w.Body)
		}
	}
}

func TestGIFWithoutEngine(t *testing.T) {
	h := handler(nil)
	w := post(h, "/gif", "1. e4 e5")
	g, err := gif.DecodeAll(w.Body)
	if err != nil || len(g.Image) != 3 || g.Delay[0] != 50 {
		t.Fatal(err)
	}
	if post(h, "/gif", "1. e5").Code != 400 || post(h, "/analyze", "1. e4").Code != 503 {
		t.Fatal("wrong error status")
	}
	if annotated(h).Code != 503 {
		t.Fatal("annotated GIF requires analysis")
	}
}

func TestTimingWithoutEngine(t *testing.T) {
	h := handler(nil)
	for _, tc := range []struct {
		timing string
		status int
	}{
		{`{"Start":1250,"End":2000}`, 200},
		{`{"Best":500}`, 503},
		{`{"Great":-500}`, 400},
	} {
		req := httptest.NewRequest("POST", "/gif", strings.NewReader(`{"pgn":"1.e4 e5","delay":500,"size":320,"timing":`+tc.timing+`}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.status || w.Code == 200 && w.Header().Get("X-Duration-Ms") != "3750" {
			t.Fatal(w.Code, w.Header())
		}
	}
}

func annotated(h http.Handler) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/gif", strings.NewReader(`{"size":640,"delay":500,"pgn":"1. f3 e5 2. g4 Qh4#","annotations":{"bar":true,"score":true,"badges":true,"arrows":true}}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestStockfishCache(t *testing.T) {
	path := os.Getenv("STOCKFISH_TEST")
	if path == "" {
		t.Skip("set STOCKFISH_TEST to the absolute engine path")
	}
	a, err := analysis.New(path, t.TempDir(), analysis.Settings{Threads: 1, HashMB: 16, Millis: 100})
	if err != nil {
		t.Fatal(err)
	}
	h := handler(a)
	for _, want := range []string{"miss", "hit"} {
		w := post(h, "/analyze", "1. f3 e5 2. g4 Qh4#")
		if w.Code != 200 || w.Header().Get("X-Cache") != want {
			t.Fatal(w.Body.String())
		}
		var result analysis.Report
		if err = json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		p := result.Positions
		if len(p) != 5 || p[3].Best != "d8h4" || p[3].Value != -1 || p[4].Terminal != "checkmate" || p[4].WDL[2] != 1000 {
			t.Fatal(p)
		}
		if p[0].Review != nil || p[3].Review == nil || p[3].Review.Label != "Blunder" ||
			p[4].Review == nil || p[4].Review.Label != "Best" || p[4].Review.Recommended != "Qh4#" {
			t.Fatalf("unexpected review on %s: %+v, %+v", want, p[3].Review, p[4].Review)
		}
	}
	w := annotated(h)
	if w.Code != 200 || w.Header().Get("X-Cache") != "hit" {
		t.Fatal(w.Body.String())
	}
	g, err := gif.DecodeAll(w.Body)
	if err != nil || len(g.Image) != 5 || g.Config.Width != 660 || g.Delay[3] != 50 {
		t.Fatal("invalid annotated GIF", err)
	}
}
