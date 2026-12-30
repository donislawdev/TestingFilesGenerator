package screens

import (
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/jobs"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/kept"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/saved"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// resume brings back the set that was on the screen when the window was closed, for a person
// who asked for that. Until they did, nothing of a set is written anywhere.
type resume struct {
	app *App
	// of is the screen whose settings were changed or made last. What somebody only looked
	// at is not what they left off with.
	of *making
}

// begin opens the last set beside the window, which does not wait for it. A set that ended
// the program would do so at every start, and nobody could get to the switch that turns this
// off, so after an end like that it is opened only for somebody who says so.
func (r *resume) begin() {
	on, last := r.app.on, r.app.keep.Now().Last
	switch {
	case !last.Resume || last.Set == "":
	case last.Set == kept.TooLong:
		on.Post(func() { on.Tell(kit.Careful, words.LastSetTooLong, words.LastSetToFile) })
	case last.Ended(time.Now()):
		r.stood()
		on.Post(func() {
			on.Ask(kit.Ask{Title: words.LastSetAsk, Body: words.LastSetAskBody, Yes: words.OpenIt, No: words.LastSetNo, Do: r.read})
		})
	default:
		r.read()
	}
}

func (r *resume) read() {
	set, on, now := r.app.keep.Now().Set, r.app.on, time.Now().Unix()
	marked := r.app.keep.Before(func(k *kept.Kept) { k.Opening = now })
	jobs.Beside(on.Post, func() {
		// A set that ends the program would do it at every start, had it not been noted first.
		<-marked
		got, err := saved.OpenText(set)
		on.Post(func() { r.opened(got, err) })
	})
}

// opened puts the set on the screen, unless the person has begun with something else.
func (r *resume) opened(got saved.Opened, err error) {
	a := r.app
	switch {
	case r.of != nil || a.at != words.PlaceCreate:
		r.stood()
	case err != nil:
		r.stood()
		a.on.Tell(kit.Careful, words.LastSetUnopened, reasons(err)[0])
	case got.Readymade != nil:
		a.presets.take(got.Readymade, words.LastSet, "")
	default:
		a.create.take(got.Set, words.LastSet, "")
		a.create.last.way = &kit.Press{Word: words.NewSet, Icon: "note-add", Tip: words.TipNewSet, Do: a.create.parts.anew}
		a.create.slot.Fill()
	}
	a.settle()
}

// opening says that the last set is being opened, or has just been.
func (r *resume) opening() bool { return r.app.keep.Now().Opening != 0 }

// stood hears that the window has stood for a moment with the set in it.
func (r *resume) stood() {
	if r.opening() {
		r.app.keep.Change(func(k *kept.Kept) { k.Opening = 0 })
	}
}

// looked hears that somebody chose a preset and changed nothing in it. What they put together
// before that is still what they left off with, unless it came to nothing.
func (r *resume) looked(before *making) {
	if before != nil && r.makes(before) {
		r.of = before
	}
}

// makes says that the settings of a screen are about any files.
func (r *resume) makes(m *making) bool {
	work, _ := m.of.Settling(r.app.keep.maker())
	return work != nil
}

// made hears that files are made from the settings of a screen. A computer that is switched
// off closes no window, so they are kept now as well.
func (r *resume) made(m *making) {
	r.of = m
	if !r.app.keep.Now().Resume {
		return
	}
	on, doc := r.app.on, m.of.Document()
	jobs.Beside(on.Post, func() {
		set, err := saved.Text(doc)
		on.Post(func() { r.written(set, err) })
	})
}

// written hears what these settings are as text. Without one the file keeps what it has.
func (r *resume) written(set string, err error) {
	if err == nil {
		r.keep(set)
	}
}

func (r *resume) keep(set string) {
	r.app.keep.Change(func(k *kept.Kept) { k.Leave(set) })
}

// leave keeps what is on the screen once the window is gone. A box that holds half a number
// makes no recipe, and then the settings are kept as they last made sense.
func (r *resume) leave() {
	r.stood()
	if r.of == nil || !r.app.keep.Now().Resume {
		return
	}
	m := r.of
	if !r.makes(m) {
		r.keep("")
		return
	}
	docs := []recipe.Document{m.of.Document()}
	if m.sound != nil {
		docs = append(docs, *m.sound)
	}
	for _, doc := range docs {
		if set, err := saved.Text(doc); err == nil {
			r.keep(set)
			return
		}
	}
}
