package host

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/chooser"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// desk is what the window asks the computer for: its browser, its file manager,
// its clipboard and its choosers.
type desk struct {
	o     Options
	app   *application.App
	frame *application.WebviewWindow
	// choosing says that a chooser is open.
	choosing bool
}

func (d *desk) failed(err error) {
	if err != nil {
		fmt.Fprintln(d.o.Errors, err)
	}
}

// tell says in the window that the system did not do what a button asked of it.
func (d *desk) tell(title, body string, err error) {
	if err == nil {
		return
	}
	d.failed(err)
	d.o.Surface.Post(func() { d.o.Surface.Tell(kit.Careful, title, body) })
}

// Open hands an address to the browser of the system. The program itself connects
// to nothing.
func (d *desk) Open(url string) {
	go func() { d.tell(words.BrowserDidNotOpen, url, d.app.Browser.OpenURL(url)) }()
}

// Show opens a folder in the file manager, or the folder of a file with the file
// marked, where the system can mark one.
func (d *desk) Show(path string, file bool) {
	go func() {
		// Asked first, so a folder that was moved away is said to be gone. A file
		// manager would open another place without a word.
		_, err := os.Stat(path)
		if err == nil {
			err = d.openFolder(path, file)
		}
		d.tell(words.FolderDidNotOpen, words.DidNotOpen(core.Shown(path)), err)
	}()
}

// Copy puts a text on the clipboard. copied hears of it on the window's thread
// once it is there.
func (d *desk) Copy(text string, copied func()) {
	go func() {
		if !d.app.Clipboard.SetText(text) {
			d.tell(words.NotCopied, words.ClipboardBusy, errClipboard)
			return
		}
		d.o.Surface.Post(copied)
	}()
}

var errClipboard = errors.New("the clipboard did not take the text")

// AskFolder asks for a folder in the window every other program of this computer
// asks in. chosen hears it on the window's thread, and hears nothing from a
// person who changed their mind.
func (d *desk) AskFolder(title, yes, from string, chosen func(string)) {
	d.ask(chooser.Question{Kind: chooser.Folder, Title: title, In: from}, yes, chosen)
}

// AskFile is the same for a file that is there.
func (d *desk) AskFile(title, yes, from string, chosen func(string)) {
	d.ask(chooser.Question{Kind: chooser.File, Title: title, In: from}, yes, chosen)
}

func (d *desk) ask(q chooser.Question, yes string, chosen func(string)) {
	if d.choosing {
		return
	}
	d.choosing = true
	answered := func(path string) {
		d.choosing = false
		if path != "" {
			chosen(path)
		}
	}
	go func() {
		// Beside the window: a path may name a share that is not there, and the
		// system can take seconds to say so.
		path := d.pathFrom(chooser.Question{Kind: q.Kind, Title: q.Title, In: core.NearestFolder(q.In), Parent: d.parent()}, yes)
		d.o.Surface.Post(func() { answered(path) })
	}()
}

// pathFrom is what a person chose, or nothing.
func (d *desk) pathFrom(q chooser.Question, yes string) string {
	if got := askTheSystem(q); got.Outcome == chooser.Chosen {
		return got.Path
	}
	// The system showed none, which is Linux without a portal, or macOS, where a panel
	// is shown from the thread of the window alone and the library goes there by itself.
	folder := q.Kind == chooser.Folder
	path, err := d.app.Dialog.OpenFile().CanChooseDirectories(folder).CanChooseFiles(!folder).CanCreateDirectories(folder).
		SetTitle(q.Title).SetButtonText(yes).SetDirectory(q.In).PromptForSingleSelection()
	if err != nil && !strings.Contains(err.Error(), changedTheirMind) {
		d.tell(words.NothingChosen, words.ChooserFailed, err)
	}
	return path
}

// changedTheirMind is how the library's own chooser on Windows says that a person
// closed it. It is the one answer it has no other sign for, and there is nothing to
// tell that person.
const changedTheirMind = "cancelled by user"
