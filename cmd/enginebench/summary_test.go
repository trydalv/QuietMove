package main

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"chessgif/analysis"
	"chessgif/replay"
)

func TestCorpus(t *testing.T) {
	games, err := corpus()
	if err != nil {
		t.Fatal(err)
	}
	plies := 0
	for _, g := range games {
		plies += len(g.positions) - 1
	}
	if len(games) != 10 || plies != 756 {
		t.Fatal(len(games), plies)
	}
}

func TestPairedDecisions(t *testing.T) {
	ps, err := replay.Positions("1.e4 e5")
	if err != nil {
		t.Fatal(err)
	}
	games := []game{{"example", ps}}
	result := func(slot int, first, grade string) measurement {
		var positions []analysis.Evaluation
		for _, p := range ps {
			positions = append(positions, analysis.Evaluation{Position: p, Score: analysis.Score{Unit: "cp", WDL: [3]int{0, 1000, 0}}})
		}
		positions[0].Best = first
		positions[1].Best = "e7e5"
		positions[1].Review = &analysis.Review{Label: grade}
		positions[2].Review = &analysis.Review{Label: "Best"}
		return measurement{Game: "example", Slot: slot, SHA256: "digest", WallMS: 10, Report: analysis.Report{Positions: positions}}
	}
	a, b := result(0, "d2d4", "Blunder"), result(1, "g1f3", "Mistake")
	b.Report.Positions[0].Value = 100
	b.Report.Positions[1].Unit = "mate"
	encode := func(rows ...measurement) io.Reader {
		var buf bytes.Buffer
		for _, row := range rows {
			if err := json.NewEncoder(&buf).Encode(row); err != nil {
				t.Fatal(err)
			}
		}
		return &buf
	}
	var out strings.Builder
	if err := compare(encode(b, a), encode(a, b), &out, games); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Reference vs itself | 2 | 2 | 2 | 1/1") {
		t.Fatal(out.String())
	}
	changed := a
	changed.Report.Settings.Millis = 500
	if err := compare(encode(a, b), encode(changed, b), io.Discard, games); err == nil {
		t.Fatal("compared mismatched settings")
	}
	for _, expected := range []string{"Total | 2 | 1 | 1 | 1/1", "either 1, both 0", "median 100, p90 100, >=100 1", "Blunder | 1 | 0 | 0"} {
		if !strings.Contains(out.String(), expected) {
			t.Fatalf("missing %q in %s", expected, out.String())
		}
	}
	mismatch := result(1, "e2e4", "Best")
	mismatch.Report.Positions[0].FEN = "unrelated"
	for _, invalid := range []io.Reader{encode(a), encode(a, a), encode(a, b, a), encode(a, mismatch)} {
		if err := compare(invalid, nil, io.Discard, games); err == nil {
			t.Fatal("accepted invalid run")
		}
	}
}
