package catalogue

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
)

// form is a set of fields the way a screen builds them.
func form() *parts.Fields { return parts.NewFields() }

// A field of the form: the name over the control, and under the control
// whatever the field has to say about its value.
func fields() Entry {
	sizeRow := func(s *parts.Fields) fyne.CanvasObject {
		e := parts.NewEntry()
		e.SetText("10mb")
		return s.Add("size", "Size", "10mb", parts.NoDetail, parts.Numeric(e))
	}
	return Entry{Name: "Fields", Covers: []string{"FieldSaying", "CellSaying", "FieldStack", "RequiredMark", "Table", "ToggleSaying"}, States: []State{
		{"a row", func() fyne.CanvasObject { return sizeRow(form()) }},
		{"a row that has to be filled in", func() fyne.CanvasObject {
			s := form()
			s.Require("size")
			return sizeRow(s)
		}},
		{"a row the run refused", func() fyne.CanvasObject {
			s := form()
			row := sizeRow(s)
			s.Mark("size", errors.New("a size of 3 B is below the smallest png, which is 73 B"))
			return row
		}},
		{"a row frozen while a run goes", func() fyne.CanvasObject {
			s := form()
			row := sizeRow(s)
			s.Freeze(true)
			return row
		}},
		{"a box to tick with its name beside it", func() fyne.CanvasObject {
			s := form()
			return s.AddToggle("label", "Label in each file", "", parts.NoDetail, parts.NewToggle(func(bool) {}))
		}},
		{"a box to tick beside a named field, level with its box", func() fyne.CanvasObject {
			s := form()
			return parts.Grid(
				s.Add("seed", "Seed", "0", parts.NoDetail, parts.Numeric(parts.NewEntry())),
				s.AddToggle("label", "Label in each file", "", parts.NoDetail, parts.NewToggle(func(bool) {})))
		}},
		{"a named control with no setting behind it", func() fyne.CanvasObject {
			// It looks like a field and is not one: nothing is ever refused
			// about it, so it carries no room for a message and no star. The
			// one in the application chooses between three ways of stating a
			// size - see parts.Fields.Named.
			s := form()
			return s.Named("How the size is given", parts.NoDetail,
				parts.NewSegments([]string{"One size", "A range", "Around a limit"}, nil))
		}},
		{"a table: the names once over the columns, cells under them", func() fyne.CanvasObject {
			// Two rows, because one row cannot show what the header is for:
			// until 2026-09-16 every cell drew its own name, and the second
			// row of a table repeated the first row's names a control's
			// height below them. The header is derived from the first row,
			// star and explanation included.
			s := form()
			s.Require("size-1", "size-2")
			table := s.Table()
			first := tableRow(table, "1", "report.txt", "10kb")
			return parts.Column(parts.GapTight,
				table.Header(first...), table.Row(first...), table.Row(tableRow(table, "2", "invoice.pdf", "2mb")...))
		}},
		{"a row of arbitrary cells", func() fyne.CanvasObject {
			s := form()
			return s.Table().Row(parts.Prose("Anything"), parts.NewEntry(), parts.NewButton(parts.Secondary, "Choose...", func() {}))
		}},
		{"a long name", func() fyne.CanvasObject {
			s := form()
			return s.Add("size", longText, "10mb", parts.NoDetail, parts.NewEntry())
		}},
	}}
}

// tableRow is one row of the catalogue's table: a name, a size that has to be
// filled in, and the button that would take the row away.
func tableRow(table *parts.Table, n, name, size string) []fyne.CanvasObject {
	e := parts.NewEntry()
	e.SetText(name)
	z := parts.NewEntry()
	z.SetText(size)
	return []fyne.CanvasObject{
		table.Cell("name-"+n, "Name", "", parts.NoDetail, e),
		table.Cell("size-"+n, "Size", "How big each file inside is.", parts.NoDetail, parts.Numeric(z)),
		parts.BesideFields(parts.NewButton(parts.Secondary, "Remove", func() {})),
	}
}

// A field drawn from a declaration - what a format's settings and a preset's
// parameters look like, one state per kind of setting the registry can declare.
func propertyField() Entry {
	declared := []struct {
		caption string
		p       format.Property
	}{
		{"a number with a range", format.Property{Name: "width", Kind: format.PropertyInt, Min: 1, Max: 20000, Unit: "px", Default: "800", Detail: "How wide the picture is."}},
		{"a choice from a closed set", format.Property{Name: "compression", Kind: format.PropertyChoice, Choices: []string{"deflate", "store"}, Default: "deflate", Detail: "How each file inside is packed."}},
		{"a yes or no", format.Property{Name: "bom", Kind: format.PropertyBool, Default: "false", Detail: "Whether the file starts with a byte order mark."}},
		{"a size", format.Property{Name: "member_size", Kind: format.PropertySize, Default: "1kb", Detail: "How big each file inside is."}},
		{"a length of time", format.Property{Name: "duration", Kind: format.PropertyDuration, Min: 1, Max: 86_400_000, Default: "10s", Detail: "How long the film plays."}},
		{"free text", format.Property{Name: "password", Kind: format.PropertyText, Shape: "text", Detail: "What the archive is locked with."}},
		{"long free text", format.Property{Name: "expected", Kind: format.PropertyText, Text: format.TextLong, Shape: "a checksum in hexadecimal", Detail: "The checksum the file should have."}},
	}
	var states []State
	for _, d := range declared {
		d := d
		states = append(states, State{d.caption, func() fyne.CanvasObject {
			s := form()
			tips := parts.NewTips()
			// Made up for the catalogue, so no language has words for them
			// and each says its English. The owner is a plain name rather
			// than text.FormatOwner, which this package has no edge to.
			_, objects := parts.DeclaredFields("format/catalogue", []format.Property{d.p}, s, tips)
			return tips.Over(parts.FieldColumn(objects...))
		}})
	}
	// A block of settings that changes a file only while a choice above it has
	// one value, as a placeholder's colours do: on the screen with the choice
	// there, and with the choice anywhere else its rows hidden and the line
	// under its name saying what they are and what brings them back.
	shown := []format.Property{
		{Name: "content", Kind: format.PropertyChoice, Choices: []string{"placeholder", "test"}, Default: "test", Detail: "What the picture shows."},
		{Name: "background", Kind: format.PropertyText, Shape: "a colour such as cccccc", Default: "cccccc", Detail: "The colour of a placeholder.",
			Group: "Placeholder", OnlyWhen: format.When("content", "placeholder")},
	}
	states = append(states,
		choosing("a block shown while the choice above it has one value", shown, "placeholder"),
		choosing("the same block hidden while the choice has another, named in the line under it", shown, "test"))
	// A box whose default the choice above it decides, as the limits of a
	// server do: the empty box says the default of the server chosen, and
	// "no limit" where that server has none.
	following := []format.Property{
		{Name: "stack", Kind: format.PropertyChoice, Choices: []string{"nginx", "php"}, Default: "nginx", Detail: "The server the limits are those of."},
		{Name: "file-limit", Kind: format.PropertySize, Detail: "The largest single file the server takes.",
			DefaultBy: format.DefaultBy{Setting: "stack", Defaults: map[string]string{"nginx": "", "php": "2mb"}}},
	}
	states = append(states,
		choosing("a box saying the default the choice above it gives", following, "php"),
		choosing("the same box where that choice gives no limit at all", following, "nginx"),
		requiredAndFolded())
	return Entry{Name: "PropertyField", Covers: []string{"FromProperty", "DeclaredFields", "DeclaredRows", "DeclaredRowsWith", "PropertyFields", "ShapedFor", "PropertyDetail"}, States: states}
}

// choosing is a list of settings drawn with the choice that opens it set to
// value, so a state shows what the rows under a choice do when it moves.
func choosing(caption string, declared []format.Property, value string) State {
	return State{caption, func() fyne.CanvasObject {
		s := form()
		tips := parts.NewTips()
		fields, objects := parts.DeclaredFields("format/catalogue", declared, s, tips)
		fields[0].Control.(*parts.Chooser).SetSelected(value)
		return tips.Over(parts.FieldColumn(objects...))
	}}
}

// requiredAndFolded is a list of settings drawn with what a format adds to
// it: a block it folds, and a box a requirement marks the moment the choice
// above it starts to need it.
func requiredAndFolded() State {
	// What a format adds to a list of settings: a block it folds, and a box a
	// requirement marks the moment the choice above it starts to need it.
	required := format.Descriptor{ID: "catalogue",
		Properties: []format.Property{
			{Name: "encoding", Kind: format.PropertyChoice, Choices: []string{"utf-16le", "utf-8"}, Default: "utf-8", Detail: "How the characters are written."},
			{Name: "bom", Kind: format.PropertyBool, Default: "false", Detail: "Whether the file opens with a byte order mark."},
			{Name: "key_case", Kind: format.PropertyChoice, Choices: []string{"camel", "snake"}, Default: "camel", Detail: "How keys are spelled.", Group: "Edge cases", Folded: true},
			{Name: "time_order", Kind: format.PropertyChoice, Choices: []string{"in-order", "out-of-order"}, Default: "in-order", Detail: "Whether times go forward.", Group: "Edge cases", Folded: true},
		},
	}
	required.Properties = format.Requiring(required.Properties, format.Requirement{When: format.When("encoding", "utf-16le"),
		Must: format.Is{Setting: "bom", Values: []string{"true"}}})
	return State{"a box a requirement marks, and a block the format folds", func() fyne.CanvasObject {
		s := form()
		tips := parts.NewTips()
		fields := make([]parts.PropertyField, 0, len(required.Properties))
		for _, p := range required.Properties {
			fields = append(fields, parts.FromProperty(p))
		}
		objects := parts.DeclaredRowsWith("format/catalogue", fields, s, tips, func(name string) string { return name }, required)
		fields[0].Control.(*parts.Chooser).SetSelected("utf-16le")
		return tips.Over(parts.FieldColumn(objects...))
	}}
}

// The count of bytes beside a size, which the row shows when the field is one
// of the ones that hold a size.
func byteCount() Entry {
	counted := func(size string) fyne.CanvasObject {
		s := form()
		s.InBytes("size")
		e := parts.NewEntry()
		e.SetText(size)
		return s.Add("size", "Size", "10mb", parts.NoDetail, parts.Numeric(e))
	}
	return Entry{Name: "ByteCount", States: []State{
		{"a size counted out", func() fyne.CanvasObject { return counted("10mb") }},
		{"nothing to count yet", func() fyne.CanvasObject { return counted("") }},
		{"a large size", func() fyne.CanvasObject { return counted("2gb") }},
		// A sentence rather than a number, broken at the width of the box -
		// the one caption that wraps.
		{"smallest, with no number until the run plans it", func() fyne.CanvasObject { return counted(core.SizeSmallest) }},
	}}
}

// The small button beside a name that shows the field's longer explanation.
func tips() Entry {
	explained := func() (fyne.CanvasObject, *parts.DetailButton) {
		tips := parts.NewTips()
		detail := tips.Say("The exact size every file will have, to the byte. Units count in 1024s, so 10mb is 10 485 760 B.")
		s := form()
		row := s.Add("size", "Size", "10mb", detail, parts.Numeric(parts.NewEntry()))
		button, _ := find(row, func(o fyne.CanvasObject) bool {
			_, ok := o.(*parts.DetailButton)
			return ok
		}).(*parts.DetailButton)
		return tips.Over(row), button
	}
	return Entry{Name: "Tips", Covers: []string{"DetailButton"}, States: []State{
		{"the button beside a name", func() fyne.CanvasObject {
			o, _ := explained()
			return o
		}},
		{"the button under the pointer", func() fyne.CanvasObject {
			o, b := explained()
			if b != nil {
				b.MouseIn(&desktop.MouseEvent{})
			}
			return o
		}},
	}}
}

func errorArea() Entry {
	return Entry{Name: "ErrorArea", States: []State{
		{"silent", func() fyne.CanvasObject { return parts.NewErrorArea().Object() }},
		{"one line", func() fyne.CanvasObject {
			a := parts.NewErrorArea()
			a.Say("size 3 B is below the smallest png, which is 73 B")
			return a.Object()
		}},
		{"a long message", func() fyne.CanvasObject {
			a := parts.NewErrorArea()
			a.Say(longText + ". " + longText)
			return a.Object()
		}},
		{"offering the fix it asks for", func() fyne.CanvasObject {
			a := parts.NewErrorArea()
			a.Say("AVIF cannot be smaller than 311 B. Requested: 1 B")
			a.Offer(parts.Fix{Label: "Use the smallest size, 311 B", Apply: func() {}})
			return a.Object()
		}},
		{"offering two ways out", func() fyne.CanvasObject {
			a := parts.NewErrorArea()
			a.Say("PNG cannot be smaller than 1596 B - each of the 3 files is different, so each has a smallest size of its own. Requested: 1 B. Ask for 1596 B, the smallest size all 3 files can have.")
			a.Offer(parts.Fix{Label: "Use the smallest size, 1 596 B", Apply: func() {}},
				parts.Fix{Label: "Make each picture as small as it can be", Apply: func() {}})
			return a.Object()
		}},
	}}
}

// verdict is the sentence answering a check, both ways it comes out, and a
// long one to see where it wraps.
func verdict() Entry {
	return Entry{Name: "Verdict", Covers: []string{"Tone"}, States: []State{
		{"a match", func() fyne.CanvasObject {
			return parts.Verdict(parts.Agrees, "Matches: every file SHA256SUMS lists is what it says.")
		}},
		{"not a match", func() fyne.CanvasObject {
			return parts.Verdict(parts.Disagrees, "Does not match: SHA256SUMS lists files that are not what it says.")
		}},
		{"a long match", func() fyne.CanvasObject {
			return parts.Verdict(parts.Agrees, "Matches: the sha512 is "+
				"ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f, as expected.")
		}},
	}}
}

func progress() Entry {
	at := func(value float64) fyne.CanvasObject {
		p := parts.NewProgress()
		p.Max = 100
		p.SetValue(value)
		return p
	}
	return Entry{Name: "Progress", States: []State{
		{"nothing done yet", func() fyne.CanvasObject { return at(0) }},
		{"half done", func() fyne.CanvasObject { return at(50) }},
		{"done", func() fyne.CanvasObject { return at(100) }},
	}}
}

func folding() Entry {
	// A fold is built open, which the first render of this catalogue found
	// out: "open" drew exactly as "closed" did, because the closed one had
	// never been closed. Guarded now, and closed here on purpose.
	// The head row is one control since O221, so it has the pointer and the
	// keyboard states a control has - and FoldHead is covered here rather
	// than as an entry of its own, because it is never on a screen without
	// the fold it heads.
	return Entry{Name: "Folding", Covers: []string{"InnerFolding", "GroupFolding", "FoldHead"}, States: []State{
		{"a block of settings, folded, saying what was chosen", func() fyne.CanvasObject {
			f := parts.NewGroupFolding("Edge cases", parts.Prose("inside the block"))
			f.Say("ID encoding base64")
			return f.Object()
		}},
		{"a block of settings, opened, inside the settings of a format", func() fyne.CanvasObject {
			f := parts.NewGroupFolding("Edge cases", parts.Prose("inside the block"))
			f.Set(true)
			return parts.NewInnerFolding("Settings for otlp", parts.Prose("above the block"), f.Object()).Object()
		}},
		{"open", func() fyne.CanvasObject {
			return parts.NewFolding("Notes for the manifest", nil, parts.Prose("inside the fold")).Object()
		}},
		{"closed", func() fyne.CanvasObject {
			f := parts.NewFolding("Notes for the manifest", nil, parts.Prose("inside the fold"))
			f.Set(false)
			return f.Object()
		}},
		{"closed, saying what it holds", func() fyne.CanvasObject {
			f := parts.NewFolding("Settings for png", nil, parts.Prose("inside the fold"))
			f.Say("width 800, height 600")
			f.Set(false)
			return f.Object()
		}},
		{"inner, open", func() fyne.CanvasObject {
			return parts.NewInnerFolding("Advanced", parts.Prose("inside the inner fold")).Object()
		}},
		{"inner, closed", func() fyne.CanvasObject {
			f := parts.NewInnerFolding("Advanced", parts.Prose("inside the inner fold"))
			f.Set(false)
			return f.Object()
		}},
		{"a long title", func() fyne.CanvasObject {
			return parts.NewFolding(longText, nil, parts.Prose("inside the fold")).Object()
		}},
		{"the head under the pointer", func() fyne.CanvasObject {
			f := parts.NewFolding("Notes for the manifest", nil, parts.Prose("inside the fold"))
			f.Head().MouseIn(&desktop.MouseEvent{})
			return f.Object()
		}},
		{"the head holding the keyboard", func() fyne.CanvasObject {
			f := parts.NewFolding("Notes for the manifest", nil, parts.Prose("inside the fold"))
			f.Head().FocusGained()
			return f.Object()
		}},
		{"shut, the head under the pointer", func() fyne.CanvasObject {
			f := parts.NewFolding("Settings for png", nil, parts.Prose("inside the fold"))
			f.Say("width 800, height 600")
			f.Set(false)
			f.Head().MouseIn(&desktop.MouseEvent{})
			return f.Object()
		}},
	}}
}

// find walks containers for the first object the predicate accepts. The rows
// a form builds are containers of containers, so this is all a builder needs
// to lay hands on the button inside one.
func find(o fyne.CanvasObject, accept func(fyne.CanvasObject) bool) fyne.CanvasObject {
	if accept(o) {
		return o
	}
	c, ok := o.(*fyne.Container)
	if !ok {
		return nil
	}
	for _, child := range c.Objects {
		if found := find(child, accept); found != nil {
			return found
		}
	}
	return nil
}
