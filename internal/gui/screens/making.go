package screens

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// making is what every screen that makes files has beside its form: what the files will
// be, and the bar that makes them. It asks the settings behind the form, and knows
// neither a set nor a ready-made one by name.
type making struct {
	app *App
	of  state.Source
	on  former

	outlook *outlook
	bar     *bar
	// wrong is what is wrong with the settings and shown to be.
	wrong state.Wrong
	// listing says that the files stand in place of the form, each with all there is to
	// know about it.
	listing bool
	// file is where these settings were saved last, or read from, and turn counts the
	// settings that took the place of others.
	file string
	turn int
	// sound are the settings as they last made sense.
	sound *recipe.Document
	*lately
}

// former is the screen around that: the form of what is made.
type former interface {
	// name is the place of the screen, and ready says that its form is open, so that
	// there is something to make.
	name() string
	ready() bool
	// show puts everything that hangs on the settings on the screen again, and lead opens
	// the box at an address.
	show()
	lead(at string)
	// looked hears what the first files will be.
	looked(look state.Look)
}

func newMaking(a *App, of state.Source, on former) *making {
	m := &making{app: a, of: of, on: on, lately: newLately(a.on)}
	m.outlook, m.bar = newOutlook(m), newBar(m)
	return m
}

func (m *making) start()   { m.bar.start() }
func (m *making) preview() { m.outlook.toggle() }
func (m *making) copy()    { m.bar.copy() }
func (m *making) save()    { m.app.sets.save(m) }

// stands hears that other settings are on the screen now, and which file they are from.
func (m *making) stands(file string) {
	m.file = file
	m.turn++
}

// here says that the person looks at the form, so a press means what is on it.
func (m *making) here() bool { return m.app.at == m.on.name() && m.on.ready() }

// beside is a screen with a form: what stands on the left of it, the form, and what it
// will give where there is room for that.
func (m *making) beside(left *kit.Slot, form kit.Element) kit.Element {
	body := []kit.Element{left.Narrow(), form}
	if m.app.on.Room() >= kit.Usual {
		body = append(body, m.outlook.slot.Narrow())
	}
	return kit.Workbench(kit.Beside(kit.GapL, body...).Grow(), m.bar.slot.Element())
}

// fill puts the list and the bar on the screen again.
func (m *making) fill() {
	m.outlook.slot.Fill()
	m.bar.slot.Fill()
}

// put is a new value of a setting, from the form, from the list or from the bar.
func (m *making) put(at, value string) {
	m.of.Put(at, value)
	m.wrong = m.of.Forgive(m.wrong, at)
	m.typed()
	m.changed()
	m.on.show()
}

// changed is a change of the settings: what the bar says about a run is over, and the
// files are worked out again.
func (m *making) changed() {
	m.app.resume.of = m
	m.bar.forget()
	m.outlook.ask()
}

// judged hears what the engine makes of the settings, which is nothing wrong or why it
// does not take them.
func (m *making) judged(refused error) {
	m.wrong = m.of.Place(refused)
	m.on.show()
}

// refused says that something is wrong with the settings, and leads to it.
func (m *making) refused() bool {
	if m.outlook.refused == nil || !m.here() {
		return false
	}
	m.judged(m.outlook.refused)
	m.toWrong()
	return true
}

// toWrong opens the first box that holds a wrong value. The folder has none: the button
// that chooses it is in the bar, unless the bar shows a run.
func (m *making) toWrong() {
	at := m.wrong.First()
	switch {
	case at == "", at == recipe.KeyOutputDir && m.app.work.Now() != nil:
		return
	case at == recipe.KeyOutputDir:
		m.app.on.Go(buttonFolder)
		return
	}
	m.on.lead(at)
}

func (m *making) folder() string { return m.of.Value(recipe.KeyOutputDir) }

func (m *making) askFolder() {
	m.app.sys.AskFor(Wanted{As: AFolder, Title: words.ChooseIn, Yes: words.UseFolder, From: m.folder()}, m.app.into)
}
