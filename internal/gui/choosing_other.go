//go:build cgo && !windows && !(linux && !android) && !(darwin && !ios)

package gui

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
)

// askTheSystem answers Unanswered, so every question goes to the toolkit's
// own chooser: this build is for a system the window is not released for, and
// asks no chooser of the system.
func askTheSystem(_ fyne.Window, _ chooser.Question) chooser.Answer {
	return chooser.Answer{Outcome: chooser.Unanswered}
}
