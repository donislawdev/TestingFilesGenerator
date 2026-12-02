package parts

import (
	"strings"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// Field is one labelled control that can say it was the one refused.
//
// A TYPE rather than a function, changed on 2026-08-12, and the change is
// structural rather than tidy. Marking a refused box arrived the day before as
// two functions - Field for a plain one, FieldSaying for one that could carry a
// refusal - so whether a box could be marked depended on which of the two
// somebody typed at the call site. Measured on the generate screen: five could
// and three could not, and every setting a format declares was in the second
// group. With thirteen formats that is dozens of boxes whose refusal appears at
// the foot of the form under an unmarked field.
//
// There is one constructor now and it takes the setting the field is about.
// A field with nowhere to put its refusal is no longer something anybody can
// write, which is the only kind of fix that survives the fiftieth field. See
// docs/UX.md section 7.0.
type Field struct {
	// Setting is the key a refusal names this field by - a recipe key, a
	// format property or a preset parameter. Never a label: the labels are
	// translated and the keys are the vocabulary both surfaces share.
	Setting string
	// Label is what somebody reads above the control.
	Label string
	// Control is the widget itself, without the edge drawn round it.
	Control fyne.CanvasObject

	area   *ErrorArea
	object fyne.CanvasObject
	// body is the field without the room under it for a refusal, so a row can
	// put the refusals of every field in it across the whole width.
	body fyne.CanvasObject
	// detail is the longer explanation behind the button beside the name.
	// Kept so that a table header, which is derived from the cells under it,
	// can draw the same button a row of the form would.
	detail Detail
	// unfold opens the block of settings this field stands in, for a field
	// inside one that starts folded (NewGroupFolding). Mark calls it, because
	// a refusal under a box nobody can see reads as a button that did nothing.
	// The screen opens the section round the block itself, as it always has.
	unfold func()
}

// Object is the field, to put on a screen.
func (f *Field) Object() fyne.CanvasObject { return f.object }

// Say shows a refusal about this field and marks its box. Both, always: the
// colour alone says nothing to a reader who cannot tell it from the others, and
// the sentence alone leaves them counting boxes.
func (f *Field) Say(message string) { f.area.Say(message) }

// Clear takes the refusal and the mark back together.
func (f *Field) Clear() { f.area.Clear() }

// Offer puts a button under what this field is complaining about, for a
// screen that knows how to put it right - the way to a directory whose
// contents a run refused. On the field rather than on Fields, which stands at
// its ceiling of methods.
func (f *Field) Offer(fixes ...Fix) { f.area.Offer(fixes...) }

// Offered is the words on each button under what this field is complaining
// about, or nothing, for a guard.
func (f *Field) Offered() []string { return f.area.Offered() }

// Saying is what this field is currently complaining about, for a guard.
func (f *Field) Saying() string { return f.area.Text() }

// Fields is every field of one screen, in the order they were built.
//
// It exists so that a refusal is placed by asking a registry rather than by
// looking up a map somebody filled in by hand. The map was real and it was
// filled in at eight call sites, three of which nobody had got to.
type Fields struct {
	list []*Field
	by   map[string]*Field

	// required are the settings this screen will not run without, by the same
	// key a refusal names them by.
	//
	// A set on the registry rather than an argument at the thirty-two places a
	// field is built. Both would work and only one of them stays true: a flag
	// typed at a call site is a second opinion about what the engine refuses,
	// and it is the copy that drifts. Declared in one line per screen and
	// checked against the engine itself by
	// TestAStarIsOnEveryBoxTheRunWillNotDoWithout, which blanks each box in
	// turn and asks whether the run actually refuses it - so the star cannot
	// quietly come to mean something the run does not do.
	//
	// Read by Add, so a screen names these BEFORE it builds its fields. Getting
	// that order wrong is not silent: the guard renders the screen and counts
	// the stars that are really there.
	required map[string]bool

	// inBytes are the settings whose value is one size, so their field shows
	// what that size counts out to. See InBytes.
	inBytes map[string]bool

	// tell is called with the setting whose box was typed into.
	//
	// It lives here rather than at the call sites because the call sites are
	// what this type exists to stop trusting. A screen wires it once and every
	// field ever added is wired with it, including the ones a chosen format or
	// a chosen preset declares long after the screen was built.
	tell func(setting string)

	// shortcuts is where a box sends a shortcut it has no use for.
	//
	// Here rather than at the call sites for the same reason tell is: the call
	// sites are what this type exists to stop trusting. A screen wires it once
	// and every box ever added is wired with it, including the ones a chosen
	// format declares long after the screen was built - and a box that missed
	// the wiring would be one where Ctrl+Enter does nothing, which is a defect
	// nobody would find by looking.
	shortcuts func(fyne.Shortcut)

	// bare are the controls on the form that have no SETTING behind them and
	// are still part of the form - the switch between the three ways of
	// stating a size. They carry a name like everything else in the column
	// since 2026-09-23, so what is bare about them is the registry entry
	// rather than the label - see Named. Each remembers how many fields stood
	// before it, so that KeepFirst can throw it away with the fields it
	// arrived with.
	//
	// A second list rather than an entry in list with an empty key, because
	// list is what a refusal is addressed against and what the guards compare
	// with the tree: a field that cannot say what it is about does not belong
	// there. Until 2026-09-16 there was no list at all, and Freeze reached
	// only list - measured on a render of the batch screen mid run, the size
	// boxes frozen and the switch above them live (O223).
	bare []bareControl
}

type bareControl struct {
	control fyne.Disableable
	after   int
}

// PassShortcutsTo says where the boxes of this screen should send a shortcut
// they have no use for. Called once, before the fields are built.
func (s *Fields) PassShortcutsTo(deliver func(fyne.Shortcut)) {
	s.shortcuts = deliver
	// The boxes that already exist, for a screen that wires this late.
	for _, f := range s.list {
		s.wireShortcuts(f.Control)
	}
}

// wireShortcuts hands every box inside a control the way out.
func (s *Fields) wireShortcuts(control fyne.CanvasObject) {
	if s.shortcuts == nil {
		return
	}
	for _, box := range boxesIn(control) {
		box.PassShortcutsTo(s.shortcuts)
	}
}

// NewFields starts an empty screen.
func NewFields() *Fields {
	return &Fields{by: map[string]*Field{}, required: map[string]bool{}, inBytes: map[string]bool{}}
}

// Require names the settings this screen will not run without, so their fields
// are drawn with the mark that says so.
//
// Called before the fields are built, and repeatedly where a screen rebuilds -
// the batch screen addresses a setting by the batch it belongs to, so the same
// setting of a second batch is a different name and has to be named again.
//
// What is NOT named here is as deliberate as what is. Where a rule binds
// several boxes together - one of size, size range or a boundary - no single
// one of them is required, because filling either of the others satisfies the
// run. Marking all three would say "fill all three", which is false. The line
// above them says "Fill in one of these three." and that is the sentence that
// carries it. The guard uses the same definition: a setting is required when
// blanking THAT box alone, with everything else answered, makes the run refuse.
func (s *Fields) Require(settings ...string) {
	for _, setting := range settings {
		s.required[setting] = true
	}
}

// Required says whether this screen was told it cannot run without a setting,
// for a guard to compare against what the engine actually does.
func (s *Fields) Required(setting string) bool { return s.required[setting] }

// InBytes names the settings whose value is one size, so their fields show what
// that size comes to.
//
// Declared rather than guessed, and the guessing version is worth naming
// because it is the obvious one: trying core.ParseSize on every box and showing
// a count wherever it succeeds. "How many" holds 1, which parses as one byte,
// so every count box on every screen would have grown a caption reading "1 B".
//
// A size RANGE and a list of sizes are deliberately not named here. Both hold
// more than one number, so one count underneath would be answering about half
// of what is in the box.
func (s *Fields) InBytes(settings ...string) {
	for _, setting := range settings {
		s.inBytes[setting] = true
	}
}

// counter is the caption showing what the size in a field comes to, or nil for
// a field that does not hold one.
//
// Wired here rather than at a call site for the reason the rest of this type
// exists: a screen names the size settings once and every field ever added
// under one of those names gets its count, including the ones a chosen format
// declares long after the screen was built.
func (s *Fields) counter(setting string, control fyne.CanvasObject) fyne.CanvasObject {
	if !s.inBytes[setting] {
		return nil
	}
	count := newByteCount()
	for _, b := range boxesIn(control) {
		b := b
		// Into the caption drawn now, whichever registration this is - see
		// wiredOnce for why the box is wrapped only the first time.
		chainOnce(&b.OnChanged, &b.counts, count, func(value string, into *ByteCount) { into.show(value) })
		// And once now, for a box that arrives with a size already in it.
		count.show(b.Text)
	}
	// Beside the box on its own line, with no room of its own around the ink,
	// so what the row puts between the box and the count is what reaches the
	// screen. Until 2026-09-14 it stood at the far end of the name's line, 190
	// px from the box it was counting for. Quiet words since 2026-09-15 - the
	// same O213 that dimmed a caption dimmed this. See QuietText.
	return count
}

// Add builds a field and hands back the thing to put on the screen.
//
// Every field gets an area for its refusal and an edge round its control. There
// is no variant without them, on purpose: the variant IS the defect.
func (s *Fields) Add(setting, label, hint string, detail Detail, control fyne.CanvasObject) fyne.CanvasObject {
	// The line under a field is now the first sentence behind its button - see
	// alsoSaying. Folded here rather than at the thirty-two call sites, so a
	// field that still carries one is not something anybody can write.
	explained := alsoSaying(hint, detail)
	// A box to tick is drawn with its name beside it wherever it comes from -
	// a screen's own switch or a setting a format declares (the prototype of
	// 2026-09-23 reached only the first, and a format's Header stayed a
	// square under its name).
	if check, is := control.(*Toggle); is {
		return s.register(setting, label, explained, check, ToggleSaying(label, explained, check))
	}
	return s.register(setting, label, explained, control,
		FieldSaying(label, explained, s.required[setting], s.counter(setting, control), control))
}

// register is what every kind of field goes through once it is built.
func (s *Fields) register(setting, label string, detail Detail, control fyne.CanvasObject, built Built) fyne.CanvasObject {
	f := &Field{Setting: setting, Label: label, Control: control, area: built.Area, object: built.Object, body: built.Body, detail: detail}
	s.list = append(s.list, f)
	// Last one wins, which is what a rebuilt screen needs: the preset screen
	// throws its parameter fields away and draws the new preset's, and an entry
	// left over would point at a box that is no longer on the screen.
	s.by[setting] = f
	s.listen(setting, control)
	s.wireShortcuts(control)
	return built.Object
}

// Named is a row of the form for a control that is not a field: it has a name
// and an explanation like everything else in the column, and no setting behind
// it, so nothing is ever refused about it and nothing of it reaches a recipe.
// The switch that chooses between three ways of saying how big is the one.
//
// It was Unlabelled until 2026-09-23, and drew the control with no name over
// it at all - which left the one control on the batch screen whose subject
// came from where it sat rather than from anything written. The registration
// is the half that did not change: a control that goes on the form has to
// freeze with the form, and that is what this list is for.
//
// The name is drawn here rather than by registering a field, and the
// difference is load bearing. A field carries the address a refusal is placed
// by, and a switch cannot be refused - one of its three is always chosen -
// so registering one would put a key in the registry that no message can ever
// arrive for, and every guard comparing the registry with what a run refuses
// would have an entry to explain.
func (s *Fields) Named(label string, detail Detail, control fyne.CanvasObject) fyne.CanvasObject {
	FreezeWith(s, control)
	return cellOf(FieldStack(headingRow(label, detail, false), control))
}

// FreezeWith has a control that is no field freeze and thaw with the form:
// Duplicate and Remove in the head of a batch, and Undo where one was
// removed. Each changes the list of batches, which a run owns while it goes
// - the reason Add a batch is off then too - and until a review of #276 they
// stayed live through a run. Registered like the switch Named draws, so a
// rebuild that keeps fewer fields lets them go with the rest. A function
// rather than a method, because Fields stands at its ceiling of methods.
func FreezeWith(s *Fields, control fyne.CanvasObject) {
	if d, ok := control.(fyne.Disableable); ok {
		s.bare = append(s.bare, bareControl{control: d, after: len(s.list)})
	}
}

// AddToggle is a switch, and since 2026-09-15 it is a field like any other: its
// name in the column of names, its square in the column of controls.
//
// It used to be the one field whose name sat on the control rather than in the
// column - the answer to O72 while names stood ABOVE their boxes. In a grid the
// name stands beside the square like every other name, so this is Add with no
// special case: WithRing leaves the square alone because it draws its own edge,
// and the switch cannot be refused so its error area never speaks.
//
// Its name stands BESIDE the square since the prototype of 2026-09-23 - see
// ToggleSaying.
func (s *Fields) AddToggle(setting, name, hint string, detail Detail, check *Toggle) fyne.CanvasObject {
	return s.Add(setting, name, hint, detail, check)
}

// Table is how fields go into a table - cells under names said once - rather
// than into rows of the form. See Table.
func (s *Fields) Table() *Table { return &Table{fields: s} }

// holding is the field one object is the whole of, or nil.
func (s *Fields) holding(object fyne.CanvasObject) *Field {
	for _, f := range s.list {
		if f.object == object {
			return f
		}
	}
	return nil
}

// WhenTypedIn asks to be told whenever anything on this screen is typed into.
//
// Set once, before or after the fields exist - Add wires whatever is added from
// then on, and the fields already there are wired here. A screen that had to
// call this per field would be the map filled in by hand all over again, which
// is the defect this whole type was built to end. See docs/UX.md section 7.0.
func (s *Fields) WhenTypedIn(tell func(setting string)) {
	// Only the field, never a second pass over the ones already added. Add
	// wires every control it takes, and the wrapper it leaves behind reads
	// s.tell at the moment somebody types rather than at the moment it was
	// wired - so a field added before this call is already covered.
	//
	// It used to walk the list here as well, and listen chains rather than
	// assigns, so every one of those fields would have reported a keystroke
	// twice. Nothing saw it because the one caller runs on a fresh Fields, and
	// this type exists so that nothing depends on what somebody remembered at
	// the call site. Found by an outside review of the whole tree, 2026-08-23.
	s.tell = tell
}

// listen makes every control under one field report a change to it: a box
// when it is typed into, a menu when a value is chosen, a switch when it is
// flipped.
//
// Chained rather than assigned, because a control that already had something to
// do on a change keeps doing it - the format menu rebuilds the settings under
// it, and a switch on the batch screen shows and hides boxes. A silently
// dropped callback is the kind of thing nobody notices until the screen stops
// reacting. The chain runs the control's own work FIRST, so what is reported
// is read off a screen that has already changed.
//
// Chained ONCE per control, and the address read at the moment of the change.
// The batch screen registers every field again on every rebuild and keeps the
// controls, and until 2026-09-23 each registration added a link: after k
// rebuilds one change was reported k times, under every address the control
// had ever had. See wiredOnce.
//
// Menus and switches since 2026-09-14. Only boxes reported until then, which
// was enough while the only listener was the live check and the only thing a
// menu could be wrong about was nothing. It stopped being enough when the
// foot of the form started saying what the form comes to: a format chosen from
// the menu changed the run and the line went on naming the old one.
func (s *Fields) listen(setting string, control fyne.CanvasObject) {
	// Read at the moment somebody types rather than at the moment this is
	// wired, so a listener asked for after the field exists still hears it -
	// and so does the address, so a control registered again reports under
	// the address it has now.
	report := func(_ string, at string) {
		if s.tell != nil {
			s.tell(at)
		}
	}
	walkControls(control, func(o fyne.CanvasObject) {
		switch it := o.(type) {
		case *Entry:
			chainOnce(&it.OnChanged, &it.reports, setting, report)
		case *Chooser:
			chainOnce(&it.OnChanged, &it.reports, setting, report)
		case *Toggle:
			chainOnce(&it.OnChanged, &it.reports, setting, func(_ bool, at string) { report("", at) })
		}
	})
}

// wiredOnce is one thing a field does when its control changes, put into the
// control ONCE and pointed at a new target on every registration.
//
// Kept on the control rather than in a map on Fields, because the control is
// what outlives a rebuild: the batch screen builds its panels again and keeps
// the boxes, so what was typed survives. A map here would also keep the boxes
// of a batch that was removed, for as long as the screen lives.
//
// Measured before it existed, in the real window on 2026-09-23 (tools/probes/
// guilag, docs/GUI-MEMORY-2026-09-23.md section 2.2): every registration
// wrapped the callback again, so the preset switch on the batch screen took
// 0.7 s at its first press and 6.1 s at its twentieth, and a size box counted
// into every caption it had ever been drawn with.
type wiredOnce[T any] struct {
	wired  bool
	target T
}

// point says where the handler reports from now on, and answers true the
// first time only - when the handler has still to be put in.
func (w *wiredOnce[T]) point(target T) (first bool) {
	w.target = target
	first = !w.wired
	w.wired = true
	return first
}

// chainOnce points one of a control's change handlers at target, and the
// first time only puts it in: the control's own callback runs first, then
// then, with the value and whatever target is pointed at by the time the
// change happens. One function for the three kinds of control and the count
// of bytes, so the rule cannot hold for some of them and not the others.
func chainOnce[V, T any](handler *func(V), to *wiredOnce[T], target T, then func(value V, at T)) {
	if !to.point(target) {
		return
	}
	already := *handler
	*handler = func(value V) {
		if already != nil {
			already(value)
		}
		then(value, to.target)
	}
}

// walkControls visits a control and everything inside it, containers included.
func walkControls(o fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	visit(o)
	if box, ok := o.(*fyne.Container); ok {
		for _, child := range box.Objects {
			walkControls(child, visit)
		}
	}
}

// Blank says whether this field is a box with nothing in it.
//
// A screen checking values while somebody types has to tell "wrong" from "not
// filled in yet". Emptying a box to retype it is the commonest thing anybody
// does in a form, and a form that turns red the moment the box is empty is
// worse than one that waits - which is why the toolkit suppresses its own
// validation while a box has the keyboard, widget/entry_validation.go. Pressing
// Preview or Generate marks it anyway: by then the person has said they are
// done.
func (s *Fields) Blank(setting string) bool {
	f, found := s.by[setting]
	if !found {
		return false
	}
	boxes := boxesIn(f.Control)
	if len(boxes) == 0 {
		return false
	}
	for _, box := range boxes {
		if strings.TrimSpace(box.Text) != "" {
			return false
		}
	}
	return true
}

// boxesIn is every box somebody types into under one control.
//
// A walk rather than a cast, because a field's control is rarely the box
// itself: a number is held to a fixed width by a container round it, and the
// output directory carries a button beside it.
func boxesIn(o fyne.CanvasObject) []*Entry {
	switch it := o.(type) {
	case *Entry:
		return []*Entry{it}
	case *fyne.Container:
		var out []*Entry
		for _, child := range it.Objects {
			out = append(out, boxesIn(child)...)
		}
		return out
	}
	return nil
}

// Len is how many fields there are, which is what a screen remembers before it
// adds the ones a chosen format or preset declares.
func (s *Fields) Len() int { return len(s.list) }

// KeepFirst throws away everything added after the count given.
//
// For a screen redrawing part of itself: the settings of a PNG are not the
// settings of a WAV, and the fields above them do not change. Keeping the whole
// registry would leave a refusal pointing at a box that is no longer on the
// screen, and clearing all of it would take the fields that never moved.
func (s *Fields) KeepFirst(n int) {
	if n < 0 || n > len(s.list) {
		return
	}
	// Cleared before it is cut, here and for bare below: a cut slice keeps its
	// array, and the array would keep every field past the cut alive - box,
	// closures and all - for as long as the screen lives.
	clear(s.list[n:])
	s.list = s.list[:n]
	// Rebuilt rather than deleted from, because the same key can have been
	// added twice and the map holds the last one. Walking forwards leaves
	// exactly the entry the list agrees with.
	s.by = make(map[string]*Field, n)
	for _, f := range s.list {
		s.by[f.Setting] = f
	}
	kept := s.bare[:0]
	for _, b := range s.bare {
		if b.after <= n {
			kept = append(kept, b)
		}
	}
	clear(s.bare[len(kept):])
	s.bare = kept
}

// Mark shows a refusal under the field it is about, and says whether it found
// one. A caller that gets false has a message about something this screen has
// no box for, and it belongs at the foot of the form.
func (s *Fields) Mark(setting string, err error) bool {
	f, ok := s.by[setting]
	if !ok {
		return false
	}
	if f.unfold != nil {
		f.unfold()
	}
	f.Say(inTheWordsOnScreen(f, err))
	f.area.Offer(fixesFor(f, err)...)
	return true
}

// inTheWordsOnScreen puts a refusal into the vocabulary of the screen it is
// shown on.
//
// The engine words a refusal once for both surfaces, and it names the setting
// by the key a recipe writes - "bmp: width cannot be ...". On the command line
// that is the only name there is. In this window the box above the message is
// called Width, so an unchanged refusal names something the screen does not
// have. That defect arrived WITH the labels on 2026-08-20: before them the key
// and the label were the same string.
//
// The refusal is ASKED for its own sentence in another name rather than having
// one searched for in it. From 2026-08-20 to 2026-08-25 this ran
// strings.ReplaceAll over the finished message, and rendering every screen in
// its refused state measured what that does:
//
//   - "the output Output directoryectory is empty", because the key behind
//     Output directory is "dir" and it lives inside "directory". Also
//     identifies, formats, sizes and size-range.
//   - "for example Group name: invoices", offering a recipe key no recipe has,
//     because the example quoted the key as a key.
//   - "an Group name", because the article in front of it stayed.
//
// Searching prose for a short word cannot be made safe by more rules about
// which matches to skip - each rule is a guess about English. The sentence
// says where its own name goes instead, and anything without a slot is shown
// exactly as the engine wrote it, which is the state this window was in before
// the labels and is merely plain rather than wrong. See core.SettingSlot.
//
// Since 2026-10-05 it is asked in the window's language as well - see
// text.Refusal, which answers in English exactly as this did before whenever
// the window speaks English or has no words for the refusal.
func inTheWordsOnScreen(f *Field, err error) string {
	return text.Refusal(err, f.Label)
}

// Clear takes back whatever one field was complaining about.
//
// One rather than all, because the others are complaining about values nobody
// has touched and those complaints are still true. Wiping them the moment a
// different box is typed into makes a refusal look answered when it is not -
// found on 2026-08-18 by the stored tree, where a size the format had refused
// went unmarked because the scene pinned the output directory afterwards.
func (s *Fields) Clear(setting string) {
	if f, found := s.by[setting]; found {
		f.Clear()
	}
}

// ClearAll empties every field, not only the one last used. Clearing one would
// leave a message under a field whose value was fixed two presses ago.
func (s *Fields) ClearAll() {
	for _, f := range s.list {
		f.Clear()
	}
}

// All is every field, for a guard to walk. In the order they were added, which
// is the order they appear on the screen.
func (s *Fields) All() []*Field { return s.list }

// Lookup is the field one setting is drawn by, or nil where this screen draws
// none - which is ordinary rather than exceptional, since a refusal can name a
// setting the screen it landed on does not have.
func (s *Fields) Lookup(setting string) *Field { return s.by[setting] }

// Marked is every setting whose box is currently saying something.
//
// It exists for a screen that puts boxes away: scrolling cannot show a box
// inside something folded shut, so the screen has to be told which ones to open
// before the form is moved. Asked for by setting rather than by field, because
// what a screen folds is named the same way everything else here is.
func (s *Fields) Marked() []string {
	var out []string
	for _, f := range s.list {
		if f.Saying() != "" {
			out = append(out, f.Setting)
		}
	}
	return out
}

// Freeze takes every control out of use while a run is going, and gives them
// back afterwards.
//
// The buttons that start a run were already dealt with - two of them looking
// pressable during a run invites a second run into the directory the first one
// is still filling - but the form itself stayed fully editable, with nothing
// saying whether changing the output directory mid run affected the files being
// written into the old one. It almost certainly did not, and the person doing
// it had no way to know that (O106).
//
// Registry wide rather than a list of controls to freeze, for the reason the
// registry exists: a field added later is covered without anybody remembering.
// Controls that cannot be disabled are skipped rather than reported, because
// this is not the place that decides what a control is.
//
// EVERY control under a field, walked through the containers round it. A path
// box is a box with Choose... beside it, and freezing the first control only
// left the button live, so a folder picked mid run landed in the grey box.
// Guarded by TestEveryControlOfAFieldIsOffWhileARunOwnsTheScreen.
func (s *Fields) Freeze(frozen bool) {
	for _, f := range s.list {
		freezeUnder(f.Control, frozen)
	}
	for _, b := range s.bare {
		setFrozen(b.control, frozen)
	}
}

// freezeUnder freezes or thaws every control under one field's control.
func freezeUnder(control fyne.CanvasObject, frozen bool) {
	walkControls(control, func(o fyne.CanvasObject) {
		if d, ok := o.(fyne.Disableable); ok {
			setFrozen(d, frozen)
		}
	})
}

func setFrozen(d fyne.Disableable, frozen bool) {
	if frozen {
		d.Disable()
		return
	}
	d.Enable()
}

// Controls is every control a person types into, for a guard comparing the
// registry against the tree. That comparison is the answer to "what about the
// fiftieth field": a control on the screen that is not here is a control whose
// refusal has nowhere to go.
func (s *Fields) Controls() []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(s.list))
	for _, f := range s.list {
		out = append(out, f.Control)
	}
	return out
}
