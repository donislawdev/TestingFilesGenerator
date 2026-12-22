package window

import (
	"sync"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
)

// permissionWriter writes what the AI assistants section changes, one change
// after another, on a worker of its own. It knows nothing of the toolkit.
//
// A change takes a few milliseconds and can take seconds: it waits its turn
// behind a terminal that is changing the same file, and a program killed in the
// middle of a change holds that turn for three (assistants.Store.Change). On
// the thread that draws, that is a window that stands still.
type permissionWriter struct {
	store assistants.Store
	// written is told, on the worker, each time nothing is left to write.
	written func()

	// mu orders the presses and the worker. In the shipped program only the
	// worker ever waits for it, and only while a press is put on the list.
	mu    sync.Mutex
	left  []permissionChange
	going bool
	// failed is why the last change that did not take did not, until somebody
	// asks.
	failed error
	// writing is the worker, for whoever has to wait until it is done.
	writing sync.WaitGroup
}

// permissionChange is one press: what it does to what the file allows.
type permissionChange func(*assistants.Settings) error

// put adds a change behind the ones still to be written.
func (w *permissionWriter) put(change permissionChange) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.left = append(w.left, change)
	if w.going {
		return
	}
	w.going = true
	w.writing.Go(w.work)
}

func (w *permissionWriter) work() {
	for change := w.next(); change != nil; change = w.next() {
		// Over what the file says now and not over what the screen showed, since
		// tfg mcp may have written it meanwhile. A file that cannot be used
		// counts as nothing allowed, and a press is the permission given again.
		_, err := w.store.Change(func(set assistants.Settings, _ error) (assistants.Settings, error) {
			err := change(&set)
			return set, err
		})
		if err != nil {
			w.mu.Lock()
			w.failed = err
			w.mu.Unlock()
		}
	}
	w.written()
}

// next is the oldest change left, or nil when there is none and the worker goes.
func (w *permissionWriter) next() permissionChange {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.left) == 0 {
		w.going = false
		return nil
	}
	change := w.left[0]
	w.left = w.left[1:]
	return change
}

// atWork is whether a change is still to be written.
func (w *permissionWriter) atWork() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.going
}

// wentWrong is why the last change that did not take did not, said once.
func (w *permissionWriter) wentWrong() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	failed := w.failed
	w.failed = nil
	return failed
}
