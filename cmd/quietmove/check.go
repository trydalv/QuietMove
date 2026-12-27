package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/gif"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"
)

// -check is an offline packaging test. It never creates a window or binds a port.
func (w *workspace) checkPackage(engine bool) error {
	h := w.handler()
	if engine {
		w.start(false)
		until := time.Now().Add(15 * time.Second)
		for {
			w.mu.Lock()
			state := w.status.State
			w.mu.Unlock()
			if state == "ready" {
				break
			}
			if state == "offline" || time.Now().After(until) {
				return fmt.Errorf("engine check failed")
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	for path, marker := range map[string]string{"/": "function setupReplay(", "/quiet-move.svg": "<svg", "/sample": "Opera Game", "/branches": "e2e4"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 || !bytes.Contains(rec.Body.Bytes(), []byte(marker)) {
			return fmt.Errorf("missing asset %s", path)
		}
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/gif", strings.NewReader(fmt.Sprintf(`{"pgn":"1.e4 e5","size":160,"delay":400,"annotations":{"score":%t}}`, engine)))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	anim, err := gif.DecodeAll(rec.Body)
	if err != nil || rec.Code != 200 || len(anim.Image) != 3 || rec.Header().Get("X-Duration-Ms") != "1200" {
		return fmt.Errorf("GIF check failed: %v", err)
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"version": version, "engine": engine, "frames": len(anim.Image)})
}
