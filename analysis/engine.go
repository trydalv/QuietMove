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
	// Nodes replaces the time limit with a repeatable amount of work.
	Nodes int `json:"nodes,omitempty"`
}
type Report struct {
	Engine            string       `json:"engine"`
	EngineFingerprint string       `json:"engineFingerprint,omitempty"`
	GradingVersion    int          `json:"gradingVersion,omitempty"`
	Settings          Settings     `json:"settings"`
	Perspective       string       `json:"perspective"`
	Positions         []Evaluation `json:"positions"`
}

type Progress struct {
	Phase string `json:"phase"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

func evaluate(ctx context.Context, engine Engine, cfg Settings, positions []Position, compare []bool, notify func(Progress), resume *checkpoint) (Report, error) {
	r := Report{Settings: cfg, Perspective: "White (W/D/L per 1000)"}
	progress := Progress{Phase: "positions", Total: len(positions)}
	if compare != nil {
		progress = Progress{Phase: "comparisons"}
		for _, selected := range compare {
			if selected {
				progress.Total++
			}
		}
	}
	session, err := engine.OpenReview(ctx, cfg, compare != nil)
	if err != nil {
		return r, err
	}
	defer session.Close()
	r.Engine = session.Name()
	saved := resume.load(r.Engine, cfg, positions, compare)
	for i := range saved {
		if compare == nil || compare[i] {
			progress.Done++
		}
	}
	if notify != nil {
		notify(progress)
	}
	for i, pos := range positions {
		if err := ctx.Err(); err != nil {
			return r, err
		}
		e := Evaluation{Position: pos}
		searched := false
		if compare != nil && !compare[i] {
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
			line, pair, err := session.Evaluate(positions[: i+1 : i+1])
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
