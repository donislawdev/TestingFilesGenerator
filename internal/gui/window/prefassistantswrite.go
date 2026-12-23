package window

import (
	"sync"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
)

// permissionWriter writes what the AI assistants section changes, one change
// after another, on a worker of its own. It knows nothing of the toolkit.
//
// A change takes a few milliseconds and can take seconds: it waits its turn
// behind a terminal that is changing the same file, a program killed in the
// middle of a change holds that turn for three (assistants.Store.Change), and a
// folder can be on a disk that has to wake up first. On the thread that draws,
// that is a window that stands still.
type permissionWriter struct {
	store assistants.Store
	// written is told, on the worker, what came of the changes each time
	// nothing is left to write.
	written func(permissionOutcome)

	// mu orders the presses and the worker. In the shipped program only the
	// worker ever waits for it, and only while a press is put on the list.
	mu   sync.Mutex
	left []permissionChange
	// given is how many changes were put on the list so far, taken how many the
	// worker has taken off it, and shown how many the screen shows the end of.
	given, taken, shown int
	going               bool
	// writing is the worker, for whoever has to wait until it is done.
	writing sync.WaitGroup
}

// permissionChange is one press: the folder it opens, or what else it does to
// what the file allows.
type permissionChange struct {
	opens string
	edit  func(*assistants.Settings) error
}

// permissionOutcome is what the file allows once some changes were written, and
// what did not go as asked.
type permissionOutcome struct {
	// upTo is how many changes had been written when the file was read. A press
	// made since then makes this old news.
	upTo int
	set  assistants.Settings
	// unusable is why the file cannot be used, and failed why the last change
	// that did not take did not. ofFolder is whether that is because of the
	// folder it was to open.
	unusable, failed error
	ofFolder         bool
}

// permissionFailure is why the last change that did not take did not, until the
// next one is made. Only the thread that draws touches it.
type permissionFailure struct {
	why error
	// ofFolder is whether that is because of the folder it was to open, and
	// keptOpen whether the window stayed open for it.
	ofFolder, keptOpen bool
}

// put adds a change behind the ones still to be written.
func (w *permissionWriter) put(change permissionChange) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.left = append(w.left, change)
	w.given++
	if w.going {
		return
	}
	w.going = true
	w.writing.Go(w.work)
}

// ended is told that the first changes, as many as upTo, were written and read
// back, and says whether there are no others.
func (w *permissionWriter) ended(upTo int) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if upTo != w.given {
		return false
	}
	w.shown = upTo
	return true
}

// saving is whether the screen does not show the end of a change yet.
func (w *permissionWriter) saving() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.shown != w.given
}

func (w *permissionWriter) work() {
	var came permissionOutcome
	for change, more := w.next(&came); more; change, more = w.next(&came) {
		if ofFolder, err := w.write(change); err != nil {
			came.failed, came.ofFolder = err, ofFolder
		}
	}
	came.set, came.unusable = w.store.Load()
	w.written(came)
}

// next takes the oldest change off the list and counts it, or says there is none
// and the worker goes.
func (w *permissionWriter) next(came *permissionOutcome) (permissionChange, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.left) == 0 {
		w.going = false
		return permissionChange{}, false
	}
	change := w.left[0]
	w.left = w.left[1:]
	w.taken++
	came.upTo = w.taken
	return change, true
}

// write does one change, and says why it could not and whether that is because
// of the folder.
//
// The folder is asked about before the turn to change the file is taken. The
// disk it is on may be slow to answer, and a turn held that long is taken for
// one left behind by a program that was killed.
func (w *permissionWriter) write(change permissionChange) (ofFolder bool, err error) {
	edit := change.edit
	if change.opens != "" {
		folder, err := w.store.Folder(change.opens)
		if err != nil {
			return true, err
		}
		edit = func(set *assistants.Settings) error { *set = set.With(folder); return nil }
	}
	// Over what the file says now and not over what the screen showed, since
	// tfg mcp may have written it meanwhile. A file that cannot be used counts
	// as nothing allowed, and a press is the permission given again.
	_, err = w.store.Change(func(set assistants.Settings, _ error) (assistants.Settings, error) {
		err := edit(&set)
		return set, err
	})
	return false, err
}
