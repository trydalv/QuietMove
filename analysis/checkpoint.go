package analysis

import (
	"encoding/json"
	"log"
	"os"
	"strings"
)

// checkpoint keeps the finished positions of one interrupted pass. It never
// shares a filename with a completed report, so Lookup cannot serve it.
// The zero value disables both loading and saving.
type checkpoint struct {
	dir, path, fingerprint string
	failed                 bool
}

func newCheckpoint(dir, report, fingerprint string) *checkpoint {
	return &checkpoint{dir: dir, path: strings.TrimSuffix(report, ".json") + ".partial.json", fingerprint: fingerprint}
}

// load returns the saved leading positions, or nil unless every one of them
// still belongs to this exact search and passes the live result checks.
func (c *checkpoint) load(engine string, cfg Settings, positions []Position, compare []bool) []Evaluation {
	if c.path == "" {
		return nil
	}
	data, err := os.ReadFile(c.path)
	if err != nil {
		return nil
	}
	var r Report
	if json.Unmarshal(data, &r) != nil || r.Engine != engine || r.EngineFingerprint != c.fingerprint ||
		r.Settings != cfg || len(r.Positions) > len(positions) {
		return nil
	}
	for i, e := range r.Positions {
		if e.Position != positions[i] {
			return nil
		}
		if e.Terminal != "" || compare != nil && !compare[i] {
			continue
		}
		if validateResult(e.Position, Line{Score: e.Score, Move: e.Best, PV: e.PV}, e.Comparison) != nil {
			return nil
		}
	}
	return r.Positions
}

// save replaces the checkpoint atomically. Losing one costs only a repeated
// search, so a full or read-only disk must not stop the review.
func (c *checkpoint) save(r Report) {
	if c.path == "" {
		return
	}
	r.EngineFingerprint = c.fingerprint
	if err := writeReport(c.dir, c.path, r); err != nil && !c.failed {
		c.failed = true
		log.Printf("Review continues but its progress cannot be saved: %v", err)
	}
}

func (c *checkpoint) remove() {
	if c.path != "" {
		_ = os.Remove(c.path)
	}
}
