package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image/gif"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGIFSaveSuggestions(t *testing.T) {
	dir := t.TempDir()
	name := "2026-12-24_Blitz_Zoë-vs-王.gif"
	for _, suffix := range []string{"", "-1", "-2"} {
		want := strings.TrimSuffix(name, ".gif") + suffix + ".gif"
		if got := nextGIFName(dir, name); got != want {
			t.Fatal(got)
		}
		if err := os.WriteFile(filepath.Join(dir, want), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, err := range []error{context.Canceled, errors.New("cancelled by user"), nil} {
		h := desktopAssets(http.NotFoundHandler(), func(string) (string, error) { return ".", err })
		r := httptest.NewRequest("POST", "/desktop/save?name="+name, strings.NewReader("GIF"))
		r.Header.Set("X-Quiet-Move", "desktop")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 204 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}

func TestNativeSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.pgn")
	chooseCount := 0
	choose := func(name string) (string, error) {
		chooseCount++
		if name != "quiet-move-annotated.pgn" {
			t.Fatalf("unexpected name %q", name)
		}
		if chooseCount == 1 {
			return "", nil
		}
		return path, nil
	}
	h := desktopAssets(http.NotFoundHandler(), choose)
	for _, tc := range []struct {
		origin, marker, name string
		code                 int
	}{
		{"https://somewhere.invalid", "desktop", "quiet-move-annotated.pgn", 403},
		{"", "", "quiet-move-annotated.pgn", 403},
		{"null", "desktop", "../test.pgn", 400},
		{"wails://localhost", "desktop", "quiet-move.exe", 400},
		{"wails://localhost", "desktop", "quiet-move-annotated.pgn", 204},
		{"http://wails.localhost", "desktop", "quiet-move-annotated.pgn", 201},
	} {
		r := httptest.NewRequest("POST", "/desktop/save?name="+tc.name, strings.NewReader("1. e4 *"))
		r.Header.Set("Origin", tc.origin)
		r.Header.Set("X-Quiet-Move", tc.marker)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatal(tc, w.Code)
		}
		if _, err := os.Stat(path); w.Code != 201 && !os.IsNotExist(err) {
			t.Fatal("unexpected write")
		}
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "1. e4 *" || chooseCount != 2 {
		t.Fatal(err, string(b), chooseCount)
	}
}
func TestStreamFlushAndDisconnect(t *testing.T) {
	var frames [][]byte
	send := func(p []byte) error {
		if len(frames) >= 2 {
			return context.Canceled
		}
		// Wails queues these slices without copying them.
		frames = append(frames, p)
		return nil
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/x-ndjson" {
			t.Fatal("missing stream header")
		}
		ctrl := http.NewResponseController(w)
		w.Write([]byte("first\n"))
		if ctrl.Flush() != nil || len(frames) != 2 || string(frames[1]) != "first\n" {
			t.Fatal(frames)
		}
		w.Write([]byte("second\n"))
		if !errors.Is(ctrl.Flush(), context.Canceled) {
			t.Fatal("disconnect ignored")
		}
	})
	serveStream(context.Background(), h, "/analyze", nil, send)
}
func TestDesktopGIF(t *testing.T) {
	var frames [][]byte
	serveStream(context.Background(), handler(nil), "/gif", []byte(`{"pgn":"1.e4 e5 2.Nf3 Nc6","size":640,"delay":500}`), func(p []byte) error {
		if len(p) > 64<<10 {
			t.Fatal("frame too large")
		}
		// Wails queues these slices without copying them.
		frames = append(frames, p)
		return nil
	})
	if len(frames) < 4 || len(frames[len(frames)-1]) != 0 {
		t.Fatalf("missing data or end frame (%d frames)", len(frames))
	}
	var meta struct {
		Status   int
		Duration string
	}
	if json.Unmarshal(frames[0], &meta) != nil || meta.Status != 200 || meta.Duration != "2500" {
		t.Fatal(string(frames[0]))
	}
	g, err := gif.DecodeAll(bytes.NewReader(bytes.Join(frames[1:], nil)))
	if err != nil || len(g.Image) != 5 {
		t.Fatal(err)
	}
}
