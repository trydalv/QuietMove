package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"chessgif"
	"chessgif/analysis"
)

// Only the public round reader registers games. Manual game links and
// editor submissions cannot populate this registry.
type broadcastRegistry struct {
	mu      sync.Mutex
	entries map[string]string
	order   []string
	bytes   int
}

func (b *broadcastRegistry) add(pgn string) string {
	key := fmt.Sprintf("%x", sha256.Sum256([]byte(pgn)))
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.entries == nil {
		b.entries = make(map[string]string)
	}
	if _, ok := b.entries[key]; ok {
		return key
	}
	b.entries[key] = pgn
	b.order = append(b.order, key)
	b.bytes += len(pgn)
	for b.bytes > 16<<20 || len(b.order) > 8192 {
		oldest := b.order[0]
		b.order = b.order[1:]
		b.bytes -= len(b.entries[oldest])
		delete(b.entries, oldest)
	}
	return key
}
func (s *publicSource) analyzeBroadcast(w http.ResponseWriter, r *http.Request, engine *analysis.Analyzer, busy chan struct{}) {
	var req struct {
		ID     string
		Millis int
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req) != nil || (req.Millis != 80 && req.Millis != 200 && req.Millis != 600) {
		http.Error(w, "Invalid live analysis settings.", 400)
		return
	}
	s.games.mu.Lock()
	pgn, ok := s.games.entries[req.ID]
	s.games.mu.Unlock()
	if !ok {
		http.Error(w, "Reopen the tournament to refresh this game.", 404)
		return
	}
	if engine == nil {
		http.Error(w, "Stockfish is unavailable.", 503)
		return
	}
	positions, err := chessgif.Positions(pgn)
	if err != nil {
		http.Error(w, "Could not read the tournament moves.", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(len(positions)+20)*time.Second)
	defer cancel()
	select {
	case busy <- struct{}{}:
		defer func() { <-busy }()
	case <-ctx.Done():
		return
	case <-time.After(5 * time.Second):
		http.Error(w, "Stockfish is busy.", 429)
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	enc := json.NewEncoder(w)
	ctrl := http.NewResponseController(w)
	err = engine.Live(ctx, positions, req.Millis, &s.scores, func(update analysis.LiveUpdate) error {
		if err := enc.Encode(update); err != nil {
			return err
		}
		return ctrl.Flush()
	})
	if err != nil && r.Context().Err() == nil {
		enc.Encode(map[string]string{"error": "Live analysis interrupted."})
	}
}
