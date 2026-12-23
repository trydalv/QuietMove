package chessgif

import (
	"chessgif/analysis"
	"fmt"

	"github.com/notnil/chess"
)

// Timing maps a move grade or position event to milliseconds. Missing keys
// use FrameDuration. The End setting is a minimum for non-mating finishes.
type Timing map[string]int

func (t Timing) NeedsAnalysis() bool {
	for key := range t {
		if key != "Start" && key != "End" && key != "Checkmate" {
			return true
		}
	}
	return false
}

func (o Options) Validate() error {
	if o.BoardSize < 128 || o.BoardSize > 2048 || o.BoardSize%8 != 0 {
		return fmt.Errorf("boardSize must be a multiple of 8 between 128 and 2048")
	}
	if o.FrameDuration < 10 || o.FrameDuration > 655350 {
		return fmt.Errorf("frameDuration must be 10 to 655350 ms")
	}
	for key, ms := range o.Timing {
		if ms < 10 || ms > 655350 {
			return fmt.Errorf("%s duration must be 10 to 655350 ms", key)
		}
		known := key == "Start" || key == "End" || key == "Checkmate"
		for _, b := range badges {
			if b.label == key {
				known = true
				break
			}
		}
		if !known {
			return fmt.Errorf("unknown timing key %q", key)
		}
	}
	return nil
}

func (r *replay) delays(o Options, report analysis.Report) ([]int, error) {
	grades := o.Timing.NeedsAnalysis()
	delays := make([]int, len(r.positions))
	for i, pos := range r.positions {
		ms := o.FrameDuration
		if i == 0 {
			if start, ok := o.Timing["Start"]; ok {
				ms = start
			}
		} else if grades {
			review := report.Positions[i].Review
			if review == nil {
				return nil, fmt.Errorf("missing move grade at frame %d", i)
			}
			if override, ok := o.Timing[review.Label]; ok {
				ms = override
			}
		}
		if i == len(r.positions)-1 {
			if mate, ok := o.Timing["Checkmate"]; ok && pos.Status() == chess.Checkmate {
				ms = mate
			} else {
				ms = max(ms, o.Timing["End"])
			}
		}
		delays[i] = (ms + 5) / 10
	}
	return delays, nil
}
