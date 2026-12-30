// Package hand uses the window the way a person does: it presses what can be
// seen, types into a field and reads what is there.
//
// The guards use it on a window that is not on any screen, and the probes on one
// that is. The program itself does not have it.
package hand

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// Hand is a hand on one window. All of it belongs to the window's thread.
type Hand struct {
	tree *ui.UI
	// area is the window of a hand that has no real one, and clock its time.
	area  ui.Rect
	clock time.Duration
}

// On is a hand on a window that is on the screen.
func On(s *kit.Surface) *Hand { return &Hand{tree: s.Tree()} }

// Without makes a window of a size without putting it on a screen, and a hand on
// it. text is the size of the letters, where 1 is 100%.
func Without(s *kit.Surface, width, height, text float64) (*Hand, error) {
	h := &Hand{tree: ui.NewUI(), area: ui.Rect{W: width, H: height}}
	if err := h.tree.SetTextScale(text); err != nil {
		return nil, err
	}
	s.Attach(h.tree)
	s.Fit(width, height)
	as, err := newLetters(h.tree)
	if err != nil {
		return nil, err
	}
	h.tree.MeasureWidget = as.measure
	if err := h.tree.AddTree(s.Content()); err != nil {
		return nil, err
	}
	return h, h.Settle()
}

// aFrame is how much time passes between two frames.
const aFrame = 16 * time.Millisecond

// Settle runs what was asked for and puts everything in its place, until there is
// nothing left to do. A window on a screen does it by itself.
func (h *Hand) Settle() error {
	if h.area.W == 0 {
		return nil
	}
	for range 200 {
		// A window on a screen is drawn between two turns too, when what a press
		// changed is not yet built again. Every row in view is asked for here, as
		// drawing it does.
		h.tree.AccessibilityTree()
		more := h.tree.Flush()
		h.clock += aFrame
		h.tree.Update(h.clock)
		if err := h.tree.Layout(h.area); err != nil {
			return err
		}
		if !more {
			return nil
		}
	}
	return errors.New("the window never comes to rest")
}

// Thing is something on the screen.
type Thing struct {
	ID, Name, Says string
	Role           string
	Off, On, Wrong bool
	// Field holds what is typed in it.
	Value string
	At    ui.Rect
}

// Things is what a person sees, or hears from a screen reader, from the top to
// the bottom.
func (h *Hand) Things() []Thing {
	var out []Thing
	for _, n := range h.tree.AccessibilityTree() {
		if n.Offscreen || n.VisibleBounds.W < 1 || n.VisibleBounds.H < 1 {
			continue
		}
		t := Thing{ID: n.WidgetID, Name: n.Name, Says: n.Description, Role: string(n.Role), Off: n.Disabled, Wrong: n.Invalid, At: n.VisibleBounds,
			On: n.Checked == ui.AccessibilityTrue || n.Selected == ui.AccessibilityTrue || n.Pressed == ui.AccessibilityTrue}
		if n.Text != nil {
			t.Value = n.Text.Value
		}
		out = append(out, t)
	}
	return out
}

// Sees says whether a text is on the screen, on its own or inside another one.
func (h *Hand) Sees(text string) bool {
	return slices.ContainsFunc(h.Things(), func(t Thing) bool { return strings.Contains(t.Name, text) || strings.Contains(t.Value, text) })
}

// Heard is what a screen reader was told to read out, the first thing first.
func (h *Hand) Heard() []string {
	var out []string
	for _, a := range h.tree.AccessibilityAnnouncements(0) {
		out = append(out, a.Text)
	}
	return out
}

// Find is the first thing with a name, on the screen or in the code. A name that no
// thing has is looked for at the beginning of names.
func (h *Hand) Find(name string, roles ...ui.AccessibilityRole) (Thing, error) {
	all := h.Things()
	fits := func(t Thing) bool { return len(roles) == 0 || slices.Contains(roles, ui.AccessibilityRole(t.Role)) }
	for _, same := range []func(Thing) bool{
		func(t Thing) bool { return t.Name == name },
		func(t Thing) bool { return t.ID == name },
		func(t Thing) bool { return strings.HasPrefix(t.Name, name) },
	} {
		if i := slices.IndexFunc(all, func(t Thing) bool { return fits(t) && same(t) }); i >= 0 {
			return all[i], nil
		}
	}
	var there []string
	for _, t := range all {
		if fits(t) {
			there = append(there, strconv.Quote(t.Name))
		}
	}
	return Thing{}, fmt.Errorf("there is no %q on the screen, only %s", name, strings.Join(there, ", "))
}

// Press presses a button, a tile, a row or a tab with the mouse.
func (h *Hand) Press(name string) error {
	t, err := h.Find(name, pressable...)
	if err != nil {
		return err
	}
	if t.Off {
		return fmt.Errorf("%q cannot be pressed now", name)
	}
	return h.At(t.At.X+t.At.W/2, t.At.Y+t.At.H/2)
}

var pressable = []ui.AccessibilityRole{ui.AccessibilityButton, ui.AccessibilityCheckbox, ui.AccessibilityRadio, ui.AccessibilitySwitch, ui.AccessibilityLink,
	ui.AccessibilityTab, ui.AccessibilityMenuItem, ui.AccessibilityMenuItemRadio, ui.AccessibilityComboBox, ui.AccessibilityListItem, ui.AccessibilityRow, ui.AccessibilityCell}

var typeable = []ui.AccessibilityRole{ui.AccessibilityTextField, ui.AccessibilityTextArea, ui.AccessibilitySpinButton}

// Pressable is what can be pressed now, and Fields what can be typed into.
func (h *Hand) Pressable() []Thing { return h.of(pressable) }
func (h *Hand) Fields() []Thing    { return h.of(typeable) }

func (h *Hand) of(roles []ui.AccessibilityRole) []Thing {
	return slices.DeleteFunc(h.Things(), func(t Thing) bool { return t.Off || !slices.Contains(roles, ui.AccessibilityRole(t.Role)) })
}

// At presses a place of the window.
func (h *Hand) At(x, y float64) error {
	h.tree.PointerMove(x, y)
	h.tree.PointerDown(x, y)
	h.tree.PointerUp(x, y)
	return h.Settle()
}

// Twice presses a place twice before the window is drawn again, the way a quick hand
// does on a slow computer.
func (h *Hand) Twice(x, y float64) error {
	h.tree.PointerMove(x, y)
	for range 2 {
		h.tree.PointerDown(x, y)
		h.tree.PointerUp(x, y)
	}
	return h.Settle()
}

// Star presses the star of a tile, which makes its format a favorite.
func (h *Hand) Star(name string) error {
	t, err := h.Find(name, pressable...)
	if err != nil {
		return err
	}
	return h.At(kit.OnStar(t.At))
}

// Hold presses something and keeps the button of the mouse down until letGo. A person
// does so for about a tenth of a second, and the window goes on meanwhile.
func (h *Hand) Hold(name string) (letGo func() error, err error) {
	t, err := h.Find(name, pressable...)
	if err != nil {
		return nil, err
	}
	x, y := t.At.X+t.At.W/2, t.At.Y+t.At.H/2
	h.tree.PointerMove(x, y)
	h.tree.PointerDown(x, y)
	return func() error {
		h.tree.PointerUp(x, y)
		return h.Settle()
	}, nil
}

// Point puts the mouse over something, without pressing.
func (h *Hand) Point(name string) error {
	t, err := h.Find(name)
	if err != nil {
		return err
	}
	h.tree.PointerMove(t.At.X+t.At.W/2, t.At.Y+t.At.H/2)
	return h.Settle()
}

// Type puts a text into a field in place of what is there.
func (h *Hand) Type(name, text string) error {
	t, err := h.Find(name, typeable...)
	if err != nil {
		return err
	}
	if err := h.tree.Focus(t.ID); err != nil {
		return err
	}
	if err := h.tree.SetSelection(t.ID, 0, len([]rune(t.Value))); err != nil {
		return err
	}
	if text == "" {
		h.tree.KeyDown(ui.KeyBackspace, false)
	} else {
		h.tree.TextInput(text)
	}
	return h.Settle()
}

// Key presses a key of the keyboard, and Tab goes to the next control.
func (h *Hand) Key(k ui.Key, shift bool) error {
	h.tree.KeyDown(k, shift)
	h.tree.KeyUp(k, shift)
	return h.Settle()
}

// Write types a text on the keyboard, whatever has it. Each letter is a key that goes down,
// then the text it stands for, as a system hands them over.
func Write(h *Hand, text string) error {
	for _, letter := range text {
		key := ui.Key(strings.ToLower(string(letter)))
		if letter == ' ' {
			key = ui.KeySpace
		}
		h.tree.KeyDown(key, false)
		h.tree.TextInput(string(letter))
		h.tree.KeyUp(key, false)
		if err := h.Settle(); err != nil {
			return err
		}
	}
	return nil
}

// Focused is the name of what has the keyboard.
func (h *Hand) Focused() string { return h.tree.Focused() }

// Roll turns the wheel over a place.
func (h *Hand) Roll(name string, by float64) error {
	w, there := h.tree.Lookup(name)
	if !there {
		return fmt.Errorf("there is no %q to roll", name)
	}
	if err := h.tree.ScrollTo(w.ID, 0, w.ScrollY+by); err != nil {
		return err
	}
	return h.Settle()
}

// Reach rolls a place down until something with a name is seen. What is below the
// edge of the window is not there for a person either.
func (h *Hand) Reach(place, name string) error {
	if _, there := h.tree.Lookup(place); !there {
		return fmt.Errorf("there is no %q to roll", place)
	}
	for was := -1.0; ; {
		if _, err := h.Find(name); err == nil {
			return nil
		}
		w, there := h.tree.Lookup(place)
		if !there || w.ScrollY == was {
			return fmt.Errorf("%q is nowhere in %q", name, place)
		}
		was = w.ScrollY
		if err := h.Roll(place, max(h.area.H/3, 60)); err != nil {
			return err
		}
	}
}

// Tree is the window itself, for what a hand has no word for.
func (h *Hand) Tree() *ui.UI { return h.tree }
