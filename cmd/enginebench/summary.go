package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strings"

	"chessgif/analysis"
)

// Compare the engine choice BEFORE each played move with the grade
// AFTER it. The last position of a game has no decision to grade.
type stats struct {
	moves, best, grades, bothPractice, eitherPractice int
	mateBoth, mateEither, sameMate                    int
	ms                                                [2]int64
	searches                                          [2]int
	cp                                                []int
	counts                                            map[string][3]int
	accuracyGaps                                      []float64
}

func practice(label string) bool {
	return label == "Blunder" || label == "Missed Chance" || label == "Missed Win" || label == "Mistake"
}

func validDecision(p analysis.Evaluation) bool {
	return p.Best != "" && (p.Unit == "cp" || p.Unit == "mate") &&
		p.WDL[0]+p.WDL[1]+p.WDL[2] == 1000 && slices.Min(p.WDL[:]) >= 0
}

func (s *stats) add(pair [2]measurement, g game) error {
	if s.counts == nil {
		s.counts = make(map[string][3]int)
	}
	for i, m := range pair {
		if m.Game != g.id || m.Slot != i || m.WallMS < 1 || len(m.Report.Positions) != len(g.positions) {
			return fmt.Errorf("missing or mismatched result for %s slot %d", g.id, i)
		}
		for j, pos := range m.Report.Positions {
			missingGrade := j > 0 && (pos.Review == nil || pos.Review.Label == "")
			missingScore := j < len(g.positions)-1 && !validDecision(pos)
			if pos.Position != g.positions[j] || missingGrade || missingScore {
				return fmt.Errorf("%s slot %d: invalid position %d", g.id, i, j)
			}
		}
		s.ms[i] += m.WallMS
		s.searches[i] += m.Comparisons
	}
	a, b := pair[0].Report.Positions, pair[1].Report.Positions
	sa, sb := pair[0].Report.Summary(), pair[1].Report.Summary()
	for _, side := range [][2]*float64{{sa.White.Accuracy, sb.White.Accuracy}, {sa.Black.Accuracy, sb.Black.Accuracy}} {
		if side[0] != nil && side[1] != nil {
			s.accuracyGaps = append(s.accuracyGaps, math.Abs(*side[0]-*side[1]))
		}
	}
	for i := 0; i < len(a)-1; i++ {
		x, y := a[i], b[i]
		s.moves++
		if x.Best == y.Best {
			s.best++
		}
		if x.Unit == "cp" && y.Unit == "cp" {
			s.cp = append(s.cp, int(math.Abs(float64(x.Value-y.Value))))
		} else {
			s.mateEither++
			if x.Unit == y.Unit {
				s.mateBoth++
				if x.Value == y.Value {
					s.sameMate++
				}
			}
		}
		l, r := a[i+1].Review.Label, b[i+1].Review.Label
		for j, label := range []string{l, r} {
			row := s.counts[label]
			row[j]++
			s.counts[label] = row
		}
		if l == r {
			s.grades++
			row := s.counts[l]
			row[2]++
			s.counts[l] = row
		}
		if practice(l) && practice(r) {
			s.bothPractice++
		}
		if practice(l) || practice(r) {
			s.eitherPractice++
		}
	}
	return nil
}

func (s stats) row(out io.Writer, id string) {
	fmt.Fprintf(out, "| %s | %d | %d | %d | %d/%d | %.2f | %.2f |\n", id, s.moves, s.best, s.grades, s.bothPractice, s.eitherPractice, float64(s.ms[0])/1000, float64(s.ms[1])/1000)
}

func nextPair(decoder *json.Decoder, id string, digests *[2]string, config *analysis.Settings) ([2]measurement, error) {
	var pair [2]measurement
	for j := 0; j < 2; j++ {
		var m measurement
		if err := decoder.Decode(&m); err != nil {
			return pair, fmt.Errorf("%s: incomplete run: %w", id, err)
		}
		if m.Slot < 0 || m.Slot >= len(pair) || pair[m.Slot].Game != "" || m.SHA256 == "" {
			return pair, fmt.Errorf("%s: invalid slot or digest", id)
		}
		if *digests == [2]string{} {
			*config = m.Report.Settings
		}
		if digests[m.Slot] == "" {
			digests[m.Slot] = m.SHA256
		}
		if m.Report.Settings != *config || m.SHA256 != digests[m.Slot] {
			return pair, fmt.Errorf("%s: engines or settings changed", id)
		}
		pair[m.Slot] = m
	}

	return pair, nil
}

func summarize(path, repeat string, w io.Writer) error {
	games, err := corpus()
	if err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var other io.Reader
	if repeat != "" {
		file, err := os.Open(repeat)
		if err != nil {
			return err
		}
		defer file.Close()
		other = file
	}
	return compare(f, other, w, games)
}

func compare(r, repeat io.Reader, w io.Writer, games []game) error {
	decoder := json.NewDecoder(r)
	var out strings.Builder
	var total, repeatStats stats
	var same [2]stats
	var other *json.Decoder
	if repeat != nil {
		other = json.NewDecoder(repeat)
	}
	var digests [2]string
	var config analysis.Settings
	seen := map[string]bool{}
	fmt.Fprintln(&out, "| Game | Plies | Same move | Same grade | Practice overlap | Reference s | Candidate s |")
	fmt.Fprintln(&out, "| --- | ---: | ---: | ---: | ---: | ---: | ---: |")
	for _, g := range games {
		pair, err := nextPair(decoder, g.id, &digests, &config)
		if err != nil {
			return err
		}
		if other != nil {
			second, err := nextPair(other, g.id, &digests, &config)
			if err != nil {
				return err
			}
			if err := repeatStats.add(second, g); err != nil {
				return err
			}
			for k := range pair {
				first, again := pair[k], second[k]
				first.Slot, again.Slot = 0, 1
				if err := same[k].add([2]measurement{first, again}, g); err != nil {
					return err
				}
			}
		}
		var one stats
		if err := one.add(pair, g); err != nil {
			return err
		}
		one.row(&out, g.id)
		if err := total.add(pair, g); err != nil {
			return err
		}
		for _, p := range g.positions[:len(g.positions)-1] {
			seen[strings.Join(strings.Fields(p.FEN)[:3], " ")+" "+p.EP] = true
		}
	}
	if err := decoder.Decode(new(measurement)); err != io.EOF {
		return fmt.Errorf("unexpected data after final pair")
	}
	total.row(&out, "Total")
	if other != nil {
		if err := other.Decode(new(measurement)); err != io.EOF {
			return fmt.Errorf("unexpected data after repeated run")
		}
		repeatStats.row(&out, "Repeat")
		same[0].row(&out, "Reference vs itself")
		same[1].row(&out, "Candidate vs itself")
		fmt.Fprintln(&out, "\nRemaining statistics describe the first run.")
	}
	fmt.Fprintf(&out, "\n%d distinct decision positions, %d / %d comparison searches.\n", len(seen), total.searches[0], total.searches[1])
	fmt.Fprintf(&out, "Mate reported by either %d, both %d, identical signed distance %d.\n", total.mateEither, total.mateBoth, total.sameMate)
	if n := len(total.cp); n > 0 {
		slices.Sort(total.cp)
		firstLarge, _ := slices.BinarySearch(total.cp, 100)
		fmt.Fprintf(&out, "Absolute centipawn spread on %d non-mate pairs (nearest rank): median %d, p90 %d, >=100 %d.\n", n, total.cp[(n-1)/2], total.cp[(9*n-1)/10], n-firstLarge)
	}
	if n := len(total.accuracyGaps); n > 0 {
		sum := 0.0
		for _, delta := range total.accuracyGaps {
			sum += delta
		}
		fmt.Fprintf(&out, "Absolute accuracy gap across %d player reviews: mean %.2f, maximum %.2f (0–100 scale).\n", n, sum/float64(n), slices.Max(total.accuracyGaps))
	}
	fmt.Fprintln(&out, "\n| Grade | Reference | Candidate | Both |")
	fmt.Fprintln(&out, "| --- | ---: | ---: | ---: |")
	var labels []string
	for l := range total.counts {
		labels = append(labels, l)
	}
	slices.Sort(labels)
	for _, l := range labels {
		row := total.counts[l]
		fmt.Fprintf(&out, "| %s | %d | %d | %d |\n", l, row[0], row[1], row[2])
	}
	_, err := io.WriteString(w, out.String())
	return err
}
