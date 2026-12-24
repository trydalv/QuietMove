//go:build ignore

// Run with go generate ./cmd/quietmove. Uses the pinned module already in the Go cache.
package main

import (
	"chessgif"
	"encoding/csv"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/notnil/chess"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func bookKey(p *chess.Position) string {
	return strings.TrimSpace(strings.Join(strings.Fields(p.String())[:3], " ") + " " + chessgif.LegalEP(p))
}

func main() {
	dir, err := exec.Command("go", "list", "-f", "{{.Dir}}", "github.com/notnil/chess/opening").Output()
	check(err)
	f, err := os.Open(filepath.Join(strings.TrimSpace(string(dir)), "eco_lichess.tsv"))
	check(err)
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	check(err)
	type branch struct {
		Move, SAN string
		Count     int
	}
	index := map[string]map[string]*branch{}
	var names [][]string
	for _, row := range rows[1:] {
		end := strings.Join(strings.Fields(row[4])[:3], " ")
		p := chess.StartingPosition()
		seen := map[string]bool{}
		for _, uci := range strings.Fields(row[3]) {
			key := bookKey(p)
			if index[key] == nil {
				index[key] = map[string]*branch{}
			}
			// Legal moves carry check and capture flags needed for correct SAN.
			var m *chess.Move
			for _, candidate := range p.ValidMoves() {
				if candidate.String() == uci {
					m = candidate
					break
				}
			}
			if m == nil {
				panic("Illegal move " + uci + " in " + row[1])
			}
			if index[key][uci] == nil {
				index[key][uci] = &branch{uci, chess.AlgebraicNotation{}.Encode(p, m), 0}
			}
			if !seen[key+uci] {
				index[key][uci].Count++
				seen[key+uci] = true
			}
			p = p.Update(m)
		}
		if strings.Join(strings.Fields(p.String())[:3], " ") != end {
			panic("Opening position mismatch in " + row[1])
		}
		names = append(names, []string{bookKey(p), row[0], row[1]})
	}
	out, err := json.Marshal(index)
	check(err)
	check(os.WriteFile("book/branches.json", out, 0644))
	out, err = json.Marshal(names)
	check(err)
	check(os.WriteFile("book/openings.json", out, 0644))
}
