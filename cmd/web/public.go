package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"chessgif"
	"chessgif/analysis"
)

// Only provider-owned URLs are constructed here. Never follow user-supplied URLs.
type publicSource struct {
	client *http.Client
	slot   chan struct{}
	retry  map[string]time.Time
	cache  map[string]cachedResponse
	games  broadcastRegistry
	scores analysis.LiveCache
}

type cachedResponse struct {
	body  []byte
	until time.Time
}

func newSource() *publicSource {
	return &publicSource{
		client: &http.Client{Timeout: 18 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		slot:   make(chan struct{}, 1),
		retry:  make(map[string]time.Time),
		cache:  make(map[string]cachedResponse),
	}
}

func (s *publicSource) get(ctx context.Context, url, accept string) ([]byte, error) {
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if entry, ok := s.cache[url]; ok && time.Now().Before(entry.until) {
		return entry.body, nil
	}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ChessStudio/1.0 (local chess viewer)")
	if time.Now().Before(s.retry[req.URL.Host]) {
		return nil, errors.New("Provider rate limit. Wait one minute before trying again.")
	}
	req.Header.Set("Accept", accept)
	res, err := s.client.Do(req)
	if err != nil {
		return nil, errors.New("Could not reach the chess service. Check your connection and retry.")
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 200:
	case 404:
		return nil, errors.New("No public game or player found. Check the spelling or game ID.")
	case 429:
		s.retry[req.URL.Host] = time.Now().Add(time.Minute)
		return nil, errors.New("Provider rate limit. Wait one minute before trying again.")
	default:
		return nil, errors.New("Chess service returned " + res.Status)
	}
	const max = 16 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, max+1))
	if err != nil || len(body) > max {
		return nil, errors.New("Could not load this archive within the 16 MB limit.")
	}
	// The slot serializes cache access. Keep at most 24 MiB of recent profile data.
	if accept != "application/x-chess-pgn" {
		used := len(body)
		for k, v := range s.cache {
			if time.Now().After(v.until) {
				delete(s.cache, k)
			} else {
				used += len(v.body)
			}
		}
		if used > 24<<20 || len(s.cache) >= 32 {
			clear(s.cache)
		}
		s.cache[url] = cachedResponse{body, time.Now().Add(5 * time.Minute)}
	}
	return body, nil
}

var gameID = regexp.MustCompile(`^[A-Za-z0-9]{8}$`)

type broadcast struct {
	Game        chessgif.GameInfo
	Positions   []analysis.Position
	PGN         string
	Clocks      []string       `json:",omitempty"`
	Evaluations map[int]string `json:",omitempty"`
}

var clockTag = regexp.MustCompile(`\[%clk ([0-9]+:[0-5][0-9]:[0-5][0-9])(?:\.[0-9]+)?\]`)
var evalTag = regexp.MustCompile(`\[%eval\s+(#?[+-]?[0-9]+(?:\.[0-9]+)?)(?:,[0-9]+)?\]`)

func liveGame(raw string) (broadcast, error) {
	if !standard(raw) {
		return broadcast{}, errors.New("Only standard chess games are supported.")
	}
	evals := map[int]string{}
	ps, g, err := chessgif.CommentedPositions(raw, func(i int, comment string) {
		if m := evalTag.FindStringSubmatch(comment); m != nil {
			evals[i] = m[1]
		}
	})
	if err != nil {
		return broadcast{}, errors.New("No playable moves available yet. Check the game or try again shortly.")
	}
	b := broadcast{Game: g, Positions: ps, Evaluations: evals}
	// Lichess exports one clock after every move when available. Avoid
	// shifting clocks to the other player when annotations are incomplete.
	matches := clockTag.FindAllStringSubmatch(raw, -1)
	if len(matches) == len(ps)-1 {
		for _, m := range matches {
			b.Clocks = append(b.Clocks, strings.TrimPrefix(m[1], "0:"))
		}
	}
	if complete(g.Result) {
		b.PGN = raw
	}
	return b, nil
}

func complete(result string) bool { return result == "1-0" || result == "0-1" || result == "1/2-1/2" }

var variant = regexp.MustCompile(`(?mi)^\[Variant "([^"]+)"\]`)

func standard(p string) bool {
	m := variant.FindStringSubmatch(p)
	return m == nil || strings.EqualFold(m[1], "standard")
}

func (s *publicSource) serve(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID, Provider, Player, Month, PGN string
		Stream                           bool
		Until                            int64
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 160<<10)).Decode(&input) != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	var out any
	var err error
	if r.URL.Path == "/spectate" {
		out, err = liveGame(input.PGN)
	} else if r.URL.Path == "/round" {
		s.round(w, r, input.ID, input.Stream)
		return
	} else if r.URL.Path == "/tournaments" {
		var raw []byte
		raw, err = s.get(r.Context(), "https://lichess.org/api/broadcast/top", "application/json")
		if err == nil {
			out, err = tournaments(raw)
		}
	} else if r.URL.Path == "/live" {
		if !gameID.MatchString(input.ID) {
			http.Error(w, "Use an eight-character Lichess game ID.", 400)
			return
		}
		var raw []byte
		raw, err = s.get(r.Context(), "https://lichess.org/game/export/"+input.ID+"?clocks=true&evals=false&opening=false", "application/x-chess-pgn")
		if err == nil {
			out, err = liveGame(string(raw))
		}
	} else {
		out, err = s.profile(r.Context(), input.Provider, input.Player, input.Month, input.Until)
	}
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
