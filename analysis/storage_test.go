package analysis

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrimReports(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, strings.Repeat("a", 64))
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"analysis.json", "comparisons-v1-" + strings.Repeat("b", 64) + ".json", "analysis.partial.json", "report-123", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("abc"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, limit := range []int64{3, 0} {
		if n, err := TrimCache(root, limit); err != nil || n != limit {
			t.Fatal(n, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "notes.txt")); err != nil {
		t.Fatal(err)
	}
}
func TestCacheWriteFailure(t *testing.T) {
	path := os.Getenv("STOCKFISH_TEST")
	if path == "" {
		t.Skip("set STOCKFISH_TEST")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a, err := New(path, file, Balanced())
	if err != nil {
		t.Fatal(err)
	}
	r, _, err := a.Run(context.Background(), []Position{{FEN: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"}})
	if err != nil || len(r.Positions) != 1 || r.Positions[0].Best == "" {
		t.Fatal(err, r)
	}
}
