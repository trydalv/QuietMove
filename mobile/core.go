// Package mobile is the small surface the iPhone app calls. It has no cgo or
// platform code, so the same calls run in desktop tests.
package mobile

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/color"
	"image/png"
	"sync"
	"time"

	"chessgif/analysis"
	"chessgif/replay"
)

// Imported games are untrusted. These limits hold any real game.
const (
	maxPGN   = 1 << 20
	maxPlies = 1000
	maxRest  = 5 * time.Second
)

type Game struct {
	Info      replay.GameInfo     `json:"info"`
	Positions []analysis.Position `json:"positions"`
}

func OpenGame(pgn string) (Game, error) {
	if len(pgn) > maxPGN {
		return Game{}, fmt.Errorf("this PGN is larger than 1 MB")
	}
	positions, info, err := replay.GamePositions(pgn)
	if err != nil {
		return Game{}, err
	}
	if len(positions) > maxPlies+1 {
		return Game{}, fmt.Errorf("this game is longer than %d half-moves", maxPlies)
	}
	return Game{info, positions}, nil
}

// Pieces returns the desktop artwork as PNG, keyed by FEN letter.
func Pieces() (map[string][]byte, error) {
	_, art := replay.ReplayArtwork()
	out := make(map[string][]byte, len(art))
	for key, img := range art {
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
		out[key] = buf.Bytes()
	}
	return out, nil
}

// Badge is the desktop artwork for one grade. Colors are red, green, blue.
type Badge struct {
	Label string `json:"label"`
	Fill  [3]int `json:"fill"`
	Text  [3]int `json:"text"`
	Icon  []byte `json:"icon"`
}

func Badges() ([]Badge, error) {
	styles, err := replay.BadgeStylesAt(4)
	if err != nil {
		return nil, err
	}
	var out []Badge
	for _, s := range styles {
		var buf bytes.Buffer
		if err := png.Encode(&buf, s.Icon); err != nil {
			return nil, err
		}
		out = append(out, Badge{s.Label, rgb(s.Fill), rgb(s.Text), buf.Bytes()})
	}
	return out, nil
}

func rgb(c color.RGBA) [3]int { return [3]int{int(c.R), int(c.G), int(c.B)} }

type Request struct {
	PGN      string            `json:"pgn"`
	Settings analysis.Settings `json:"settings"`
	// CacheDir holds finished and interrupted reviews. Empty disables both.
	CacheDir string `json:"cacheDir"`
}

type Review struct {
	Report  analysis.Report  `json:"report"`
	Summary analysis.Summary `json:"summary"`
	// Alternatives lets the app replay each costly move and the better one.
	Alternatives []analysis.Alternative `json:"alternatives"`
	Cached       bool                   `json:"cached"`
	Cancelled    bool                   `json:"cancelled"`
	// CancelMS runs from the request to the engine being fully stopped.
	CancelMS int64 `json:"cancelMS"`
	WallMS   int64 `json:"wallMS"`
}

// Core runs one review at a time.
type Core struct {
	engine    analysis.Engine
	mu        sync.Mutex
	stop      context.CancelFunc
	stoppedAt time.Time
	progress  analysis.Progress
	rest      time.Duration
}

func New(engine analysis.Engine) *Core { return &Core{engine: engine} }

func (c *Core) Progress() analysis.Progress {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.progress
}

// Cancel does nothing when no review is running.
func (c *Core) Cancel() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stop != nil && c.stoppedAt.IsZero() {
		c.stoppedAt = time.Now()
		c.stop()
	}
}

// SetRest pauses after each searched position so a hot phone can cool down.
// Every search keeps its full budget, so grades and cached reviews still
// apply. It takes effect at the next position of a running review.
func (c *Core) SetRest(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rest = min(max(d, 0), maxRest)
}

func (c *Core) Review(req Request) (Review, error) {
	s := req.Settings
	if s.Threads < 1 || s.Threads > 4 || s.HashMB < 1 || s.HashMB > 128 || s.Millis < 1 || s.Millis > 10000 || s.Nodes < 0 || s.Nodes > 10_000_000 {
		return Review{}, fmt.Errorf("invalid search settings")
	}
	game, err := OpenGame(req.PGN)
	if err != nil {
		return Review{}, err
	}
	a, err := analysis.NewWithEngine(c.engine, req.CacheDir, s)
	if err != nil {
		return Review{}, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c.mu.Lock()
	if c.stop != nil {
		c.mu.Unlock()
		return Review{}, fmt.Errorf("another review is running")
	}
	c.stop, c.stoppedAt, c.progress = cancel, time.Time{}, analysis.Progress{}
	c.mu.Unlock()

	start := time.Now()
	report, hit, err := a.WithProgress(func(p analysis.Progress) {
		c.mu.Lock()
		c.progress = p
		rest := c.rest
		c.mu.Unlock()
		// The finished position is already saved. Nothing follows the last one.
		if rest == 0 || p.Done == 0 || p.Done == p.Total {
			return
		}
		select {
		case <-ctx.Done():
		case <-time.After(rest):
		}
	}).Analyze(ctx, game.Positions)
	out := Review{WallMS: time.Since(start).Milliseconds()}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.stop = nil
	if errors.Is(err, context.Canceled) {
		out.Cancelled, out.CancelMS = true, time.Since(c.stoppedAt).Milliseconds()
		return out, nil
	}
	if err != nil {
		return Review{}, err
	}
	out.Report, out.Summary, out.Alternatives, out.Cached = report, report.Summary(), report.Alternatives(), hit
	return out, nil
}
