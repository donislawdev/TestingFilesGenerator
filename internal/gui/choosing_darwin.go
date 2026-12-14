//go:build cgo && darwin && !ios

package gui

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
)

// askTheSystem asks the open panel of AppKit on the toolkit's thread, which on
// macOS is the main thread, the only one AppKit shows a panel from, and
// returns what it answered. Called beside the window, which waits for it.
//
// Nothing covers the window meanwhile, and nothing has to. The panel runs on
// that thread until it closes, so the window waits for it as every program's
// window waits for a panel shown that way, and no press reaches it.
func askTheSystem(_ fyne.Window, question chooser.Question) chooser.Answer {
	var got chooser.Answer
	fyne.DoAndWait(func() { got = chooser.Ask(question) })
	return got
}
