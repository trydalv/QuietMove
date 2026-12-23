package analysis

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

func Balanced() Settings { return Settings{Threads: 2, HashMB: 64, Millis: 200} }

type Analyzer struct {
	worker            *variationWorker
	path, dir, digest string
	cfg               Settings
	cacheOnly         bool
	progress          func(Progress)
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
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	h := sha256.New()
	if _, err = io.Copy(h, file); err != nil {
		return nil, err
	}
	return &Analyzer{worker: &variationWorker{}, path: path, dir: dir, digest: fmt.Sprintf("%x", h.Sum(nil)), cfg: cfg}, nil
}

// The cache key deliberately excludes visual options and PGN annotations.
func (a *Analyzer) Run(ctx context.Context, positions []Position) (Report, bool, error) {
	return a.cached(ctx, positions, nil)
}

func (a *Analyzer) cached(ctx context.Context, positions []Position, compare []bool) (Report, bool, error) {
	var r Report
	if len(positions) == 0 {
		return r, false, fmt.Errorf("missing positions")
	}
	// The directory version covers both single-PV and comparison reports.
	key, _ := json.Marshal([]any{"v2", a.digest, a.cfg, positions})
	dir := filepath.Join(a.dir, fmt.Sprintf("%x", sha256.Sum256(key)))
	path := filepath.Join(dir, "analysis.json")
	cfg := a.cfg
	if compare != nil {
		cfg.Millis *= 3
		mask, _ := json.Marshal(compare)
		path = filepath.Join(dir, fmt.Sprintf("comparisons-v1-%x.json", sha256.Sum256(mask)))
	}
	if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &r) == nil && len(r.Positions) == len(positions) && r.Settings == cfg {
		return r, true, nil
	}
	if a.cacheOnly {
		return Report{}, false, errCacheMiss
	}
	r, err := evaluate(ctx, a.path, cfg, positions, compare, a.progress)
	if err != nil {
		return Report{}, false, err
	}
	if err = writeReport(dir, path, r); err != nil {
		log.Printf("Review ready but cache write failed: %v", err)
	} else if _, err = TrimCache(a.dir, MaxCacheBytes); err != nil {
		log.Printf("Cache cleanup failed: %v", err)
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
