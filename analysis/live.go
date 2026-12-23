package analysis

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"
	"sync"

	"github.com/notnil/chess"
)

// LiveCache is shared by tournament viewers on the same local engine.
type LiveCache struct {
	mu      sync.Mutex
	entries map[[32]byte]Evaluation
	order   [][32]byte
	oldest  int
}

func (c *LiveCache) store(key [32]byte, e Evaluation) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = make(map[[32]byte]Evaluation)
	}
	if _, ok := c.entries[key]; !ok {
		if len(c.order) == 8192 {
			delete(c.entries, c.order[c.oldest])
			c.order[c.oldest] = key
			c.oldest = (c.oldest + 1) % len(c.order)
		} else {
			c.order = append(c.order, key)
		}
	}
	c.entries[key] = e
}

type LiveUpdate struct {
	Index int `json:"index"`
	Score
	Advantage float64 `json:"advantage"`
	Best      string  `json:"bestMove,omitempty"`
	SAN       string  `json:"san,omitempty"`
	Terminal  string  `json:"terminal,omitempty"`
	NextGrade string  `json:"nextGrade,omitempty"`
	Cached    bool    `json:"cached"`
}

// Live searches newest first, so the previous evaluation needed to grade a
// new move is normally already cached. Preserve full history for repetitions.
func (a *Analyzer) Live(ctx context.Context, ps []Position, ms int, cache *LiveCache, emit func(LiveUpdate) error) error {
	if len(ps) == 0 || ms < 50 || ms > 1000 {
		return fmt.Errorf("invalid live search")
	}
	var history strings.Builder
	history.WriteString("position fen " + ps[0].FEN)
	ends := make([]int, len(ps))
	for i, p := range ps {
		if i == 1 {
			history.WriteString(" moves")
		}
		if i > 0 {
			history.WriteString(" " + p.Move)
		}
		ends[i] = history.Len()
	}
	var engine uciSession
	var next Evaluation
	for i := len(ps) - 1; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			return err
		}
		cmd := history.String()[:ends[i]]
		key := sha256.Sum256([]byte(fmt.Sprintf("%s/%d/%s", a.digest, ms, cmd)))
		cache.mu.Lock()
		e, hit := cache.entries[key]
		cache.mu.Unlock()
		if !hit {
			var err error
			if engine.close == nil {
				cfg := a.cfg
				cfg.Threads = 1
				engine, err = startEngine(ctx, a.path, cfg, 1)
				if err != nil {
					return err
				}
				defer engine.close()
			}
			e, err = searchPosition(engine, ms, cmd, ps[i], false)
			if err != nil {
				return err
			}
			cache.store(key, e)
		}
		e.Position = ps[i]
		update := LiveUpdate{Index: i, Score: e.Score, Advantage: e.Advantage(), Best: e.Best, Terminal: e.Terminal, Cached: hit}
		if e.Best != "" {
			fen, err := chess.FEN(e.FEN)
			if err != nil {
				return err
			}
			pos := chess.NewGame(fen).Position()
			legal := pos.ValidMoves()
			for _, m := range legal {
				if m.String() == e.Best {
					update.SAN = chess.AlgebraicNotation{}.Encode(pos, m)
					break
				}
			}
			if i+1 < len(ps) {
				update.NextGrade = classify(e, next, len(legal) == 1).Label
			}
		}
		if err := emit(update); err != nil {
			return err
		}
		next = e
	}
	return nil
}
