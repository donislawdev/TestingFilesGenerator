// Package screens is what the window shows: where a person can be, what stands
// there, and what a press comes to.
//
// A screen reads the state in internal/front, puts parts of internal/gui/kit
// together and hands presses back to that state. It decides nothing about files
// itself, and it draws nothing itself.
package screens

import (
	"runtime/debug"
	"slices"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/assistants"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/ownfile"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// System is what the window asks the computer for.
type System interface {
	// Open hands an address to the browser. The program connects to nothing.
	Open(url string)
	// Show opens a folder in the file manager, or the folder of a file with the
	// file marked.
	Show(path string, file bool)
	Copy(text string, copied func())
	// AskFor lets the person choose a file or a folder. chosen hears nothing from somebody who
	// changed their mind.
	AskFor(w Wanted, chosen func(string))
	// Chosen is the look the person gave the window, Offered what there is to choose
	// from on this screen, and Choose puts another one on. App.Looked hears of it.
	Chosen() kept.Look
	Offered() kept.Sizes
	Choose(choices ...kept.Choice)
	// Busy says whether closing the window now would stop something.
	Busy(on bool)
	Close()
}

// Wants is what somebody is asked to choose.
type Wants int

const (
	// AFolder, AFile and ASet are there already. A set is a file that holds one.
	AFolder Wants = iota
	AFile
	ASet
	// ANewSet is a name to write a set under. The system asks before it hands over the name
	// of a file that is there.
	ANewSet
)

// Wanted is a question to the chooser of the system: its title, the word on its button,
// where it opens, and what a new file is called.
type Wanted struct {
	As                     Wants
	Title, Yes, From, Name string
}

// App is the program behind the window. All of it belongs to the window's
// thread.
type App struct {
	on   *kit.Surface
	sys  System
	work work
	at   string
	here *kit.Slot
	side *sidebar

	// The screens, and the same ones by the name of their mark.
	places
	all map[string]place
	// support asks for a donation, once.
	support support
	keep    *memo
	exit    exit
	sets    sets
	resume  resume
	// Assistants is where the permissions of AI assistants are, for a test. Without it
	// they are in the home folder, where the command line looks for them too.
	Assistants *assistants.Store
	// spare gives memory back once the window has been left alone.
	spare *time.Timer
}

// New is the program at its first screen. folder is where the files go until
// somebody chooses another one, and remembered the file with what the window remembers.
func New(folder string, remembered ownfile.File) *App {
	a := &App{at: words.PlaceCreate}
	a.on = kit.NewSurface(func() kit.Element { return kit.Frame(a.side.marks(), a.here.Tall()) })
	a.here = a.on.Slot(func() kit.Element { return a.open().screen() })
	a.work = work{jobs.New(a.on.Post, a.moved)}
	a.keep = newMemo(a.on, remembered)
	a.support.app, a.exit.app, a.sets.app, a.resume.app = a, a, a, a
	if chosen := a.keep.Now().Folder; chosen != "" {
		folder = chosen
	}
	a.places = places{create: newCreate(a, state.NewSet(folder)), presets: newPresets(a, state.NewReadymade(folder)), tools: newTools(a), found: newFound(a), help: &help{app: a}, settings: newSettings(a)}
	a.all = a.named()
	a.side = newSidebar(a)
	a.side.fit()
	a.on.Changed = a.settle
	a.resume.begin()
	return a
}

// Use gives the program the computer it runs on.
func (a *App) Use(sys System) { a.sys = sys }

// Surface is what the window draws.
func (a *App) Surface() *kit.Surface { return a.on }

// ---- what is remembered

// Look is how the window looked when it was closed last, and Looked hears what the person
// chose about it since.
func (a *App) Look() kept.Look { return a.keep.Now().Look }
func (a *App) Looked(choices ...kept.Choice) {
	a.keep.Change(func(k *kept.Kept) { k.Wear(choices...) })
}

// limited hears that runs may take another amount of memory from now on. What is set up
// already was worked out with the old one.
func (a *App) limited() {
	for _, m := range a.makers() {
		m.outlook.ask()
	}
}

// into sends the files of every screen to the folder a person chose on one of them.
func (a *App) into(folder string) {
	left := a.resume.of
	for _, m := range a.makers() {
		m.put(recipe.KeyOutputDir, folder)
	}
	// All of them have it, so it does not say which one the person left off with.
	a.resume.of = left
	a.keep.Change(func(k *kept.Kept) { k.Into(folder) })
}

// AskToClose is what closing the window comes to while something runs, and Finish ends
// what still goes on once the window is gone. stood is how large the person left it, or
// nothing when they never changed that.
func (a *App) AskToClose() { a.exit.ask() }
func (a *App) Finish(stood *kept.Window) {
	a.resume.leave()
	a.keep.finish(stood)
}

// ---- work

// moved hears of every job that began, went on or ended.
func (a *App) moved(j *jobs.Job) {
	a.exit.busy()
	if j.State == jobs.Ended {
		a.ended(j)
	}
	for _, m := range a.makers() {
		m.bar.moved(j)
	}
	a.found.moved()
	if a.work.Now() == nil {
		a.settle()
	}
}

func (a *App) ended(j *jobs.Job) {
	switch out := j.Outcome.(type) {
	case *results.Run:
		a.found.take(out)
		a.support.ended(out.Ending == results.Whole)
		if a.told(j) || a.found.tells(out) {
			a.on.Say(headline(out))
			return
		}
		a.on.Tell(toneOf(out), headline(out), out.Title)
	case *results.Removal:
		a.found.removed(out)
		for _, m := range a.makers() {
			m.bar.removed(out.Run)
		}
	}
}

// told says that the end of a job shows by itself on the screen it was started from.
func (a *App) told(j *jobs.Job) bool {
	return slices.ContainsFunc(a.makers(), func(m *making) bool { return m.bar.tells(j) })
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
	opening := a.resume.opening()
	a.spare = time.AfterFunc(spareAfter, func() {
		debug.FreeOSMemory()
		if opening {
			a.on.Post(a.resume.stood)
		}
	})
}
