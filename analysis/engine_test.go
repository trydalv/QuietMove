package analysis

import (
	"strings"
	"testing"
)

func TestScore(t *testing.T) {
	f := strings.Fields("info depth 14 seldepth 19 score cp -125 wdl 10 90 900 nodes 1000")
	s, ok := score(f, true)
	if !ok || s.Value != 125 || s.WDL != [3]int{900, 90, 10} || s.Depth != 14 {
		t.Fatal(s)
	}
	if _, ok = score(f[:9], false); ok {
		t.Fatal("accepted incomplete WDL")
	}
}
