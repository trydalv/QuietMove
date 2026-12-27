package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

var errBusy = errors.New("the engine is busy")

// turns gives the engine to one request at a time. A review in the background
// steps aside as soon as the user needs the engine.
type turns struct {
	slot    chan struct{}
	mu      sync.Mutex
	waiting int                // Requests by the user that wait for the slot.
	stop    context.CancelFunc // Ends the background review, if one is running.
}

func newTurns() *turns { return &turns{slot: make(chan struct{}, 1)} }

// take waits for the engine on behalf of the user.
func (t *turns) take(ctx context.Context, patience time.Duration) (release func(), err error) {
	t.mu.Lock()
	t.waiting++
	if t.stop != nil {
		t.stop()
	}
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		t.waiting--
		t.mu.Unlock()
	}()
	timeout := time.NewTimer(patience)
	defer timeout.Stop()
	select {
	case t.slot <- struct{}{}:
		return func() { <-t.slot }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timeout.C:
		return nil, errBusy
	}
}

// borrow takes the engine only if nobody uses it or waits for it. The returned
// context ends when the user needs it.
func (t *turns) borrow(ctx context.Context) (borrowed context.Context, release func(), err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.waiting > 0 {
		return nil, nil, errBusy
	}
	select {
	case t.slot <- struct{}{}:
	default:
		return nil, nil, errBusy
	}
	borrowed, t.stop = context.WithCancel(ctx)
	return borrowed, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.stop()
		t.stop = nil
		<-t.slot
	}, nil
}
