package photofit

import (
	"context"
	"sync"
)

// room is how much memory the photos may take together. Sixteen photos of fifty
// million pixels, one to a processor, would take more than most machines have.
//
// The queue the engine writes files through (internal/engine/parallel.go) is the
// same idea for work that was planned: it knows every file and what it takes
// before the first is begun, and gives turns by that. How large a photo is comes
// from the photo, so this one gives room to whoever asks and fits.
type room struct {
	mu    sync.Mutex
	freed *sync.Cond
	all   int64
	left  int64
}

// newRoom is room for so many bytes, nought being no limit.
func newRoom(all int64) *room {
	r := &room{all: all, left: all}
	r.freed = sync.NewCond(&r.mu)
	return r
}

// take waits until there is room. False is a photo that would not fit in an
// empty one, or a stop that came while it waited.
func (r *room) take(ctx context.Context, n int64) bool {
	if r.all <= 0 {
		return true
	}
	if n > r.all {
		return false
	}
	// Somebody waiting is woken by a stop as well.
	defer context.AfterFunc(ctx, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.freed.Broadcast()
	})()
	r.mu.Lock()
	defer r.mu.Unlock()
	for r.left < n && ctx.Err() == nil {
		r.freed.Wait()
	}
	if ctx.Err() != nil {
		return false
	}
	r.left -= n
	return true
}

func (r *room) give(n int64) {
	if r.all <= 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.left += n
	r.freed.Broadcast()
}
