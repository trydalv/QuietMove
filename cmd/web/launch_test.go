package main

import (
	"chessgif/analysis"
	"net"
	"net/http"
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
	server := httptest.NewServer(h)
	defer server.Close()
	if runningVersion(server.URL) != "test" {
		t.Fatal("version check failed")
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

func TestReuseQuietMove(t *testing.T) {
	s := httptest.NewServer(handler(nil))
	defer s.Close()
	port := s.Listener.Addr().(*net.TCPAddr).Port
	ln, url, err := listenLocal(port, true)
	if ln != nil {
		defer ln.Close()
	}
	if err != nil || ln != nil || url != s.URL {
		t.Fatalf("reuse: %s %v", url, err)
	}
}

func TestAvoidOtherServer(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("other app")) }))
	defer s.Close()
	port := s.Listener.Addr().(*net.TCPAddr).Port
	if ln, _, err := listenLocal(port, false); err == nil {
		ln.Close()
		t.Fatal("explicit port unexpectedly changed")
	}
	ln, url, err := listenLocal(port, true)
	if err != nil || ln == nil || url != "" {
		t.Fatalf("fallback: %s %v", url, err)
	}
	defer ln.Close()
	if ln.Addr().(*net.TCPAddr).Port == port {
		t.Fatal("expected a different port")
	}
}

func TestIgnoreRedirect(t *testing.T) {
	app := httptest.NewServer(handler(nil))
	defer app.Close()
	other := httptest.NewServer(http.RedirectHandler(app.URL+"/", http.StatusFound))
	defer other.Close()
	if isQuietMove(other.URL) {
		t.Fatal("followed a redirect")
	}
}
