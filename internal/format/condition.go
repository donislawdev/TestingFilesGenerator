package format

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// Condition is when a setting changes a file: while ANY of its alternatives
// holds, and an alternative holds while ALL of its tests do. The colours of a
// placeholder change a picture only while content is placeholder - one
// alternative of one test. An OTLP batch exists only while the formatting is
// record per line AND the signal is not metrics, and an id is spelled while
// the signal is traces, OR log records name their trace, OR metrics carry
// exemplars.
//
// That much shape and no more, because that is what the formats need: on
// 2026-12-01 tools/probes/pairconflicts asked every format which of its
// settings it refuses beside which values of others, and found 45 values in
// otlp, log and xml that nothing declared - a window offered them, and the
// person learned they could not be had only after pressing Generate - and the
// guard built from it found the archive and pdf rules on numbers and on a
// password the same day. Every one of them fits a list of alternatives of
// tests: a value of a list, a number at least so big, a text given. A language
// of expressions would be one more thing to learn for no case that needs it,
// which is what JointLimit refused too. docs/USTAWIENIA-WARUNKOWE-2026-12-01.md.
//
// Declared rather than known by the places that care, because four of them
// do. The format refuses such a setting while it would change nothing, since a
// value read and ignored is a colour somebody waits for in silence (rule 6) -
// and that refusal is made here, from the declaration, for every format
// (Descriptor.misapplied), so it cannot disagree with the other three. A
// window hides the field, since a field that cannot change the file is a field
// nobody should have to read past - the owner's decision of 2026-11-17
// (docs/SIZE-FIXES-2026-11-16.md section 6.5). And tfg formats says so beside
// the setting, so the command line learns it before the refusal does.
//
// A test of a setting that itself changes nothing does not hold: a setting
// that changes nothing has no value. So a condition names only the setting it
// is about and inherits what that one needs - the temporality of OTLP metrics
// names the metric kind, and the signal the metric kind needs comes with it.
type Condition struct {
	// Any is the alternatives, each a list of tests that all have to hold.
	// Empty means always.
	Any [][]Is
	// Because is why the setting changes nothing when the condition does not
	// hold, in the words the refusal uses - "it shapes spans". Only the format
	// knows it. Zero leaves the refusal with the condition alone.
	Because core.Said
}

// Is is one test of a condition, of one of three kinds by the setting it
// names: a choice or a switch holds one of Values, a number is at least
// AtLeast, a text is Given. Setting is declared earlier in the same list for a
// condition, so a form reads down from the setting to what it shows, and no
// chain of conditions can loop.
type Is struct {
	Setting string
	Values  []string
	AtLeast int64
	Given   bool
}

// When is the condition of one test of a choice or a switch, the shape every
// condition had until 2026-12-01.
func When(setting string, values ...string) Condition {
	return Condition{Any: [][]Is{{{Setting: setting, Values: values}}}}
}

// AtLeast is the condition that a number is n or more.
func AtLeast(setting string, n int64) Condition {
	return Condition{Any: [][]Is{{{Setting: setting, AtLeast: n}}}}
}

// Given is the condition that a text is not left empty.
func Given(setting string) Condition {
	return Condition{Any: [][]Is{{{Setting: setting, Given: true}}}}
}

// And is c holding together with other: every alternative of one beside every
// alternative of the other. A condition with no alternatives always holds, so
// it leaves the other one as it is, with c's reason when c gives one.
func (c Condition) And(other Condition) Condition {
	if c.IsZero() {
		if !c.Because.IsZero() {
			other.Because = c.Because
		}
		return other
	}
	if other.IsZero() {
		return c
	}
	out := Condition{Because: c.Because}
	for _, mine := range c.Any {
		for _, theirs := range other.Any {
			out.Any = append(out.Any, append(slices.Clone(mine), theirs...))
		}
	}
	return out
}

// Or is c with the alternatives of the others after its own. One that always
// holds makes the whole always hold, which is the condition with none.
func (c Condition) Or(others ...Condition) Condition {
	if c.IsZero() || slices.ContainsFunc(others, Condition.IsZero) {
		return Condition{}
	}
	out := Condition{Because: c.Because, Any: slices.Clone(c.Any)}
	for _, o := range others {
		out.Any = append(out.Any, o.Any...)
	}
	return out
}

// For is c with the reason the refusal gives when it does not hold.
func (c Condition) For(why core.Said) Condition {
	c.Because = why
	return c
}

// IsZero is whether there is no condition, so the setting always applies.
func (c Condition) IsZero() bool { return len(c.Any) == 0 }

// Single is the one test of a condition made of exactly one, which is all
// tfg formats --json could say about a condition until 2026-12-01 and what it
// still says under only_when. False for any other condition.
func (c Condition) Single() (Is, bool) {
	if len(c.Any) == 1 && len(c.Any[0]) == 1 {
		return c.Any[0][0], true
	}
	return Is{}, false
}

// Settings is every setting the condition tests, each once, in the order it
// first names them.
func (c Condition) Settings() []string {
	var out []string
	for _, is := range c.tests() {
		if !slices.Contains(out, is.Setting) {
			out = append(out, is.Setting)
		}
	}
	return out
}

// tests is every test of every alternative, in order.
func (c Condition) tests() []Is {
	var out []Is
	for _, all := range c.Any {
		out = append(out, all...)
	}
	return out
}

// Describe is the condition in the words tfg formats prints after what a
// setting takes, the settings and values marked as Property.Allowed marks the
// values it names: "only when content is `placeholder`", "only when formatting
// is `record-per-line` and signal is `traces` or `logs`".
func (c Condition) Describe() string {
	alternatives := make([]string, len(c.Any))
	for i, all := range c.Any {
		tests := make([]string, len(all))
		for j, is := range all {
			tests[j] = is.Describe()
		}
		alternatives[i] = strings.Join(tests, " and ")
	}
	return "only when " + strings.Join(alternatives, ", or ")
}

// Describe is one test in the words of Condition.Describe: "`pages` is 2 or
// more".
func (is Is) Describe() string {
	switch {
	case is.Given:
		return core.Literal(is.Setting) + " is given"
	case len(is.Values) == 0:
		return fmt.Sprintf("%s is %d or more", core.Literal(is.Setting), is.AtLeast)
	}
	return fmt.Sprintf("%s is %s", core.Literal(is.Setting), strings.Join(core.LiteralEach(is.Values), " or "))
}

// Applies reports whether p changes anything while the settings declared
// beside it have the values value gives. A setting left out, which value
// answers with nothing, has its default - the value a format reads it as.
func (p Property) Applies(declared []Property, value func(name string) string) bool {
	return p.OnlyWhen.holds(declared, value)
}

// holds is whether c holds with the values value gives.
func (c Condition) holds(declared []Property, value func(name string) string) bool {
	if c.IsZero() {
		return true
	}
	for _, all := range c.Any {
		if !slices.ContainsFunc(all, func(is Is) bool { return !is.passes(declared, value) }) {
			return true
		}
	}
	return false
}

// passes is whether the setting of the test changes anything itself and holds
// what the test asks of it.
func (is Is) passes(declared []Property, value func(name string) string) bool {
	q, ok := declaredAs(declared, is.Setting)
	if !ok || !q.Applies(declared, value) {
		return false
	}
	return is.heldBy(valueOrDefault(q, value))
}

// heldBy is whether a value of the test's setting holds it. A number that does
// not read as one holds nothing - the setting's own check refuses it first.
func (is Is) heldBy(v string) bool {
	switch {
	case is.Given:
		return v != ""
	case len(is.Values) == 0:
		n, err := strconv.ParseInt(v, 10, 64)
		return err == nil && n >= is.AtLeast
	}
	return slices.Contains(is.Values, v)
}

// failing is each test that keeps c from holding, as the setting it names
// and the value it has - one for each alternative, the first test of it that
// fails. A test that fails because its own setting changes nothing gives the
// tests that keep THAT one from applying instead, so the sentence names the
// setting somebody can change: the signal, not the metric kind hidden behind it.
func (c Condition) failing(declared []Property, value func(name string) string) []Is {
	var out []Is
	for _, all := range c.Any {
		at := slices.IndexFunc(all, func(is Is) bool { return !is.passes(declared, value) })
		if at >= 0 {
			out = addOnce(out, all[at].why(declared, value)...)
		}
	}
	return out
}

// why is what keeps a failing test from holding: its own setting and what that
// holds, or - when its setting changes nothing itself - what keeps that one
// from applying.
func (is Is) why(declared []Property, value func(name string) string) []Is {
	q, ok := declaredAs(declared, is.Setting)
	switch {
	case !ok:
		return nil
	case q.Applies(declared, value):
		return []Is{{Setting: is.Setting, Values: []string{valueOrDefault(q, value)}, Given: is.Given}}
	default:
		return q.OnlyWhen.failing(declared, value)
	}
}

// addOnce is out with each test whose setting it does not name yet.
func addOnce(out []Is, tests ...Is) []Is {
	for _, is := range tests {
		if !slices.ContainsFunc(out, func(o Is) bool { return o.Setting == is.Setting }) {
			out = append(out, is)
		}
	}
	return out
}

// declaredAs is the setting declared under name.
func declaredAs(declared []Property, name string) (Property, bool) {
	at := slices.IndexFunc(declared, func(q Property) bool { return q.Name == name })
	if at < 0 {
		return Property{}, false
	}
	return declared[at], true
}

// valueOrDefault is what q holds: the value stated, or its default.
func valueOrDefault(q Property, value func(name string) string) string {
	if v := value(q.Name); v != "" {
		return v
	}
	return q.Default
}

// AnyConditional is whether one of props declares a condition or a
// requirement. A damage, a preset and a tool declare their settings as
// Property too, and none of their engines refuses from these - so their
// registries refuse the declaration, rather than letting a window hide or hold
// a field the command line still takes in silence.
func AnyConditional(props []Property) bool {
	return slices.ContainsFunc(props, func(p Property) bool { return !p.OnlyWhen.IsZero() || len(p.Requires) > 0 })
}

// ConditionProblem is what is wrong with a condition in props that nothing
// could keep, or nothing when every one can be kept. A test of a setting
// declared later, or of one that is not a closed set, is one a window could
// not show and hide by - and declared later is also what keeps a chain of
// conditions from looping back on itself. A test naming a value the setting
// does not have can never hold, and one covering every value always holds and
// says nothing.
func ConditionProblem(props []Property) string {
	for i, p := range props {
		if why := p.OnlyWhen.problem(props[:i], p.Name); why != "" {
			return why
		}
	}
	return ""
}

// problem is what is wrong with c as the condition of name, which may test
// only what before declares.
func (c Condition) problem(before []Property, name string) string {
	if slices.ContainsFunc(c.Any, func(all []Is) bool { return len(all) == 0 }) {
		return fmt.Sprintf("%s has an alternative with no test in it", name)
	}
	for _, is := range c.tests() {
		if why := testProblem(before, name, is); why != "" {
			return why
		}
	}
	return ""
}

// testProblem is what is wrong with one test of the condition of name, which
// may test only what is declared before it.
func testProblem(before []Property, name string, is Is) string {
	q, ok := declaredAs(before, is.Setting)
	if !ok {
		return fmt.Sprintf("%s depends on %s, which is not declared before it", name, is.Setting)
	}
	return kindProblem(q, name, is)
}

// kindProblem is what is wrong with a test of q by the kind q is: a list held
// to some of its values, a number to a floor inside its range, a text to being
// given, and one kind of test at a time.
func kindProblem(q Property, name string, is Is) string {
	kinds := 0
	for _, used := range []bool{len(is.Values) > 0, is.AtLeast != 0, is.Given} {
		if used {
			kinds++
		}
	}
	if kinds != 1 {
		return fmt.Sprintf("%s tests %s for %d things at once, and a test is one", name, is.Setting, kinds)
	}
	values, closed := closedValues(q)
	switch {
	case closed && len(is.Values) > 0:
		if len(is.Values) >= len(values) {
			return fmt.Sprintf("%s depends on %s holding some of its values and not all of them", name, is.Setting)
		}
		if bad := slices.IndexFunc(is.Values, func(v string) bool { return !slices.Contains(values, v) }); bad >= 0 {
			return fmt.Sprintf("%s depends on %s being %s, which it cannot be", name, is.Setting, is.Values[bad])
		}
	case q.Kind == PropertyInt && is.AtLeast != 0:
		if is.AtLeast <= q.Min || (q.Max != 0 && is.AtLeast > q.Max) {
			return fmt.Sprintf("%s depends on %s being at least %d, which every value or none of them is", name, is.Setting, is.AtLeast)
		}
	case q.Kind == PropertyText && is.Given:
	default:
		return fmt.Sprintf("%s tests %s for something a %s cannot hold", name, is.Setting, q.Kind)
	}
	return ""
}

// closedValues is every value a choice or a switch can hold, and false for a
// setting whose values are open.
func closedValues(q Property) ([]string, bool) {
	switch q.Kind {
	case PropertyChoice:
		return q.Choices, true
	case PropertyBool:
		return []string{"true", "false"}, true
	default:
		// A number, a size, a duration or a text holds open values.
		return nil, false
	}
}
