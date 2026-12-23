package chessgif

import (
	"chessgif/analysis"
	"context"
	"fmt"
	"image/gif"
	"io"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestExportCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := RenderContext(ctx, strings.NewReader("1.e4"), DefaultOptions(), Annotations{}, analysis.Report{}); err != context.Canceled {
		t.Fatal(err)
	}
}

func TestClippedAnimation(t *testing.T) {
	pgn := "1. e4 e5 2. Nf3 Nc6 3. Bc4 Nf6 4. O-O"
	opts := DefaultOptions()
	opts.BoardSize = 160
	opts.Theme = "jade"
	opts.From = 5
	opts.To = 7
	opts.Flip = true
	opts.Smooth = true
	g, err := RenderReviewed(strings.NewReader(pgn), opts, Annotations{}, analysis.Report{})
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, v := range g.Delay {
		total += v
	}
	if len(g.Image) != 9 || total != 300 {
		t.Fatal(len(g.Image), total)
	}
	if err = gif.EncodeAll(io.Discard, g); err != nil {
		t.Fatal(err)
	}
	opts.To = 8
	if CheckFrameBudget(pgn, opts, Annotations{}) == nil {
		t.Fatal("out-of-range export accepted")
	}
}

func BenchmarkExportHeap(b *testing.B) {
	pgn := "[White \"One\"]\n[Black \"Two\"]\n\n" + strings.Repeat("Nf3 Nf6 Ng1 Ng8 ", 24) + "Nf3 Nf6 Ng1"
	for _, size := range []int{400, 640, 800, 1024} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			opts := DefaultOptions()
			opts.BoardSize = size
			runtime.GC()
			var mem runtime.MemStats
			runtime.ReadMemStats(&mem)
			start := mem.HeapAlloc
			stop := make(chan struct{})
			result := make(chan uint64)
			go func() {
				var peak uint64
				ticker := time.NewTicker(10 * time.Millisecond)
				defer ticker.Stop()
				for {
					select {
					case <-stop:
						result <- peak
						return
					case <-ticker.C:
						var sample runtime.MemStats
						runtime.ReadMemStats(&sample)
						peak = max(peak, sample.HeapAlloc)
					}
				}
			}()
			defer func() {
				close(stop)
				peak := <-result
				b.ReportMetric(float64(max(start, peak)-start)/(1<<20), "MiB-peak-heap")
			}()
			for i := 0; i < b.N; i++ {
				anim, err := RenderReviewed(strings.NewReader(pgn), opts, Annotations{}, analysis.Report{})
				if err != nil {
					b.Fatal(err)
				}
				if len(anim.Image) != 100 {
					b.Fatal(len(anim.Image))
				}
				if err = gif.EncodeAll(io.Discard, anim); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
