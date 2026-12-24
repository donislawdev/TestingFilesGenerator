package catalogue

import (
	"errors"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
)

// The ranks of text, from the title of a screen down to a note. A scale is a
// thing a person looks at as a whole, which is why every rank is here once,
// one under another, and once more with a long line to see where it wraps.
func textRanks() Entry {
	return Entry{Name: "Title", Covers: []string{"Subtitle", "Titled", "TitledWith", "Heading", "Subheading", "Prose", "Explanation", "Note", "Caption", "QuietText", "Bullets", "Ledger", "WordTable"}, States: []State{
		{"the title of a screen", func() fyne.CanvasObject { return parts.Title("Single batch") }},
		{"the sentence under a title", func() fyne.CanvasObject {
			return parts.Subtitle("Files of one format, with a manifest that says how the system under test should react to them.")
		}},
		{"a title with its sentence", func() fyne.CanvasObject {
			return parts.Titled("Single batch", "Files of one format, with a manifest that says how the system under test should react to them.")
		}},
		// The head of Several batches, and the same head with a title too long
		// for the room the button leaves it - the title has to end before the
		// button rather than run under it.
		{"a title with a button for the whole screen", func() fyne.CanvasObject {
			return parts.TitledWith("Several batches", "Several batches of files in one run, each with its own format and size.",
				parts.NewButton(parts.Secondary, "Open recipe...", func() {}))
		}},
		{"a long title before its button", func() fyne.CanvasObject {
			return parts.TitledWith(longText, longText, parts.NewButton(parts.Secondary, "Open recipe...", func() {}))
		}},
		{"the name of a field", func() fyne.CanvasObject { return parts.Heading("Output directory") }},
		{"the name of a block inside a section", func() fyne.CanvasObject { return parts.Subheading("Typically finds") }},
		{"a paragraph", func() fyne.CanvasObject {
			return parts.Prose("Every file has exactly the size you ask for, to the byte, or the run refuses before writing anything.")
		}},
		{"an explanation naming values to type", func() fyne.CanvasObject {
			// The groups of the picture sizes preset, where the owner could
			// not tell the names to type from the words describing them.
			return parts.Explanation("Which sizes the set holds: `screens` for the sizes of screens, `avatars` for profile " +
				"pictures and `social` for covers, banners, posts and thumbnails. Leave it at `all` for every one of them.")
		}},
		{"a note that has to stay visible", func() fyne.CanvasObject {
			return parts.Note("The limit of 100 000 files is this tool's, not the disk's.")
		}},
		{"a list of short statements", func() fyne.CanvasObject {
			return parts.Bullets([]string{"Upload validators", "Size limits", "Archive handling"})
		}},
		{"a list whose items do not fit on one line", func() fyne.CanvasObject {
			// Here because the list above could not show it and the window
			// now draws one: the About screen's three steps, where the third
			// runs to two lines. Rule 4 of the owner's list asks every
			// component to be in this catalogue with a very long text in it,
			// and a marker beside a wrapped item is exactly the case that
			// list of short statements cannot ask about (O235).
			// Twice the long line rather than once: measured off the stored
			// tree, one of them is 504 px inside 777 px of room and does not
			// wrap at all, so a state built from it would have been a state
			// that cannot show the thing it is named after.
			return parts.Bullets([]string{"One line", longText + " " + longText})
		}},
		{"a caption, the smallest rank", func() fyne.CanvasObject {
			return parts.Caption("10 485 760 B")
		}},
		// A table of words - what is carried in the binary, under which
		// licence, and whose - and the row whose first two columns ask for
		// so much that the last would be left a sliver, which is the one the
		// About screen really has.
		{"a table of three columns, the last one wrapping", func() fyne.CanvasObject {
			return parts.Ledger([][3]string{
				{"fyne.io/fyne/v2", "BSD-3-Clause", "(C) 2018 Fyne.io developers (see AUTHORS)"},
				{"Mesa 3D, llvmpipe software renderer  26.2.0", "MIT AND Apache-2.0 WITH LLVM-exception AND BSL-1.0",
					"Copyright (C) 1999-2007 Brian Paul, Copyright (C) 2008 VMware, Inc."},
				{"golang.org/x/text", "BSD-3-Clause", longText},
			})
		}},
		// What a tool found, under headings: the two columns of paths share
		// the room the numbers leave.
		{"a table under headings, with two columns that wrap", func() fyne.CanvasObject {
			return parts.WordTable([]string{"Photo", "Before", "After", "Saved", "Width and height", "New file"}, [][]string{
				{"IMG_1.jpg", "4.2 MB", "98.1 KB", "97%", "4032 x 3024 > 1846 x 1385", "smaller/IMG_1.jpg"},
				{longText + ".png", "", "1 023.9 KB", "0%", "800 x 600", "smaller/" + longText + ".png"},
			}, []bool{true, false, false, false, false, true})
		}},
		{"a long line at every rank", func() fyne.CanvasObject {
			return parts.Column(parts.GapField,
				parts.Title(longText), parts.Heading(longText), parts.Subheading(longText),
				parts.Prose(longText), parts.Note(longText))
		}},
	}}
}

// barAfterARun is the bar the way a finished run leaves it when what the run
// offers has no room beside the buttons that run something: the offers on a
// line of their own under them (parts.ActionRow).
func barAfterARun() fyne.CanvasObject {
	return parts.ActionBarEnds(container.NewHBox(parts.NewButton(parts.Quiet, "Donate", func() {}).InTheBar()),
		parts.NewButton(parts.Secondary, "Copy command", func() {}).InTheBar(),
		parts.ActionRow([]fyne.CanvasObject{
			parts.NewButton(parts.Secondary, "Preview", func() {}).InTheBar(),
			parts.NewButton(parts.Primary, "Generate", func() {}).InTheBar()},
			parts.NewButton(parts.Secondary, "Open folder", func() {}).InTheBar(),
			parts.NewButton(parts.Secondary, "Open manifest", func() {}).InTheBar(),
			parts.NewButton(parts.Secondary, "Open instructions with a much longer name", func() {}).InTheBar()))
}

// readWithButton is something to read with a button about it at its right edge.
func readWithButton(said string) fyne.CanvasObject {
	return parts.WithButton(parts.Prose(said), parts.NewButton(parts.Secondary, "Copy", func() {
		// Shown and never pressed: this window only draws the parts.
	}))
}

// What a screen is built from besides its fields: the panel a section is,
// the line between two things, and the bar a run is started from.
func structure() Entry {
	twoRows := func() []fyne.CanvasObject {
		s := form()
		one := s.Add("size", "Size", "10mb", parts.NoDetail, parts.NewEntry())
		two := s.Add("count", "How many files", "1", parts.NoDetail, parts.NewEntry())
		return []fyne.CanvasObject{one, two}
	}
	return Entry{Name: "Section", Covers: []string{"Divider", "ActionBar", "ActionBarEnds", "ActionRow"}, States: []State{
		{"a section of two rows", func() fyne.CanvasObject {
			return parts.Section("File configuration", twoRows()...)
		}},
		{"a section with a line across it", func() fyne.CanvasObject {
			rows := twoRows()
			return parts.Section("Output", rows[0], parts.Divider(), rows[1])
		}},
		{"a list of things to read, each with its button", func() fyne.CanvasObject {
			return parts.Section("Results", readWithButton("a short one"), readWithButton(longText))
		}},
		{"the bar a run starts from", func() fyne.CanvasObject {
			// Composed the way the work screens compose it: the rail at the
			// left edge, the buttons in a row of their own, centred.
			return parts.ActionBar(container.NewHBox(parts.NewButton(parts.Quiet, "Donate", func() {}).InTheBar()),
				parts.ButtonRow(
					parts.NewButton(parts.Secondary, "Preview", func() {}).InTheBar(),
					parts.NewButton(parts.Primary, "Generate", func() {}).InTheBar()))
		}},
		{"the bar with a button at its right end", func() fyne.CanvasObject {
			// Copy command's place on the work screens: the run buttons stay
			// centred between the two ends.
			return parts.ActionBarEnds(container.NewHBox(parts.NewButton(parts.Quiet, "Donate", func() {}).InTheBar()),
				parts.NewButton(parts.Secondary, "Copy command", func() {}).InTheBar(),
				parts.ButtonRow(
					parts.NewButton(parts.Secondary, "Preview", func() {}).InTheBar(),
					parts.NewButton(parts.Primary, "Generate", func() {}).InTheBar()))
		}},
		{"the bar after a run, its offers on a line of their own", barAfterARun},
		{"fields in columns, each as wide as its value needs", func() fyne.CanvasObject {
			s := form()
			return parts.Section("File configuration",
				s.Add("format", "Format", "", parts.NoDetail, parts.NewChooser([]string{"avif", "png"}, nil)),
				s.Add("size", "Size", "10mb", parts.NoDetail, parts.Numeric(parts.NewEntry())),
				s.Add("count", "How many files", "1", parts.NoDetail, parts.Numeric(parts.NewEntry())),
				s.Add("damage", "Damage", "", parts.NoDetail, parts.NewChooser([]string{"none"}, nil)),
				parts.Wide(s.Add("dir", "Output directory", "", parts.NoDetail, parts.NewEntry())))
		}},
		{"a row with a refusal under it", func() fyne.CanvasObject {
			s := form()
			grid := parts.Section("File configuration",
				s.Add("size", "Size", "10mb", parts.NoDetail, parts.Numeric(parts.NewEntry())),
				s.Add("count", "How many files", "1", parts.NoDetail, parts.Numeric(parts.NewEntry())),
				s.Add("seed", "Seed", "0", parts.NoDetail, parts.Numeric(parts.NewEntry())))
			s.Mark("size", errors.New("size 3 B is below the smallest png, which is 73 B"))
			s.Mark("count", errors.New(longText))
			return grid
		}},
		{"a section with a long title", func() fyne.CanvasObject {
			return parts.Section(longText, twoRows()...)
		}},
	}}
}
