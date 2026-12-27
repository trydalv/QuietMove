package analysis

import (
	"context"
	"fmt"

	"github.com/notnil/chess"
)

// Engine supplies chess searches. Grading, progress and cache policy belong
// to Analyzer. Fingerprint must identify both the engine build and its model.
type Engine interface {
	Fingerprint() string
	Probe(context.Context, Settings) (string, error)
	OpenReview(ctx context.Context, cfg Settings, compare bool) (ReviewSession, error)
	Continuations(context.Context, Settings, *chess.Game) ([]Continuation, error)
}

// ReviewSession runs one pass, bound to the context used to open it.
// Evaluate receives the read-only game history including the current board.
// Return scores from White's perspective and moves in UCI notation.
type ReviewSession interface {
	Name() string
	Evaluate(history []Position) (Line, *Comparison, error)
	Close()
}

// NewWithEngine accepts an already configured engine. An empty cache
// directory disables disk access, e.g. when a mobile host owns storage.
func NewWithEngine(engine Engine, dir string, cfg Settings) (*Analyzer, error) {
	if engine == nil || engine.Fingerprint() == "" {
		return nil, fmt.Errorf("missing engine identity")
	}
	return &Analyzer{engine: engine, dir: dir, digest: engine.Fingerprint(), cfg: cfg}, nil
}

func (a *Analyzer) Probe(ctx context.Context) (string, error) {
	return a.engine.Probe(ctx, a.cfg)
}

func (a *Analyzer) Continuations(ctx context.Context, g *chess.Game) ([]Continuation, error) {
	return a.engine.Continuations(ctx, a.cfg.exploring(), g)
}

// The shared reviewer relies on complete White-relative scores from every
// engine. Never let an incomplete search become a cached review.
func validateResult(pos Position, top Line, pair *Comparison) error {
	start, err := chess.FEN(pos.FEN)
	if err != nil {
		return err
	}
	moves := chess.NewGame(start).ValidMoves()
	valid := func(line Line) bool {
		if line.Depth <= 0 || (line.Unit != "mate" && line.Unit != "cp") {
			return false
		}
		w, d, l := line.WDL[0], line.WDL[1], line.WDL[2]
		if w < 0 || d < 0 || l < 0 || w > 1000 || d > 1000 || l > 1000 || w+d+l != 1000 {
			return false
		}
		for _, m := range moves {
			if m.String() == line.Move {
				return true
			}
		}
		return false
	}
	if !valid(top) {
		return fmt.Errorf("invalid score or illegal recommendation %q", top.Move)
	}
	if pair != nil && (pair.First != top || pair.Second.Move == top.Move || pair.Second.Depth != top.Depth || !valid(pair.Second)) {
		return fmt.Errorf("invalid candidate pair")
	}
	return nil
}
