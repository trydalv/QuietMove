package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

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
	other := httptest.NewServer(http.RedirectHandler(app.URL+"/quiet-move.svg", http.StatusFound))
	defer other.Close()
	if isQuietMove(other.URL) {
		t.Fatal("followed a redirect")
	}
}
