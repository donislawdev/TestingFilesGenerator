//go:build cgo && windows

package gui

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
)

// askTheSystem asks the dialog of File Explorer and returns what it answered.
// Called beside the window: the dialog waits for a person, on a thread of its
// own (chooser.Ask).
//
// Nothing covers the window meanwhile. The dialog stands over it and Windows
// keeps the window still until the dialog closes, as it does for every
// program, so there is nothing to explain and nothing to press in the wrong
// place. A press in the moment before the dialog appears is the one choose
// refuses while a question stands.
func askTheSystem(_ fyne.Window, question chooser.Question) chooser.Answer {
	return chooser.Ask(question)
}
