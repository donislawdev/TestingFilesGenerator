package jobs

import (
	"context"
	"time"
)

// Latest answers a question that changes while somebody types: what would these
// settings make. Only the newest question matters, so an older one is dropped,
// and one is worked on at a time, however fast the typing is.
type Latest struct {
	post func(func())
	// after is how long the typing has to rest before the work begins.
	after time.Duration
	// turn lets one worker through. A question that is already being worked on
	// stops at its next file, and the one after it waits here rather than beside
	// it.
	turn   chan struct{}
	cancel context.CancelFunc
}

// NewLatest is a place for one question that begins once it has rested.
func NewLatest(post func(func()), after time.Duration) *Latest {
	return &Latest{post: post, after: after, turn: make(chan struct{}, 1),
		cancel: func() { /* no question has been asked yet */ }}
}

// Ask drops the question before this one and works on this one. work runs beside
// the surface, and the function it hands back runs on its thread, unless another
// question came in the meantime.
func (l *Latest) Ask(work func(ctx context.Context) (then func())) {
	l.cancel()
	ctx, cancel := context.WithCancel(context.Background())
	rested := time.AfterFunc(l.after, func() { l.answer(ctx, work) })
	l.cancel = func() { cancel(); rested.Stop() }
}

// answer runs on a goroutine of the clock.
func (l *Latest) answer(ctx context.Context, work func(ctx context.Context) (then func())) {
	select {
	case <-ctx.Done():
		return
	case l.turn <- struct{}{}:
	}
	defer func() { <-l.turn }()
	defer fell(l.post)
	if ctx.Err() != nil {
		return
	}
	then := work(ctx)
	l.post(func() {
		if ctx.Err() == nil {
			then()
		}
	})
}

// Forget drops the question, so that nothing answers it any more.
func (l *Latest) Forget() { l.cancel() }
