package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type mockProvider func(*http.Request) (*http.Response, error)

func (f mockProvider) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}
}
func TestRecordedClocks(t *testing.T) {
	game, err := liveGame("1. e4 { [%clk 0:02:59] } 1... c5 { [%clk 0:02:56] } 2. Nf3 { [%clk 0:02:51.5] } *")
	if err != nil || strings.Join(game.Clocks, ",") != "02:59,02:56,02:51" || game.PGN != "" {
		t.Fatal(game.Clocks, err)
	}
	game, err = liveGame("1. e4 (1. d4 { [%clk 0:02:59] }) c5 { [%clk 0:02:50] } *")
	if err != nil || strings.Join(game.Clocks,",")!=",02:50" {
		t.Fatal("misaligned clock", game.Clocks, err)
	}
}

func TestPublicViewer(t *testing.T) {
	s := newSource()
	count := 0
	s.client.Transport = mockProvider(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/game/export/abcd1234":
			count++
			return response(200, []string{"1. e4 *", "1. e4 c5 *", "1. e4 c5 2. Nf3 1-0"}[count-1]), nil
		}
		t.Fatalf("Unexpected request %v", r.URL)
		return nil, nil
	})
	run := func(path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.serve(w, httptest.NewRequest("POST", path, strings.NewReader(body)))
		return w
	}
	if w := run("/live", `{"id":"bad"}`); w.Code != 400 {
		t.Fatal(w.Code)
	}
	for i := 1; i <= 3; i++ {
		w := run("/live", `{"id":"abcd1234"}`)
		var game broadcast
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &game) != nil || len(game.Positions) != i+1 || (game.PGN != "") != (i == 3) {
			t.Fatal(i, w.Body)
		}
	}
	if _, err := liveGame("[Variant \"Atomic\"]\n1. e4 *"); err == nil {
		t.Fatal("accepted variant")
	}
}

func TestImportGames(t *testing.T) {
	for _, provider := range []string{"chess", "lichess"} {
		t.Run(provider, func(t *testing.T) {
			s := newSource()
			calls := 0
			s.client.Transport = mockProvider(func(r *http.Request) (*http.Response, error) {
				calls++
				switch r.URL.Path {
				case "/pub/player/alice", "/api/user/alice":
					return response(200, `{"username":"Alice","title":"WGM"}`), nil
				case "/api/games/user/alice":
					if r.URL.Query().Get("ongoing") != "false" || r.Header.Get("Accept") != "application/x-ndjson" {
						t.Fatal(r)
					}
					return response(200, `{"pgn":"[Result \"*\"]\n1. e4 *"}
{"pgn":"[Result \"1-0\"]\n1. e4 1-0"}
{"pgn":"[Result \"0-1\"]\n[Variant \"Atomic\"]\n1. e4 0-1"}`), nil
				case "/pub/player/alice/games/archives":
					return response(200, `{"archives":["https://api.chess.com/pub/player/alice/games/2025/11","https://api.chess.com/pub/player/alice/games/2025/12"]}`), nil
				case "/pub/player/alice/games/2025/12":
					return response(200, `{"games":[{"pgn":"[Result \"1-0\"]\n1. e4 1-0","rules":"chess"},{"pgn":"[Result \"1-0\"]\n1. e4 1-0","rules":"bughouse"}]}`), nil
				}
				t.Fatal(r.URL)
				return nil, nil
			})
			for i := 0; i < 2; i++ {
				p, err := s.profile(context.Background(), provider, "Alice", "", 0)
				if err != nil || p.Username != "Alice" || len(p.Games) != 1 || !strings.Contains(p.Games[0], "1-0") {
					t.Fatal(p, err)
				}
			}
			if calls != map[string]int{"chess": 3, "lichess": 2}[provider] {
				t.Fatal("profile cache", calls)
			}
			if _, err := s.profile(context.Background(), provider, "Alice", "2025/13", 0); err == nil {
				t.Fatal("invalid month accepted")
			}
		})
	}
}
func TestOlderLichessGames(t *testing.T) {
	s := newSource()
	s.client.Transport = mockProvider(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/api/user/alice" {
			return response(200, `{"username":"Alice"}`), nil
		}
		switch r.URL.Query().Get("until") {
		case "":
			return response(200, strings.Repeat(`{"createdAt":1750000000000,"pgn":"[Result \"1-0\"]\n1. e4 1-0"}`+"\n", 20)), nil
		case "1749999999999":
			return response(200, ""), nil
		default:
			t.Fatal("Wrong cursor", r.URL)
		}
		return nil, nil
	})
	first, err := s.profile(context.Background(), "lichess", "Alice", "", 0)
	if err != nil || first.NextBefore != 1749999999999 || len(first.Games) != 20 {
		t.Fatal(first, err)
	}
	last, err := s.profile(context.Background(), "lichess", "Alice", "", first.NextBefore)
	if err != nil || last.NextBefore != 0 || len(last.Games) != 0 {
		t.Fatal(last, err)
	}
}

func TestProviderCooldown(t *testing.T) {
	s := newSource()
	calls := 0
	s.client.Transport = mockProvider(func(r *http.Request) (*http.Response, error) { calls++; return response(429, ""), nil })
	for _, host := range []string{"lichess.org", "lichess.org", "api.chess.com"} {
		if _, err := s.get(context.Background(), "https://"+host, "application/json"); err == nil {
			t.Fatal("missing rate limit")
		}
	}
	if calls != 2 {
		t.Fatal(calls)
	}
}

func TestCanceledProviderRequestReleasesQueue(t *testing.T) {
	s := newSource()
	started := make(chan struct{})
	s.client.Transport = mockProvider(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/wait" {
			close(started)
			<-r.Context().Done()
			return nil, r.Context().Err()
		}
		return response(200, "ok"), nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, err := s.get(ctx, "https://lichess.org/wait", "application/json"); done <- err }()
	<-started
	canceled, stop := context.WithCancel(context.Background())
	stop()
	if _, err := s.get(canceled, "https://lichess.org/queued", "application/json"); err != context.Canceled {
		t.Fatal(err)
	}
	cancel()
	if err := <-done; err == nil {
		t.Fatal("interrupted fetch reported success")
	}
	if len(s.slot) != 0 {
		t.Fatal("request slot still held")
	}
	if raw, err := s.get(context.Background(), "https://lichess.org/next", "application/json"); err != nil || string(raw) != "ok" {
		t.Fatal(string(raw), err)
	}
}

func TestPublicRoutes(t *testing.T) {
	h := handler(nil)
	for _, path := range []string{"/profile", "/live", "/tournaments", "/round", "/spectate"} {
		for _, tc := range []struct {
			method, origin string
			code           int
		}{
			{"GET", "", 403}, {"POST", "https://example.com", 403}, {"POST", "", 400},
		} {
			req := httptest.NewRequest(tc.method, path, strings.NewReader("{"))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", tc.origin)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tc.code {
				t.Fatalf("%s %s status %d", tc.method, path, w.Code)
			}
		}
	}
}
func TestBookContinuations(t *testing.T) {
	var index map[string]map[string]struct {
		Move, SAN string
		Count     int
	}
	if err := json.Unmarshal(branches, &index); err != nil {
		t.Fatal(err)
	}
	start := index["rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq"]
	if start["e2e4"].SAN != "e4" || start["d2d4"].Count < 1 {
		t.Fatal(start)
	}
	var names [][]string
	if err := json.Unmarshal(openings, &names); err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, b := range start {
		total += b.Count
	}
	if total != len(names) {
		t.Fatal(total, len(names))
	}
	hasCheck, hasMate := false, false
	for _, moves := range index {
		for _, m := range moves {
			hasCheck = hasCheck || strings.HasSuffix(m.SAN, "+")
			hasMate = hasMate || strings.HasSuffix(m.SAN, "#")
		}
	}
	if !hasCheck || !hasMate {
		t.Error("opening SAN lost check or mate flags")
	}
}
