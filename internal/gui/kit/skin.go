package kit

import (
	ui "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// thin is the look of the library with one change: what has the keyboard is
// marked by a fine line. The library draws its own mark three pixels wide around
// the control.
type thin struct{ ui.Skin }

// face is how every control of the window is drawn.
var face = func() ui.Skin {
	f, _ := skins.Lookup(skins.Borealis)
	return thin{f.Skin}
}()

// Skin is how the library draws its controls for this program.
func Skin() ui.Skin { return face }

// PaintsOnlyFromArguments lets the library copy what did not change from the last
// frame.
func (thin) PaintsOnlyFromArguments() { /* that it is there is the answer */ }

func (t thin) OwnsSelectionIndicator(k ui.Kind) bool {
	s, ok := t.Skin.(ui.SelectionIndicatorSkin)
	return ok && s.OwnsSelectionIndicator(k)
}

func (thin) DrawsLight() bool { return true }

// PaintFrame is a field that can be typed in. Its own edge takes the colour, so
// the field does not grow when it is clicked.
func (t thin) PaintFrame(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
	return t.ringed(r, w, s, t.Skin.PaintFrame)
}

func (t thin) PaintControl(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
	switch w.Kind {
	case ui.SelectKind:
		return t.ringed(r, w, s, t.Skin.PaintControl)
	case ui.ButtonKind, ui.DropdownKind, ui.ToggleKind, ui.ToggleGroupKind:
		return t.pressable(r, w, s)
	case ui.SwitchKind:
		return paintSwitch(r, w, s)
	default:
		return t.Skin.PaintControl(r, w, s)
	}
}

// ringed draws a control without the library's mark and puts ours on its edge.
func (thin) ringed(r *ui.Renderer, w *ui.Widget, s ui.ControlState, draw func(*ui.Renderer, *ui.Widget, ui.ControlState) bool) bool {
	on := s.Focused && !s.Disabled
	s.Focused = false
	kept := r.Theme
	defer func() { r.Theme = kept }()
	_, r.Theme.Input = th.outlined()
	if !draw(r, w, s) {
		return false
	}
	if on {
		c := r.Theme.Ring
		if s.Invalid {
			c = r.Theme.Destructive
		}
		r.Border(w.Bounds, r.Theme.Corner(ui.RadiusMD), th.ring(), c)
	}
	return true
}

func isMain(w *ui.Widget) bool {
	return w.Kind == ui.ButtonKind && (w.Variant == ui.Default || w.Variant == "")
}

func (t thin) pressable(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
	if w.Kind == ui.ButtonKind && w.Variant == ui.Link {
		return paintLink(r, w, s)
	}
	on := s.Focused && !s.Disabled
	s.Focused = false
	kept := r.Theme
	defer func() { r.Theme = kept }()
	if w.Variant == ui.Outline {
		fill, edge := th.outlined()
		// The library mixes a part of the ground into the edge, so it is told to mix
		// the edge with itself.
		r.Theme.Card, r.Theme.Border, r.Theme.Background = fill, edge, edge
	}
	if isMain(w) {
		if s.Disabled {
			return paintOff(r, w)
		}
		r.Theme.Primary, r.Theme.PrimaryForeground = th.button()
		if s.Hovered && !s.Pressed {
			// The library leaves a filled button as it is under the mouse. The
			// colour itself is lighter, because a veil would pale the words too.
			r.Theme.Primary = mix(r.Theme.Primary, ink{R: 255, G: 255, B: 255, A: 255}, 0.18)
		}
	}
	if !t.Skin.PaintControl(r, w, s) {
		return false
	}
	if s.Pressed && !s.Disabled && w.Variant != ui.Default {
		answer(r, w)
	}
	if on {
		// Outside a button, because a button can have the colour of the line.
		r.Border(w.Bounds.Inset(-2.5), r.Theme.Corner(ui.RadiusMD)+2.5, th.ring(), r.Theme.Ring)
	}
	return true
}

// answer shows that a button that is not filled feels a press. The library shows
// that of a filled one alone.
func answer(r *ui.Renderer, w *ui.Widget) {
	deep := ink{A: 60}
	if !th.Dark {
		deep.A = 22
	}
	r.Fill(w.Bounds, r.Theme.Corner(ui.RadiusMD), deep)
}

// paintLink is an action inside a sentence. Its words begin where the words over
// it do, and a line under them answers the mouse.
func paintLink(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
	b, c := w.Bounds, th.accent
	switch {
	case s.Disabled:
		c = th.faint
	case s.Pressed:
		c = mix(th.accent, th.card, 0.3)
	}
	wide, _ := r.Measure(w.Text, textBody, weightLabel)
	r.Text(b, w.Text, textBody, weightLabel, c, false)
	if s.Hovered && !s.Disabled {
		r.Fill(ui.Rect{X: b.X, Y: b.Y + b.H - 2, W: min(wide, b.W), H: 1}, 0, c)
	}
	if s.Focused && !s.Disabled {
		r.Border(b.Inset(-3), corner(th.control), th.ring(), r.Theme.Ring)
	}
	return true
}

// paintSwitch is a switch that is seen while it is off as well. The library gives one that
// is off the colour of the ground and a white knob, which on a light card is nothing.
func paintSwitch(r *ui.Renderer, w *ui.Widget, s ui.ControlState) bool {
	on := 0.0
	switch {
	case s.Progress != nil:
		on = max(0, min(1, s.Progress.Checked))
	case s.Checked:
		on = 1
	}
	r.WithOpacity(s.DisabledOpacity(faded), func() {
		b, round := w.Bounds, w.Bounds.H/2
		_, edge := th.outlined()
		if s.Hovered && !s.Disabled {
			edge = th.ink
		}
		r.Fill(b, round, mix(th.card, th.accent, on))
		r.Border(b, round, 1.5, mix(edge, th.accent, on))
		side := b.H - 2*knobRoom
		r.Fill(ui.Rect{X: b.X + knobRoom + (b.W-side-2*knobRoom)*on, Y: b.Y + knobRoom, W: side, H: side}, side/2, mix(edge, th.onAccent, on))
	})
	if s.Focused && !s.Disabled {
		r.Border(w.Bounds.Inset(-2.5), w.Bounds.H/2+2.5, th.ring(), r.Theme.Ring)
	}
	return true
}

// paintOff is the main button while it cannot be pressed: grey, so it does not
// look like one that can, and with words that can still be read.
func paintOff(r *ui.Renderer, w *ui.Widget) bool {
	round := r.Theme.Corner(ui.RadiusMD)
	r.Fill(w.Bounds, round, mix(th.card, th.ink, 0.08))
	r.Border(w.Bounds, round, 1, th.edge())
	_, word := insideButton(r, w)
	r.Text(word, w.Text, textBody, weightLabel, th.faint, true)
	return true
}
