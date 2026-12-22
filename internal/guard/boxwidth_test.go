package guard

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"fyne.io/fyne/v2/test"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/parts"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/window"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

// A box is a promise about what goes in it.
//
// Measured off a render on 2026-08-20: the width and height boxes of a BMP
// were 806 px wide for a whole number from 1 to 20000, on a screen where "how
// many" - also a whole number - was 140. Two boxes on one screen, the same
// kind of value, six times the difference. A box running most of the window
// while holding four digits promises something the field cannot take, and it
// costs a full row of height each.
//
// Asked of every format the registry holds rather than of BMP, because the
// width comes from the declared kind and nothing here names a format.
func TestABoxForANumberIsNotAsWideAsTheForm(t *testing.T) {
	generate, choose, _ := formatsLaidOut(t)

	checked := 0
	for _, d := range format.All() {
		choose.to(d.ID)
		for _, p := range d.Properties {
			if p.Kind != format.PropertyInt && p.Kind != format.PropertySize && p.Kind != format.PropertyDuration {
				continue
			}
			control := controlUnder(generate, settingLabelOf(p))
			if control == nil {
				t.Errorf("%s declares %q and the window draws no field for it", d.ID, p.Name)
				continue
			}
			width := typedInWidth(control)
			if width > float32(parts.ColumnWidth)/2 {
				t.Errorf("%s.%s holds a %s and its box is %.0f px of a %.0f px column."+
					" A box that wide promises something the value cannot be",
					d.ID, p.Name, p.Kind, width, float32(parts.ColumnWidth))
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no format declares a number or a size, so this guard checked nothing")
	}
	t.Logf("%d boxes for a number or a size, none of them the width of the form", checked)
}

// And it is wide enough for what it is already showing.
//
// The other half, and it is here because shrinking the boxes broke it on the
// first try: at the width every other number box uses, "worked out from the
// size" was cut off mid-word. A box too narrow to show its own placeholder is
// the same defect as one six times too wide - it is not the width of what goes
// in it.
func TestABoxIsWideEnoughForItsOwnPlaceholder(t *testing.T) {
	generate, choose, _ := formatsLaidOut(t)

	checked := 0
	for _, d := range format.All() {
		choose.to(d.ID)
		for _, p := range d.Properties {
			if p.Kind != format.PropertyInt && p.Kind != format.PropertySize && p.Kind != format.PropertyDuration {
				continue
			}
			control := controlUnder(generate, settingLabelOf(p))
			if control == nil {
				continue
			}
			hint := placeholderShownFor(p)
			if needs, got := boxNeededFor(hint), typedInWidth(control); got < needs {
				t.Errorf("%s.%s shows %q, which needs a box of %.0f px, in a box %.0f px wide - so it is cut off",
					d.ID, p.Name, hint, needs, got)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no format declares a number or a size, so this guard checked nothing")
	}
}

// placeholderShownFor is what an untouched box of this setting says, worked out
// the same way the window works it out.
//
// A copy of one line rather than a call, because the window's own is
// unexported - and it is the string the guard has to know to ask its question
// at all. TestTheWindowDrawsAFieldForEveryDeclaredProperty already pins that
// the sentence under the field comes from the declaration, so the two cannot
// drift apart in what they mean.
func placeholderShownFor(p format.Property) string {
	if p.Default == "" {
		return text.PlaceholderWorkedOut()
	}
	return text.PlaceholderLeftEmpty(p.Default)
}

// boxNeededFor is how wide a box has to be to show words without cutting
// them: the words, and the two paddings on each side the toolkit lays an
// entry's text out inside.
//
// Written out here rather than asked of parts.roomFor, which says the same
// thing, because a guard that called it would agree with it whatever it said.
// One copy for both screens since a review of #195: the single batch screen
// compared the words with the whole box, the batch screen with the room inside
// it, and "worked out from the size" - 165 px of words - fits the first in a
// 179 px box and not the second.
func boxNeededFor(words string) float32 {
	return fyne.MeasureText(words, theme.TextSize(), fyne.TextStyle{}).Width + theme.InnerPadding()*2 + theme.Padding()*2
}

// formatsLaidOut opens the window, puts it on a canvas and hands back a way to
// change format that leaves the screen laid out afterwards.
//
// Laid out is the point. The first version of this guard read MinSize, and a
// bare entry asks for very little however wide it is drawn - so a mutation
// taking the width control away entirely left it green. What a person sees is
// the size the layout gave the box, which only exists once something has been
// laid out, and choosing a format rebuilds that part of the tree.
// It returns the host as well, which is the repair made on 2026-08-27.
//
// Without it a guard that presses Generate has nothing to join the work with,
// and since 2026-08-26 planning runs on a worker - so the guard reads the
// screen before the refusal has reached it. Measured:
// TestARefusalNamesTheBoxTheWayTheScreenNamesIt saw nothing on screen but the
// word "Width", which is the label of the field, and so passed both of its
// checks trivially - one satisfied by the label alone, the other by there
// being no line carrying a refusal at all. The full mutation run reported it
// as a hole.
func formatsLaidOut(t *testing.T) (fyne.CanvasObject, *formatChooser, *fakeHost) {
	t.Helper()
	ourTheme(t)
	host := newFakeHost(t)
	window.Open(host)
	if host.content == nil {
		t.Fatal("opening the window put no screen in it")
	}
	w := test.NewWindow(host.content)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(window.LargestOpening.Width, 1600))

	generate := tabNamed(t, host.content, text.TabOneTarget())
	picker, ok := controlUnder(generate, text.FieldFormat()).(*parts.Chooser)
	if !ok {
		t.Fatal("the format field is not a list to choose from, so this guard read the wrong tree")
	}
	return generate, &formatChooser{t: t, w: w, picker: picker}, host
}

type formatChooser struct {
	t      *testing.T
	w      fyne.Window
	picker *parts.Chooser
}

// to chooses a format and lays the screen out again. Resizing to the size it
// already is does nothing, so it goes past and comes back.
func (c *formatChooser) to(id string) {
	c.t.Helper()
	c.picker.SetSelected(id)
	c.w.Resize(fyne.NewSize(window.LargestOpening.Width, 1599))
	c.w.Resize(fyne.NewSize(window.LargestOpening.Width, 1600))
}

// typedInWidth is how wide the box a person types into ended up.
//
// The registered control is a wrapper - Sized decides the width and is itself
// stretched to the column by the layout above it - so asking the registered
// object its size answers about the wrapper and reports the full width for
// every field. The same trap parts.inside exists for, and it cost this guard
// a run: it reported nine boxes at 808 px of an 820 px column while the render
// beside it showed them at 178.
func typedInWidth(control fyne.CanvasObject) float32 {
	widest := float32(0)
	var step func(o fyne.CanvasObject)
	step = func(o fyne.CanvasObject) {
		switch v := o.(type) {
		case *parts.Entry:
			if v.Size().Width > widest {
				widest = v.Size().Width
			}
		case *fyne.Container:
			for _, child := range v.Objects {
				step(child)
			}
		}
	}
	step(control)
	if widest == 0 {
		return control.Size().Width
	}
	return widest
}

// The same rule on the screen that draws the same settings again.
//
// Two screens build a field from a declaration: the single batch screen and
// the batch list. They went through different code and only one of them was
// fixed on the first try - which is the shape D1 keeps coming apart in, one
// surface at a time. Measured before this: the batch list drew bmp.width at
// the full column width while the single batch screen drew it at 178 px.
func TestABoxForANumberIsNotAsWideAsTheFormOnTheBatchScreen(t *testing.T) {
	ourTheme(t)
	host := newFakeHost(t)
	window.Open(host)
	if host.content == nil {
		t.Fatal("opening the window put no screen in it")
	}
	batches := selectTab(t, host.content, text.TabRecipe())
	w := test.NewWindow(host.content)
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(window.LargestOpening.Width, 1600))

	picker, ok := controlUnder(batches, text.FieldFormat()).(*parts.Chooser)
	if !ok {
		t.Fatal("the first batch has no format list, so this guard read the wrong tree")
	}
	// Laid out again after each choice, because choosing rebuilds this part of
	// the tree and a box that has not been laid out reports the size it asks
	// for rather than the size it got. That is what let the first version of
	// this guard pass against a screen drawing every box at the full width.
	layOut := func() {
		w.Resize(fyne.NewSize(window.LargestOpening.Width, 1599))
		w.Resize(fyne.NewSize(window.LargestOpening.Width, 1600))
	}

	checked := 0
	// What a format declares arrives folded away since 2026-08-25, and a box
	// that is not on the screen has no laid out width - so without this the
	// guard measured zero for every format and stayed green against a screen
	// drawing every box full width. Caught by the mutation runner rather than
	// by reading it: O127, where a mutation finds its pattern, compiles, and
	// proves nothing because what it breaks no longer reaches the assertion.
	//
	// Opened once and asserted open afterwards, because the fold is remembered
	// across a change of format - pressing it again would shut it.
	opened := false
	for _, d := range format.All() {
		narrow := false
		for _, p := range d.Properties {
			if p.Kind == format.PropertyInt || p.Kind == format.PropertySize || p.Kind == format.PropertyDuration {
				narrow = true
			}
		}
		if !narrow {
			continue
		}
		picker.SetSelected(d.ID)
		if opened {
			assertFoldOpen(t, batches, "", text.SettingsFor(d.ID))
		} else {
			openFold(t, batches, "", text.SettingsFor(d.ID))
			opened = true
		}
		layOut()
		for _, p := range d.Properties {
			if p.Kind != format.PropertyInt && p.Kind != format.PropertySize && p.Kind != format.PropertyDuration {
				continue
			}
			control := controlUnder(batches, settingLabelOf(p))
			if control == nil {
				t.Errorf("%s declares %q and the batch screen draws no field for it", d.ID, p.Name)
				continue
			}
			width := typedInWidth(control)
			if width > float32(parts.ColumnWidth)/2 {
				t.Errorf("on the batch screen %s.%s holds a %s and its box is %.0f px of a %.0f px column",
					d.ID, p.Name, p.Kind, width, float32(parts.ColumnWidth))
			}
			// And no narrower than what it shows when left alone, which is the
			// half the grid made the one that matters: since 2026-09-23 a box
			// left unshaped takes one column, 179 px here, and "worked out from
			// the size" needs 189 px of box (boxNeededFor). Measured on
			// 2026-10-15, shaped 374 px and unshaped 179, and until then this
			// guard asked only for the ceiling, which both pass.
			hint := placeholderShownFor(p)
			if needs := boxNeededFor(hint); width < needs {
				t.Errorf("on the batch screen %s.%s shows %q, which needs %.0f px, in a box %.0f px wide - so it is cut off",
					d.ID, p.Name, hint, needs, width)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no format with a number reached the batch screen, so this guard checked nothing")
	}
}

// settingLabelOf is what the label above a declared setting reads.
func settingLabelOf(p format.Property) string { return text.SettingLabel(p.Name) }

// A declared setting stands its box on the same edge as every field above
// it, on both screens that draw them.
//
// Until 2026-09-14 this guard asked for two narrow settings to SHARE a row,
// because a name standing over its box left two thirds of the panel empty
// beside it and pairing took the batch screen from 1259 px to 1173. A form
// laid out as rows has no such width to fill - a row is as tall as one box -
// and the property that replaces it is GUI rule 13: the box of a setting a
// format declares begins where the box of "Format" begins, however long the
// setting's name. That is what a column of names worked out from EVERY name
// buys, and what a column measured from the fields on the screen would
// break the moment a format with a longer setting name was chosen.
//
// Both screens, because the width went into one of them first and the other
// kept drawing full width boxes until the next commit - and then the pairing
// went into one of them first as well. It is the same declaration drawn by two
// pieces of code, so it is the same defect waiting twice.
func TestADeclaredSettingStandsOnTheSameEdgeAsTheFieldsAboveIt(t *testing.T) {
	ourTheme(t)
	content, _ := laidOutWindow(t)

	for _, tab := range []string{text.TabOneTarget(), text.TabRecipe()} {
		t.Run(tab, func(t *testing.T) {
			screen := tabContent(t, content, tab)

			picker, ok := controlUnder(screen, text.FieldFormat()).(*parts.Chooser)
			if !ok {
				t.Fatal("this screen has no format list, so this guard read the wrong tree")
			}
			// A format declaring settings with names of two lengths.
			picker.SetSelected("bmp")
			// What a format declares arrives folded away since 2026-08-25, and
			// a box that is not on the screen has no position to measure.
			openFold(t, screen, "", text.SettingsFor("bmp"))

			format, ok := objectBox(screen, controlUnder(screen, text.FieldFormat()))
			if !ok {
				t.Fatal("the format list is not laid out")
			}
			// Since 2026-09-23 the settings a format declares stand in a group
			// framed inside the section, laid in the same grid of columns the
			// section uses - so the first of them begins on the group's inner
			// edge, the format list's edge moved in by the frame's room, and
			// none of them begins before it.
			edge := format.X + parts.GroupInset
			for i, name := range []string{"width", "height"} {
				control := controlUnder(screen, text.SettingLabel(name))
				if control == nil {
					t.Fatalf("bmp declares %s and no field on this screen holds it", name)
				}
				box, ok := objectBox(screen, control)
				if !ok {
					t.Fatalf("the box for %s is not laid out", name)
				}
				if off := box.X - edge; i == 0 && (off > 1 || off < -1) {
					t.Errorf("the box for %s begins at x=%.0f and the group's inner edge is at x=%.0f, so the "+
						"first setting a format declares does not stand where its group begins", name, box.X, edge)
				}
				if box.X < edge-1 {
					t.Errorf("the box for %s begins at x=%.0f, before the group's inner edge at x=%.0f", name, box.X, edge)
				}
			}
		})
	}
}

// Only a path takes the whole row.
//
// The owner's question from the running window on 2026-09-21: why are Batch
// name, File names, Password, Spread, Kind of case and Manifest file name so
// long. They took the row on the sentence that free text has no length to
// promise, which is true and beside the point - a name is a short thing, and
// a box 806 px wide for one promises something the value will never be, the
// same defect TestABoxForANumberIsNotAsWideAsTheForm holds for a number.
// The one value that can be long is a path, so the output directory keeps
// the row and everything else typed into these screens is held under half
// the column.
//
// Every box a person types into, on all three screens, rather than the six
// the owner named: the seventh is the one nobody names. The folded sections
// are opened first, because a box that is not on the screen has no laid out
// width (the lesson of the guard above), and the two boxes the report named
// inside them - a password, a kind of case - are exactly the ones a guard
// reading the open screen would never see.
func TestOnlyAPathTakesTheWholeRow(t *testing.T) {
	ourTheme(t)
	host := newFakeHost(t)
	window.Open(host)
	if host.content == nil {
		t.Fatal("opening the window put no screen in it")
	}
	w := test.NewWindow(host.content)
	t.Cleanup(w.Close)
	layOut := func() {
		w.Resize(fyne.NewSize(window.LargestOpening.Width, 1599))
		w.Resize(fyne.NewSize(window.LargestOpening.Width, 1600))
	}
	layOut()

	batches := selectTab(t, host.content, text.TabRecipe())
	// A zip holds the one password box in the registry, and the notes hold the
	// kind of case.
	if picker, ok := controlUnder(batches, text.FieldFormat()).(*parts.Chooser); ok {
		picker.SetSelected("zip")
	} else {
		t.Fatal("the first batch has no format list, so this guard read the wrong tree")
	}
	openFold(t, batches, "", text.SettingsFor("zip"))
	openFold(t, batches, text.BatchHeading(1), text.SectionManifestNotes())
	layOut()

	half := float32(parts.ColumnWidth) / 2
	checked, paths := 0, 0
	for _, tab := range []string{text.TabOneTarget(), text.TabPresets(), text.TabRecipe()} {
		screen := selectTab(t, host.content, tab)
		layOut()
		path := controlUnder(screen, text.FieldOutputDir())
		if path == nil {
			t.Fatalf("the %s screen has no output directory, so this guard cannot tell the path from the rest", tab)
		}
		onThePath := map[fyne.CanvasObject]bool{}
		walk(path, func(o fyne.CanvasObject) { onThePath[o] = true })

		walk(screen, func(o fyne.CanvasObject) {
			box, is := o.(*parts.Entry)
			if !is || !box.Visible() || box.Size().Width == 0 {
				return
			}
			if onThePath[box] {
				paths++
				return
			}
			checked++
			if box.Size().Width > half {
				t.Errorf("%s: the box holding %q (placeholder %q) is %.0f px of a %d px column, and only a path is allowed the row",
					tab, box.Text, box.PlaceHolder, box.Size().Width, parts.ColumnWidth)
			}
		})
	}
	// The boxes the owner named, by name, so a screen that stopped drawing
	// one of them is a red guard and not a smaller count.
	for _, named := range []struct{ tab, label string }{
		{text.TabOneTarget(), text.FieldTargetID()},
		{text.TabOneTarget(), text.FieldNameTemplate()},
		{text.TabPresets(), text.SettingLabel("spread")},
		{text.TabRecipe(), text.FieldManifest()},
		{text.TabRecipe(), text.FieldGroup()},
		{text.TabRecipe(), text.FieldPurpose()},
		{text.TabRecipe(), text.SettingLabel("password")},
	} {
		screen := selectTab(t, host.content, named.tab)
		if named.tab == text.TabPresets() {
			// The box measured here belongs to size-boundaries, so the preset
			// is named rather than left to whichever one the screen opens with.
			choosePreset(t, screen, "size-boundaries")
		}
		layOut()
		control := controlUnder(screen, named.label)
		if control == nil {
			t.Errorf("%s: no field is labelled %q, so its width cannot be measured", named.tab, named.label)
			continue
		}
		if width := typedInWidth(control); width == 0 || width > half {
			t.Errorf("%s: the box under %q is %.0f px wide (nought is a box not on the screen)", named.tab, named.label, width)
		}
	}
	if checked < 6 || paths < 3 {
		t.Fatalf("checked %d boxes and %d paths across three screens, which is not the whole window", checked, paths)
	}
	t.Logf("%d boxes held under half the column, %d paths allowed the row", checked, paths)
}

// A box for a value declared long takes the row, and on the Tools tab nothing
// else but a path does.
//
// The guard above holds three screens and none of them declares a long value.
// The Tools tab has one: the checksum a file should have, 64 digits for a
// sha256, drawn 140 px wide until 2026-09-30 and showing about twenty of them
// (docs/NARZEDZIA-SUMY-2026-09-29.md §14). Every tool of the registry is chosen
// in turn, so one registered tomorrow is held the day it arrives, and the long
// boxes are counted, so a screen that stopped drawing the one there is today
// turns this red rather than passing on nothing.
func TestALongValueTakesTheRowAndOnTheToolsTabNothingElseButAPathDoes(t *testing.T) {
	ourTheme(t)
	host := newFakeHost(t)
	window.Open(host)
	w := test.NewWindow(host.content)
	t.Cleanup(w.Close)
	layOut := func() {
		w.Resize(fyne.NewSize(window.LargestOpening.Width, 1599))
		w.Resize(fyne.NewSize(window.LargestOpening.Width, 1600))
	}
	screen := selectTab(t, host.content, text.TabTools())
	menu := chooserUnder(t, screen, text.FieldTool())

	half := float32(parts.ColumnWidth) / 2
	long, short := 0, 0
	for _, d := range tool.All() {
		menu.SetSelected(text.ToolChoice(d.ID, d.Question))
		layOut()
		mayTakeTheRow := map[fyne.CanvasObject]bool{}
		allowed := func(label string) {
			if control := controlUnder(screen, label); control != nil {
				walk(control, func(o fyne.CanvasObject) { mayTakeTheRow[o] = true })
			}
		}
		for _, in := range d.Inputs {
			allowed(text.SettingLabel(in.Name))
		}
		for _, p := range d.Settings {
			// Named here and not asked of TakesTheRow: the window asks that, and
			// one more kind added to it by mistake has to be seen.
			if p.Text == format.TextLong || p.Text == format.TextFolder {
				allowed(text.SettingLabel(p.Name))
			}
		}
		walk(screen, func(o fyne.CanvasObject) {
			box, is := o.(*parts.Entry)
			if !is || !box.Visible() || box.Size().Width == 0 {
				return
			}
			switch {
			case !mayTakeTheRow[box] && box.Size().Width > half:
				t.Errorf("%s: the box with placeholder %q is %.0f px of a %d px column, and only a path or a long value may take the row",
					d.ID, box.PlaceHolder, box.Size().Width, parts.ColumnWidth)
			case mayTakeTheRow[box]:
			default:
				short++
			}
		})
		for _, p := range d.Settings {
			if p.Text != format.TextLong && p.Text != format.TextFolder {
				continue
			}
			width := typedInWidth(controlUnder(screen, text.SettingLabel(p.Name)))
			if width <= half {
				t.Errorf("%s declares %s long and its box is %.0f px, under half the %d px column", d.ID, p.Name, width, parts.ColumnWidth)
			}
			long++
		}
	}
	if long == 0 || short == 0 {
		t.Fatalf("measured %d long boxes and %d short ones on the Tools tab - the checksum a file should have is declared long, "+
			"so this guard read a screen that is not the one it was written for", long, short)
	}
	t.Logf("%d long boxes took the row, %d short ones stayed under half the column", long, short)
}
