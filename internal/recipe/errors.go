package recipe

import (
	"fmt"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// A recipe is refused with every problem it has, not the first one.
//
// Fixing a file one error per run is the cheapest way to make somebody stop
// using the tool, and a recipe written by hand usually has more than one thing
// wrong with it the first time.

// Problem is one thing wrong with a recipe.
//
// It carries three parts on purpose: what is wrong, why that rule exists, and
// what to do instead. An error that only states the first leaves the reader to
// guess the other two.
type Problem struct {
	What core.Said
	Why  core.Said
	Fix  core.Said
	// At is the setting this problem is about, in the vocabulary the two
	// surfaces share: a recipe key, with a 1-based index wherever a list is
	// involved, as in targets[2].size or targets[2].contains[1].format.
	//
	// It exists because prose cannot be pointed at a box. A window draws a
	// field per setting and has to mark the one that was refused, and the
	// sentence a person reads names a target by its id - which is the right
	// thing to read and the wrong thing to look a widget up by, since the box
	// holding a missing id has no id in it yet.
	//
	// Empty for a problem about the document as a whole rather than one of its
	// settings. A reader of this field has to expect that and put such a
	// refusal where refusals about the whole run go.
	At string
}

func (p Problem) String() string {
	return p.InTheWordsOf(core.LastSettingSegment(p.At))
}

// InTheWordsOf is the same refusal with the setting named the way one surface
// names it - see core.SettingSlot.
//
// String is this with the recipe key, so the command line prints what it
// always printed and a window asks for the label above the box.
func (p Problem) InTheWordsOf(name string) string { return p.Reworded(name, nil) }

// Reworded is InTheWordsOf with the values worded by w - see core.Said.Reworded.
func (p Problem) Reworded(name string, w core.Wording) string {
	if name == "" {
		name = core.LastSettingSegment(p.At)
	}
	return core.InTheWordsOf(p.Said().Reworded("", w), name)
}

// Said is the whole problem, for a window that says it in its own language,
// with the setting slot left for the window to fill.
func (p Problem) Said() core.Said {
	// A refusal whose reason already says what to change - a setting that
	// changes nothing while another holds - has no fix of its own, and a
	// line under it would hold a full stop and nothing else.
	if p.Fix.IsZero() {
		return core.Says("recipe.ProblemNoFix", "%s - %s.", core.A("What", p.What), core.A("Why", p.Why))
	}
	// A fix borrowed from a refusal said on its own as well - a damage's
	// Instead - is a whole sentence, and a second full stop after it would be
	// one too many.
	if strings.HasSuffix(p.Fix.String(), ".") {
		return core.Says("recipe.ProblemFixEnds", "%s - %s.\n  %s", core.A("What", p.What), core.A("Why", p.Why), core.A("Fix", p.Fix))
	}
	return core.Says("recipe.Problem", "%s - %s.\n  %s.", core.A("What", p.What), core.A("Why", p.Why), core.A("Fix", p.Fix))
}

// Error makes one problem an error in its own right, so a refused recipe can be
// handed on as the problems it holds rather than as one block of text.
func (p Problem) Error() string { return p.String() }

// AboutSetting is the address, under the name the surfaces already ask for it
// by.
//
// The window places a refusal by asking whether it implements this - see
// runner.refuse in internal/gui/window - and the engine, the format registry
// and the preset package all answer it already. Answering it here means a
// refused recipe is placed the same way as everything else rather than by a
// branch that knows what a recipe problem is.
func (p Problem) AboutSetting() string { return p.At }

// ValidationError is a recipe that parsed but does not describe a run this
// build can carry out.
type ValidationError struct {
	Name     string
	Problems []Problem
}

// Unwrap hands out the problems as errors, so a caller that places refusals one
// by one can place all of them instead of the first.
//
// The window already opens a joined error into the ones it carries and looks
// each up by the setting it is about, which is how a form with three bad boxes
// marks three. A refused recipe was the one refusal that arrived as a single
// error, so all of it landed at the foot of the form however many settings it
// named. This closes that without the window learning what a recipe is.
//
// The message of the whole is unchanged: it still lists every problem, because
// the command line prints the error and a reader there wants the list.
func (e *ValidationError) Unwrap() []error {
	out := make([]error, 0, len(e.Problems))
	for _, p := range e.Problems {
		out = append(out, p)
	}
	return out
}

func (e *ValidationError) Error() string {
	var b strings.Builder
	b.WriteString(core.SaysN("recipe.Refused", "%s has %d problem and nothing was written:", "%s has %d problems and nothing was written:",
		core.A("Name", e.Name), core.A("Count", len(e.Problems))).String())
	for _, p := range e.Problems {
		fmt.Fprintf(&b, "\n\n- %s", p.String())
	}
	return b.String()
}

// SyntaxError is a file that is not readable as YAML at all, or that carries a
// key no version of the recipe schema has.
//
// The message comes from the parser, which points at the line and the column.
// Rewriting it would lose that.
type SyntaxError struct {
	Name   string
	Detail string
	// UTF16 says the file starts with the byte order mark of UTF-16. The
	// sentence above says what the file is and why. What to do instead
	// depends on the surface that read it, so the command line adds that.
	UTF16 bool
}

func (e *SyntaxError) Error() string { return e.Said().String() }

// Said is the refusal, for a window that says it in its own language. The
// parser's own words follow it as they came - they point at a line and a
// column, and rewriting them would lose that.
func (e *SyntaxError) Said() core.Said {
	return core.Says("recipe.Unreadable", "%s cannot be read as a recipe:\n%s", core.A("Name", e.Name), core.A("Detail", e.Detail))
}

// whereWhat is a refusal from below the reader, said with the place it is
// about in front of it.
func whereWhat(where spot, what core.Said) core.Said {
	return core.Says("recipe.WhereWhat", "%s: %s", core.A("Where", where), core.A("What", what))
}

// cannotBe is a declared setting refused its value, with the place in front.
// The setting is named as a registry word, so a window says its label.
//
// A secret is named and never quoted, as the format's own refusal does it
// (format.PropertyValueError, Hidden): this sentence is printed to a terminal
// and kept in CI logs, which the manifest beside the file is not.
func cannotBe(where spot, value *format.PropertyValueError) core.Said {
	if value.Hidden && value.OfTheValue {
		return core.Says("recipe.CannotBeTheValueGiven", "%s: %s cannot be the value given",
			core.A("Where", where), core.A("Key", core.LabelTerm(value.Key)))
	}
	if value.Hidden {
		return core.Says("recipe.CannotBeGiven", "%s: %s cannot be given",
			core.A("Where", where), core.A("Key", core.LabelTerm(value.Key)))
	}
	return core.Says("recipe.CannotBe", "%s: %s cannot be %q",
		core.A("Where", where), core.A("Key", core.LabelTerm(value.Key)), core.A("Value", value.Value))
}

// problems collects everything wrong with one recipe.
type problems struct {
	name string
	list []Problem
}

func (p *problems) add(at string, what, why, fix core.Said) {
	p.list = append(p.list, Problem{What: what, Why: why, Fix: fix, At: at})
}

// notYet is a key the recipe document describes and this build cannot honour.
//
// It is its own kind of message because the answer is different: the recipe is
// not wrong, the tool is not there yet. Saying "unknown key" would send the
// reader looking for a typo that does not exist.
func (p *problems) notYet(key string, why, fix core.Said) {
	p.add(key, core.Says("recipe.NotYet", "%s is not in this build yet", core.A("Key", key)), why, fix)
}

// notYetIn is the same for a key inside a target, where the sentence names the
// target and the address does not - see spot.
func (p *problems) notYetIn(where spot, setting string, why, fix core.Said) {
	p.add(where.of(setting), core.Says("recipe.NotYetIn", "%s: %s is not in this build yet", core.A("Where", where), core.A("Key", setting)), why, fix)
}

// spot is one place in a recipe, in the two vocabularies this tool needs at
// once: the prose a person reads and the address a window marks a box by.
//
// One string cannot do both, and the reason is not tidiness. The prose names a
// target by its id as soon as it has one, because that is what somebody
// recognises in a list of twenty targets. The address has to stay positional,
// because the box that holds a missing id is drawn before anybody types one
// into it - so the refusal about it cannot be addressed by the id it lacks.
//
// It renders as the prose, so every message built with %s reads as it did
// before this type existed.
type spot struct {
	says core.Said
	key  string
	// whole means the address is the whole of this spot whatever setting is
	// named under it. A preset's target has no boxes of its own on any
	// screen, so every refusal about it lands on the one box that is about
	// the preset - see presetTargetSpot.
	whole bool
}

func (s spot) String() string { return s.says.String() }

// Said is the place as a sentence, so a window names it in its own language.
func (s spot) Said() core.Said { return s.says }

// of names a setting inside this spot: targets[2] and "size" make
// targets[2].size. A dotted setting is passed through, for the settings that
// have a part of their own such as expected.reason.
func (s spot) of(setting string) string {
	if s.whole {
		return s.key
	}
	if s.key == "" {
		return setting
	}
	return s.key + "." + setting
}

// entry names one item of a list inside this spot, counted from one the way the
// prose counts, so the two halves agree about which entry is meant.
func (s spot) entry(list string, index int) spot {
	if s.whole {
		return spot{says: entrySaid(s, list, index), key: s.key, whole: true}
	}
	return spot{
		says: entrySaid(s, list, index),
		key:  fmt.Sprintf("%s.%s[%d]", s.key, list, index+1),
	}
}

// entrySaid is one entry of a list inside a spot, counted from one.
func entrySaid(s spot, list string, index int) core.Said {
	return core.Says("recipe.Entry", "%s: %s entry %d", core.A("Where", s.says), core.A("List", list), core.A("Number", index+1))
}

// presetTargetSpot is where one target the preset contributed is.
//
// Its prose says whose the target is, because a person looking at the file
// will not find it there, and its address is the extends key - the one box a
// screen has that is about the preset. The position counts inside the
// preset's own list, which is what "tfg preset eject" prints.
func presetTargetSpot(index int, id string) spot {
	s := spot{
		says:  core.Says("recipe.PresetTargetNumber", "the preset's target %d", core.A("Number", index+1)),
		key:   KeyExtends,
		whole: true,
	}
	if id != "" {
		s.says = core.Says("recipe.PresetTarget", "the preset's target %q", core.A("Target", id))
	}
	return s
}

// targetSpot is where one entry of the targets list is.
func targetSpot(index int, id string) spot {
	s := spot{
		says: core.Says("recipe.TargetNumber", "target %d", core.A("Number", index+1)),
		// Built from the same helper a surface uses, so the address a refusal
		// arrives with and the address a box is registered under cannot differ
		// in their shape. What they can still differ in is which setting was
		// meant, and a guard covers that.
		key: core.TargetPrefix(index + 1),
	}
	if id != "" {
		s.says = core.Says("recipe.Target", "target %q", core.A("Target", id))
	}
	return s
}

func (p *problems) err() error {
	if len(p.list) == 0 {
		return nil
	}
	return &ValidationError{Name: p.name, Problems: p.list}
}
