package screens

import (
	guide "github.com/donislawdev/TestingFilesGenerator/internal/front/help"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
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
	save()
}

// quiet is a screen where those keys do nothing.
type quiet struct{}

func (quiet) start()   { /* nothing is made here */ }
func (quiet) preview() { /* and so there is nothing to look at before */ }
func (quiet) copy()    { /* nor a command that would make it */ }
func (quiet) save()    { /* nor settings to keep */ }

// places are the screens there are.
type places struct {
	create   *create
	presets  *presets
	tools    *tools
	found    *found
	help     *help
	settings *settings
}

func (p places) named() map[string]place {
	return map[string]place{words.PlaceCreate: p.create, words.PlacePresets: p.presets, words.PlaceTools: p.tools, words.PlaceResults: p.found, words.PlaceHelp: p.help, words.PlaceSettings: p.settings}
}

// makers are the screens files are made on.
func (p places) makers() []*making { return []*making{p.create.making, p.presets.making} }

// open is the screen the person is at.
func (a *App) open() place { return a.all[a.at] }

// Go opens a screen. The one before it is let go of, and what a person typed
// there is in the state behind it.
func (a *App) Go(place string) {
	a.at = place
	for _, m := range a.makers() {
		if m.on.name() == place {
			m.outlook.back()
		}
	}
	a.here.Swap()
	if place == words.PlaceCreate && a.create.parts.choosing {
		a.create.parts.gallery.search()
	}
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
		{words.KeyExplain, words.DoesExplain, a.on.Keyboard.Explain},
		{keyToCreate, words.DoesCreate, a.goTo(words.PlaceCreate)},
		{keyToPresets, words.DoesPresets, a.presets.open},
		{keyToTools, words.DoesTools, a.tools.open},
		{keyToResults, words.DoesResults, a.goTo(words.PlaceResults)},
		{words.KeySettings, words.DoesSettings, a.settings.open},
		{words.KeyCollapse, words.DoesCollapse, a.side.collapse},
		{words.KeyAdd, words.DoesAdd, a.create.parts.more},
		{keyCreate, words.DoesMake, func() { a.open().start() }},
		{keyPreview, words.DoesPreview, func() { a.open().preview() }},
		{keyCopy, words.DoesCopy, func() { a.open().copy() }},
		{words.KeyNew, words.DoesNew, a.create.parts.anew},
		{words.KeySave, words.DoesSave, func() { a.open().save() }},
		{words.KeyOpen, words.DoesOpen, a.sets.open},
		{keyStop, words.DoesStop, a.stop},
	}
	for i, k := range all {
		all[i].Do = a.unlessAsked(k.Do)
	}
	return all
}

// stop ends what is going. On the screen of tools that is the tool, and never a run of files
// that nobody sees there. A gallery that is open is in front of the run, so it closes first.
func (a *App) stop() {
	parts := a.create.parts
	switch {
	case a.at == words.PlaceTools:
		a.tools.work.stop()
	case a.at == words.PlaceCreate && parts.choosing && parts.gallery.close():
	default:
		a.work.stop()
	}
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
	keyToCreate  = "Ctrl+1"
	keyToPresets = "Ctrl+2"
	keyToTools   = "Ctrl+3"
	keyToResults = "Ctrl+4"

	keyCreate  = "Ctrl+Enter"
	keyPreview = "Ctrl+P"
	keyCopy    = "Ctrl+Shift+C"
	keyStop    = "Escape"
)
