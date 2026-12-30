package screens

import (
	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/state"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

// parts is what can be done with the parts of a set: adding one, making it another format,
// copying it, and taking it out again.
type parts struct {
	c       *create
	gallery *gallery
	// choosing says that the gallery is open: the set is empty, or gets one more format.
	choosing bool
}

func newParts(c *create) *parts {
	p := &parts{c: c, gallery: newGallery(c.app.on, c.app.keep.Keeper)}
	p.gallery.again, p.gallery.opens, p.gallery.lately = c.app.again, c.app.sets.open, c.slot
	p.choose(nil, p.first)
	return p
}

// head names what the form is about and holds what can be done with it.
func (p *parts) head() kit.Element {
	c := p.c
	switch c.part {
	case allParts:
		return kit.Heading(words.WholeTitle, words.WholeBody)
	case everyPart:
		return c.every.head()
	case basePart:
		return p.headOfBase()
	}
	of := c.set.Parts[c.part]
	f := catalog.Of(of.Format)
	return kit.Subject(kit.SheetOf(f).Picture(true), f.Upper(), kit.Hint(nameInFull(f)),
		kit.Button(kit.Press{Word: words.PartChange, Icon: "grid", Tip: words.TipChange, Do: p.change}),
		kit.PictureButton("content-copy", kit.Press{Word: words.PartCopy, Tip: words.TipCopy, Do: p.only(of, p.copy)}),
		kit.PictureButton("delete", kit.Press{Word: words.PartRemove, Tip: words.TipRemove, Do: p.only(of, p.remove)}))
}

// choose opens the gallery. back is the way out of it, or nothing for the first
// format of a set.
func (p *parts) choose(back func(), pick func(id string)) {
	title, body := words.GalleryTitle, words.GalleryBody
	if back != nil {
		title, body = words.AddingTitle, words.AddingBody
	}
	p.choosing, p.c.listing = true, false
	p.gallery.ask(title, body, back, func(id string) {
		// A tile pressed twice in a hurry is still one format.
		if p.choosing {
			pick(id)
		}
	})
	p.c.app.again()
	p.gallery.search()
}

func (p *parts) first(id string) {
	if !p.c.empty() {
		// Somebody who adds to the set has taken it for the one they want.
		p.c.was(nil)
	}
	p.arranged(p.c.set.Add(id))
	p.c.begin()
}

func (p *parts) add() { p.choose(p.back, p.first) }

// more is the key for one more format, which works on every screen. The gallery that is
// open already only gets the keyboard.
func (p *parts) more() {
	if p.c.app.at != words.PlaceCreate {
		p.c.app.Go(words.PlaceCreate)
	}
	if p.choosing {
		p.gallery.search()
	} else {
		p.add()
	}
}

func (p *parts) change() {
	at := p.c.part
	p.choose(p.back, func(id string) {
		gone := p.c.set.Change(at, id)
		p.arranged(at)
		if len(gone) > 0 {
			p.c.was(&change{tone: kit.Careful, title: words.FormatChanged, body: words.SettingsGone(catalog.Of(id).Upper(), gone)})
		}
		p.c.begin()
	})
}

func (p *parts) back() { p.c.open(p.c.part) }

// arranged opens a part after one came, went or became another format. What is wrong
// is known by the place of its part, and the places are not what they were.
func (p *parts) arranged(part int) {
	p.c.changed()
	p.c.wrong = p.c.set.Place(p.c.outlook.refused)
	p.c.open(part)
}

// only does something to a part for as long as the form is about it. Two quick presses
// can both come before the window is drawn again, and the second one would copy or
// remove whatever part the form went on to.
func (p *parts) only(of *state.Part, do func()) func() {
	return func() {
		c := p.c
		if !p.choosing && !c.listing && c.part >= 0 && c.part < len(c.set.Parts) && c.set.Parts[c.part] == of {
			do()
		}
	}
}

func (p *parts) copy() { p.arranged(p.c.set.Copy(p.c.part)) }

func (p *parts) remove() {
	set, at := p.c.set, p.c.part
	name := set.Title(at)
	part := set.Remove(at)
	p.c.was(&change{tone: kit.Fine, title: words.Removed(name), back: func() {
		set.Insert(at, part)
		p.arranged(at)
	}})
	p.left(at)
}

// anew puts the whole set away and begins another one, from any screen.
func (p *parts) anew() {
	if p.c.empty() {
		p.more()
		return
	}
	p.c.take(state.NewSet(p.c.folder()), words.NewSetBegun, "")
}

// left opens what is nearest to a place of the set, or the gallery when nothing is left.
func (p *parts) left(at int) {
	c := p.c
	switch {
	case c.empty():
		c.stands("")
		c.changed()
		p.choose(nil, p.first)
	case len(c.set.Parts) == 0, at == basePart && c.set.Base != nil:
		p.arranged(basePart)
	default:
		p.arranged(min(max(at, 0), len(c.set.Parts)-1))
	}
}
