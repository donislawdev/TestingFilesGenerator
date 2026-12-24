package parts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Entry is a box to type in that does not swallow this window's own shortcuts.
//
// It exists because of a measurement in the toolkit source rather than a
// preference, and the measurement is worth carrying: a keyboard shortcut is
// delivered to the FOCUSED widget if that widget can take shortcuts at all, and
// only reaches the canvas when nothing is focused - internal/driver/glfw
// window.go asks whether the focused object can take shortcuts and gives it the
// shortcut when it can.
// widget.Entry can take them, its handler holds Copy, Cut, Paste, Select all,
// Undo and Redo, and an unknown one returns without a word - fyne.ShortcutHandler
// TypedShortcut, "if !ok { return }".
//
// So on a screen that is a form, the keyboard is almost always in a box, and a
// shortcut registered on the canvas would never arrive. Ctrl+Enter would do
// nothing exactly when somebody has just finished typing, which is the moment
// they would press it.
//
// What this does NOT do is second guess the toolkit. Everything widget.Entry
// knows about is handed straight to it. Only a desktop.CustomShortcut is passed
// on, and an Entry never registers one of those - the toolkit builds them for
// key combinations it has no meaning for, which is exactly what ours are.
type Entry struct {
	widget.Entry

	// onOurs is where a shortcut goes when this box has no use for it. Set by
	// the screen, because the screen is what knows the canvas.
	onOurs func(fyne.Shortcut)

	// reports and counts are the two things a field does when this box
	// changes - tell the screen under which address, and count the bytes into
	// which caption. Wired once and re-pointed on every registration, see
	// wiredOnce in fields.go.
	reports wiredOnce[string]
	counts  wiredOnce[*ByteCount]
	// shows is the rows a change of this box shows and hides, for a number or
	// a text other settings depend on - see applying.
	shows wiredOnce[*applying]

	// ring is the edge a field draws round this box when the keyboard is in it
	// or a run refused it, so a box carries the same 2 px mark as the menu and
	// the switch beside it rather than only the toolkit's own 1 px border -
	// which came out at 2.0 against the resting border, under the 3.0 a state
	// is held to (O207). Nil until a field wires one, which is every field the
	// box stands in.
	ring *Ring

	// takes is the kind of path this box holds, set by NewPathBox, and nought
	// for every box that holds something else. See PathTargets.
	takes Takes
	// many says the box holds a list of paths, one on a line, and done is the
	// list the last run finished with. See PutPaths.
	many bool
	done string
}

// NewEntry builds one.
func NewEntry() *Entry {
	e := &Entry{}
	e.ExtendBaseWidget(e)
	return e
}

// useRing takes the edge a field draws round this box. The box keeps its own
// toolkit border at rest - the ring stays invisible until the keyboard arrives
// or a run refuses the box - so there is one line round it in every state and
// the ring is the 2 px one that says something has changed.
func (e *Entry) useRing(r *Ring) { e.ring = r }

// FocusGained draws the ring as well as letting the box do its own thing.
func (e *Entry) FocusGained() {
	e.Entry.FocusGained()
	if e.ring != nil {
		e.ring.Focus(true)
	}
}

// FocusLost takes the ring away again.
func (e *Entry) FocusLost() {
	e.Entry.FocusLost()
	if e.ring != nil {
		e.ring.Focus(false)
	}
}

// CreateRenderer is the toolkit's own, with the border of a box switched off
// drawn quieter than the border at rest. See quietWhenOff.
func (e *Entry) CreateRenderer() fyne.WidgetRenderer {
	return quietWhenOff{WidgetRenderer: e.Entry.CreateRenderer(), entry: e}
}

// quietWhenOff recolours the border of a box switched off for a run.
//
// The toolkit draws that border in the disabled ink it also writes the value
// in (fyne v2.8.1 widget/entry.go, Refresh: the border and the text both read
// ColorNameDisabled) - an ink bright enough to read, and so an edge BRIGHTER
// than the box has at rest: measured on 2026-09-24, #7F7F85 switched off
// against #4E4E55 at rest. The form is switched off for every run, so every
// run it read as more outlined than the form you can type in.
//
// Recoloured at the source rather than covered. Laying the field's ring over
// it was tried first and measured: the toolkit's border stands inside the box,
// a pixel off the ring's line, and the bright one still showed beside the
// dark. The border is the one rectangle the renderer strokes. The value keeps
// the toolkit's disabled ink, which is what keeps it readable.
type quietWhenOff struct {
	fyne.WidgetRenderer
	entry *Entry
}

func (q quietWhenOff) Refresh() {
	q.WidgetRenderer.Refresh()
	if !q.entry.Disabled() {
		return
	}
	for _, o := range q.Objects() {
		if edge, ok := o.(*canvas.Rectangle); ok && edge.StrokeWidth > 0 {
			edge.StrokeColor = PaletteColour(theme.ColorNameSeparator, theme.VariantDark)
			edge.Refresh()
		}
	}
}

// PassShortcutsTo says where a shortcut this box has no use for should go.
//
// Called with the canvas rather than resolved from the widget, because
// CanvasForObject answers nil until the box has been laid out - and a shortcut
// pressed before the first layout is a shortcut silently lost.
func (e *Entry) PassShortcutsTo(onOurs func(fyne.Shortcut)) { e.onOurs = onOurs }

// TypedShortcut hands the toolkit what the toolkit understands, and passes on
// what only this window does.
func (e *Entry) TypedShortcut(shortcut fyne.Shortcut) {
	if _, ours := shortcut.(*desktop.CustomShortcut); ours && e.onOurs != nil {
		e.onOurs(shortcut)
		return
	}
	e.Entry.TypedShortcut(shortcut)
}

// TypedKey passes Escape on and hands everything else to the box.
//
// Escape needs its own path because the toolkit never turns it into a shortcut:
// a key becomes one only when a modifier is held - internal/driver/glfw
// window.go, "shortcut == nil && modifier != 0" - so Escape alone arrives here
// as an ordinary key and would stop.
//
// It is passed on as a shortcut all the same, so that the window has ONE place
// where a key means something rather than a shortcut table and a key table that
// have to agree.
//
// Nothing is swallowed: widget.Entry has no use for Escape, measured rather
// than assumed - its TypedKey handles the arrows, Return, Backspace, Delete and
// the rest, and Escape is not among them.
func (e *Entry) TypedKey(event *fyne.KeyEvent) {
	if event != nil && event.Name == fyne.KeyEscape && e.onOurs != nil {
		e.onOurs(&desktop.CustomShortcut{KeyName: fyne.KeyEscape})
		return
	}
	e.Entry.TypedKey(event)
}
