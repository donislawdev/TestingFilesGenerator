package parts

import (
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// PropertyField is a control drawn from a declaration, with the way to read it
// back.
type PropertyField struct {
	// Name is the key this value goes under, exactly as the format declared it.
	// Never translated - it is a contract key, G8.
	Name string
	// Control is the widget itself.
	Control fyne.CanvasObject
	// Value is what the user has put in, as text. Text because that is what a
	// recipe and a --set flag both carry, so the engine judges one thing however
	// it was asked.
	Value func() string
	// Chosen says whether what Value returns is something somebody picked,
	// rather than what the field started on.
	//
	// It exists because a menu cannot be empty: it opens on its declared
	// default and so always has a value, which is fine for what is SENT - a
	// default present and a default absent mean the same to a format - and
	// wrong for what is SAID. A folded section that lists every setting it
	// holds, whether or not anybody touched one, stops being a summary: log
	// declares seven and the line ran off the edge of the window, reported
	// from a screenshot on 2026-08-31.
	//
	// A box somebody types in answers this the old way, on emptiness, and
	// that difference is deliberate. For a preset parameter an empty box and
	// a typed default are NOT the same thing - the manifest records which
	// numbers were ours through defaulted, untouchable rule 5 - so hiding a
	// typed value there would hide a real one.
	Chosen func() bool
	// Set puts a value into the control, as the text a recipe carries it as,
	// and says whether the control can hold it: a menu holds only what it
	// lists and a switch only true and false. A recipe a screen opens has
	// been judged already, so a false here is a screen that cannot show a
	// value the reader accepted - and the screen says so rather than showing
	// something else.
	Set func(string) bool
	// Declared is the declaration the field was drawn from, so the rows can be
	// laid out, and what the fields send worked out, from the fields alone -
	// see DeclaredRows and StatedValues.
	Declared format.Property
	// placeHolder says again what an empty box does, for a setting whose
	// default a choice above it decides (format.DefaultBy) - see
	// applying.sayDefaults. Nil for every control that is not a box.
	placeHolder func(string)
}

// FromProperty draws the field a declaration describes.
//
// This is the whole reason properties are declared rather than only named. A
// declaration carries a name, a kind, a range or a closed set, a default and a
// sentence - which is everything needed to draw a field, so a format that gains
// a property gains its field with no window code at all.
//
// It validates nothing, and that is G1 rather than an omission. The value goes
// to the engine as text and the registry refuses what the declaration forbids,
// in the words the declaration builds. A number box that stops at its own idea
// of the range would be a second copy of the rules, and the copy would be the
// one that drifts - with the window quietly accepting or refusing something the
// command line does not.
//
// An empty control sends nothing rather than sending emptiness. The registry
// reads an empty value as "not stated", which is what leaving a field alone
// means, so a format that works its own answer out still gets to.
func FromProperty(p format.Property) PropertyField { return fromProperty(p, false) }

// fromProperty is FromProperty for a setting of a tool, or of anything else.
func fromProperty(p format.Property, ofATool bool) PropertyField {
	var f PropertyField
	switch p.Kind {
	case format.PropertyChoice:
		f = choiceField(p, ofATool)
	case format.PropertyBool:
		f = boolField(p)
	default:
		f = textField(p, ofATool)
	}
	f.Declared = p
	return f
}

// An empty control means "not stated", and no box somebody types in is filled
// in with its declared default. That is a correction rather than a preference,
// and it was found by a guard rather than by reading.
//
// Filling the default in makes "I did not state this" impossible to express
// from a window, because every field arrives at the engine carrying a value.
// For a format setting that is harmless - the value equals the default either
// way. For a preset parameter it destroys a contract: the manifest records
// WHICH numbers were ours through defaulted, untouchable rule 5, and a window
// that states everything would never mark anything. Measured on 2026-08-05 by
// running one preset from both surfaces: the command line recorded
// defaulted: [spread] and the window recorded nothing.
//
// Menus stopped being part of that on 2026-08-27, and the exception is measured
// rather than granted. The paragraph above stays because it is still true of
// every box a person types in - see choiceField for the two ends of the
// measurement that took menus out of it.
//
// What the default is stays visible, in the sentence under the field - Allowed
// ends with ", default 10mb" - and in the placeholder.

// choiceField is a closed set, so it is a list rather than a box to type in.
// Nobody can misspell a value that is not typed. A setting with a declared
// default opens on that default.
//
// It used to open on an extra first entry reading "not stated - a4", and the
// reason written here was that the entry is what lets the manifest record a
// value as defaulted rather than chosen, untouchable rule 5. Measured on
// 2026-08-27, at both ends, and that is not what happens at either:
//
//   - A format setting. An ICO run with embed left alone and one asking for
//     embed=bmp produce the same bytes and the same manifest, which writes
//     embed: bmp in both. The word defaulted appears in neither.
//   - A preset setting. Defaulted is built from the parameters a preset
//     DECLARES, and format is a global flag rather than one of them, so a run
//     that never states it records defaulted: [spread] and never names format.
//
// So the entry cost every menu a third value that read as a state and was not
// one, beside two entries that already did the same thing. The one thing it did
// change is recipe_hash, since two recipes differing by a line are two recipes,
// and no screen in this window writes a recipe out.
//
// Boxes somebody types in are NOT this case and were left alone: a preset's
// limit and spread are parameters, so an empty box there does reach the
// manifest as defaulted. Measured in the same run.
func choiceField(p format.Property, ofATool bool) PropertyField {
	sel := NewChooser(p.Choices, nil)
	sel.ShownAs = func(v string) string { return text.ChoiceName(p.Name, v) }
	sel.PlaceHolder = leftAlone(p, ofATool)
	if p.Default != "" {
		sel.SetSelected(p.Default)
	}
	return PropertyField{
		Name:    p.Name,
		Control: sel,
		Value:   func() string { return sel.Selected },
		Chosen:  func() bool { return sel.Selected != "" && sel.Selected != p.Default },
		Set: func(v string) bool {
			if !slices.Contains(p.Choices, v) {
				return false
			}
			sel.SetSelected(v)
			return true
		},
	}
}

// boolField is the one kind that cannot be left unstated. A switch has two
// positions and no third one for silence, so it starts where the declaration
// says and always sends what it shows.
func boolField(p format.Property) PropertyField {
	// A Toggle rather than the toolkit's own switch, for the reason Toggle
	// gives: pressed with the mouse, widget.Check leaves a disc behind it in
	// the focus colour and never takes it off. Declared settings are the second
	// place switches come from and the one nobody would remember, because there
	// is no bool property in the registry today - the first format to declare
	// one would have arrived with the defect already fixed everywhere else.
	check := NewToggle(nil)
	check.SetChecked(p.Default == "true")
	return PropertyField{
		Name:    p.Name,
		Control: check,
		Value:   func() string { return strconv.FormatBool(check.Checked) },
		Chosen:  func() bool { return strconv.FormatBool(check.Checked) != p.Default },
		Set: func(v string) bool {
			on, err := strconv.ParseBool(v)
			if err != nil || v != strconv.FormatBool(on) {
				return false
			}
			check.SetChecked(on)
			return true
		},
	}
}

// textField covers a number, a size and free text alike, because all three are
// a box somebody types into and the difference between them is what the engine
// accepts rather than what the box does.
func textField(p format.Property, ofATool bool) PropertyField {
	entry := NewEntry()
	entry.SetPlaceHolder(leftAlone(p, ofATool))
	return PropertyField{
		Name:    p.Name,
		Control: entry,
		Value:   func() string { return entry.Text },
		// A box answers on emptiness, for the reason on Chosen.
		Chosen: func() bool { return entry.Text != "" },
		Set: func(v string) bool {
			entry.SetText(v)
			return true
		},
		placeHolder: entry.SetPlaceHolder,
	}
}

// leftAlone is what happens if this field is not touched. A number or a size
// with no default is worked out from the size the file was asked for.
//
// Free text with no default is not, and until 2026-09-29 its box said it was:
// the password of an archive read "worked out from the size". Nothing is
// worked out there - an empty password is no password - and the same would
// have been said of the author of a PDF. What leaving it empty gives is the
// format's to say, in the sentence beside the box.
//
// Nor is anything worked out for a tool, which makes no file of any size: the
// limit of archive-scan read "worked out from the size" on the day it arrived
// (2026-10-19), and an empty limit is no limit.
//
// Nor for a setting whose default a choice above it decides, the limits of a
// server: those boxes said "worked out from the size" until 2026-12-17 (O383).
// What they say depends on the choice, so the form says it once it has the
// choice's value, and again whenever it changes - see applying.sayDefaults.
func leftAlone(p format.Property, ofATool bool) string {
	switch {
	case !p.DefaultBy.IsZero():
		return ""
	case p.Default != "" && len(p.Choices) > 0:
		// A value of a list is said the way the list says it.
		return text.PlaceholderLeftEmpty(text.ChoiceName(p.Name, p.Default))
	case p.Default != "":
		return text.PlaceholderLeftEmpty(p.Default)
	case p.Kind == format.PropertyText || ofATool:
		return text.PlaceholderNotSet()
	default:
		return text.PlaceholderWorkedOut()
	}
}

// leftAloneBy is what the empty box of p says while the choice its default
// follows holds value: "default: 1mb", or "default: no limit" where that value
// has no such limit. Nothing for a value the choice does not offer, which the
// form never holds.
func leftAloneBy(p format.Property, value string) string {
	def, ok := p.DefaultBy.For(value)
	switch {
	case !ok:
		return ""
	case def == "":
		return text.PlaceholderLeftEmpty(text.PlaceholderNoLimit())
	}
	return text.PlaceholderLeftEmpty(def)
}

// leftAloneEvery is every placeholder the box of p can show, so the box is
// made as wide as the widest - a box sized to the stack it opened on would cut
// the default of the next one mid-word.
func leftAloneEvery(p format.Property, ofATool bool) []string {
	if p.DefaultBy.IsZero() {
		return []string{leftAlone(p, ofATool)}
	}
	values := p.DefaultBy.Values()
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, leftAloneBy(p, v))
	}
	return out
}

// PropertyFields draws every field one format declares, in the order it
// declared them, each with the sentence saying what it takes.
//
// The sentence is Property.Allowed, which is the one "tfg formats" prints, put
// together in the window's language by Allowed. Two surfaces describing one
// format in two ways is D1 breaking in the place nobody thinks to compare, so a
// guard holds the English of the two to one sentence.
//
// Each field is registered with the screen, so a setting a format declares can
// be told it was the one refused. Until 2026-08-12 these were the only fields on
// either screen that could not: they were built with the plain Field function,
// which had nowhere to put a refusal, so "width must be between 1 and 20000"
// appeared at the foot of the form with nothing marked. Thirteen formats
// declare fourteen of these between them.
func PropertyFields(d format.Descriptor, into *Fields, tips *Tips) ([]PropertyField, []fyne.CanvasObject) {
	owner := text.FormatOwner(d.ID)
	fields := make([]PropertyField, 0, len(d.Properties))
	for _, p := range d.Properties {
		fields = append(fields, fromProperty(p, false))
	}
	objects := DeclaredRowsWith(owner, fields, into, tips, func(name string) string { return name }, d)

	// A rule binding two settings belongs beside them and nowhere else. Drawn
	// from Min and Max alone, two number boxes would offer twenty thousand by
	// twenty thousand and the run would refuse the pair - which is the defect
	// JointLimit was declared to close.
	//
	// Here rather than in DeclaredFields because only a format has them. A
	// preset declares parameters and no joint limits, so asking it for some
	// would be a field nothing fills.
	for _, j := range d.JointLimits {
		objects = append(objects, Note(JointLimit(owner, j)))
	}
	return fields, objects
}

// JointLimit is JointLimit.Describe in the window's language, with the two
// settings called by the labels of their boxes rather than by the keys a
// recipe writes, since the note stands under boxes named Width and Height. A
// guard asks the English of the two to agree to the letter once the keys are
// put back, for every limit declared.
func JointLimit(owner text.Owner, j format.JointLimit) string {
	return text.AllowedJointly(text.SettingLabel(j.Of), text.SettingLabel(j.By), j.Most(),
		text.Unit(j.Unit), text.JointReason(owner, j.Of, j.By, j.Why))
}

// DeclaredFields draws every field a list of declared settings describes, in
// the order it was declared, each with the sentence saying what it takes.
//
// THREE screens draw declared settings, not two, and until 2026-08-24 only two
// of them came through here. The preset screen had a loop of its own, because a
// preset declares its parameters as the same format.Property and it grew its
// own way of drawing them - so everything added here had to be remembered
// there. It already had not been: pairing two narrow settings onto one row went
// in on 2026-08-20 and never reached the preset screen, and the count of bytes
// beside a size had to be written twice on the day it was added, which is what
// made this obvious.
//
// One setting a row since 2026-09-14. Two narrow settings used to share a row,
// and that was a way of using the width a name standing OVER its box left
// empty beside it - with the name beside the box there is no such width, a
// row is as tall as one box, and a form reads down one column of names.
//
// The owner is whose declaration the list is, which is half of the key every
// sentence of it is found under in another language - see text.Owner.
func DeclaredFields(owner text.Owner, declared []format.Property, into *Fields, tips *Tips) ([]PropertyField, []fyne.CanvasObject) {
	fields := make([]PropertyField, 0, len(declared))
	for _, p := range declared {
		fields = append(fields, fromProperty(p, text.IsTool(owner)))
	}
	return fields, DeclaredRows(owner, fields, into, tips, func(name string) string { return name })
}

// DeclaredRows lays out fields already drawn from a declaration, each
// registered under the address the screen gives its name.
//
// Apart from DeclaredFields for the batch screen, which keeps its fields
// across a rebuild so that what was typed survives it, and lays them out
// again under addresses naming the batch. It drew them with loops of its own
// until 2026-11-17 - one for a batch's settings and one for the parameters of
// the preset it builds on - and neither had the name of a block nor the count
// of bytes under a size, which is how a difference between two screens
// drawing one declaration starts. A setting shown only while another has some
// values is the third thing, and it lives here once (see applying).
func DeclaredRows(owner text.Owner, fields []PropertyField, into *Fields, tips *Tips, address func(name string) string) []fyne.CanvasObject {
	return DeclaredRowsWith(owner, fields, into, tips, address, format.Descriptor{})
}

// DeclaredRowsWith is DeclaredRows for the settings of a format, which may
// require some of them to hold a value while others hold theirs - see
// applying.required. A preset, a damage and a tool require nothing, and pass
// an empty descriptor through DeclaredRows.
func DeclaredRowsWith(owner text.Owner, fields []PropertyField, into *Fields, tips *Tips,
	address func(name string) string, d format.Descriptor) []fyne.CanvasObject {
	objects := make([]fyne.CanvasObject, 0, len(fields))
	shown := &applying{fields: fields, required: d.Requirements(), formatID: d.ID,
		into: into, address: address, marked: map[string]bool{}}
	var heading fyne.CanvasObject
	var block []int
	first := 0
	for i, f := range fields {
		p := f.Declared
		folded := p.Group != "" && p.Folded
		if i == 0 || fields[i-1].Declared.Group != p.Group {
			first = i
		}
		// A block of settings opens with its name, drawn as the name of a block
		// inside a section - the same heading as the files inside an archive.
		// tfg formats prints the same name in the same place. A block the
		// format folds has its name on the fold instead, see foldBlock.
		switch {
		case p.Group == "" || folded:
			heading = nil
		case i == first:
			heading = Subheading(text.SettingGroup(owner, p.Group))
			objects = append(objects, heading)
		}
		row := declaredRow(owner, f, into, tips, address(p.Name))
		shown.rows = append(shown.rows, applyingRow{row: row, heading: heading, field: into.Lookup(address(p.Name))})
		if folded {
			block = append(block, i)
		} else {
			objects = append(objects, row)
		}
		if i < len(fields)-1 && fields[i+1].Declared.Group == p.Group {
			continue
		}
		// The block ends here. The line naming its hidden settings goes under
		// its last row, and a folded block goes on the screen as one fold.
		line := shown.lineFor(first, i, heading)
		switch {
		case folded:
			objects = append(objects, foldBlock(text.SettingGroup(owner, p.Group), fields, shown, block, line))
			block = nil
		case line != nil:
			objects = append(objects, line.note)
		}
	}
	shown.wire()
	return objects
}

// declaredRow is the row of one declared setting, registered under at.
func declaredRow(owner text.Owner, f PropertyField, into *Fields, tips *Tips, at string) fyne.CanvasObject {
	p := f.Declared
	// A setting the format itself calls a size gets its count of bytes.
	// Read off the declaration rather than off the name, so a format that
	// declares a size tomorrow gets this without a line of window code -
	// the same reason the field is drawn from the declaration at all.
	if p.Kind == format.PropertySize {
		into.InBytes(at)
	}
	// The label is the window's own wording and the key a recipe writes
	// is behind the button. Until 2026-08-20 the key WAS the label, so a
	// screen where every other name is capitalised and spaced carried
	// bit_depth and entry_size among them.
	//
	// The button is what makes that safe rather than a loss: this is a tool
	// whose window and whose recipe file are two ways into one engine, so
	// somebody who finds a setting here has to be able to write it down.
	// For a tool that is a flag rather than a recipe key - see WrittenAs.
	row := into.Add(at, text.SettingLabel(p.Name), PropertyDetail(owner, p),
		tips.Say(text.WrittenAs(owner, p.Name)), shapedFor(p, f.Control, text.IsTool(owner)))
	if longText(p) {
		row = Wide(row)
	}
	return row
}

// foldBlock puts the rows of one block of settings in a fold that starts
// folded, saying while folded which of them somebody chose. The fold is the
// heading of each row, so it goes from the screen when none of them applies,
// as a block's name does, and each field opens it when a refusal marks it.
func foldBlock(title string, fields []PropertyField, shown *applying, block []int, line *hiddenLine) fyne.CanvasObject {
	rows := make([]fyne.CanvasObject, 0, len(block)+1)
	for _, i := range block {
		rows = append(rows, shown.rows[i].row)
	}
	if line != nil {
		rows = append(rows, line.note)
	}
	fold := NewGroupFolding(title, rows...)
	if line != nil {
		line.heading = fold.Object()
	}
	// Said on closing and on every change of what applies. Say keeps the
	// line hidden while the fold is open, where the rows speak for themselves.
	say := func() { fold.Say(settingsSaidOf(fields, block)) }
	fold.OnChange = func(open bool) {
		if !open {
			say()
		}
	}
	shown.summaries = append(shown.summaries, say)
	say()
	for _, i := range block {
		shown.rows[i].heading = fold.Object()
		opensFrom(shown.rows[i].field, fold)
	}
	return fold.Object()
}

// opensFrom has a refusal marking field open the fold it stands in.
func opensFrom(field *Field, fold *Folding) {
	if field != nil {
		field.unfold = func() { fold.Set(true) }
	}
}

// longText is free text the declaration calls long, which takes the row the
// way a path does - see format.TextLong.
func longText(p format.Property) bool {
	return p.Text == format.TextLong && p.Kind == format.PropertyText
}

// ShapedFor gives a control the width the value in it needs.
//
// A box is a promise about what goes in it. Measured off a render on
// 2026-08-20: the width and height boxes of a BMP were 806 px wide for a whole
// number from 1 to 20000, on a screen where "how many" - also a whole number -
// was 140. The declaration says which of the two a setting is, so nothing here
// names a format.
//
// Numbers and sizes take the number box, free text takes the text box, and a
// closed set is as wide as its longest value plus the arrow (see Menu). Free
// text took the whole row until 2026-09-21 on the sentence that it has no
// length to promise - an archive's password and a preset's list of sizes
// were 806 px wide - and the owner asked why. See TextWidth.
// The width is the wider of the box every other value of that shape on these
// screens uses and whatever it takes to show this field's own placeholder.
// Shrinking to the first alone clipped "worked out from the size" mid-word -
// which is the same defect the other way up, since a box has to be able to
// show what it is already showing.
//
// Text the declaration calls long is left to the row it is given - see
// format.TextLong and DeclaredFields.
func ShapedFor(p format.Property, control fyne.CanvasObject) fyne.CanvasObject {
	return shapedFor(p, control, false)
}

// shapedFor is ShapedFor for a setting of a tool, whose box shows another
// placeholder - see leftAlone.
func shapedFor(p format.Property, control fyne.CanvasObject, ofATool bool) fyne.CanvasObject {
	switch {
	case longText(p):
		return control
	case narrowOnAScreen(p):
		return Sized(fyne.Max(NumericWidth, roomForEvery(leftAloneEvery(p, ofATool))), control)
	case p.Kind == format.PropertyText:
		return Sized(fyne.Max(TextWidth, roomForEvery(leftAloneEvery(p, ofATool))), control)
	}
	return control
}

// roomForEvery is how wide a box has to be to show the widest of words.
func roomForEvery(words []string) float32 {
	var most float32
	for _, w := range words {
		most = fyne.Max(most, roomFor(w))
	}
	return most
}

// roomFor is how wide a box has to be to show a string without cutting it.
//
// The toolkit lays an entry's text out inside two paddings on each side. Asked
// of the font rather than guessed from a character count, because the font is
// proportional and "worked out from the size" is mostly narrow letters.
func roomFor(words string) float32 {
	size := fyne.MeasureText(words, theme.TextSize(), fyne.TextStyle{})
	return size.Width + theme.InnerPadding()*2 + theme.Padding()*2
}

// narrowOnAScreen is whether a setting's value is short enough that a full
// width box would be lying about it.
//
// It also decides which settings go two to a row, and those are one question
// rather than two: a row of two is only readable when neither of them wanted
// the width in the first place.
func narrowOnAScreen(p format.Property) bool {
	switch p.Kind {
	case format.PropertyInt, format.PropertySize, format.PropertyDuration:
		return true
	default:
		return false
	}
}

// PropertyDetail is what a property takes and what it is for, in that order.
// What it takes comes first because that is what somebody looking at an empty
// box needs.
//
// Exported because two screens draw these fields now, and the sentence has to be
// composed one way. A screen assembling it itself would be D1 breaking in the
// place nobody compares: two surfaces describing one format in two wordings.
//
// The owner is whose declaration p is - see DeclaredFields.
func PropertyDetail(owner text.Owner, p format.Property) string {
	detail := allowedOnAScreen(p)
	if said := text.SettingDetail(owner, p.Name, p.Detail); said != "" {
		if detail != "" {
			detail += ". "
		}
		detail += said
	}
	return detail
}

// allowedOnAScreen is what a setting takes, for somebody who can see the
// control as well as the sentence.
//
// It is Property.Allowed everywhere except a closed set of values, and there it
// says nothing, because the menu above the sentence IS the list. The format
// setting spelled all twenty out in prose - two lines of a screen that is
// already taller than its window, duplicating the menu directly above them, and
// growing by one more name with every format this project adds (O105).
//
// The command line keeps the list, and that is the point of doing this here
// rather than in Allowed: in a terminal there is no menu to read it off, so the
// sentence is the only place the values exist.
// The default is not said here either, and that is not an omission: the menu's
// first entry says "not stated" and carries the default in its own words, so
// repeating it under the control would be the same duplication one line down.
//
// A switch is the same case: the switch IS its two values, so "true or false"
// says nothing it does not, in the recipe's words rather than the window's.
// What it started on is still said, as on or off, because once it is pressed
// the screen no longer shows it.
func allowedOnAScreen(p format.Property) string {
	switch {
	case p.Kind == format.PropertyChoice:
		return ""
	case p.Kind == format.PropertyBool && p.Default == "":
		return ""
	case p.Kind == format.PropertyBool:
		return text.AllowedDefault(text.SwitchState(p.Default == "true"))
	}
	return Allowed(p)
}

// Allowed is Property.Allowed in the window's language, put together from the
// same parts in the same order. A guard asks the English of the two to agree to
// the letter for every setting declared, so this cannot become a second opinion
// about what a setting takes (D1).
func Allowed(p format.Property) string {
	what := allowedKind(p)
	switch {
	case p.Default != "" && what == "":
		return text.AllowedDefault(core.Literal(p.Default))
	case p.Default != "":
		return text.AllowedWithDefault(what, core.Literal(p.Default))
	case p.DefaultBy.IsZero():
		return what
	}
	by := p.DefaultBy
	each := make([]string, 0, len(by.Defaults))
	for _, v := range by.Values() {
		if def, _ := by.For(v); def != "" {
			each = append(each, text.AllowedDefaultFor(core.Literal(def), core.Literal(v)))
		} else {
			each = append(each, text.AllowedNoLimitFor(core.Literal(v)))
		}
	}
	if what == "" {
		return text.AllowedDefaultBy(core.Literal(by.Setting), strings.Join(each, ", "))
	}
	return text.AllowedWithDefaultBy(what, core.Literal(by.Setting), strings.Join(each, ", "))
}

// allowedKind is the part of Allowed that the kind of the setting decides.
func allowedKind(p format.Property) string {
	switch p.Kind {
	case format.PropertyInt:
		return allowedNumber(p)
	case format.PropertyChoice:
		return text.AllowedOneOf(core.LiteralEach(p.Choices))
	case format.PropertyBool:
		return text.AllowedTrueOrFalse()
	case format.PropertySize:
		return text.AllowedSize()
	case format.PropertyDuration:
		// The bounds are written the way a recipe writes them, 1h or 33ms,
		// in every language, as a size's 2mb is.
		if p.Min == 0 && p.Max == 0 {
			return text.AllowedDuration()
		}
		return text.AllowedDurationRange(core.FormatDuration(p.Min), core.FormatDuration(p.Max))
	default:
		// A text setting describes itself with its shape or not at all - the
		// same default as Property.Allowed, so a kind added tomorrow reads the
		// same on both surfaces until somebody gives it words.
		return text.Shape(p.Shape)
	}
}

// allowedNumber is a whole number, with its range and what it counts when the
// declaration says.
func allowedNumber(p format.Property) string {
	ranged := p.Min != 0 || p.Max != 0
	switch {
	case p.Unit == "" && ranged:
		return text.AllowedRange(p.Min, p.Max)
	case p.Unit == "":
		return text.AllowedWholeNumber()
	case ranged:
		return text.AllowedRangeOf(text.Unit(p.Unit), p.Min, p.Max)
	}
	return text.AllowedWholeNumberOf(text.Unit(p.Unit))
}
