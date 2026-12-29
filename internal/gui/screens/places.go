package screens

import (
	"slices"

	guide "github.com/donislawdev/TestingFilesGenerator/internal/front/help"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/icon"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// place is a screen a person can be at. What the window has for all of them, which is the
// rail, the keys and the help, asks the one that is open and knows none by name.
type place interface {
	screen() kit.Element
	// topic is the page of the help about the screen as it is now.
	topic() guide.ID
	// start, preview and copy are what the keys for that do here.
	start()
	preview()
	copy()
}

// quiet is a screen where those keys do nothing.
type quiet struct{}

func (quiet) start()   { /* nothing is made here */ }
func (quiet) preview() { /* and so there is nothing to look at before */ }
func (quiet) copy()    { /* nor a command that would make it */ }

// places are the screens there are.
type places struct {
	create   *create
	found    *found
	help     *help
	settings *settings
}

func (p places) named() map[string]place {
	return map[string]place{words.PlaceCreate: p.create, words.PlaceResults: p.found, words.PlaceHelp: p.help, words.PlaceSettings: p.settings}
}

// makers are the screens files are made on.
func (p places) makers() []*making { return []*making{p.create.making} }

// open is the screen the person is at.
func (a *App) open() place { return a.all[a.at] }

// railOf is the strip on the left. A new screen is a new mark here, and a key of its own
// in Keys.
func (a *App) railOf() kit.Rail {
	return kit.Rail{Logo: kit.Logo(icon.PNG), Here: func() string { return a.at }, Busy: a.work.busy,
		Upper: []kit.Place{
			{Icon: iconMake, Name: words.PlaceCreate, Tip: words.TipCreate, Keys: "Ctrl+1", Go: a.goTo(words.PlaceCreate)},
			{Icon: "history", Name: words.PlaceResults, Tip: words.TipResults, Keys: "Ctrl+2", Go: a.goTo(words.PlaceResults)},
		},
		Lower: []kit.Place{
			{Icon: "settings", Name: words.PlaceSettings, Tip: words.TipSettings, Keys: words.KeySettings, Go: a.settings.open},
			{Icon: "help", Name: words.PlaceHelp, Tip: words.TipHelp, Keys: words.KeyHelp, Go: a.help.open},
			{Icon: "heart", Name: words.PlaceDonate, Tip: text.DetailDonate(), Red: true, Away: true, Go: func() { a.sys.Open(text.SupportURL) }},
			{Icon: "github", Name: words.PlaceGitHub, Tip: text.DetailGitHub(), Away: true, Go: func() { a.sys.Open(text.RepositoryURL) }},
		},
	}
}

func (a *App) marks() kit.Rail {
	r := a.rail
	if a.on.Low() {
		// Every screen keeps its place, and the pages in the browser give way. The help
		// leads to them as well.
		r.Lower = slices.DeleteFunc(slices.Clone(r.Lower), func(p kit.Place) bool { return p.Away })
	}
	return r
}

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
		{words.KeySettings, words.DoesSettings, a.settings.open},
		{keyCreate, words.DoesMake, func() { a.open().start() }},
		{keyPreview, words.DoesPreview, func() { a.open().preview() }},
		{keyCopy, words.DoesCopy, func() { a.open().copy() }},
		{keyStop, words.DoesStop, a.work.stop},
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
