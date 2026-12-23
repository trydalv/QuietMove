package main

import (
	"bytes"
	"context"
	_ "embed"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

//go:embed testdata/review.js
var reviewChecks []byte

func TestReviewBrowser(t *testing.T) {
	browser := os.Getenv("QUIETMOVE_BROWSER")
	if browser == "" {
		t.Skip("set QUIETMOVE_BROWSER to a Chromium-based browser executable")
	}
	page, err := studioPage()
	if err != nil {
		t.Fatal(err)
	}
	// Keep the real embedded DOM and handlers, replacing just startup sample loading.
	start := bytes.LastIndex(page, []byte("run('sample')"))
	if start < 0 {
		t.Fatal("missing startup call")
	}
	page = append(page[:start:start], reviewChecks...)
	page = append(page, "</script><img src='/hold'></html>"...)
	done := make(chan struct{}, 1)
	app := handler(nil)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/hold":
			select {
			case <-done:
			case <-r.Context().Done():
			case <-time.After(12 * time.Second):
			}
			return
		case "/done":
			done <- struct{}{}
			return
		case "/":
		default:
			app.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, browser, "--headless", "--no-first-run", "--no-default-browser-check",
		"--force-prefers-reduced-motion", "--user-data-dir="+t.TempDir(), "--dump-dom", server.URL)
	cmd.WaitDelay = 3 * time.Second
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			t.Fatalf("browser: %v (%v): %.800s", err, ctx.Err(), exit.Stderr)
		}
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte("<body>PASS</body>")) {
		body := string(out)
		if _, tail, found := strings.Cut(body, "<body"); found {
			body = tail
		}
		t.Fatalf("browser checks failed: %.600s", body)
	}
}
