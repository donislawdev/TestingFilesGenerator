package catalogue

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
)

// The open list draws its rows only once it has a canvas to draw them on, so
// the two states a row has under a person's hands - the pointer on it and the
// keyboard on it - cannot be reached from a builder that runs before the
// canvas exists. They are looked at as stored scenes of the window instead
// (generate-menu-hovered and generate-menu-keyed), which is where they arise.
// What CAN be built here is everything the list is given: few values, many,
// a value already chosen, the kind of thing each value is, and the room a
// window leaves it - the list has no ceiling of its own, the window it opens
// in sets one (parts.ListCeiling), so the cut face is built by telling the
// list about a short window.
//
// Nor has it a width of its own. On a form the list is as wide as the box it
// drops from - the list of formats wider, for the names beside its values -
// and on its own it is as wide as a row with no words, so a list
// stood here bare was a 42 px strip with the first letter of each value on
// it - seen on the render of 2026-09-15, and accepted with the rest of the
// catalogue before anybody read it at that height. Each state is drawn as
// wide as the box a menu of the same values would be, which is the rule the
// form follows.
func openList() Entry {
	few := []string{"png", "jpg", "avif"}
	many := []string{"avif", "bmp", "csv", "docx", "gif", "html", "ico", "jpg", "json", "jxl", "log", "md"}
	// shortWindow is the height of the window the cut state stands in - a
	// value the state is given, like the words above, not a look. Tall enough
	// for a few rows of the list and not for all twelve.
	const shortWindow = 240
	return Entry{Name: "OpenList", Covers: []string{"ListRow", "KindOfFile", "FilterBox", "KindHeading"}, Natural: true, States: []State{
		{"a few values, one chosen", func() fyne.CanvasObject {
			return asWideAsItsBox(few, parts.NewOpenList(few, "jpg", func(string, bool) {}, func(bool) {}))
		}},
		{"nothing chosen yet", func() fyne.CanvasObject {
			// The list under a box that shows "not stated": no tick anywhere,
			// and the words start where the box's word does. The state the
			// owner reported as words floating in a rectangle (O220).
			return asWideAsItsBox(few, parts.NewOpenList(few, "", func(string, bool) {}, func(bool) {}))
		}},
		{"more values than a short window shows at once", func() fyne.CanvasObject {
			l := parts.NewOpenList(many, "json", func(string, bool) {}, func(bool) {})
			l.LimitTo(parts.ListCeiling(shortWindow))
			return asWideAsItsBox(many, l)
		}},
		{"every value with the kind of thing it is", func() fyne.CanvasObject {
			l := parts.NewOpenList(many, "docx", func(string, bool) {}, func(bool) {})
			l.KindOf = parts.KindOfFile
			return asWideAsItsBox(many, l)
		}},
		{"every value drawn under its name, longer than the value", func() fyne.CanvasObject {
			// As wide as the box that draws the names, which is wider than
			// one drawing the values.
			box := parts.NewChooser(namedValues, func(string) {})
			box.ShownAs = nameOfValue
			l := parts.NewOpenList(namedValues, "landscape", func(string, bool) {}, func(bool) {})
			l.ShowEach(nameOfValue)
			return asWideAsTheBoxOf(box, l)
		}},
		{"a long value", func() fyne.CanvasObject {
			values := []string{longText, "png"}
			return asWideAsItsBox(values, parts.NewOpenList(values, "png", func(string, bool) {}, func(bool) {}))
		}},
		{"every format, under the heading of its kind, with a box to filter", func() fyne.CanvasObject {
			return everyFormat("")
		}},
		{"typed into, with the letters that matched in bold", func() fyne.CanvasObject {
			return everyFormat("p")
		}},
		{"typed into, with nothing left", func() fyne.CanvasObject {
			return everyFormat("zz")
		}},
	}}
}

// everyFormat is the list the format menu drops down - every format, grouped,
// with its filter - holding what was typed into the filter. As tall as a short
// window lets it be, the way the form's own list is.
func everyFormat(typed string) fyne.CanvasObject {
	ids := format.IDs()
	l := parts.NewOpenList(ids, "png", func(string, bool) {}, func(bool) {})
	l.KindOf = parts.KindOfFile
	l.GroupUnder(parts.KindHeading)
	l.NameEach(parts.NameOfFormat)
	l.WithFilter()
	l.LimitTo(parts.ListCeiling(everyFormatWindow))
	if typed != "" {
		l.Filter().SetText(typed)
	}
	return asWideAsItsBox(ids, l)
}

// everyFormatWindow is the height of the window the list of every format
// stands in here - a value the state is given, like the words above, not a
// look. Tall enough to show a few headings and the rows under them.
const everyFormatWindow = 640

// asWideAsItsBox gives an open list the width it is drawn at under the menu it
// would drop from: the box a Chooser of the same values is given by
// parts.Menu, or wider where the list needs it - the list of formats, which
// names every value (parts.ListWidth).
func asWideAsItsBox(values []string, list *parts.OpenList) fyne.CanvasObject {
	return asWideAsTheBoxOf(parts.NewChooser(values, func(string) {}), list)
}

// asWideAsTheBoxOf is asWideAsItsBox for a box that is given more than its
// values - the names it draws them under.
func asWideAsTheBoxOf(box *parts.Chooser, list *parts.OpenList) fyne.CanvasObject {
	return parts.Sized(parts.ListWidth(box), list)
}

func tabs() Entry {
	// The strip as the window has it, five screens since the Preferences
	// tab of 2026-09-29.
	five := func() *parts.Tabs {
		return parts.NewTabs(
			&parts.Tab{Text: "Single batch", Content: parts.Prose("the first screen")},
			&parts.Tab{Text: "Presets", Content: parts.Prose("the second screen")},
			&parts.Tab{Text: "Several batches", Content: parts.Prose("the third screen")},
			&parts.Tab{Text: "Preferences", Content: parts.Prose("the fourth screen")},
			&parts.Tab{Text: "About", Content: parts.Prose("the fifth screen")},
		)
	}
	return Entry{Name: "Tabs", Covers: []string{"TabWord", "Tabbed"}, States: []State{
		{"the strip, first word chosen", func() fyne.CanvasObject { return five() }},
		{"a word under the pointer", func() fyne.CanvasObject {
			t := five()
			t.Words()[1].MouseIn(&desktop.MouseEvent{})
			return t
		}},
		{"a word holding the keyboard", func() fyne.CanvasObject {
			t := five()
			t.Words()[2].FocusGained()
			return t
		}},
		{"the strip with its screens under it", func() fyne.CanvasObject {
			return parts.Tabbed(five())
		}},
		{"long words", func() fyne.CanvasObject {
			return parts.NewTabs(
				&parts.Tab{Text: longText, Content: parts.Prose("one")},
				&parts.Tab{Text: "Short", Content: parts.Prose("two")},
			)
		}},
	}}
}

// actionLine is a sentence with the one button that answers it. UndoLine is
// the line that stands where the last press changed the list of batches, with
// Undo: a removed batch with a short summary, a long one that wraps, the
// plain line of a batch whose head said nothing, and a recipe opened over the
// form. The last state is the line Cover lays over the whole window while the
// chooser of a Linux desktop is open, drawn here as the line alone, since a
// cover is the whole window and not a part of it.
func actionLine() Entry {
	return Entry{Name: "ActionLine", Covers: []string{"UndoLine"}, States: []State{
		{"a batch removed", func() fyne.CanvasObject { return undoSaying("Batch removed: invoices · pdf · 10 files · 1mb") }},
		{"long summary", func() fyne.CanvasObject { return undoSaying("Batch removed: " + longText + " · png · 1000 files") }},
		{"nothing said", func() fyne.CanvasObject { return undoSaying("Batch removed") }},
		{"a recipe opened", func() fyne.CanvasObject { return undoSaying("Opened archive-upload.yaml - 9 batches") }},
		{"waiting for a chooser", func() fyne.CanvasObject {
			line, _ := parts.ActionLine("Your system opened a window of its own to choose in. It may be behind this one. Stop choosing closes it and changes nothing here.", "Stop choosing", func() {})
			return line
		}},
	}}
}

// undoSaying is the line with Undo pressing nothing.
func undoSaying(said string) fyne.CanvasObject {
	line, _ := parts.UndoLine(said, func() {})
	return line
}
