package screens

import (
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/front/catalog"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
)

const (
	listParts = "parts"
	listWhole = "whole"
	columnSet = "set"
)

// column is the set on the left of the form, and what holds for all of it.
type column struct {
	c    *create
	slot *kit.Slot
}

func newColumn(c *create) *column {
	l := &column{c: c}
	l.slot = c.app.on.Slot(l.element)
	return l
}

func (l *column) element() kit.Element {
	c := l.c
	var rows []kit.Item
	if c.set.Base != nil {
		rows = append(rows, l.base())
	}
	// The preset stands before the parts, so their rows are that many places further down.
	before := len(rows)
	for i := range c.set.Parts {
		rows = append(rows, l.row(i))
	}
	return kit.SetColumn(columnSet,
		kit.InSetColumn(kit.Beside(kit.GapXS, kit.Title(words.SetHeading).Grow(), c.parts.begins(), c.app.sets.saves(c.making), c.app.sets.opens())),
		kit.Items(listParts, kit.Parts, kit.PartsInView(c.app.on), rows, func(at int) {
			part := at - before
			if part < 0 {
				part = basePart
			}
			// The list may still show a part that has just been taken out.
			if part != c.part && part < len(c.set.Parts) && (part >= 0 || c.set.Base != nil) {
				c.open(part)
			}
		}),
		kit.InSetColumn(kit.Button(kit.Press{Word: words.AddFormat, Icon: "content-add", Do: c.parts.add}).Wide()),
		kit.InSetColumn(kit.Line()),
		kit.InSetColumn(kit.Title(words.WholeHeading)),
		l.whole(),
	)
}

// whole is what holds for more than one part. All the parts at once have a form of their
// own as soon as there are two.
func (l *column) whole() kit.Element {
	c := l.c
	rows := []kit.Item{{Icon: "settings", Title: words.WholeTitle, Note: words.WholeNote, Opens: true, Chosen: c.part == allParts, Wrong: c.wrong.InWhole()}}
	open := []func(){func() { c.open(allParts) }}
	if len(c.set.Parts) > 1 {
		rows = append(rows, kit.Item{Icon: "ruler", Title: words.EveryTitle, Note: words.EveryNote, Opens: true, Chosen: c.part == everyPart})
		open = append(open, c.every.open)
	}
	return kit.Items(listWhole, kit.Marks, 2, rows, func(at int) { open[at]() })
}

// base is the row of the preset the set is built on.
func (l *column) base() kit.Item {
	c := l.c
	row := kit.Item{Icon: iconOfPreset(c.set.Base.ID()), Title: c.set.Base.RunTitle(), Note: words.OnePreset, Chosen: c.part == basePart, Wrong: c.wrong.InBase()}
	if n := c.outlook.settled.OfBase(); n > 0 {
		row.Note = words.PresetWith(n)
	}
	if row.Wrong {
		row.Note = words.NeedsLook
	}
	return row
}

func (l *column) row(at int) kit.Item {
	c := l.c
	row := kit.Item{Sheet: kit.SheetOf(catalog.Of(c.set.Parts[at].Format)), Title: c.set.Title(at), Note: c.set.Note(at),
		Chosen: at == c.part, Wrong: slices.Contains(c.wrong.Parts, at)}
	if row.Wrong {
		row.Note = words.NeedsLook
	}
	return row
}
