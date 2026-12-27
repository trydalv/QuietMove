package analysis

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/notnil/chess"
)

// Continuation contains the first move in UCI notation and the line in SAN.
type Continuation struct {
	Score
	Move string   `json:"move"`
	SAN  []string `json:"san"`
}

// exploring limits a search by time, since someone is waiting for it and the
// result is not saved. It does not need to repeat, so it may use two threads.
func (s Settings) exploring() Settings {
	if s.Nodes > 0 {
		s.Nodes, s.Threads, s.HashMB = 0, 2, 64
	}
	return s
}

// Deeper uses a separate search budget without changing saved review settings.
func (a Analyzer) Deeper() *Analyzer { a.cfg.Millis = 1000; return &a }

// Continuations searches just the displayed position, separate from the
// recorded game's grades and disk cache.
func (a *uciEngine) Continuations(ctx context.Context, cfg Settings, g *chess.Game) ([]Continuation, error) {
	if g.Outcome() != chess.NoOutcome {
		return nil, nil
	}
	n := min(3, len(g.ValidMoves()))
	var command strings.Builder
	command.WriteString("position fen " + g.Positions()[0].String())
	for i, m := range g.Moves() {
		if i == 0 {
			command.WriteString(" moves")
		}
		command.WriteString(" " + m.String())
	}
	pos := g.Position()
	var latest, iteration []Continuation
	err := a.variationSearch(ctx, cfg, command.String(), func(f []string) {
		if len(f) < 2 || f[0] != "info" {
			return
		}
		rank, pv := slices.Index(f, "multipv"), slices.Index(f, "pv")
		if rank < 0 || rank+1 >= len(f) || pv < 0 || pv+1 >= len(f) {
			return
		}
		k, err := strconv.Atoi(f[rank+1])
		s, ok := score(f, pos.Turn() == chess.Black)
		if err != nil || !ok || k < 1 || k > n {
			return
		}
		if k == 1 {
			iteration = nil
		}
		if k != len(iteration)+1 || k > 1 && iteration[0].Depth != s.Depth {
			return
		}
		iteration = append(iteration, Continuation{Score: s, Move: f[pv+1], SAN: f[pv+1 : min(pv+7, len(f))]})
		// Only publish complete iterations, even if time runs out mid-search.
		if k == n {
			latest = iteration
		}
	})
	if err != nil {
		return nil, err
	}
	if len(latest) == 0 {
		return nil, fmt.Errorf("engine did not return a complete line")
	}
	for i, line := range latest {
		p := pos
		for j, uci := range line.SAN {
			var move *chess.Move
			for _, m := range p.ValidMoves() {
				if m.String() == uci {
					move = m
					break
				}
			}
			if move == nil {
				return nil, fmt.Errorf("invalid move in engine line")
			}
			latest[i].SAN[j] = chess.AlgebraicNotation{}.Encode(p, move)
			p = p.Update(move)
		}
	}
	return latest, nil
}
