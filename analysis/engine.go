// Package analysis evaluates main-line positions with a local UCI engine.
package analysis

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strconv"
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
	Review     *Review     `json:"review,omitempty"`
	Comparison *Comparison `json:"comparison,omitempty"`
}
type Settings struct {
	Threads int `json:"threads"`
	HashMB  int `json:"hashMB"`
	Millis  int `json:"milliseconds"`
}
type Report struct {
	Engine      string       `json:"engine"`
	Settings    Settings     `json:"settings"`
	Perspective string       `json:"perspective"`
	Positions   []Evaluation `json:"positions"`
}

// UCI reports scores for the side to move. Store everything from White's side.
func score(fields []string, black bool) (Score, bool) {
	var s Score
	for i, key := range fields {
		switch key {
		case "lowerbound", "upperbound":
			return Score{}, false
		case "depth", "score", "wdl":
		default:
			continue
		}
		n := 1
		if key == "score" {
			n = 2
		}
		if key == "wdl" {
			n = 3
		}
		if i+n >= len(fields) {
			return s, false
		}
		for j := 1; j <= n; j++ {
			token := fields[i+j]
			if key == "score" && j == 1 {
				s.Unit = token
				continue
			}
			v, err := strconv.Atoi(token)
			if err != nil {
				return s, false
			}
			switch key {
			case "depth":
				s.Depth = v
			case "score":
				s.Value = v
			case "wdl":
				s.WDL[j-1] = v
			}
		}
	}
	if black {
		s.Value = -s.Value
		s.WDL[0], s.WDL[2] = s.WDL[2], s.WDL[0]
	}
	return s, s.Depth > 0 && (s.Unit == "mate" || s.Unit == "cp") && s.WDL[0]+s.WDL[1]+s.WDL[2] == 1000
}

type Progress struct {
	Phase string `json:"phase"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

func evaluate(ctx context.Context, path string, cfg Settings, positions []Position, compare []bool, notify func(Progress)) (Report, error) {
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
	if notify != nil {
		notify(progress)
	}
	multiPV := 1
	if compare != nil {
		multiPV = 2
	}
	u, err := startEngine(ctx, path, cfg, multiPV)
	if err != nil {
		return r, err
	}
	defer u.close()
	r.Engine = u.name
	history := "position fen " + positions[0].FEN
	for i, pos := range positions {
		if i == 1 {
			history += " moves"
		}
		if i > 0 {
			history += " " + pos.Move
		}
		e := Evaluation{Position: pos}
		if compare != nil && !compare[i] {
			r.Positions = append(r.Positions, e)
			continue
		}
		e, err = searchPosition(u, cfg.Millis, history, pos, compare != nil)
		if err != nil {
			return r, fmt.Errorf("position %d: %w", i, err)
		}
		r.Positions = append(r.Positions, e)
		progress.Done++
		if notify != nil {
			notify(progress)
		}
	}
	return r, nil
}

func searchPosition(u uciSession, millis int, history string, pos Position, compare bool) (Evaluation, error) {
	e := Evaluation{Position: pos}
	black := strings.Fields(pos.FEN)[1] == "b"
	switch pos.Terminal {
	case "checkmate":
		e.Unit = "mate"
		if black {
			e.WDL[0] = 1000
		} else {
			e.WDL[2] = 1000
		}
	case "stalemate", "draw":
		e.Unit = "cp"
		e.WDL[1] = 1000
	default:
		var pair Comparison
		err := u.exchange(fmt.Sprintf("%s\ngo movetime %d", history, millis), "bestmove", func(f []string) {
			// bestmove can come from an unfinished iteration. Publish the
			// move and score together from the last complete line or pair.
			if f[0] == "info" && len(f) > 1 && f[1] == "depth" {
				if s, ok := score(f, black); ok {
					if compare {
						if pair.update(f, s) {
							complete := pair
							e.Comparison = &complete
							e.Score, e.Best = complete.First.Score, complete.First.Move
						}
						if e.Comparison != nil {
							return
						}
					}
					if j := slices.Index(f, "multipv"); j < 0 || j+1 < len(f) && f[j+1] == "1" {
						if pv := slices.Index(f, "pv"); pv >= 0 && pv+1 < len(f) {
							e.Score, e.Best = s, f[pv+1]
						}
					}
				}
			}
		})
		if err != nil {
			return e, err
		}
		if e.Depth == 0 || e.Best == "" {
			return e, fmt.Errorf("missing score or WDL")
		}
	}
	return e, nil
}

type uciSession struct {
	interrupt context.CancelFunc
	options   map[string]bool
	name      string
	exchange  func(command, end string, read func([]string)) error
	close     func()
}

func startEngine(ctx context.Context, path string, cfg Settings, multiPV int) (uciSession, error) {
	ctx, cancel := context.WithCancel(ctx)
	var u uciSession
	u.interrupt = cancel
	cmd := exec.CommandContext(ctx, path)
	hideEngineWindow(cmd)
	in, err := cmd.StdinPipe()
	if err != nil {
		cancel()
		return u, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		cancel()
		return u, err
	}
	if err = cmd.Start(); err != nil {
		cancel()
		return u, err
	}
	u.close = func() { in.Close(); cancel(); cmd.Wait() }
	scanner := bufio.NewScanner(out)
	u.exchange = func(command, end string, read func([]string)) error {
		if _, err := fmt.Fprintln(in, command); err != nil {
			return err
		}
		for scanner.Scan() {
			f := strings.Fields(scanner.Text())
			if len(f) == 0 {
				continue
			}
			read(f)
			if f[0] == end {
				return nil
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if scanner.Err() != nil {
			return scanner.Err()
		}
		return io.ErrUnexpectedEOF
	}
	u.options = make(map[string]bool)
	err = u.exchange("uci", "uciok", func(f []string) {
		if len(f) > 2 && f[0] == "option" && f[1] == "name" {
			u.options[f[2]] = true
		}
		if len(f) > 2 && f[0] == "id" && f[1] == "name" {
			u.name = strings.Join(f[2:], " ")
		}
	})
	if err != nil {
		u.close()
		return u, err
	}
	init := fmt.Sprintf("setoption name Threads value %d\nsetoption name Hash value %d\nsetoption name UCI_ShowWDL value true\nucinewgame\nisready", cfg.Threads, cfg.HashMB)
	if multiPV > 1 {
		init = fmt.Sprintf("setoption name MultiPV value %d\n", multiPV) + init
	}
	if err = u.exchange(init, "readyok", func([]string) {}); err != nil {
		u.close()
		return u, err
	}
	return u, nil
}

func (a *Analyzer) Probe(ctx context.Context) (string, error) {
	u, err := startEngine(ctx, a.path, a.cfg, 1)
	if err != nil {
		return "", err
	}
	defer u.close()
	for _, name := range []string{"UCI_ShowWDL", "MultiPV", "Threads", "Hash"} {
		if !u.options[name] {
			return "", fmt.Errorf("engine lacks %s", name)
		}
	}
	if u.name == "" {
		return "", fmt.Errorf("missing UCI engine name")
	}
	return u.name, nil
}
