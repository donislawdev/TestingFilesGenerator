package parts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Cover lays an ActionLine over the whole window and hands back what takes it
// off again. Until then nothing under it can be pressed: the window is
// dimmed, and a press anywhere but the line's button reaches nothing.
//
// It is for a wait the window cannot hold still by itself, where another
// program asks something on its behalf in a window of its own - the chooser
// of a Linux desktop, which does not keep this window from being pressed and
// may stand behind it. The line says what the window waits for, and its
// button is the way out when the other window cannot be found.
//
// Sized twice for the reason Tips.open is: a wrapping line knows the height
// it needs only once it knows its width.
func Cover(on fyne.Canvas, said, label string, do func()) (withdraw func()) {
	line, _ := ActionLine(said, label, do)
	cover := widget.NewModalPopUp(line, on)
	cover.Resize(fyne.NewSize(PromptWidth, cover.MinSize().Height))
	cover.Resize(fyne.NewSize(PromptWidth, cover.MinSize().Height))
	cover.Show()
	return cover.Hide
}
