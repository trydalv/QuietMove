package analysis

import (
	"bufio"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

// Dial starts one engine and returns its UCI streams. Reads must end once ctx
// is cancelled or the stream is closed. Close must be safe to repeat.
type Dial func(ctx context.Context) (io.ReadWriteCloser, error)

type uciEngine struct {
	dial   Dial
	digest string
	worker variationWorker
}

// NewUCI identifies a trusted local executable with an embedded model.
func NewUCI(path string) (Engine, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return nil, err
	}
	return &uciEngine{dial: processDialer(path), digest: fmt.Sprintf("%x", h.Sum(nil))}, nil
}

// NewUCIStream reviews with an engine reached without a subprocess, such as
// one linked into a phone app. The fingerprint must cover its build and model.
func NewUCIStream(fingerprint string, dial Dial) (Engine, error) {
	if fingerprint == "" || dial == nil {
		return nil, fmt.Errorf("missing engine identity or connection")
	}
	return &uciEngine{dial: dial, digest: fingerprint}, nil
}

func (a *uciEngine) Fingerprint() string { return a.digest }

type uciReview struct {
	session uciSession
	millis  int
	compare bool
}

func (a *uciEngine) OpenReview(ctx context.Context, cfg Settings, compare bool) (ReviewSession, error) {
	lines := 1
	if compare {
		lines = 2
	}
	u, err := startEngine(ctx, a.dial, cfg, lines)
	if err != nil {
		return nil, err
	}
	return &uciReview{u, cfg.Millis, compare}, nil
}

func (s *uciReview) Name() string { return s.session.name }
func (s *uciReview) Close()       { s.session.close() }

func (s *uciReview) Evaluate(history []Position) (Line, *Comparison, error) {
	if len(history) == 0 || strings.ContainsAny(history[0].FEN, "\r\n") {
		return Line{}, nil, fmt.Errorf("invalid starting position")
	}
	var command strings.Builder
	command.WriteString("position fen ")
	command.WriteString(history[0].FEN)
	if len(history) > 1 {
		command.WriteString(" moves")
		for _, p := range history[1:] {
			if strings.ContainsAny(p.Move, " \r\n\t") {
				return Line{}, nil, fmt.Errorf("invalid move")
			}
			command.WriteByte(' ')
			command.WriteString(p.Move)
		}
	}
	// A fixed budget starts from a clean state, so that a result depends on the
	// position alone and not on what was searched before it.
	if s.session.settings.Nodes > 0 {
		if err := s.session.exchange("ucinewgame\nisready", "readyok", func([]string) {}); err != nil {
			return Line{}, nil, err
		}
	}
	e, err := searchPosition(s.session, s.millis, command.String(), history[len(history)-1], s.compare)
	return Line{Score: e.Score, Move: e.Best, PV: e.PV}, e.Comparison, err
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
	// Some engines round each probability independently. Preserve wins and
	// losses and put a single rounding unit into draws, symmetrically for
	// either side. Reject missing, negative or materially inconsistent data.
	w, d, l := s.WDL[0], s.WDL[1], s.WDL[2]
	if w < 0 || d < 0 || l < 0 || w > 1000 || d > 1000 || l > 1000 ||
		w+l > 1000 || w+d+l < 999 || w+d+l > 1001 {
		return Score{}, false
	}
	s.WDL[1] = 1000 - w - l
	if black {
		s.Value = -s.Value
		s.WDL[0], s.WDL[2] = s.WDL[2], s.WDL[0]
	}
	return s, s.Depth > 0 && (s.Unit == "mate" || s.Unit == "cp")
}

func searchPosition(u uciSession, millis int, history string, pos Position, compare bool) (Evaluation, error) {
	e := Evaluation{Position: pos}
	fields := strings.Fields(pos.FEN)
	if len(fields) < 2 {
		return e, fmt.Errorf("invalid FEN")
	}
	black := fields[1] == "b"
	var pair Comparison
	read := func(f []string) {
		// bestmove can come from an unfinished iteration. Publish the
		// move and score together from the last complete line or pair.
		if f[0] == "info" && len(f) > 1 && f[1] == "depth" {
			if s, ok := score(f, black); ok {
				if compare {
					if pair.update(f, s) {
						complete := pair
						e.Comparison = &complete
						e.Score, e.Best, e.PV = complete.First.Score, complete.First.Move, complete.First.PV
					}
					if e.Comparison != nil {
						return
					}
				}
				if j := slices.Index(f, "multipv"); j < 0 || j+1 < len(f) && f[j+1] == "1" {
					if pv := slices.Index(f, "pv"); pv >= 0 && pv+1 < len(f) {
						e.Score, e.Best, e.PV = s, f[pv+1], principal(f)
					}
				}
			}
		}
	}
	if err := u.search(history, millis, read); err != nil {
		return e, err
	}
	if e.Depth == 0 || e.Best == "" {
		return e, fmt.Errorf("missing score or WDL")
	}
	return e, nil
}

// principal returns the first moves of an info line. Later ones are guesses.
func principal(f []string) string {
	pv := slices.Index(f, "pv")
	if pv < 0 {
		return ""
	}
	return strings.Join(f[pv+1:min(len(f), pv+1+maxPV)], " ")
}

type uciSession struct {
	settings  Settings
	interrupt context.CancelFunc
	options   map[string]bool
	name      string
	exchange  func(command, end string, read func([]string)) error
	close     func()
}

// Caissa 2.0 can return only bestmove on a timed forced reply or mate in
// one. Ask once for a bounded search with the same history, never guess a score.
func (u uciSession) search(history string, millis int, read func([]string)) error {
	var sawDepth, bestMove bool
	limit := fmt.Sprintf("movetime %d", millis)
	if u.settings.Nodes > 0 {
		limit = fmt.Sprintf("nodes %d", u.settings.Nodes)
	}
	err := u.exchange(history+"\ngo "+limit, "bestmove", func(f []string) {
		if len(f) > 1 {
			sawDepth = sawDepth || f[0] == "info" && f[1] == "depth"
			bestMove = bestMove || f[0] == "bestmove"
		}
		read(f)
	})
	if err != nil || sawDepth || !bestMove {
		return err
	}
	return u.exchange(history+"\ngo nodes 50000", "bestmove", read)
}

// processDialer runs a local executable. Cancelling the context kills it.
func processDialer(path string) Dial {
	return func(ctx context.Context) (io.ReadWriteCloser, error) {
		cmd := exec.CommandContext(ctx, path)
		hideEngineWindow(cmd)
		in, err := cmd.StdinPipe()
		if err != nil {
			return nil, err
		}
		out, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		if err = cmd.Start(); err != nil {
			return nil, err
		}
		return &engineProcess{out, in, cmd}, nil
	}
}

type engineProcess struct {
	io.Reader
	in  io.WriteCloser
	cmd *exec.Cmd
}

func (p *engineProcess) Write(b []byte) (int, error) { return p.in.Write(b) }

// Close expects the dialing context to be cancelled, which ends the process.
func (p *engineProcess) Close() error { p.in.Close(); return p.cmd.Wait() }

func startEngine(ctx context.Context, dial Dial, cfg Settings, multiPV int) (uciSession, error) {
	ctx, cancel := context.WithCancel(ctx)
	var u uciSession
	u.settings = cfg
	u.interrupt = cancel
	conn, err := dial(ctx)
	if err != nil {
		cancel()
		return u, err
	}
	u.close = func() { cancel(); conn.Close() }
	scanner := bufio.NewScanner(conn)
	u.exchange = func(command, end string, read func([]string)) error {
		if _, err := fmt.Fprintln(conn, command); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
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

func (a *uciEngine) Probe(ctx context.Context, cfg Settings) (string, error) {
	u, err := startEngine(ctx, a.dial, cfg, 1)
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
