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
	// taken is how many changes the worker has taken off the list so far.
	taken int
	going bool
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

// permissionPresses is how the changes made on the screen went, as far as the
// screen has been told. Only the thread that draws touches it.
type permissionPresses struct {
	// made is how many there were, and shown how many of them the screen shows
	// the end of. Between the two a change is being written.
	made, shown int
	// failed is why the last change that did not take did not, until the next
	// one is made, and ofFolder whether that is because of the folder it was to
	// open. keptOpen is whether the window stayed open for it.
	failed             error
	ofFolder, keptOpen bool
}

// oneMore is told a change was made. What was said about the one before it goes.
func (p *permissionPresses) oneMore() {
	*p = permissionPresses{made: p.made + 1, shown: p.shown}
}

// ended is told what came of some changes, and says whether there are no others.
func (p *permissionPresses) ended(o permissionOutcome) bool {
	if o.failed != nil {
		p.failed, p.ofFolder = o.failed, o.ofFolder
	}
	if o.upTo != p.made {
		return false
	}
	p.shown = o.upTo
	return true
}

// saving is whether a change is still being written.
func (p *permissionPresses) saving() bool { return p.shown != p.made }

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
