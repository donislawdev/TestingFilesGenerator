//go:build cgo

package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/storage"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
)

// Choosing a file or a folder asks the chooser of the system first, the
// window every other program on the computer opens for it (internal/gui/
// chooser, docs/SYSTEM-CHOOSER-2026-12-14.md), and the toolkit's own chooser
// when the system has none to show or ends the question without a person.
// How the system is asked, and what this window does meanwhile, is in the
// file of each system: choosing_windows.go, choosing_darwin.go,
// choosing_linux.go and choosing_other.go.

func (d desktop) ChooseDirectory(from string, chosen func(string)) {
	d.choose(chooser.Question{Kind: chooser.Folder, Title: text.ChooserFolder()}, from, chosen)
}

func (d desktop) ChooseFile(from string, chosen func(string)) {
	d.choose(chooser.Question{Kind: chooser.File, Title: text.ChooserFile()}, from, chosen)
}

// recipePatterns are the names a recipe is offered under. A recipe is YAML,
// and a file under any other name is still reached under every file.
var recipePatterns = []string{"*.yaml", "*.yml"}

func (d desktop) ChooseRecipe(from string, chosen func(string)) {
	d.choose(chooser.Question{Kind: chooser.File, Title: text.ChooserRecipe(),
		Sorts:      []chooser.Sort{{Name: text.ChooserRecipes(), Patterns: recipePatterns}},
		Everything: text.ChooserAnyFile()}, from, chosen)
}

// choose asks question over this window, starting near from, the path the box
// that asked holds, and hands chosen the path chosen, or nothing when the
// person changed their mind, on the toolkit's thread.
//
// The folder to start in is looked for beside the window, because a box may
// name a share that is not there and the system can take seconds to say so.
// The chooser of the system is given the nearest folder that is there, and
// reads it itself. The toolkit's own reads it on the window's thread, so it
// is given one only when it is small enough (showBeside).
//
// While a question stands a second press asks nothing. A chooser takes a
// moment to appear, and on Windows the window cannot be pressed only once it
// has, so a press in between would open a second one over the first. The
// second press is answered with nothing at once, as a person changing their
// mind is, so the button that turned itself off for it comes back.
func (d desktop) choose(question chooser.Question, from string, chosen func(string)) {
	if *d.choosing {
		chosen("")
		return
	}
	*d.choosing = true
	question.Parent = parentOf(d.Window)
	// Beside the window, and written out here rather than in a method of its
	// own, so the guard over the window's thread reads this body.
	go func() {
		question.In = core.NearestFolder(from)
		got := askTheSystem(d.Window, question)
		fyne.Do(func() { d.answered(got, question.Kind, from, chosen) })
	}()
}

// answered ends a question on the window's thread: chosen hears the path, or
// nothing when the person changed their mind, and a question the system did
// not answer is asked again in the toolkit's chooser.
func (d desktop) answered(got chooser.Answer, kind chooser.Kind, from string, chosen func(string)) {
	*d.choosing = false
	if got.Outcome != chooser.Chosen {
		d.chooseInTheToolkit(kind, from, chosen)
		return
	}
	chosen(got.Path)
}

// parentOf is the window a chooser stands over, as the system names it: the
// window handle on Windows and the X11 window on Linux. Nothing on Wayland,
// which names a window to no other program the toolkit speaks to, and nothing
// on macOS, whose panel waits on the thread that draws rather than over one
// window.
func parentOf(w fyne.Window) uintptr {
	switch c := nativeContext(w).(type) {
	case driver.WindowsWindowContext:
		return c.HWND
	case driver.X11WindowContext:
		return c.WindowHandle
	}
	return 0
}

// chooseInTheToolkit asks in the toolkit's own chooser, the one the window had
// before it asked the system: when the system shows none, which is Windows
// Server without its desktop or Linux without a portal, and when it answers
// with an address the toolkit's chooser could not read either.
func (d desktop) chooseInTheToolkit(kind chooser.Kind, from string, chosen func(string)) {
	if kind == chooser.Folder {
		showBeside(dialog.NewFolderOpen(pickedFolder(chosen), d.Window), from)
		return
	}
	showBeside(dialog.NewFileOpen(func(file fyne.URIReadCloser, err error) {
		chosen(pickedPath(file, err))
	}, d.Window), from)
}

// pickedFolder hands chosen the folder the toolkit's picker answered with.
//
// Nothing chosen and nothing to say. Cancelling a picker is an ordinary
// answer rather than a failure, and an error here is the toolkit failing to
// read a directory - which the field the person can still type into makes
// survivable. A folder chosen goes in the system's spelling, the same text a
// drop of this folder puts in the box - see window.PathOf.
func pickedFolder(chosen func(string)) func(fyne.ListableURI, error) {
	return func(dir fyne.ListableURI, err error) {
		if err != nil || dir == nil {
			chosen("")
			return
		}
		chosen(window.PathOf(dir))
	}
}

// showBeside shows a picker in the folder nearest to from, the path its box
// holds, or where the toolkit opens one when the box is empty or names nothing
// on a disk that is there.
//
// The folder is looked for on a worker and the picker shown from the
// interface thread after it, for the reason choose gives.
func showBeside(picker *dialog.FileDialog, from string) {
	go func() {
		start := folderNearest(from)
		fyne.Do(func() { showAt(picker, start) })
	}()
}

// pickerListsAtMost is the most entries a folder may hold for a picker to
// open in it: about 120 ms of listing on the interface thread at 60 us an
// entry, measured on 2026-12-02 (core.PickerStart).
const pickerListsAtMost = 2000

// folderNearest is the folder a picker opens in for from as the toolkit names
// one (core.PickerStart), or nil for the toolkit's own start. A folder found
// and gone before the toolkit asked about it is refused, and leaves that
// start too.
func folderNearest(from string) fyne.ListableURI {
	dir := core.PickerStart(from, pickerListsAtMost)
	if dir == "" {
		return nil
	}
	start, err := storage.ListerForURI(storage.NewFileURI(dir))
	if err != nil {
		return nil
	}
	return start
}

// showAt shows the picker in start, or where it opens by itself for nil.
func showAt(picker *dialog.FileDialog, start fyne.ListableURI) {
	if start != nil {
		picker.SetLocation(start)
	}
	picker.Show()
}

// pickedPath is the path of the file the toolkit's picker handed over, or
// nothing, with the reader closed either way. The picker hands back the file
// already opened for reading, and a tool opens it again itself - it has to, to
// see whether it is a file at all before reading - so only the path goes on.
//
// Closed whenever one is handed over, error or not: the toolkit's rule is that
// a reader which is not nil is the callback's to close (fyne v2.8.1,
// dialog/file.go:871). Its own file reader hands back a wrapper with nothing
// open inside when the open failed (internal/repository/file.go:337), so no
// handle leaked before 2026-09-30 - the order follows the rule rather than
// that detail, which a review of #157 asked for.
func pickedPath(file fyne.URIReadCloser, err error) string {
	if file == nil {
		return ""
	}
	_ = file.Close()
	if err != nil {
		return ""
	}
	return window.PathOf(file.URI())
}
