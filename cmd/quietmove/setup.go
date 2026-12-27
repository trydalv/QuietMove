package main

import (
	"chessgif/analysis"
	"chessgif/internal/stockfish"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"sync"
	"time"
)

type engineStatus struct {
	App, Version, State, Message, Engine, Cache, Notice string
	Managed                                             bool
	Settings                                            analysis.Settings
}

type workspace struct {
	mu     sync.Mutex
	status engineStatus
	engine *analysis.Analyzer
	cancel context.CancelFunc
}

func (s *workspace) start(repair bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil || s.engine != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	cfg := s.status
	s.status.State = "working"
	s.status.Message = "Checking local engine…"
	go func() {
		defer cancel()
		var err error
		var a *analysis.Analyzer
		var name string
		if info, e := os.Stat(cfg.Engine); cfg.Managed && (repair || e != nil || info.Size() == 0) {
			s.mu.Lock()
			s.status.Message = "Downloading and verifying Stockfish 18…"
			s.mu.Unlock()
			err = stockfish.Setup(ctx, cfg.Engine, repair)
		}
		if err == nil && ctx.Err() == nil {
			s.mu.Lock()
			s.status.Message = "Checking engine compatibility…"
			s.mu.Unlock()
			a, err = analysis.New(cfg.Engine, cfg.Cache, cfg.Settings)
			if err == nil {
				probe, stop := context.WithTimeout(ctx, 10*time.Second)
				name, err = a.Probe(probe)
				stop()
			}
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		s.cancel = nil
		switch {
		case ctx.Err() != nil:
			s.status.State = "offline"
			s.status.Message = "Setup cancelled."
		case err != nil:
			s.status.State = "offline"
			s.status.Message = err.Error()
		default:
			s.engine = a
			s.status.State = "ready"
			s.status.Message = name
		}
	}()
}

func (s *workspace) control(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		if r.Header.Get("Origin") != "http://"+r.Host || r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "Local requests only", 403)
			return
		}
		switch r.URL.Query().Get("action") {
		case "cancel":
			s.mu.Lock()
			if s.cancel != nil {
				s.cancel()
			}
			s.mu.Unlock()
		case "retry":
			s.start(false)
		case "repair":
			s.start(true)
		}
	}
	s.mu.Lock()
	status := s.status
	s.mu.Unlock()
	if r.Method != "POST" {
		status.Engine = ""
		status.Cache = ""
		status.Message = ""
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
