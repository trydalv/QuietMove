package main

import (
	"bytes"
	"context"
	_ "embed"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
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
	page = bytes.Replace(page, []byte("<script>"), []byte(`<script>window.onerror=(msg,url,line,col,e)=>fetch('/done',{method:'POST',body:msg+' '+line+' '+e?.stack})</script><script>`), 1)
	start := bytes.LastIndex(page, []byte("run('sample')"))
	if start < 0 {
		t.Fatal("missing startup call")
	}
	page = append(page[:start:start], reviewChecks...)
	page = append(page, "</script><img src='/hold'></html>"...)
	done := make(chan struct{})
	result := make(chan string, 1)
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
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
			if err != nil || r.Method != "POST" {
				http.Error(w, "expected test result", 400)
				return
			}
			select {
			case result <- string(body):
				close(done)
			default:
				http.Error(w, "duplicate test result", 409)
			}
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
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	err = cmd.Run()
	if err != nil {
		t.Fatalf("browser: %v (%v): %.800s", err, ctx.Err(), diagnostics.String())
	}
	// Some Windows launchers detach before the browser completes. Use the
	// test page's response rather than relying on inherited stdout.
	select {
	case body := <-result:
		if body != "PASS" {
			t.Fatalf("browser checks failed: %.800s", body)
		}
	case <-ctx.Done():
		t.Fatalf("no browser result: %.800s", diagnostics.String())
	}
}
