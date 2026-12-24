package main

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"debug/pe"
	"encoding/json"
	"image/gif"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	metadata := binary
	resources := filepath.Dir(binary)
	if runtime.GOOS == "windows" {
		f, err := pe.Open(binary)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		hdr, ok := f.OptionalHeader.(*pe.OptionalHeader64)
		if !ok || hdr.Subsystem != pe.IMAGE_SUBSYSTEM_WINDOWS_GUI || f.Section(".rsrc") == nil {
			t.Fatal("expected GUI executable with icon resources")
		}
	}
	if runtime.GOOS == "darwin" && filepath.Base(resources) == "MacOS" {
		resources = filepath.Join(resources, "..", "Resources")
		metadata = filepath.Join(t.TempDir(), "thin")
		arch := map[string]string{"amd64": "x86_64", "arm64": "arm64"}[runtime.GOARCH]
		if out, err := exec.Command("lipo", binary, "-thin", arch, "-output", metadata).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", out, err)
		}
	}
	build, err := buildinfo.ReadFile(metadata)
	if err != nil {
		t.Fatal(err)
	}
	settings := map[string]string{}
	for _, s := range build.Settings {
		settings[s.Key] = s.Value
	}
	if settings["GOARCH"] != runtime.GOARCH || settings["GOOS"] != runtime.GOOS {
		t.Fatalf("package targets %s/%s, test runs on %s/%s", settings["GOOS"], settings["GOARCH"], runtime.GOOS, runtime.GOARCH)
	}
	for _, name := range []string{"NOTICES.txt", "START-HERE.txt"} {
		if info, err := os.Stat(filepath.Join(resources, name)); err != nil || info.Size() == 0 {
			t.Fatal(name, err)
		}
	}
	notices, err := os.ReadFile(filepath.Join(resources, "NOTICES.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"LICENSE", "BRANDING.md", "THIRD_PARTY.md"} {
		content, err := os.ReadFile(filepath.Join("..", "..", path))
		if err != nil {
			t.Fatal(err)
		}
		normalize := func(b []byte) string { return strings.ReplaceAll(string(b), "\r\n", "\n") }
		if !strings.Contains(normalize(notices), normalize(content)) {
			t.Fatalf("missing %s in packaged notices", path)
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
	for path, marker := range map[string]string{"/": "function setupReplay(", "/quiet-move.svg": "<svg", "/sample": "Opera Game", "/branches": "e2e4"} {
		res, err := client.Get(base + path)
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil || res.StatusCode != 200 || !bytes.Contains(content, []byte(marker)) {
			t.Fatalf("embedded resource %s: %s, %v", path, res.Status, err)
		}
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
