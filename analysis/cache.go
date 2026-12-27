package analysis

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

func DefaultEnginePath() string {
	if runtime.GOOS == "windows" {
		return "engines/stockfish-18.exe"
	}
	return "engines/stockfish-18"
}

// Balanced repeats exactly: one thread and a fixed number of nodes give the
// same review on every computer. Millis only applies to exploring a position.
func Balanced() Settings { return Settings{Threads: 1, HashMB: 16, Millis: 200, Nodes: 25000} }

type Analyzer struct {
	engine      Engine
	dir, digest string
	cfg         Settings
	cacheOnly   bool
	progress    func(Progress)
}

// WithProgress scopes notifications to this copy of the analyzer. Cached
// passes have no engine work to report.
func (a Analyzer) WithProgress(fn func(Progress)) *Analyzer {
	a.progress = fn
	return &a
}

var errCacheMiss = errors.New("analysis not cached")

// Lookup returns a complete cached review without launching Stockfish.
func (a Analyzer) Lookup(ctx context.Context, positions []Position) (Report, bool, error) {
	a.cacheOnly = true
	report, hit, err := a.Analyze(ctx, positions)
	if errors.Is(err, errCacheMiss) {
		return Report{}, false, nil
	}
	return report, hit, err
}

func New(path, dir string, cfg Settings) (*Analyzer, error) {
	engine, err := NewUCI(path)
	if err != nil {
		return nil, err
	}
	return NewWithEngine(engine, dir, cfg)
}

// The cache key deliberately excludes visual options and PGN annotations.
func (a *Analyzer) Run(ctx context.Context, positions []Position) (Report, bool, error) {
	return a.cached(ctx, positions, pass{targets: positions})
}

// pass is one round of searches over a game. The first covers all positions.
// Later ones have a name and look at a few positions with another budget.
type pass struct {
	name    string
	key     string // Tells passes with the same name apart.
	scale   int    // Multiplies the budget. Zero leaves it unchanged.
	pair    bool   // Compare the two best moves.
	targets []Position
	pick    []bool // Targets to search, or nil for all of them.
	// history returns the moves up to target i. By default the targets are
	// consecutive positions of one game.
	history func(i int) []Position
}

func (p pass) skips(i int) bool { return p.pick != nil && !p.pick[i] }

func (a *Analyzer) cached(ctx context.Context, positions []Position, p pass) (Report, bool, error) {
	var r Report
	if len(positions) == 0 {
		return r, false, fmt.Errorf("missing positions")
	}
	cfg := a.cfg
	if p.scale > 0 {
		cfg.Millis *= p.scale
		cfg.Nodes *= p.scale
	}
	var dir, path string
	resume := &checkpoint{}
	if a.dir != "" {
		// The directory version covers every pass.
		key, _ := json.Marshal([]any{"v2", a.digest, a.cfg, positions})
		dir = filepath.Join(a.dir, fmt.Sprintf("%x", sha256.Sum256(key)))
		path = filepath.Join(dir, "analysis.json")
		if p.name != "" {
			path = filepath.Join(dir, fmt.Sprintf("%s-v1-%x.json", p.name, sha256.Sum256([]byte(p.key))))
		}
		if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &r) == nil && len(r.Positions) == len(p.targets) && r.Settings == cfg {
			r.EngineFingerprint = a.digest
			return r, true, nil
		}
		resume = newCheckpoint(dir, path, a.digest)
	}
	if a.cacheOnly {
		return Report{}, false, errCacheMiss
	}
	r, err := evaluate(ctx, a.engine, cfg, p, a.progress, resume)
	if err != nil {
		return Report{}, false, err
	}
	r.EngineFingerprint = a.digest
	if a.dir == "" {
		return r, false, nil
	}
	if err = writeReport(dir, path, r); err != nil {
		log.Printf("Review ready but cache write failed: %v", err)
	} else {
		resume.remove()
		if _, err = TrimCache(a.dir, MaxCacheBytes); err != nil {
			log.Printf("Cache cleanup failed: %v", err)
		}
	}
	return r, false, nil
}

func writeReport(dir, path string, r Report) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "report-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
