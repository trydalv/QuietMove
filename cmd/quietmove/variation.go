package main

import (
	"chessgif"
	"chessgif/analysis"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/notnil/chess"
)

type branchPosition struct {
	analysis.Position
	Legal []string `json:"legal"`
}

// Send the board first so users can keep moving while Stockfish searches.
func serveVariation(w http.ResponseWriter, r *http.Request, engine *analysis.Analyzer, busy chan struct{}, pgn string, ply int, moves []string, legalOnly bool) {
	g, err := chessgif.Variation(pgn, ply, moves)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	state := branchPosition{Position: analysis.Position{FEN: g.Position().String(), Label: "Start"}, Legal: []string{}}
	state.EP = chessgif.LegalEP(g.Position())
	if all := g.Moves(); len(all) > 0 {
		before := g.Positions()[len(all)-1]
		last := all[len(all)-1]
		dots := ". "
		if before.Turn() == chess.Black {
			dots = "... "
		}
		state.Label = strings.Fields(before.String())[5] + dots + chess.AlgebraicNotation{}.Encode(before, last)
		state.Move = last.String()
	}
	switch g.Method() {
	case chess.Checkmate:
		state.Terminal = "checkmate"
	case chess.Stalemate:
		state.Terminal = "stalemate"
	default:
		if g.Outcome() == chess.Draw {
			state.Terminal = "draw"
		} else {
			for _, m := range g.ValidMoves() {
				state.Legal = append(state.Legal, m.String())
			}
		}
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	enc := json.NewEncoder(w)
	if enc.Encode(state) != nil || legalOnly || state.Terminal != "" || http.NewResponseController(w).Flush() != nil {
		return
	}
	if engine == nil {
		enc.Encode(map[string]string{"error": "The engine is unavailable."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	select {
	case busy <- struct{}{}:
		defer func() { <-busy }()
	case <-ctx.Done():
		enc.Encode(map[string]string{"error": "The engine is busy. Try again."})
		return
	}
	lines, err := engine.Continuations(ctx, g)
	if err != nil {
		if r.Context().Err() == nil {
			enc.Encode(map[string]string{"error": "Unable to evaluate this position."})
		}
		return
	}
	enc.Encode(map[string]any{"lines": lines, "advantage": analysis.Evaluation{Score: lines[0].Score}.Advantage(), "tactic": analysis.ContinuationTactic(g, lines[0].Move)})
}
