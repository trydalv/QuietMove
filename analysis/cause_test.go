package analysis

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// example is a position from testdata/causes.json. Kind names the reason that
// must be found, or is empty when none can be proven. Never lists reasons that
// look close but would be wrong.
type example struct {
	Name, FEN, Move, Before, After, Best, Reply string
	Earlier, Last                               string // Position and move before FEN.
	Kind, Theme, Slip, Text                     string
	Never                                       []string
	Unsound                                     bool // The engine rejects the counted move.
}

func (e example) report(t *testing.T) Report {
	t.Helper()
	score := func(s string) Score {
		unit, scale := "cp", 100.
		if strings.Contains(s, "M") {
			unit, scale = "mate", 1
		}
		value, err := strconv.ParseFloat(strings.Replace(s, "M", "", 1), 64)
		if err != nil {
			t.Fatal(err)
		}
		return Score{Unit: unit, Value: int(value*scale + map[bool]float64{true: .5, false: -.5}[value > 0])}
	}
	first := func(line string) string { return strings.Fields(line)[0] }
	side := "White"
	if strings.Fields(e.FEN)[1] == "b" {
		side = "Black"
	}
	r := Report{Positions: []Evaluation{
		{Position: Position{FEN: e.Earlier}},
		{Position: Position{FEN: e.FEN, Move: e.Last}, Score: score(e.Before), Best: first(e.Best), PV: e.Best},
		{Position: Position{Move: e.Move}, Score: score(e.After), Best: first(e.Reply), PV: e.Reply, Review: &Review{Side: side, Label: "Blunder", Loss: .5}},
	}}
	count(t, &r, !e.Unsound)
	narrate(&r)
	return r
}

func TestCauses(t *testing.T) {
	data, err := os.ReadFile("testdata/causes.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples []example
	if err := json.Unmarshal(data, &examples); err != nil {
		t.Fatal(err)
	}
	found, silent := map[string]bool{}, map[string]bool{}
	for _, e := range examples {
		t.Run(e.Name, func(t *testing.T) {
			r := e.report(t)
			// An illegal move would silently cut the line short.
			n, _ := r.narrator(2)
			played, best := n.lines()
			if len(played) != len(strings.Fields(e.Reply))+1 || len(best) != len(strings.Fields(e.Best)) {
				t.Errorf("illegal move in %s or %s", numbered(played), numbered(best))
			}
			review := r.Positions[2].Review
			cause := Cause{}
			if review.Cause != nil {
				cause = *review.Cause
			}
			if cause.Kind != e.Kind {
				t.Errorf("kind %q, want %q: %s", cause.Kind, e.Kind, review.Reason)
			}
			if e.Theme != "" && cause.Theme != e.Theme {
				t.Errorf("theme %q, want %q", cause.Theme, e.Theme)
			}
			if e.Slip != "" && cause.Slip != e.Slip {
				t.Errorf("slip %q, want %q", cause.Slip, e.Slip)
			}
			if e.Text != "" && review.Reason != e.Text {
				t.Errorf("text %q, want %q", review.Reason, e.Text)
			}
			if slices.Contains(e.Never, cause.Kind) {
				t.Errorf("unproven %s: %s", cause.Kind, review.Reason)
			}
		})
		found[e.Kind] = true
		for _, kind := range e.Never {
			silent[kind] = true
		}
	}
	for _, kind := range []string{AllowedMate, MissedMate, LostToCheck, MissedCheck, LostMaterial, MissedMaterial, WonLess, RecapturedLess, AllowedPromotion, MissedPromotion, AllowedTrade, MissedTrade} {
		if !found[kind] || !silent[kind] {
			t.Errorf("%s needs an example and a counterexample", kind)
		}
	}
}
