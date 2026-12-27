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
)

// Only provider-owned URLs are constructed here. Never follow user-supplied URLs.
type publicSource struct {
	client *http.Client
	slot   chan struct{}
	retry  map[string]time.Time
	cache  map[string]cachedResponse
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
	req.Header.Set("User-Agent", "QuietMove/1.0 (local chess viewer)")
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

func complete(result string) bool { return result == "1-0" || result == "0-1" || result == "1/2-1/2" }

var variant = regexp.MustCompile(`(?mi)^\[Variant "([^"]+)"\]`)

func standard(p string) bool {
	m := variant.FindStringSubmatch(p)
	return m == nil || strings.EqualFold(m[1], "standard")
}

func (s *publicSource) serve(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Provider, Player, Month string
		Until                   int64
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 160<<10)).Decode(&input) != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	out, err := s.profile(r.Context(), input.Provider, input.Player, input.Month, input.Until)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}
