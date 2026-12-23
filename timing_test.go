package chessgif

import (
	"bytes"
	"chessgif/analysis"
	"image/gif"
	"slices"
	"strings"
	"testing"
)

func TestPlayback(t *testing.T) {
	const pgn = "1. f3 e5 2. g4 Qh4#"
	positions, err := Positions(pgn)
	if err != nil {
		t.Fatal(err)
	}
	report := analysis.Report{}
	for i, p := range positions {
		e := analysis.Evaluation{Position: p}
		if i > 0 {
			e.Review = &analysis.Review{Label: []string{"", "Good", "Best", "Blunder", "Best"}[i]}
		}
		report.Positions = append(report.Positions, e)
	}
	opts := DefaultOptions()
	opts.BoardSize = 256
	for _, tc := range []struct {
		timing Timing
		want   []int
	}{
		{nil, []int{100, 100, 100, 100, 100}},
		{Timing{"Start": 375, "End": 5000, "Checkmate": 4000}, []int{38, 100, 100, 100, 400}},
		{Timing{"Best": 500, "Blunder": 2500, "End": 2000}, []int{100, 100, 50, 250, 200}},
		{Timing{"Best": 2000, "End": 500}, []int{100, 100, 200, 100, 200}},
	} {
		opts.Timing = tc.timing
		var buf bytes.Buffer
		var r analysis.Report
		if tc.timing.NeedsAnalysis() {
			r = report
		}
		if err := ConvertReviewed(&buf, strings.NewReader(pgn), opts, Annotations{}, r); err != nil {
			t.Fatal(err)
		}
		gifData, err := gif.DecodeAll(&buf)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(gifData.Delay, tc.want) {
			t.Errorf("%v: got %v, want %v", tc.timing, gifData.Delay, tc.want)
		}
	}
}

func TestTimingValidation(t *testing.T) {
	opts := DefaultOptions()
	for _, timing := range []Timing{{"Best": -10}, {"Start": 655351}, {"Unknown": 100}, {"Forced": 0}, {"Great": 3000}} {
		opts.Timing = timing
		if err := Convert(&bytes.Buffer{}, strings.NewReader("1. e4"), opts); err == nil {
			t.Errorf("accepted invalid or unanalyzed timing %v", timing)
		}
	}
}
