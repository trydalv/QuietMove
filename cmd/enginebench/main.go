// Command enginebench measures Quiet Move's actual two-pass desktop reviews.
// It uses only bundled fixtures and an isolated disposable analysis cache.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"chessgif"
	"chessgif/analysis"
	"chessgif/replay"
)

//go:embed testdata/*.pgn
var fixtures embed.FS

type game struct {
	id        string
	positions []analysis.Position
}

func corpus() ([]game, error) {
	paths, err := fixtures.ReadDir("testdata")
	if err != nil {
		return nil, err
	}
	ps, err := replay.Positions(chessgif.SamplePGN)
	if err != nil {
		return nil, err
	}
	games := []game{{"opera", ps}}
	for _, p := range paths {
		data, err := fixtures.ReadFile("testdata/" + p.Name())
		if err != nil {
			return nil, err
		}
		ps, err := replay.Positions(string(data))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p.Name(), err)
		}
		games = append(games, game{strings.TrimSuffix(p.Name(), ".pgn"), ps})
	}
	return games, nil
}

type measurement struct {
	Game        string
	Slot        int
	SHA256      string
	WallMS      int64
	Comparisons int
	Report      analysis.Report
}

func run(ctx context.Context, engine analysis.Engine, cache string, cfg analysis.Settings, g game, slot int) (measurement, error) {
	var m measurement
	a, err := analysis.NewWithEngine(engine, cache, cfg)
	if err != nil {
		return m, err
	}
	a = a.WithProgress(func(p analysis.Progress) {
		if p.Phase == "comparisons" {
			m.Comparisons = p.Total
		}
	})
	// Worst case is a comparison at every position, plus startup and scheduling.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second+time.Duration(6*len(g.positions)*cfg.Millis)*time.Millisecond)
	defer cancel()
	start := time.Now()
	report, hit, err := a.Analyze(ctx, g.positions)
	m.WallMS = time.Since(start).Milliseconds()
	if err != nil {
		return m, err
	}
	if hit {
		return m, fmt.Errorf("unexpected cached result")
	}
	m.Report = report
	m.Game = g.id
	m.Slot = slot
	return m, nil
}

func benchmark(ctx context.Context, paths [2]string, cfg analysis.Settings, out io.Writer, reverse bool, focus string) error {
	games, err := corpus()
	if err != nil {
		return err
	}
	if paths[0] == "" || paths[1] == "" {
		return fmt.Errorf("pass -reference and -candidate paths to trusted local UCI binaries")
	}
	if cfg.Millis < 1 || cfg.Millis > 5000 || cfg.HashMB < 1 || cfg.HashMB > 512 || cfg.Threads < 1 || cfg.Threads > 8 {
		return fmt.Errorf("invalid search settings")
	}
	root, err := os.MkdirTemp("", "quietmove-bench-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)
	var engines [2]analysis.Engine
	for i, path := range paths {
		engine, err := analysis.NewUCI(path)
		if err != nil {
			return err
		}
		engines[i] = engine
		probe, cancel := context.WithTimeout(ctx, 15*time.Second)
		name, err := engine.Probe(probe, cfg)
		cancel()
		if err != nil {
			return fmt.Errorf("probe %s: %w", path, err)
		}
		log.Printf("slot %d: %s %s", i, name, engine.Fingerprint())
	}
	log.Printf("%s/%s %s settings %+v", runtime.GOOS, runtime.GOARCH, runtime.Version(), cfg)
	enc := json.NewEncoder(out)
	if focus != "" {
		return recheck(ctx, engines, cfg, games, focus, enc)
	}
	for i, g := range games {
		for j := range paths {
			slot := (i + j) % 2
			if reverse {
				slot = 1 - slot
			}
			log.Printf("%s (%d plies) slot %d", g.id, len(g.positions)-1, slot)
			m, err := run(ctx, engines[slot], filepath.Join(root, fmt.Sprintf("%d-%d", i, slot)), cfg, g, slot)
			if err != nil {
				return fmt.Errorf("%s slot %d: %w", g.id, slot, err)
			}
			m.SHA256 = engines[slot].Fingerprint()
			if err := enc.Encode(m); err != nil {
				return err
			}
			log.Printf("%d ms, %d comparison searches", m.WallMS, m.Comparisons)
		}
	}
	return nil
}

// Recheck disputed positions with an empty hash, full move history and two
// candidate lines. Keep these observations separate from the timed cohort.
func recheck(ctx context.Context, engines [2]analysis.Engine, cfg analysis.Settings, games []game, focus string, enc *json.Encoder) error {
	for _, target := range strings.Split(focus, ",") {
		id, num, _ := strings.Cut(target, ":")
		ply, err := strconv.Atoi(num)
		var history []analysis.Position
		for _, g := range games {
			if g.id == id && err == nil && ply >= 0 && ply < len(g.positions) && g.positions[ply].Terminal == "" {
				history = g.positions[:ply+1]
			}
		}
		if history == nil {
			return fmt.Errorf("invalid game:ply %q", target)
		}
		for _, engine := range engines {
			if err := inspect(ctx, engine, cfg, history, target, enc); err != nil {
				return err
			}
		}
	}
	return nil
}

func inspect(ctx context.Context, engine analysis.Engine, cfg analysis.Settings, history []analysis.Position, target string, enc *json.Encoder) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	s, err := engine.OpenReview(ctx, cfg, true)
	if err != nil {
		return err
	}
	defer s.Close()
	line, pair, err := s.Evaluate(history)
	if err != nil {
		return err
	}
	return enc.Encode(struct {
		Position, Engine string
		Settings         analysis.Settings
		Choice           analysis.Line
		Comparison       *analysis.Comparison
	}{target, s.Name(), cfg, line, pair})
}

func main() {
	var cfg analysis.Settings
	var paths [2]string
	flag.StringVar(&paths[0], "reference", analysis.DefaultEnginePath(), "trusted reference UCI executable")
	flag.StringVar(&paths[1], "candidate", "", "trusted candidate UCI executable")
	flag.IntVar(&cfg.Millis, "ms", 150, "milliseconds per position (comparisons use 3x)")
	flag.IntVar(&cfg.HashMB, "hash", 32, "hash size in MiB")
	flag.IntVar(&cfg.Threads, "threads", 1, "search threads")
	reverse := flag.Bool("reverse", false, "reverse alternating engine order")
	results := flag.String("summary", "", "summarize a completed JSONL run instead of starting engines")
	repeat := flag.String("repeat", "", "with -summary, measure repeatability against a second JSONL run")
	focus := flag.String("focus", "", "recheck positions after these plies (e.g. opera:30,0001-1:67) with two lines")
	flag.Parse()
	if *repeat != "" && *results == "" {
		log.Fatal("-repeat requires -summary")
	}
	if *results != "" {
		if err := summarize(*results, *repeat, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := benchmark(ctx, paths, cfg, os.Stdout, *reverse, *focus); err != nil {
		log.Fatal(err)
	}
}
