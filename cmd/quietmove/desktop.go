package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type saveDialog func(string) (string, error)

var gifName = regexp.MustCompile(`^\d{4}-\d\d-\d\d_[\pL\pM\pN_-]+\.gif$`)

var exportName = regexp.MustCompile(`^quiet-move-(game\.gif|analysis\.json|annotated\.pgn|(summary|evaluation)\.png|library-\d{4}-\d{2}-\d{2}\.json)$`)

// Wails dispatches requests from the embedded page directly to this handler.
// No network listener or path chosen by JavaScript is used.
func desktopAssets(h http.Handler, choose saveDialog) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			switch r.Header.Get("Origin") {
			case "http://wails.localhost", "https://wails.localhost", "wails://localhost", "", "null":
			default:
				http.Error(w, "Unexpected origin", 403)
				return
			}
			// WKWebView and WebKitGTK may omit Origin for custom schemes.
			if r.Header.Get("X-Quiet-Move") != "desktop" {
				http.Error(w, "Expected desktop request", 403)
				return
			}
			r.Header.Set("Origin", "http://"+r.Host)
		}
		if r.URL.Path == "/desktop/save" {
			name := r.URL.Query().Get("name")
			if r.Method != "POST" || (!exportName.MatchString(name) && !gifName.MatchString(name)) || len(name) > 200 {
				http.Error(w, "Invalid export name", 400)
				return
			}
			raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256<<20))
			if err != nil || len(raw) == 0 {
				http.Error(w, "Could not read export", 400)
				return
			}
			dest, err := choose(name)
			// Wails on Windows returns an internal (unexported) cancellation error.
			if (err == nil && (dest == "" || dest == ".")) || errors.Is(err, context.Canceled) || (err != nil && err.Error() == "cancelled by user") {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if err != nil {
				http.Error(w, "Could not open the save dialog.", 500)
				return
			}
			if os.WriteFile(dest, raw, 0600) != nil {
				http.Error(w, "Could not save file. Choose a writable folder and try again.", 500)
				return
			}
			w.WriteHeader(http.StatusCreated)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// WebView2 buffers regular responses until completion. Carry interactive
// requests over Wails streams so progress, cancellation and live positions
// work even for games that run for hours.
func registerStreams(app *application.App, h http.Handler) {
	for _, path := range []string{"/analyze", "/variation", "/gif"} {
		app.HandleStream(strings.TrimPrefix(path, "/"), func(c *application.StreamConn) {
			defer c.Close()
			payload, err := c.Receive()
			if err != nil {
				return
			}
			serveStream(c.Context(), h, path, payload, c.Send)
		})
	}
}

type streamResponse struct {
	headers http.Header
	send    func([]byte) error
	writer  *bufio.Writer
	started bool
	err     error
}

func (s *streamResponse) Header() http.Header { return s.headers }
func (s *streamResponse) WriteHeader(code int) {
	if s.started {
		return
	}
	s.started = true
	meta, _ := json.Marshal(map[string]any{"status": code, "duration": s.headers.Get("X-Duration-Ms")})
	s.err = s.send(meta)
}
func (s *streamResponse) Write(b []byte) (int, error) {
	s.WriteHeader(http.StatusOK)
	if s.err != nil {
		return 0, s.err
	}
	return s.writer.Write(b)
}
func (s *streamResponse) Flush() { _ = s.FlushError() }
func (s *streamResponse) FlushError() error {
	if s.err == nil {
		s.err = s.writer.Flush()
	}
	return s.err
}

type frameWriter func([]byte) error

func (send frameWriter) Write(b []byte) (int, error) {
	n := 0
	for len(b) > 0 {
		size := min(len(b), 64<<10)
		// StreamConn.Send retains its slice while bufio reuses the buffer.
		if err := send(bytes.Clone(b[:size])); err != nil {
			return n, err
		}
		b = b[size:]
		n += size
	}
	return n, nil
}

func serveStream(ctx context.Context, h http.Handler, path string, payload []byte, send func([]byte) error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, path, bytes.NewReader(payload))
	if err != nil {
		return
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Accept", "application/x-ndjson")
	out := &streamResponse{headers: make(http.Header), send: send, writer: bufio.NewWriterSize(frameWriter(send), 64<<10)}
	defer func() {
		if v := recover(); v != nil && v != http.ErrAbortHandler {
			panic(v)
		}
	}()
	h.ServeHTTP(out, r)
	if out.started && out.FlushError() == nil {
		_ = send(nil)
	}
}
