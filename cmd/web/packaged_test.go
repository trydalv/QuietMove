package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image/gif"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Exercise the actual archive binary with an isolated, initially empty data directory.
func TestPackagedStartup(t *testing.T) {
	binary := os.Getenv("QUIETMOVE_BINARY")
	if binary == "" {
		t.Skip("set QUIETMOVE_BINARY to the extracted executable")
	}
	version := os.Getenv("QUIETMOVE_VERSION")
	engine := os.Getenv("STOCKFISH_TEST")
	if version == "" || engine == "" {
		t.Fatal("expected QUIETMOVE_VERSION and STOCKFISH_TEST")
	}
	for _, name := range []string{"NOTICES.txt", "START-HERE.txt"} {
		if info, err := os.Stat(filepath.Join(filepath.Dir(binary), name)); err != nil || info.Size() == 0 {
			t.Fatal(name, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	dir := t.TempDir()
	cmd := exec.CommandContext(ctx, binary, "-open=false", "-setup=false", "-port", "18847", "-engine", engine, "-data-dir", dir)
	cmd.Dir = dir
	var logs bytes.Buffer
	cmd.Stderr = &logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		cmd.Wait()
		if t.Failed() {
			t.Log(logs.String())
		}
	}()
	client := http.Client{Timeout: 15 * time.Second}
	const base = "http://127.0.0.1:18847"
	for {
		if ctx.Err() != nil {
			t.Fatal("startup timeout")
		}
		res, err := client.Get(base + "/status")
		if err == nil {
			var state engineStatus
			err = json.NewDecoder(res.Body).Decode(&state)
			res.Body.Close()
			if err != nil || state.App != "Quiet Move" || state.Version != version || state.State == "offline" {
				t.Fatal(state, err)
			}
			if state.State == "ready" {
				break
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	res, err := client.Post(base+"/gif", "application/json", strings.NewReader(`{"pgn":"1.e4 e5","size":160,"delay":400,"annotations":{"score":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	anim, err := gif.DecodeAll(res.Body)
	if res.StatusCode != 200 || err != nil || len(anim.Image) != 3 || res.Header.Get("X-Duration-Ms") != "1200" {
		t.Fatal("packaged GIF failed", res.Status, err)
	}
}
