package parts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// WithButton is something a person reads with a button about it at the right
// edge: one checksum of a result and Copy, one folder of a list and the button
// that takes it off. The words take the room the button leaves and wrap in it,
// and the button keeps its height beside words of several lines.
func WithButton(said fyne.CanvasObject, button *Button) fyne.CanvasObject {
	return container.NewBorder(nil, nil, nil, container.NewVBox(button), said)
}
