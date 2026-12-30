package screens

import (
	"cmp"
	"errors"
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/results"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/saved"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// sets is how what is on a screen gets into a file of its own, and back from there.
type sets struct {
	app *App
	// folder is where the last such file stands, which is where the chooser opens.
	folder string
	// writing is how many of them are on their way to the disk.
	writing int
	// unsaved is why the last one did not get there, until somebody was told.
	unsaved error
	// chosen counts the files somebody chose to open. The one chosen last is shown,
	// whichever is read first.
	chosen int
}

// saves is the button that saves the settings of a screen, and opens the one that puts
// others in their place.
func (s *sets) saves(m *making) kit.Element {
	return kit.PictureButton("document-save", kit.Press{Word: words.SaveSet, Tip: words.TipSaveSet, Keys: words.KeySave, Do: m.save})
}
func (s *sets) opens() kit.Element {
	return kit.PictureButton("folder-open", kit.Press{Word: words.OpenSet, Tip: words.TipOpenSet, Keys: words.KeyOpen, Do: s.open})
}

// begins is the button that puts the set away for a new one.
func (p *parts) begins() kit.Element {
	return kit.PictureButton("note-add", kit.Press{Word: words.NewSet, Tip: words.TipNewSet, Keys: words.KeyNew, Do: p.anew})
}

// ---- into a file

// save asks for a file and puts the settings into it. What is wrong with them is told
// before that: a set that makes no files could not be opened again.
func (s *sets) save(m *making) {
	if !m.here() || m.refused() {
		return
	}
	doc, settle := m.of.Document(), m.outlook.settling()
	if m.outlook.current {
		s.ask(m, doc)
		return
	}
	// The rules of a preset take a moment, and nobody has heard yet what they say.
	jobs.Beside(s.app.on.Post, func() {
		_, err := settle()
		s.app.on.Post(func() { s.judged(m, doc, err) })
	})
}

// judged hears what the rules say.
func (s *sets) judged(m *making, doc recipe.Document, refused error) {
	if s.unsaved = refused; !s.unheard() {
		s.ask(m, doc)
	}
}

// ask lets the person say where the file goes, and writes it beside the window.
func (s *sets) ask(m *making, doc recipe.Document) {
	name := saved.Name(doc)
	if m.file != "" {
		name = filepath.Base(m.file)
	}
	s.app.sys.AskFor(Wanted{As: ANewSet, Title: words.SaveSet, Yes: words.SaveIt, From: s.from(), Name: name}, func(path string) { s.write(m, path, doc) })
}

func (s *sets) write(m *making, path string, doc recipe.Document) {
	s.writing++
	s.app.exit.busy()
	jobs.Beside(s.app.on.Post, func() {
		inside, err := saved.Keep(path, doc)
		s.app.on.Post(func() { s.wrote(m, path, inside, err) })
	})
}

// wrote hears that a file is there, or why not. A window that was asked to close meanwhile
// goes now, and tells by itself of a set that was not saved.
func (s *sets) wrote(m *making, path string, inside bool, err error) {
	s.writing--
	if s.unsaved = err; err == nil {
		m.file, s.folder = path, filepath.Dir(path)
		says := ""
		if !inside {
			says = words.SavedNoFolder
		}
		s.app.on.Tell(kit.Fine, words.SetSaved(core.Shown(filepath.Base(path))), says)
	}
	s.app.exit.busy()
	if !s.app.exit.closing && !s.app.exit.leaving {
		s.unheard()
	}
	s.app.exit.leave()
}

// unheard tells of a set that was not saved, once, and says whether there was one.
func (s *sets) unheard() bool {
	if s.unsaved == nil {
		return false
	}
	s.app.on.Tell(kit.Bad, words.SetNotSaved, results.Reason(s.unsaved))
	s.unsaved = nil
	return true
}

// from is where a chooser of these files opens.
func (s *sets) from() string { return cmp.Or(s.folder, s.app.create.folder()) }

// ---- out of a file

// open asks for a file and shows what it holds on the screen it was saved from.
func (s *sets) open() {
	s.app.sys.AskFor(Wanted{As: ASet, Title: words.OpenSet, Yes: words.OpenIt, From: s.from()}, s.read)
}

func (s *sets) read(path string) {
	s.folder = filepath.Dir(path)
	s.chosen++
	turn := s.chosen
	jobs.Beside(s.app.on.Post, func() {
		got, err := saved.Open(path)
		s.app.on.Post(func() { s.opened(turn, path, got, err) })
	})
}

// opened puts what was read on the screen, or says why it cannot. turn is which of the
// chosen files it is.
func (s *sets) opened(turn int, path string, got saved.Opened, err error) {
	name := core.Shown(filepath.Base(path))
	switch {
	case turn != s.chosen:
		// Another one was chosen since.
	case err != nil:
		s.closed(name, err)
	case got.Readymade != nil:
		s.app.presets.take(got.Readymade, words.Opened(name), path)
	default:
		s.app.create.take(got.Set, words.Opened(name), path)
	}
}

// mostReasons is how many mistakes of a file are told at once. Somebody who mends a file
// opens it again.
const mostReasons = 3

// reasons is why a file cannot be opened, in sentences.
func reasons(err error) []string {
	var out []string
	var unshown *state.NotShownError
	if errors.As(err, &unshown) {
		for _, one := range unshown.Says {
			out = append(out, core.ShownText(one))
		}
	} else {
		for _, one := range state.Spread(err) {
			out = append(out, results.Reason(one))
		}
	}
	if more := len(out) - mostReasons; more > 0 {
		out = append(out[:mostReasons], words.MoreProblems(more))
	}
	return out
}

// closed says that a file was not opened. A question that waits for its answer stays, and
// the first reason is told beside it.
func (s *sets) closed(name string, err error) {
	why, body := reasons(err), words.NotOpenedBody
	if unshown := (*state.NotShownError)(nil); errors.As(err, &unshown) {
		body = words.NotShownBody
	}
	if s.app.on.Asked() {
		s.app.on.Tell(kit.Bad, words.NotOpened(name), why[0])
		return
	}
	s.app.on.Ask(kit.Ask{Title: words.NotOpened(name), Body: body, About: []kit.Element{kit.Bullets(why)},
		Yes: words.NotOpenedAnother, No: words.NotOpenedClose, Do: s.open})
}
