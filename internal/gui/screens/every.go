package screens

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// everyPart is the place of the form that changes every part at once.
const everyPart = -2

// every is that form: the settings the parts have in common, and the way back from what
// was done to them there.
type every struct {
	c    *create
	form *state.Every
	undo *kit.Slot
}

func newEvery(c *create) *every {
	e := &every{c: c}
	e.undo = c.app.on.Slot(func() kit.Element {
		return kit.Button(kit.Press{Word: words.Undo, Icon: "content-undo", Tip: words.TipUndoEvery, Do: e.back}).Off(!e.form.Changed())
	})
	return e
}

// open shows the form.
func (e *every) open() {
	e.form = state.EveryPart(e.c.set)
	e.c.open(everyPart)
	e.begin()
}

// begin puts the keyboard where a size is typed. While there is no such box it stays where
// it is: on the ways to give a size it would look as if one of them was chosen.
func (e *every) begin() {
	if box := e.form.SizeBox(); box != "" {
		e.c.form.Go(box)
	}
}

func (e *every) head() kit.Element {
	return kit.Heading(words.EveryTitle, words.EveryBody, e.undo.Narrow())
}

func (e *every) cards() []page.Card { return e.form.Form(e.c.wrong) }

// back puts everything back that was there when the form was opened.
func (e *every) back() {
	e.form.Undo()
	e.c.changed()
	e.c.judged(e.c.outlook.refused)
	e.begin()
}

// leads goes to the box that stands for the one at an address, and says whether there is one.
func (e *every) leads(at string) bool {
	box := ""
	if e.c.part == everyPart && !e.c.listing && e.c.ready() {
		box = e.form.Box(at)
	}
	if box != "" {
		e.c.form.Go(box)
	}
	return box != ""
}
