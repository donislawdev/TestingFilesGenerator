package format

import (
	"fmt"
	"slices"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// What a format requires of one setting while others hold their values, the
// blocks a window folds, and the refusals the declaration makes of a request -
// beside Condition in condition.go, apart from it because the two together
// stood past the longest a file here may be.

// Requirement is what one setting has to hold while a condition does: XML in
// UTF-16 opens with a byte order mark, a document of mixed pages has two pages
// or more, an archive locked with a method has a password to lock it with.
//
// A second shape beside Condition because the setting does not stop changing
// anything - it changes exactly what the format cannot do without. Made a
// condition on bom instead, a recipe saying bom: true beside UTF-16, which is
// what the refusal told people to write until 2026-12-01, would be refused as
// a setting that changes nothing. A window sets a switch the requirement names
// and holds it while the condition does, and marks any other box it names
// before Generate. The command line is refused. Both from this.
type Requirement struct {
	When Condition
	// Must is one test, of the setting required. One rather than a condition
	// of alternatives, because the refusal has to say what to set, and "one
	// of these things" is not something to set.
	Must Is
	// Because is why, in the words the refusal uses.
	Because core.Said
}

// Holds is whether the condition of r holds, so Must has to.
func (r Requirement) Holds(declared []Property, value func(name string) string) bool {
	return r.When.holds(declared, value)
}

// RequirementProblem is what is wrong with a requirement in props nothing
// could keep: one carried by a setting it is not about, the conditions of
// Condition on both halves, or one its own condition tests.
func RequirementProblem(props []Property) string {
	for _, p := range props {
		if why := p.requirementProblem(props); why != "" {
			return why
		}
	}
	return ""
}

// requirementProblem is what is wrong with the first requirement p carries
// that nothing could keep.
func (p Property) requirementProblem(props []Property) string {
	for _, r := range p.Requires {
		if why := r.problem(props, p); why != "" {
			return why
		}
	}
	return ""
}

// problem is what is wrong with r carried by p.
func (r Requirement) problem(props []Property, p Property) string {
	if r.Must.Setting != p.Name {
		return fmt.Sprintf("%s carries a requirement about %s", p.Name, r.Must.Setting)
	}
	if why := kindProblem(p, "a requirement", r.Must); why != "" {
		return why
	}
	if r.When.IsZero() || slices.Contains(r.When.Settings(), p.Name) {
		return fmt.Sprintf("the requirement on %s has no condition, or tests %s itself", p.Name, p.Name)
	}
	return r.When.problem(props, p.Name)
}

// FoldProblem is what is wrong with the folded blocks of props: a setting
// folded outside any block, or a block folded for some of its settings and not
// the rest, which would draw half a block as a fold.
func FoldProblem(props []Property) string {
	for _, p := range props {
		if p.Folded && p.Group == "" {
			return fmt.Sprintf("%s is folded and is in no block", p.Name)
		}
		if slices.ContainsFunc(props, func(q Property) bool { return q.Group == p.Group && q.Folded != p.Folded }) {
			return fmt.Sprintf("the block %s is folded for some of its settings only", p.Group)
		}
	}
	return ""
}

// Requiring is props with each requirement attached to the setting it is
// about. A requirement about a setting props does not hold panics: this runs
// at registration, and a rule dropped there is a rule nobody keeps.
func Requiring(props []Property, reqs ...Requirement) []Property {
	out := slices.Clone(props)
	for _, r := range reqs {
		at := slices.IndexFunc(out, func(p Property) bool { return p.Name == r.Must.Setting })
		if at < 0 {
			panic(fmt.Sprintf("format: a requirement about %s, which these settings do not hold", r.Must.Setting))
		}
		out[at].Requires = append(slices.Clone(out[at].Requires), r)
	}
	return out
}

// Folding is props with the block named group folded - see Property.Folded.
func Folding(props []Property, group string) []Property {
	out := slices.Clone(props)
	for i := range out {
		if out[i].Group == group {
			out[i].Folded = true
		}
	}
	return out
}

// Requirements is every requirement the settings of d carry.
func (d Descriptor) Requirements() []Requirement {
	var out []Requirement
	for _, p := range d.Properties {
		out = append(out, p.Requires...)
	}
	return out
}

// misapplied is every refusal the declaration makes of what was stated: a
// setting asked for while it changes nothing, and a required value missing.
//
// A value equal to the default was not asked for. A window sends every field
// it draws, and a menu always holds its default - the log format learned that
// from a screenshot on 2026-08-31, when it refused the four shapes without a
// level for a severity nobody had touched, and it is the rule here for every
// format at once.
func (d Descriptor) misapplied(props map[string]string) []error {
	value := func(name string) string { return props[name] }
	var bad []error
	for _, p := range d.Properties {
		v := props[p.Name]
		if v == "" || v == p.Default || p.Applies(d.Properties, value) {
			continue
		}
		failing := p.OnlyWhen.failing(d.Properties, value)
		bad = append(bad, &PropertyValueError{
			Format: d.ID, Key: p.Name, Value: v, Hidden: p.Text == TextSecret, Boxes: boxes(p.Name, failing),
			Reason: changesNothing(p.OnlyWhen.Because, failing),
		})
	}
	for _, r := range d.Requirements() {
		if refused := r.Refusal(d.ID, d.Properties, value); refused != nil {
			bad = append(bad, refused)
		}
	}
	return bad
}

// Refusal is what a request is refused for under r, or nil while it keeps r.
// One function for the command line, which is refused at the start of a run,
// and a window, which shows it under the box the moment the condition starts
// to hold - so the two cannot word it apart.
func (r Requirement) Refusal(formatID string, declared []Property, value func(name string) string) *PropertyValueError {
	q, ok := declaredAs(declared, r.Must.Setting)
	if !ok || !q.Applies(declared, value) || !r.Holds(declared, value) {
		return nil
	}
	v := valueOrDefault(q, value)
	if r.Must.heldBy(v) {
		return nil
	}
	return &PropertyValueError{
		Format: formatID, Key: q.Name, Value: v, Hidden: q.Text == TextSecret && v != "",
		Boxes: append([]string{q.Name}, r.When.Settings()...), Reason: required(r),
	}
}

// boxes is the setting refused and the ones the sentence names, for a window
// to mark each.
func boxes(name string, failing []Is) []string {
	out := []string{name}
	for _, is := range failing {
		out = append(out, is.Setting)
	}
	return out
}

// changesNothing is the reason a setting asked for while it changes nothing is
// refused: why, what holds now, and what to change - the four parts of D6
// with the value itself in front, said by the refusal.
func changesNothing(because core.Said, failing []Is) core.Said {
	now := make(core.Conjoined, len(failing))
	change := make(core.Disjoined, len(failing))
	for i, is := range failing {
		now[i] = holdsNow(is)
		change[i] = core.Says("format.SettingNamed", "%s", core.A("Name", core.LabelTerm(is.Setting)))
	}
	if because.IsZero() {
		return core.Says("format.ChangesNothingWhile", "it changes nothing while %s. Change %s, or leave {setting} out",
			core.A("Now", now), core.A("Change", change))
	}
	return core.Says("format.ChangesNothingBecause", "%s, and it changes nothing while %s. Change %s, or leave {setting} out",
		core.A("Why", because), core.A("Now", now), core.A("Change", change))
}

// holdsNow is what a failing test's setting holds, in a sentence: "signal is
// logs", "pages is 1", "password is not given".
func holdsNow(is Is) core.Said {
	if is.Given {
		return core.Says("format.SettingNotGiven", "%s is not given", core.A("Name", core.LabelTerm(is.Setting)))
	}
	return core.Says("format.SettingHolds", "%s is %s",
		core.A("Name", core.LabelTerm(is.Setting)), core.A("Value", core.Choice{Of: is.Setting, Value: is.Values[0]}))
}

// required is the reason a value a requirement forbids is refused: why, what
// to set the setting to, and the other way out - changing what the condition
// tests.
func required(r Requirement) core.Said {
	change := make(core.Disjoined, 0, len(r.When.Settings()))
	for _, s := range r.When.Settings() {
		change = append(change, core.Says("format.SettingNamed", "%s", core.A("Name", core.LabelTerm(s))))
	}
	switch {
	case r.Must.Given:
		return core.Says("format.RequiredGiven", "%s. Give {setting}, or change %s",
			core.A("Why", r.Because), core.A("Change", change))
	case len(r.Must.Values) == 0:
		return core.Says("format.RequiredAtLeast", "%s. Set {setting} to %d or more, or change %s",
			core.A("Why", r.Because), core.A("AtLeast", r.Must.AtLeast), core.A("Change", change))
	}
	values := make(core.Disjoined, len(r.Must.Values))
	for i, v := range r.Must.Values {
		values[i] = core.Says("format.SettingValue", "%s", core.A("Value", core.Choice{Of: r.Must.Setting, Value: v}))
	}
	return core.Says("format.RequiredBecause", "%s. Set {setting} to %s, or change %s",
		core.A("Why", r.Because), core.A("Values", values), core.A("Change", change))
}
