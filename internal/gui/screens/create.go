package screens

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	guide "github.com/donislawdev/TestingFilesGenerator/internal/front/help"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// allParts is the place of the form that holds for every part, and basePart that of the
// preset the set is built on.
const (
	allParts = -1
	basePart = -3
)

// create is the screen where files are put together: the set on the left, the
// form of one part, what the set will give, and the bar that makes the files.
type create struct {
	*making
	set *state.Set
	// part is the one whose settings are open, allParts, everyPart or basePart.
	part  int
	parts *parts
	every *every

	column *column
	form   *kit.Form
	// notes is what the preset says about the values it was given.
	notes *kit.Slot
}

func newCreate(a *App, set *state.Set) *create {
	c := &create{set: set}
	c.making = newMaking(a, state.Of(set), c)
	c.form = kit.NewForm(a.on, c.put, c.press)
	c.notes = a.on.Slot(c.said)
	c.column, c.parts, c.every = newColumn(c), newParts(c), newEvery(c)
	return c
}

const scrollForm = "form"

func (c *create) name() string { return words.PlaceCreate }
func (c *create) ready() bool  { return !c.parts.choosing }

// empty says that there is nothing to make files from.
func (c *create) empty() bool { return len(c.set.Parts) == 0 && c.set.Base == nil }

func (c *create) topic() guide.ID {
	if c.empty() {
		return guide.First
	}
	return guide.Create
}

func (c *create) screen() kit.Element {
	switch {
	case c.parts.choosing:
		return c.parts.gallery.screen()
	case c.listing:
		return c.outlook.table()
	}
	parts := []kit.Element{kit.Column(0, c.parts.head(), c.slot.Element()).Wide(), c.form.Element(c.cards())}
	if c.part == basePart {
		parts[1] = kit.Column(0, parts[1].Wide(), c.notes.Element()).Wide()
	}
	return c.beside(c.column.slot, kit.Scroll(scrollForm, kit.Column(kit.GapL, parts...).Wide()))
}

func (c *create) cards() []page.Card {
	switch c.part {
	case allParts:
		return c.set.Whole(c.wrong)
	case everyPart:
		return c.every.cards()
	case basePart:
		return state.FormOfBase(c.set, c.wrong)
	}
	return c.set.Form(c.part, c.wrong)
}

// open shows the settings of a part, or of the whole set.
func (c *create) open(part int) {
	c.listing, c.parts.choosing, c.part = false, false, part
	c.moved()
	kit.ToTop(scrollForm)
	c.app.again()
}

// begin puts the keyboard where work on a new format begins, which is its size. What stands
// there is replaced by the next key.
func (c *create) begin() { c.form.Go(c.set.SizeBox(c.part)) }

// ---- a change in the form

// press is a button inside the form: one more row of files in an archive, or a
// row less. The rows after it have other places then.
func (c *create) press(at string) {
	if _, key := state.Position(at); key == core.KeyContains {
		c.set.AddInside(at)
	} else {
		c.set.DropInside(at)
	}
	c.typed()
	c.changed()
	c.judged(c.outlook.refused)
}

// show puts the set as it stands into the screen that is open.
func (c *create) show() {
	if c.app.at != words.PlaceCreate {
		return
	}
	if !c.parts.choosing && (c.listing || !c.form.Show(c.cards())) {
		c.app.again()
		return
	}
	if c.part == everyPart {
		c.every.undo.Fill()
	}
	if c.part == basePart {
		c.notes.Fill()
	}
	c.column.slot.Fill()
	c.fill()
}

// looked takes in what the names of the files carry in a folder that holds some already.
func (c *create) looked(look state.Look) { c.set.Number = look.Number }

func (c *create) lead(at string) {
	if c.every.leads(at) {
		return
	}
	part, _ := state.Position(at)
	if state.InBase(at) {
		part = basePart
	}
	if part != c.part || c.listing || c.parts.choosing {
		c.open(part)
	}
	c.form.Go(at)
}
