package kit

import (
	"strings"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// SearchBox is the name of the search box of a screen, for Go. A screen has one at most.
const SearchBox = "search"

// Searching is what a search box does: Type with every change of its text, Take when Enter
// is pressed in it and Down for the arrow that leads into the list under it.
type Searching struct {
	Type       func(string)
	Take, Down func()
}

// Search is a search box. It stands only over a list that is longer than a person sees at
// once.
func Search(at, empty, value string, do Searching) Element {
	box := ui.NewInput(ui.InputProps{Placeholder: empty, Value: value, OnChange: do.Type, OnCommit: func(string) { do.Take() }}).
		ID(at).AccessibleName(empty).Grow(1)
	box.Widget.OnKey = func(key ui.Key, with ui.Modifiers) bool {
		if key != ui.KeyDown || with != (ui.Modifiers{}) {
			return false
		}
		do.Down()
		return true
	}
	return Element{ui.NewInputGroup(
		paint(sizeSearch, size.control, func(r *ui.Renderer, b ui.Rect) {
			icon(r, ui.Rect{X: b.X + float64(GapM), Y: b.Y + (b.H-sizeIcon)/2, W: sizeIcon, H: sizeIcon}, "search", th.faint)
		}),
		box,
	).Height(ui.Px(size.control + float64(GapXS))).Fluid().NoShrink()}
}

// ListOf is the name of a list, for Go.
func ListOf(name string) string { return scrollOf + name }

// Keyboard is where what is typed in a window goes.
type Keyboard struct {
	on *Surface
	// givingBack says that it goes back to a control that was built again.
	givingBack bool
}

// At says that what is typed now goes to this control.
func (k *Keyboard) At(id string) bool { return k.on.tree.Focused() == id }

func (k *Keyboard) stand(id string) {
	if err := k.on.tree.Focus(id); err != nil {
		k.on.Failed(err)
	}
}

// holder is the control that has the keyboard, before it is built again.
type holder struct{ id, says string }

func holderIn(tree *ui.UI) holder {
	if w, there := tree.Lookup(tree.Focused()); there {
		return holder{w.ID, w.Text}
	}
	return holder{}
}

// giveBack gives the keyboard back to a control that was built again. One without a
// name of its own is known by its place, and what stands there now may be another
// one: it is the same when it says the same.
func (k *Keyboard) giveBack(h holder) {
	tree := k.on.tree
	if h.id == "" || tree.Focused() == h.id {
		return
	}
	w, there := tree.Lookup(h.id)
	if there && (w.Text == h.says || !strings.HasPrefix(h.id, "@")) {
		k.givingBack = true
		tree.RestoreFocus(h.id)
		k.givingBack = false
	}
}

// Search gives the keyboard to the search box of the screen, when it has one.
func (k *Keyboard) Search() { k.on.tree.FocusWidget(SearchBox) }

// Explain opens the help of the setting that has the keyboard. The Tab key goes back from
// there to the setting.
func (k *Keyboard) Explain() {
	at, _, _ := strings.Cut(strings.TrimPrefix(k.on.tree.Focused(), controlOf), valueOf)
	if _, there := k.on.tree.Lookup(HelpOf(at)); there {
		k.stand(HelpOf(at))
	}
}

// typed gives the keyboard to the search box when somebody starts to type away from it.
// The letter itself comes right after the key, so it is the first one in the box. No key
// is taken: whatever else it does still happens.
func (k *Keyboard) typed(key ui.Key, with ui.Modifiers) bool {
	at, there := k.on.tree.Lookup(k.on.tree.Focused())
	if isLetter(key, with) && !(there && takesLetters(at.Kind)) {
		k.Search()
	}
	return false
}

// isLetter says that a key is a letter, a digit or a sign: those have names of one
// character.
func isLetter(key ui.Key, with ui.Modifiers) bool {
	return len(key) == 1 && !with.Control && !with.Alt && !with.Meta
}

// takesLetters says that a letter means something to a control of this kind. A closed list
// goes to the choice that begins with it.
func takesLetters(kind ui.Kind) bool {
	return kind == ui.InputKind || kind == ui.TextareaKind || kind == ui.SelectKind
}

// entered marks what is in a box of one line when the keyboard comes to it, so that the next
// letter takes its place. A press of the mouse then puts the cursor where it was pressed, and
// a box that was only built again keeps its text as it is: somebody is typing in it.
func (k *Keyboard) entered(e ui.Event) {
	if e.Type != ui.Focus || k.givingBack {
		return
	}
	if box, there := k.on.tree.Lookup(e.ID); there && box.Kind == ui.InputKind {
		if err := k.on.tree.SetSelection(box.ID, 0, len([]rune(box.Text))); err != nil {
			k.on.Failed(err)
		}
	}
}
