//go:build darwin && !ios && cgo

package guard

import (
	"testing"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
)

// AppKit shows a panel from the main thread alone, and made anywhere else one
// crashes the program or never answers. So the panel of macOS is asked on the
// window's thread, and asked anywhere else it answers Unanswered at once, which
// the window says on the screen (internal/gui/chooser/panel_darwin.go).
//
// Asked here from a goroutine of its own. The main thread belongs to the
// goroutine that runs the tests of this package, so a
// goroutine started here is never on it. Ten seconds without an answer is a
// panel shown, or a thread stuck in AppKit, either of which is the check gone.
func TestThePanelOfMacOSIsNotShownOffTheMainThread(t *testing.T) {
	answered := make(chan chooser.Answer, 1)
	go func() { answered <- chooser.Ask(chooser.Question{Kind: chooser.File, Title: "Choose a file"}) }()
	select {
	case got := <-answered:
		if got.Outcome != chooser.Unanswered {
			t.Fatalf("asked off the main thread, the panel answered %+v - want Unanswered, so the window says there is no chooser", got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("asked off the main thread, the panel has not answered in ten seconds: a panel was made off the main thread")
	}
}
