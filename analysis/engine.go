// Package analysis evaluates main-line positions with a local chess engine.
package analysis

import (
	"context"
	"fmt"
	"strings"
)

type Position struct {
	EP       string `json:"ep,omitempty"`
	FEN      string `json:"fen"`
	Label    string `json:"after"`
	Move     string `json:"played,omitempty"`
	Terminal string `json:"terminal,omitempty"`
}
type Score struct {
	Unit  string `json:"unit"`
	Value int    `json:"value"`
	WDL   [3]int `json:"wdl"`
	Depth int    `json:"depth"`
}
type Evaluation struct {
	Position
	Score
	Best       string      `json:"bestMove,omitempty"`
	PV         string      `json:"pv,omitempty"`
	Review     *Review     `json:"review,omitempty"`
	Comparison *Comparison `json:"comparison,omitempty"`
}
type Settings struct {
	Threads int `json:"threads"`
	HashMB  int `json:"hashMB"`
	Millis  int `json:"milliseconds"`
	// Nodes replaces the time limit of a review with a repeatable amount of
	// work. Use one thread, since several make a search vary again.
	Nodes int `json:"nodes,omitempty"`
}
type Report struct {
	Engine            string       `json:"engine"`
	EngineFingerprint string       `json:"engineFingerprint,omitempty"`
	GradingVersion    int          `json:"gradingVersion,omitempty"`
	ReasonVersion     int          `json:"reasonVersion,omitempty"`
	Settings          Settings     `json:"settings"`
	Perspective       string       `json:"perspective"`
	Positions         []Evaluation `json:"positions"`
}

type Progress struct {
	Phase string `json:"phase"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

func evaluate(ctx context.Context, engine Engine, cfg Settings, p pass, notify func(Progress), resume *checkpoint) (Report, error) {
	r := Report{Settings: cfg, Perspective: "White (W/D/L per 1000)"}
	progress := Progress{Phase: "positions"}
	if p.name != "" {
		progress.Phase = p.name
	}
	for i := range p.targets {
		if !p.skips(i) {
			progress.Total++
		}
	}
	history := p.history
	if history == nil {
		history = func(i int) []Position { return p.targets[: i+1 : i+1] }
	}
	session, err := engine.OpenReview(ctx, cfg, p.pair)
	if err != nil {
		return r, err
	}
	defer session.Close()
	r.Engine = session.Name()
	saved := resume.load(r.Engine, cfg, p)
	for i := range saved {
		if !p.skips(i) {
			progress.Done++
		}
	}
	if notify != nil {
		notify(progress)
	}
	for i, pos := range p.targets {
		if err := ctx.Err(); err != nil {
			return r, err
		}
		e := Evaluation{Position: pos}
		searched := false
		if p.skips(i) {
			r.Positions = append(r.Positions, e)
			continue
		}
		switch pos.Terminal {
		case "checkmate":
			e.Unit = "mate"
			fields := strings.Fields(pos.FEN)
			if len(fields) < 2 {
				return r, fmt.Errorf("invalid terminal FEN at position %d", i)
			}
			if fields[1] == "b" {
				e.WDL[0] = 1000
			} else {
				e.WDL[2] = 1000
			}
		case "stalemate", "draw":
			e.Unit = "cp"
			e.WDL[1] = 1000
		default:
			if i < len(saved) {
				e.Score, e.Best, e.PV, e.Comparison = saved[i].Score, saved[i].Best, saved[i].PV, saved[i].Comparison
				break
			}
			line, pair, err := session.Evaluate(history(i))
			if err != nil {
				return r, fmt.Errorf("position %d: %w", i, err)
			}
			if err := ctx.Err(); err != nil {
				return r, err
			}
			if err := validateResult(pos, line, pair); err != nil {
				return r, fmt.Errorf("position %d: %w", i, err)
			}
			e.Score, e.Best, e.PV, e.Comparison = line.Score, line.Move, line.PV, pair
			searched = true
		}
		r.Positions = append(r.Positions, e)
		if i < len(saved) {
			continue
		}
		if searched {
			resume.save(r)
		}
		progress.Done++
		if notify != nil {
			notify(progress)
		}
	}
	return r, nil
}
