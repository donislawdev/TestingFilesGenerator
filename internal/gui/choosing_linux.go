//go:build cgo && linux && !android

package gui

import (
	"context"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// askTheSystem asks the file chooser portal of the desktop, with the window
// covered until it answers, and returns what it answered. Called beside the
// window: the portal may take seconds to start, and the answer comes when a
// person gives it.
//
// The window is covered because the chooser of a Linux desktop is another
// program's window. It does not hold this one still, and on some desktops it
// is not kept in front of it, so without a word here a person could press a
// button, see nothing happen, and not know the chooser is waiting behind. The
// cover says so, and Stop choosing closes that chooser and changes nothing
// here, which is the way out when it cannot be found. The cover also stands in
// the moment before the chooser appears, which on a desktop that starts its
// portal only when asked takes a while.
func askTheSystem(w fyne.Window, question chooser.Question) chooser.Answer {
	asked, stop := context.WithCancel(context.Background())
	defer stop()
	var withdraw func()
	fyne.DoAndWait(func() {
		withdraw = parts.Cover(w.Canvas(), text.ChooserWaiting(), text.ButtonStopChoosing(), stop)
	})
	got := chooser.Ask(asked, question)
	fyne.DoAndWait(withdraw)
	return got
}
