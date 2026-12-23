package main

import (
	"chessgif"
	"chessgif/analysis"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type config struct {
	InputPath  string           `json:"inputPath"`
	OutputPath string           `json:"outputPath"`
	Grading    analysis.Grading `json:"grading"`
	chessgif.Options
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "chessgif:", err)
		os.Exit(1)
	}
}

func run() error {
	c := config{OutputPath: "temp/output.gif", Options: chessgif.DefaultOptions()}
	if _, err := os.Stat("sample.pgn"); err == nil {
		c.InputPath = "sample.pgn"
	}
	data, err := os.ReadFile("config.json")
	if err == nil {
		if err = json.Unmarshal(data, &c); err != nil {
			return fmt.Errorf("config.json: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	flag.StringVar(&c.InputPath, "in", c.InputPath, "PGN file")
	flag.StringVar(&c.OutputPath, "out", c.OutputPath, "output GIF")
	flag.IntVar(&c.FrameDuration, "delay", c.FrameDuration, "milliseconds per half-move")
	flag.IntVar(&c.BoardSize, "size", c.BoardSize, "board width in pixels")
	enginePath := flag.String("engine", analysis.DefaultEnginePath(), "Stockfish path for grade-based timing")
	fixed := flag.Bool("fixed", false, "ignore timing overrides from config.json")
	flag.StringVar(&c.Grading.Mode, "grading", c.Grading.Mode, "objective or rating for grade-based timing")
	flag.IntVar(&c.Grading.White, "white-elo", c.Grading.White, "White rating override")
	flag.IntVar(&c.Grading.Black, "black-elo", c.Grading.Black, "Black rating override")
	flag.Parse()
	if *fixed {
		c.Timing = nil
	}
	if err := c.Options.Validate(); err != nil {
		return err
	}
	if flag.NArg() != 0 {
		return fmt.Errorf("use -in game.pgn to specify the input")
	}
	if !strings.EqualFold(filepath.Ext(c.OutputPath), ".gif") {
		return fmt.Errorf("output must end in .gif")
	}
	pgn := []byte(chessgif.SamplePGN)
	if c.InputPath != "" {
		pgn, err = os.ReadFile(c.InputPath)
		if err != nil {
			return err
		}
	}
	var report analysis.Report
	if c.Timing.NeedsAnalysis() {
		positions, game, err := chessgif.GamePositions(string(pgn))
		if err != nil {
			return err
		}
		grading, err := c.Grading.Resolve(game.WhiteElo, game.BlackElo)
		if err != nil {
			return err
		}
		engine, err := analysis.New(*enginePath, "cache", analysis.Balanced())
		if err != nil {
			return err
		}
		result, _, err := engine.Analyze(context.Background(), positions)
		if err != nil {
			return err
		}
		report = result.WithGrading(grading)
	}
	dir := filepath.Dir(c.OutputPath)
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	// Publish only a completely encoded game.
	out, err := os.CreateTemp(dir, "chessgif-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	err = chessgif.ConvertReviewed(out, strings.NewReader(string(pgn)), c.Options, chessgif.Annotations{}, report)
	closeErr := out.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", c.InputPath, err)
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(out.Name(), c.OutputPath); err != nil {
		return err
	}
	fmt.Println("Created", c.OutputPath)
	return nil
}
