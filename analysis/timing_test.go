package analysis

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/notnil/chess"
)

const (
	// 9. Nxd5 Nxd5 10. Qxd5 Qa5+ wins the bishop on b5. The check is gone once
	// White has castled.
	uncastled = "r2qk2r/pp1b1ppp/2n2n2/1Bbp4/8/2N1PN2/PP3PPP/R1BQK2R w KQkq - 2 9"
	// 3... Bc5 leaves the pawn on e5 without the defender that belongs on c6.
	unguarded = "rnbqkb1r/pppp1ppp/5n2/4p3/4P3/2N2N2/PPPP1PPP/R1BQKB1R b KQkq - 3 3"
)

// clock is an engine with one opinion for each position: before the move, after
// it, and with the better move made first. Values are for the player.
type clock struct {
	best              string
	before, bad, both int
	start             string
	black             bool
	asked             int
}

func (*clock) Fingerprint() string                             { return "clock" }
func (*clock) Probe(context.Context, Settings) (string, error) { return "Clock", nil }
func (*clock) Continuations(context.Context, Settings, *chess.Game) ([]Continuation, error) {
	return nil, errors.New("unexpected variation")
}
func (c *clock) OpenReview(context.Context, Settings, bool) (ReviewSession, error) { return c, nil }
func (*clock) Name() string                                                        { return "Clock" }
func (*clock) Close()                                                              {}
func (c *clock) Evaluate(history []Position) (Line, *Comparison, error) {
	last := history[len(history)-1]
	start, err := chess.FEN(last.FEN)
	if err != nil {
		return Line{}, nil, err
	}
	value, move := c.both, chess.NewGame(start).ValidMoves()[0].String()
	switch {
	case last.FEN == c.start:
		value, move = c.before, c.best
	case last.Move != "":
		value = c.bad
	default:
		c.asked++
	}
	wdl := [3]int{value / 2, value % 2, 1000 - value/2 - value%2}
	centipawns := value - 1000
	if c.black {
		wdl[0], wdl[2], centipawns = wdl[2], wdl[0], -centipawns
	}
	return Line{Score: Score{Unit: "cp", Value: centipawns, Depth: 9, WDL: wdl}, Move: move, PV: move}, nil, nil
}

func TestTiming(t *testing.T) {
	for _, tt := range []struct {
		name, fen, move, best string
		before, bad, both     int
		asked                 bool
		kind, text            string
	}{
		{"castling repairs it", uncastled, "c3d5", "e1g1", 1000, 100, 1100, true, NeededCastling, "Comes too early. The king needed to castle first."},
		{"developing repairs it", unguarded, "f8c5", "b8c6", 960, 380, 960, true, NeededDevelopment, "Comes too early. The knight was needed on c6 first."},
		{"castling does not repair it", uncastled, "c3d5", "e1g1", 1000, 100, 700, true, "", ""},
		{"the free move alone could explain it", uncastled, "c3d5", "e1g1", 1000, 700, 1400, true, "", ""},
		{"a small cost", uncastled, "c3d5", "e1g1", 1000, 850, 1000, false, "", ""},
		{"a capture was missed", uncastled, "c3d5", "b5c6", 1000, 100, 1100, false, "", ""},
		{"an ordinary move was better", uncastled, "c3d5", "a2a3", 1000, 100, 1100, false, "", ""},
		{"both moves are not possible", uncastled, "e1f1", "e1g1", 1000, 100, 1100, false, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			start, err := chess.FEN(tt.fen)
			if err != nil {
				t.Fatal(err)
			}
			played := follow(chess.NewGame(start).Position(), tt.move)
			if len(played) != 1 || len(follow(chess.NewGame(start).Position(), tt.best)) != 1 {
				t.Fatal("illegal move")
			}
			positions := []Position{{FEN: tt.fen}, {FEN: played[0].next.String(), Move: tt.move, Label: played[0].san}}
			engine, dir := &clock{best: tt.best, before: tt.before, bad: tt.bad, both: tt.both, start: tt.fen, black: strings.Fields(tt.fen)[1] == "b"}, t.TempDir()
			a, err := NewWithEngine(engine, dir, Settings{Threads: 1, HashMB: 1, Nodes: 1})
			if err != nil {
				t.Fatal(err)
			}
			r, _, err := a.Analyze(context.Background(), positions)
			if err != nil {
				t.Fatal(err)
			}
			if tt.asked != (engine.asked == 1) {
				t.Errorf("asked %d times", engine.asked)
			}
			review := r.Positions[1].Review
			if tt.kind == "" && review.Cause != nil || tt.kind != "" && (review.Cause == nil || review.Cause.Kind != tt.kind || review.Reason != tt.text) {
				t.Errorf("%+v %q", review.Cause, review.Reason)
			}
			// The round is saved and known to the cache cleanup.
			again, hit, err := a.Lookup(context.Background(), positions)
			if err != nil || !hit || !reflect.DeepEqual(r, again) {
				t.Error("the saved review differs", hit, err)
			}
			files, _ := filepath.Glob(filepath.Join(dir, "*", "timing-*.json"))
			if len(files) == 1 != tt.asked {
				t.Error(files)
			}
			for _, f := range files {
				if !cacheReport.MatchString(filepath.Base(f)) {
					t.Error("cleanup would miss", f)
				}
			}
		})
	}
}
