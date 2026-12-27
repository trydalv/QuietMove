package main

import (
	"chessgif/analysis"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

var version string

func main() {
	data := flag.String("data-dir", "", "folder for engines and cached reviews")
	path := flag.String("engine", "", "path to a trusted local UCI engine with MultiPV and WDL")
	install := flag.Bool("setup", true, "download missing Stockfish on supported platforms")
	check := flag.Bool("check", false, "check packaged resources and GIF rendering without opening a window")
	flag.Parse()
	if err := launch(*data, *path, *install, *check); err != nil {
		log.Println(err)
		if !*check {
			showError(err.Error())
		}
		os.Exit(1)
	}
}

func launch(data, path string, install, check bool) error {
	if version == "" {
		version = "development"
	}
	if data == "" {
		root, err := os.UserCacheDir()
		if err != nil {
			return err
		}
		data = filepath.Join(root, "QuietMove")
	}
	data, err := filepath.Abs(data)
	if err != nil {
		return err
	}
	enginePath := path
	systemEngine := runtime.GOOS == "linux" && runtime.GOARCH == "arm64"
	if enginePath == "" {
		enginePath = filepath.Join(data, analysis.DefaultEnginePath())
		if systemEngine {
			if p, err := exec.LookPath("stockfish"); err == nil {
				enginePath = p
			} else {
				enginePath = "/usr/games/stockfish"
			}
		}
	}
	cfg := engineStatus{App: "Quiet Move", Version: version, Engine: enginePath, Cache: filepath.Join(data, "cache"), Managed: install && path == "" && !systemEngine, Settings: analysis.Balanced()}
	w := &workspace{status: cfg}
	if check {
		return w.checkPackage(path != "")
	}
	if err := os.MkdirAll(data, 0700); err != nil {
		return fmt.Errorf("cannot open Quiet Move's data folder: %w", err)
	}
	return desktop(w, data)
}
