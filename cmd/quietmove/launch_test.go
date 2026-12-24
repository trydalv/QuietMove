package main

import (
	"chessgif/analysis"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOfflineWorkspace(t *testing.T) {
	s := &workspace{status: engineStatus{App: "Quiet Move", Version: "test", Engine: filepath.Join(t.TempDir(), "missing"), Settings: analysis.Balanced()}}
	h := s.handler()
	s.start(false)
	if w := post(h, "/gif", "1.e4"); w.Code != 200 {
		t.Fatal(w.Code)
	}
	end := time.Now().Add(3 * time.Second)
	for {
		s.mu.Lock()
		state := s.status.State
		s.mu.Unlock()
		if state == "offline" {
			break
		}
		if time.Now().After(end) {
			t.Fatal(state)
		}
		time.Sleep(time.Millisecond)
	}
	req := httptest.NewRequest("POST", "/status?action=retry", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal("untrusted setup request accepted")
	}
	req.Header.Set("Origin", "http://"+req.Host)
	req.URL.RawQuery = ""
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "offline") {
		t.Fatal(w.Body)
	}
}
