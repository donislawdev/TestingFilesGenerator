package host

import (
	"strings"
	"sync"
	"sync/atomic"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
)

// end is what a person is told when there is no window to tell it in.
type end struct {
	title string
	// begun says that the window came up.
	begun atomic.Bool
	once  sync.Once
}

// alert says why there is no window, in a dialog of the system. The first line is the
// cause, and what follows it is for whoever repairs the program: it is on the standard
// error already.
//
// The dialog has a thread of its own. On the thread of the window it would keep
// that window's messages going, and a window that has just broken would break again
// under it. It is shown once: whatever breaks meanwhile waits for it.
func (e *end) alert(err error) {
	e.once.Do(func() {
		read := make(chan struct{})
		go func() {
			defer close(read)
			chooser.Alert(e.title, e.why(err))
		}()
		<-read
	})
}

// why is an error of the library as a person reads it: a window that never came up
// is another matter than one that broke.
func (e *end) why(err error) string {
	cause, _, _ := strings.Cut(strings.TrimSpace(err.Error()), "\n")
	cause = core.ShownText(strings.TrimPrefix(cause, "panic error: "))
	if !e.begun.Load() {
		return words.DidNotStart(cause, needs)
	}
	return words.LastWords(cause)
}
