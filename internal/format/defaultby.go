package format

import (
	"fmt"
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// DefaultBy is the default of a setting that has no one default: the value of
// a choice declared before it decides which. The body limit of server-limits
// is the limit of the server chosen above it - 1mb for nginx, 8mb for PHP -
// and no single Default could say that.
//
// Declared rather than left to the sentence beside the field, because a field
// with no Default says what an empty box does on its own: until 2026-12-17 the
// window put "worked out from the size" in the three limit boxes of that
// preset, true of a picture's width and untrue of a server's limit (O383). With
// this the box says the number the run will use, and says it again when the
// server changes.
//
// Only a preset declares one. The preset is what fills an empty parameter in,
// so the preset is what can keep the promise. A format, a damage and a tool
// fill theirs from Default, and their registries refuse a DefaultBy rather
// than show a default nothing would use.
type DefaultBy struct {
	// Setting is the choice that decides.
	Setting string
	// Defaults is the default for every value of that choice, written the way
	// a person would write it. Nothing is a limit that value does not have at
	// all, said as "no limit" - every setting that declares one today is a
	// limit.
	Defaults map[string]string
}

// IsZero is whether there is no DefaultBy, which is every setting with one
// default or none.
func (d DefaultBy) IsZero() bool { return d.Setting == "" }

// For is the default while the choice holds value, and whether value is one
// of the choice's at all. Nothing with true is no limit.
func (d DefaultBy) For(value string) (string, bool) {
	v, ok := d.Defaults[value]
	return v, ok
}

// Values are the values of the choice, in the order its menu lists them -
// SortChoices, which every registry sorts a choice with.
func (d DefaultBy) Values() []string {
	out := make([]string, 0, len(d.Defaults))
	for v := range d.Defaults {
		out = append(out, v)
	}
	SortChoices(out)
	return out
}

// noLimit is how a value with no default is said, in Describe and in the
// window's placeholder.
const noLimit = "no limit"

// Describe is the default in the words of Allowed: "default by `stack`:
// `30000000` for `aspnet`, `1mb` for `nginx`".
func (d DefaultBy) Describe() string {
	each := make([]string, 0, len(d.Defaults))
	for _, v := range d.Values() {
		each = append(each, defaultForWords(d.Defaults[v], v))
	}
	return "default by " + core.Literal(d.Setting) + ": " + strings.Join(each, ", ")
}

// defaultForWords is one default of Describe: "`1mb` for `nginx`", or "no
// limit for `nginx`". The window's words mirror it, and a guard asks the
// English of the two to agree.
func defaultForWords(def, value string) string {
	if def == "" {
		return noLimit + " for " + core.Literal(value)
	}
	return core.Literal(def) + " for " + core.Literal(value)
}

// AnyDefaultBy is whether one of props declares a DefaultBy - which only a
// preset may, see DefaultBy.
func AnyDefaultBy(props []Property) bool {
	return slices.ContainsFunc(props, func(p Property) bool { return !p.DefaultBy.IsZero() })
}

// DefaultByProblem is what is wrong with a DefaultBy in props that nothing
// could keep, or nothing when every one can be kept.
//
// The choice is declared before the setting, so a window has its value when it
// draws the box, and has a default of its own, so an untouched form has a
// value to show. Every value of the choice has a default, so no value leaves
// the box saying nothing, and no default names a value the choice does not
// have. A default is one the setting itself takes, since the run will use it.
// And a setting has a Default or a DefaultBy, never both, because the two
// would answer the same question twice.
func DefaultByProblem(props []Property) string {
	for i, p := range props {
		if p.DefaultBy.IsZero() {
			continue
		}
		if why := p.defaultByProblem(props[:i]); why != "" {
			return why
		}
	}
	return ""
}

func (p Property) defaultByProblem(before []Property) string {
	d := p.DefaultBy
	if p.Default != "" {
		return fmt.Sprintf("%s has a default and a default by %s, and only one of the two can be its default", p.Name, d.Setting)
	}
	q, ok := declaredAs(before, d.Setting)
	if !ok {
		return fmt.Sprintf("%s takes its default by %s, which is not declared before it", p.Name, d.Setting)
	}
	if q.Kind != PropertyChoice {
		return fmt.Sprintf("%s takes its default by %s, which is not a choice", p.Name, d.Setting)
	}
	if q.Default == "" {
		return fmt.Sprintf("%s takes its default by %s, which has no default, so an untouched form would have none to show", p.Name, d.Setting)
	}
	for _, v := range q.Choices {
		if _, ok := d.Defaults[v]; !ok {
			return fmt.Sprintf("%s has no default for %s %s", p.Name, d.Setting, v)
		}
	}
	for _, v := range d.Values() {
		if !slices.Contains(q.Choices, v) {
			return fmt.Sprintf("%s has a default for %s %s, which %s does not offer", p.Name, d.Setting, v, d.Setting)
		}
		if def := d.Defaults[v]; def != "" && !p.Allows(def).IsZero() {
			return fmt.Sprintf("%s has the default %q for %s %s, which it does not take itself", p.Name, def, d.Setting, v)
		}
	}
	return ""
}
