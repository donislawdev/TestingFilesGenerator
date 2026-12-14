package parts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// UndoLine is what stands where the last press changed a list, until the next
// change to it: what the press did, and Undo, which puts back what it changed.
//
// Instead of a question before removing, which the audit of 2026-12-01 weighed
// (UX-GUI-007 in docs/UX-AUDIT-GUI-2026-12-01.md): a question makes every
// press of Remove answer it to protect the rare one that was a slip, and Undo
// costs a press only to the slip.
//
// On a panel's surface, so the place the batch stood stays visible and Undo
// sits at its right edge, about where Remove was. The words wrap and stand
// level with the middle of the button, as BesideFields holds a button level
// with the boxes beside it.
//
// The button comes back as well, for the screen to freeze with its form
// while a run owns it (FreezeWith).
func UndoLine(said string, undo func()) (fyne.CanvasObject, *Button) {
	return ActionLine(said, text.ButtonUndo(), undo)
}

// ActionLine is a sentence and the one button that answers it, laid as
// UndoLine lays them: the words wrap and stand level with the middle of the
// button at the right edge, on a panel's surface. UndoLine is one, and Cover
// lays one over the whole window.
func ActionLine(said, label string, do func()) (fyne.CanvasObject, *Button) {
	line := NewQuietText(said)
	line.Wrapping = fyne.TextWrapWord
	middle := container.NewVBox(layout.NewSpacer(), line, layout.NewSpacer())
	button := NewButton(Secondary, label, do)
	back := ButtonRow(button)
	return container.NewStack(panelSurface(), Padded(Inset, container.NewBorder(nil, nil, nil, back, Padded(TabInset, middle)))), button
}
