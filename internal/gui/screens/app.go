// Package screens is what the window shows: where a person can be, what stands
// there, and what a press comes to.
//
// A screen reads the state in internal/front, puts parts of internal/gui/kit
// together and hands presses back to that state. It decides nothing about files
// itself, and it draws nothing itself.
package screens

import (
	"errors"
	"runtime/debug"
	"slices"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/icon"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
)

// System is what the window asks the computer for.
type System interface {
	// Open hands an address to the browser. The program connects to nothing.
	Open(url string)
	// Show opens a folder in the file manager, or the folder of a file with the
	// file marked.
	Show(path string, file bool)
	Copy(text string, copied func())
	AskFolder(title, yes, from string, chosen func(string))
	// Busy says whether closing the window now would stop something.
	Busy(on bool)
	Close()
}

// App is the program behind the window. All of it belongs to the window's
// thread.
type App struct {
	on    *kit.Surface
	sys   System
	queue *jobs.Queue
	at    string
	here  *kit.Slot
	rail  kit.Rail

	create *create
	found  *found
	help   *help
	// support asks for a donation, once.
	support support
	// screens are the places a person can be at.
	screens map[string]func() kit.Element
	// keep is what the window remembers from one start to the next.
	keep *kept.Keeper
	// spare gives memory back once the window has been left alone.
	spare *time.Timer
	// closing says that the window goes as soon as the work has stopped.
	closing bool
}

// New is the program at its first screen. folder is where the files go until
// somebody says otherwise, and remembered the file with what the window remembers.
func New(folder string, remembered ownfile.File) *App {
	a := &App{at: words.PlaceCreate}
	a.on = kit.NewSurface(func() kit.Element { return kit.Frame(a.marks(), a.here.Tall()) })
	a.here = a.on.Slot(a.screen)
	a.queue = jobs.New(a.on.Post, a.moved)
	a.keep = kept.NewKeeper(remembered, a.on.Post, a.forgetful)
	a.support.app = a
	a.create, a.found, a.help = newCreate(a, state.NewSet(folder)), newFound(a), &help{app: a}
	a.screens = map[string]func() kit.Element{words.PlaceCreate: a.create.screen, words.PlaceResults: a.found.screen, words.PlaceHelp: a.help.screen}
	a.rail = kit.Rail{Logo: kit.Logo(icon.PNG), Here: func() string { return a.at }, Busy: a.busy,
		Upper: []kit.Place{
			{Icon: iconMake, Name: words.PlaceCreate, Tip: words.TipCreate, Keys: "Ctrl+1", Go: a.goTo(words.PlaceCreate)},
			{Icon: "history", Name: words.PlaceResults, Tip: words.TipResults, Keys: "Ctrl+2", Go: a.goTo(words.PlaceResults)},
		},
		Lower: []kit.Place{
			{Icon: "help", Name: words.PlaceHelp, Tip: words.TipHelp, Keys: words.KeyHelp, Go: a.help.open},
			{Icon: "heart", Name: words.PlaceDonate, Tip: text.DetailDonate(), Red: true, Away: true, Go: func() { a.sys.Open(text.SupportURL) }},
			{Icon: "github", Name: words.PlaceGitHub, Tip: text.DetailGitHub(), Away: true, Go: func() { a.sys.Open(text.RepositoryURL) }},
		},
	}
	a.on.Marks(len(a.rail.Upper) + len(a.rail.Lower))
	a.on.Changed = a.settle
	return a
}

// maker is this program as the one that makes the files.
func maker() state.Maker { return state.Maker{Program: "tfg-gui"} }

// forgetful tells that what the window remembers could not be read or written.
func (a *App) forgetful(err error) {
	path := core.Shown(a.keep.Path())
	switch {
	case errors.Is(err, kept.ErrUnusable):
		a.on.Tell(kit.Careful, words.SettingsUnusable, words.FixSettings(path))
	case errors.Is(err, kept.ErrUnopened):
		a.on.Tell(kit.Careful, words.SettingsUnusable, words.OpenSettings(path))
	case errors.Is(err, ownfile.ErrNoHome):
		a.on.Tell(kit.Careful, words.SettingsUnsaved, words.NoHomeForSettings)
	default:
		a.on.Tell(kit.Careful, words.SettingsUnsaved, words.CheckSettingsFolder(path))
	}
}

// Finish ends what still goes on once the window is gone.
func (a *App) Finish() { a.keep.Finish() }

// Use gives the program the computer it runs on.
func (a *App) Use(sys System) { a.sys = sys }

// Surface is what the window draws.
func (a *App) Surface() *kit.Surface { return a.on }

func (a *App) marks() kit.Rail {
	r := a.rail
	if a.on.Low() {
		// Every screen keeps its place, and the pages in the browser give way. The help
		// leads to them as well.
		r.Lower = slices.DeleteFunc(slices.Clone(r.Lower), func(p kit.Place) bool { return p.Away })
	}
	return r
}

func (a *App) screen() kit.Element { return a.screens[a.at]() }

// Go opens a screen. The one before it is let go of, and what a person typed
// there is in the state behind it.
func (a *App) Go(place string) {
	a.at = place
	a.here.Swap()
	a.settle()
}

func (a *App) goTo(place string) func() { return func() { a.Go(place) } }

// again builds the open screen once more, for a change that moves its parts.
func (a *App) again() { a.here.Fill() }

// Keys are the presses that work on every screen. None of them reaches past a
// question: the toolkit keeps the mouse and Tab in it, and knows nothing of these.
func (a *App) Keys() []Key {
	all := []Key{
		{words.KeyHelp, words.DoesHelp, a.help.toggle},
		{"Ctrl+1", words.DoesCreate, a.goTo(words.PlaceCreate)},
		{"Ctrl+2", words.DoesResults, a.goTo(words.PlaceResults)},
		{keyCreate, words.DoesMake, a.create.bar.start},
		{keyPreview, words.DoesPreview, a.create.outlook.show},
		{keyCopy, words.DoesCopy, a.create.bar.copy},
		{keyStop, words.DoesStop, a.stop},
	}
	for i, k := range all {
		all[i].Do = a.unlessAsked(k.Do)
	}
	return all
}

func (a *App) unlessAsked(do func()) func() {
	return func() {
		if !a.on.Asked() {
			do()
		}
	}
}

// Key is one press, what it does in a sentence of the help, and what it does.
type Key struct {
	Keys, Does string
	Do         func()
}

const (
	keyCreate  = "Ctrl+Enter"
	keyPreview = "Ctrl+P"
	keyCopy    = "Ctrl+Shift+C"
	keyStop    = "Escape"
)

// ---- work

// moved hears of every job that began, went on or ended.
func (a *App) moved(j *jobs.Job) {
	now := a.queue.Now()
	a.sys.Busy(now != nil)
	if j.State == jobs.Ended {
		a.ended(j)
	}
	a.create.bar.moved(j)
	a.found.moved()
	if now == nil {
		a.settle()
	}
}

func (a *App) ended(j *jobs.Job) {
	switch out := j.Outcome.(type) {
	case *results.Run:
		a.found.take(out)
		if out.Ending == results.Whole {
			a.support.made(out)
		}
		if a.create.bar.tells(j) || a.found.tells(out) {
			a.on.Say(headline(out))
			return
		}
		a.on.Tell(toneOf(out), headline(out), out.Title)
	case *results.Removal:
		a.found.removed(out)
		a.create.bar.removed(out.Run)
	}
}

// stage is which work is on and how much waits behind it. As long as it is the same
// one, all that changes is how far the work is, and the buttons beside that are left
// as they are. A button that is built again under a finger never hears the finger go
// up, and this happens ten times a second.
type stage struct {
	job    *jobs.Job
	state  jobs.State
	behind int
}

func (a *App) stage() stage {
	now := a.queue.Now()
	if now == nil {
		return stage{}
	}
	return stage{now, now.State, len(a.queue.Behind())}
}

// busy is the thin bar under a place of the rail.
func (a *App) busy() (string, float64) {
	now := a.queue.Now()
	if now == nil {
		return "", 0
	}
	return words.PlaceResults, max(0.02, now.Progress.Share())
}

// stops is the button that ends the work that is going.
func (a *App) stops(now *jobs.Job) kit.Element {
	p := kit.Press{Name: buttonStop, Word: words.Stop, Icon: "media-stop", Tip: words.TipStop, Keys: "Esc", Do: func() { a.queue.Stop(now) }}
	if now.Deletes {
		p.Tip = words.TipStopDelete
	}
	if now.State == jobs.Stopping {
		p.Word = words.StoppingNow
	}
	return kit.Button(p).Off(now.State == jobs.Stopping)
}

func (a *App) stop() {
	if now := a.queue.Now(); now != nil {
		a.queue.Stop(now)
	}
}

// AskToClose is what closing the window comes to while something runs. Once a person
// said yes there is nothing more to ask: the window goes when the work has stopped, and
// no answer would keep it.
func (a *App) AskToClose() {
	if a.closing {
		return
	}
	ask := kit.Ask{Title: words.CloseAsk, Body: words.CloseBody, Yes: words.CloseYes, No: words.CloseNo, Do: a.close}
	if now := a.queue.Now(); now != nil && now.Deletes {
		ask.Title, ask.Body, ask.No = words.CloseDeleting, words.CloseDeletingBody, words.CloseDeletingNo
	}
	a.on.Ask(ask)
}

// close stops the work and waits for it beside the window, so the file that is
// being written is whole or gone and the manifest lists what is there.
func (a *App) close() {
	a.closing = true
	wait := a.queue.Close()
	go func() {
		wait()
		a.on.Post(a.sys.Close)
	}()
}

// ---- memory

// spareAfter is how long the window is left alone before what it does not need
// is given back to the system.
const spareAfter = 1500 * time.Millisecond

// settle gives back the memory a screen took to build. A screen is let go of when
// another one opens, but Go keeps the room it had for the next one, and a window
// that stands open all day has no next one.
func (a *App) settle() {
	if a.spare != nil {
		a.spare.Stop()
	}
	a.spare = time.AfterFunc(spareAfter, debug.FreeOSMemory)
}
