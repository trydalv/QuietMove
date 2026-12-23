package analysis

import (
	"context"
	"sync"
	"time"
)

// Each analyzer owns at most one idle variation process. A checked-out
// process belongs exclusively to its request until the search completes.
type variationWorker struct {
	mu    sync.Mutex
	idle  *uciSession
	timer *time.Timer
}

func (w *variationWorker) take() *uciSession {
	w.mu.Lock()
	defer w.mu.Unlock()
	u := w.idle
	if u != nil {
		w.timer.Stop()
		w.idle = nil
	}
	return u
}

func (w *variationWorker) put(u *uciSession) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.idle != nil {
		u.close()
		return
	}
	w.idle = u
	var timer *time.Timer
	timer = time.AfterFunc(20*time.Second, func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.timer == timer && w.idle == u {
			w.idle = nil
			u.close()
		}
	})
	w.timer = timer
}

func (a *Analyzer) variationSearch(ctx context.Context, command string, read func([]string)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	u := a.worker.take()
	if u != nil {
		interrupt := context.AfterFunc(ctx, u.interrupt)
		err := u.exchange("ucinewgame\nisready", "readyok", func([]string) {})
		if err == nil {
			err = u.exchange(command, "bestmove", read)
			if interrupt() && err == nil && ctx.Err() == nil {
				a.worker.put(u)
				return nil
			}
			u.close()
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		interrupt()
		u.close()
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	process, cancel := context.WithCancel(context.Background())
	stop := context.AfterFunc(ctx, cancel)
	fresh, err := startEngine(process, a.path, a.cfg, 3)
	if err != nil {
		stop()
		cancel()
		return err
	}
	freshClose := fresh.close
	fresh.close = func() { cancel(); freshClose() }
	err = fresh.exchange(command, "bestmove", read)
	if stop() && err == nil && ctx.Err() == nil {
		a.worker.put(&fresh)
		return nil
	}
	fresh.close()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}
