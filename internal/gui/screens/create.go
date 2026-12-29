package screens

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/page"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/recipe"
)

// view is what the Create screen shows of the set.
type view int

const (
	// choosing is the gallery: the set is empty, or gets one more format.
	choosing view = iota
	// setting is the form of one part, or of the whole set.
	setting
	// listing is the files that would be made, where the window has no room for
	// them beside the form.
	listing
)

// whole is the place of the form that holds for every part.
const whole = -1

// create is the screen where files are put together: the set on the left, the
// form of one part, what the set will give, and the bar that makes the files.
type create struct {
	app  *App
	set  *state.Set
	view view
	// part is the one whose settings are open, or whole.
	part int
	// wrong is what is wrong with the set and shown to be.
	wrong state.Wrong

	gallery *gallery
	column  *column
	form    *kit.Form
	outlook *outlook
	bar     *bar

	// gone is the part that was taken out last, for Undo.
	gone *takenOut
	// says is a sentence over the form: what a change took with it.
	says string
}

type takenOut struct {
	at   int
	part *state.Part
	name string
}

func newCreate(a *App, set *state.Set) *create {
	c := &create{app: a, set: set}
	c.gallery = newGallery(a.on, a.keep)
	c.gallery.again = a.again
	c.form = kit.NewForm(a.on, c.put, c.press)
	c.column, c.outlook, c.bar = newColumn(c), newOutlook(c), newBar(c)
	c.choose(nil, c.first)
	return c
}

const scrollForm = "form"

func (c *create) screen() kit.Element {
	switch {
	case c.view == listing && c.app.on.Room() < kit.Usual:
		return c.outlook.table()
	case c.view == choosing:
		return c.gallery.screen()
	}
	body := []kit.Element{c.column.slot.Narrow(), kit.Scroll(scrollForm, kit.Column(kit.GapL, c.head(), c.form.Element(c.cards())).Wide())}
	if c.app.on.Room() >= kit.Usual {
		body = append(body, c.outlook.slot.Narrow())
	}
	return kit.Workbench(kit.Beside(kit.GapL, body...).Grow(), c.bar.slot.Element())
}

func (c *create) cards() []page.Card {
	if c.part == whole {
		return c.set.Whole(c.wrong)
	}
	return c.set.Form(c.part, c.wrong)
}

// head names what the form is about and holds what can be done with it.
func (c *create) head() kit.Element {
	if c.part == whole {
		return kit.Heading(words.WholeTitle, words.WholeBody)
	}
	of := c.set.Parts[c.part]
	f := catalog.Of(of.Format)
	line := kit.Subject(kit.SheetOf(f), f.Upper(), nameInFull(f),
		kit.Button(kit.Press{Word: words.PartChange, Icon: "grid", Tip: words.TipChange, Do: c.change}),
		kit.PictureButton("content-copy", kit.Press{Word: words.PartCopy, Tip: words.TipCopy, Do: c.only(of, c.copyPart)}),
		kit.PictureButton("delete", kit.Press{Word: words.PartRemove, Tip: words.TipRemove, Do: c.only(of, c.remove)}))
	switch {
	case c.says != "":
		return kit.Column(kit.GapM, line, kit.Notice(kit.Careful, words.FormatChanged, c.says)).Wide()
	case c.gone != nil:
		return kit.Column(kit.GapM, line,
			kit.Notice(kit.Fine, words.Removed(c.gone.name), "", kit.Button(kit.Press{Word: words.Undo, Icon: "content-undo", Do: c.undo}))).Wide()
	}
	return line
}

// ---- choosing a format

// choose opens the gallery. back is the way out of it, or nothing for the first
// format of a set.
func (c *create) choose(back func(), pick func(id string)) {
	title, body := words.GalleryTitle, words.GalleryBody
	if back != nil {
		title, body = words.AddingTitle, words.AddingBody
	}
	c.view = choosing
	c.gallery.ask(title, body, back, func(id string) {
		// A tile pressed twice in a hurry is still one format.
		if c.view == choosing {
			pick(id)
		}
	})
	c.app.again()
}

func (c *create) first(id string) { c.arranged(c.set.Add(id)) }

func (c *create) add() { c.choose(c.back, c.first) }

func (c *create) change() {
	at := c.part
	c.choose(c.back, func(id string) {
		gone := c.set.Change(at, id)
		c.arranged(at)
		if len(gone) > 0 {
			c.says = words.SettingsGone(catalog.Of(id).Upper(), gone)
		}
	})
}

func (c *create) back() { c.open(c.part) }

// open shows the settings of a part, or of the whole set.
func (c *create) open(part int) {
	c.view, c.part, c.says = setting, part, ""
	kit.ToTop(scrollForm)
	c.app.again()
}

// arranged is open after a part came, went or became another format. What is wrong
// is known by the place of its part, and the places are not what they were.
func (c *create) arranged(part int) {
	c.bar.forget()
	c.outlook.ask()
	c.wrong = c.set.Place(c.outlook.refused)
	c.open(part)
}

// ---- the parts of the set

// only does something to a part for as long as the form is about it. Two quick presses
// can both come before the window is drawn again, and the second one would copy or
// remove whatever part the form went on to.
func (c *create) only(of *state.Part, do func()) func() {
	return func() {
		if c.view == setting && c.part >= 0 && c.part < len(c.set.Parts) && c.set.Parts[c.part] == of {
			do()
		}
	}
}

func (c *create) copyPart() { c.arranged(c.set.Copy(c.part)) }

func (c *create) remove() {
	at := c.part
	name := c.set.Title(at)
	c.gone = &takenOut{at: at, part: c.set.Remove(at), name: name}
	if len(c.set.Parts) == 0 {
		c.outlook.ask()
		c.choose(nil, c.first)
		return
	}
	c.arranged(min(at, len(c.set.Parts)-1))
}

func (c *create) undo() {
	back := c.gone
	c.gone = nil
	if back != nil {
		c.set.Insert(back.at, back.part)
		c.arranged(back.at)
	}
}

// ---- a change in the form

func (c *create) put(at, value string) {
	c.set.Put(at, value)
	c.wrong = c.wrong.Forgive(c.set, at)
	c.changed()
	c.show()
}

// press is a button inside the form: one more row of files in an archive, or a
// row less. The rows after it have other places then.
func (c *create) press(at string) {
	if _, key := state.Position(at); key == core.KeyContains {
		c.set.AddInside(at)
	} else {
		c.set.DropInside(at)
	}
	c.changed()
	c.judged(c.outlook.refused)
}

func (c *create) changed() {
	c.says, c.gone = "", nil
	c.bar.forget()
	c.outlook.ask()
}

// show puts the set as it stands into the screen that is open.
func (c *create) show() {
	if c.view == listing || c.view == setting && !c.form.Show(c.cards()) {
		c.app.again()
		return
	}
	c.column.slot.Fill()
	c.outlook.slot.Fill()
	c.bar.slot.Fill()
}

// judged hears what the engine makes of the set, which is nothing wrong or why
// it takes it not.
func (c *create) judged(refused error) {
	c.wrong = c.set.Place(refused)
	c.show()
}

// toWrong opens the first box that holds a wrong value. The folder has none: the
// button that chooses it is in the bar, unless the bar shows a run.
func (c *create) toWrong() {
	at := c.wrong.First()
	switch {
	case at == "", at == recipe.KeyOutputDir && c.app.queue.Now() != nil:
		return
	case at == recipe.KeyOutputDir:
		c.app.on.Go(buttonFolder)
		return
	}
	if part, _ := state.Position(at); part != c.part || c.view != setting {
		c.view, c.part = setting, part
		kit.ToTop(scrollForm)
		c.app.again()
	}
	c.app.on.Go(kit.ControlOf(at))
}
