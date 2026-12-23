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

// Continuations searches just the displayed position, separate from the
// recorded game's grades and disk cache.
func (a *Analyzer) Continuations(ctx context.Context, g *chess.Game) ([]Continuation, error) {
	if g.Outcome() != chess.NoOutcome {
		return nil, nil
	}
	n := min(3, len(g.ValidMoves()))
	u, err := startEngine(ctx, a.path, a.cfg, n)
	if err != nil {
		return nil, err
	}
	defer u.close()
	var command strings.Builder
	command.WriteString("position fen " + g.Positions()[0].String())
	for i, m := range g.Moves() {
		if i == 0 {
			command.WriteString(" moves")
		}
		command.WriteString(" " + m.String())
	}
	fmt.Fprintf(&command, "\ngo movetime %d", a.cfg.Millis*2)
	pos := g.Position()
	var latest, iteration []Continuation
	err = u.exchange(command.String(), "bestmove", func(f []string) {
		if len(f) < 2 || f[0] != "info" || slices.Contains(f, "lowerbound") || slices.Contains(f, "upperbound") {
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
		return nil, fmt.Errorf("Stockfish did not return a complete line")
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
