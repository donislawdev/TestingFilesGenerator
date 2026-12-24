package parts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// Takes is what a path box holds: a folder, a file, or either.
//
// Declared once, on the box, and read by everything that puts a path into it:
// the picker beside it opens for that kind, and a folder or a file dropped onto
// the window lands only in a box that takes it. Two declarations - which picker
// and what a drop may bring - would be two answers to one question, and the
// copy is the one that drifts.
type Takes int

// The two kinds of path, and both. Nought is a box that takes no path at all,
// which is every box that is not a path box.
const (
	TakesFolder Takes = 1 << iota
	TakesFile
	TakesEither = TakesFolder | TakesFile
)

// Holds says whether a box that takes these takes a path of that kind.
func (t Takes) Holds(kind Takes) bool { return kind != 0 && t&kind == kind }

// Pickers opens the picker for each kind of path, beside the path from, and
// calls back with the path picked, or with nothing when the person changed
// their mind - which leaves the box as it was.
type Pickers struct {
	Folder, File func(from string, chosen func(string))
}

// NewPathBox is a box for a path with a button beside it that opens a picker.
//
// Typing a path is fine when you have one to hand and hopeless when you do not,
// so the box carries a way to browse to one. The box stays editable: a picker
// that replaced typing would take away pasting a path somebody sent you, which
// is how most of these get filled in.
//
// A box that takes a folder or a file has a button for each, because the picker
// of no system offers both at once. A list of paths (NewPathList) is the same
// box with a line for every path.
//
// One box and one button for every path on every screen, so a path field looks
// and behaves the same whatever it names (GUI rule 2). Moved here from the
// window on 2026-11-14 so that it is a part the catalogue draws and the box can
// say what it takes.
func NewPathBox(box *Entry, takes Takes, pickers Pickers) *fyne.Container {
	box.takes = takes
	if box.PlaceHolder == "" {
		box.SetPlaceHolder(pathHint(box))
	}
	switch {
	case takes == TakesEither:
		return container.NewBorder(nil, nil, nil, Column(GapTight,
			pickFor(box, text.ButtonChooseFile(), pickers.File),
			pickFor(box, text.ButtonChooseFolder(), pickers.Folder)), box)
	case box.many:
		return container.NewBorder(nil, nil, nil, Column(GapTight, pickFor(box, text.ButtonChoose(), pickers.Folder)), box)
	case takes == TakesFolder:
		return container.NewBorder(nil, nil, nil, pickFor(box, text.ButtonChoose(), pickers.Folder), box)
	}
	return container.NewBorder(nil, nil, nil, pickFor(box, text.ButtonChoose(), pickers.File), box)
}

// pickFor is a button that opens a picker for a box, beside the last path the
// box holds.
func pickFor(box *Entry, says string, choose func(from string, chosen func(string))) *Button {
	var pick *Button
	pick = NewButton(Secondary, says, func() {
		pick.Disable()
		from := ""
		if held := PathsIn(box); len(held) > 0 {
			from = held[len(held)-1]
		}
		choose(from, func(path string) { answered(box, pick, path) })
	})
	return pick
}

// answered is the picker's answer reaching its box. The button is off from
// the press until then: finding the folder to open in can take seconds on a
// share that is not there, and a second press meanwhile opened a second
// picker (review of #276). A box frozen in between belongs to a run, which
// gives the button back when it thaws the form, and a path picked then would
// change a box the run is not reading - so nothing is taken.
func answered(box *Entry, pick *Button, path string) {
	if box.Disabled() {
		return
	}
	pick.Enable()
	if path != "" {
		PutPaths(box, []string{path})
	}
}

// pathHint is what an empty path box says, which is also the one place on the
// screen that tells somebody a folder or a file can be dropped there.
//
// A list of files alone would be told it takes folders as well. No tool has one,
// and the day one does it gets a sentence of its own here.
func pathHint(box *Entry) string {
	switch {
	case box.many && box.takes == TakesFolder:
		return text.HintDropFolders()
	case box.many:
		return text.HintDropEither()
	case box.takes == TakesFolder:
		return text.HintDropFolder()
	}
	return text.HintDropFile()
}

// PathTarget is a path box on a screen, with the field it stands in.
type PathTarget struct {
	Field *Field
	Box   *Entry
	Takes Takes
	// Many says the box holds a list of paths.
	Many bool
}

// PathTargets is every path box among the fields of a screen, in the order
// they were built - which is the order they stand on the screen.
//
// Read from the registry every time rather than kept, because the registry is
// what a screen rebuilds: the Tools tab draws the boxes of whichever tool is
// chosen, and a list kept from before would point at boxes no longer there.
// A function rather than a method, because Fields stands at its ceiling of
// methods.
func PathTargets(s *Fields) []PathTarget {
	var out []PathTarget
	for _, f := range s.list {
		out = append(out, pathBoxesOf(f)...)
	}
	return out
}

// pathBoxesOf is the path boxes under one field, which is one box or none on
// every screen today.
func pathBoxesOf(f *Field) []PathTarget {
	var out []PathTarget
	for _, box := range boxesIn(f.Control) {
		if box.takes != 0 {
			out = append(out, PathTarget{Field: f, Box: box, Takes: box.takes, Many: box.many})
		}
	}
	return out
}
