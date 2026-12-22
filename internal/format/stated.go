package format

import (
	"fmt"
	"maps"
	"slices"
)

// CheckStated is every problem with the values stated for a list of declared
// settings, in the order of their names - a format's, a damage's, a preset's or
// a tool's. The refusals are the same types whoever declared the setting, so a
// form puts each under the box it is about and the command line ends with the
// same code. owner fills the field those types call Format.
//
// unknown answers for a name that is not declared, where the owner knows more
// about such a name than that, and nil from it lets the name through. Without
// it the refusal lists the names there are.
//
// An empty value means "not stated", the same as leaving the name out, because
// that is what an unset flag and an empty recipe entry both look like by the
// time they arrive here.
//
// In a file of its own since 2026-09-30, when format.go went past the ceiling
// on the length of a file. It is the one part of the package that is not
// about a format.
func CheckStated(owner string, declared []Property, stated map[string]string, unknown func(name string) error) []error {
	known := make(map[string]Property, len(declared))
	for _, p := range declared {
		known[p.Name] = p
	}
	if unknown == nil {
		unknown = func(name string) error {
			return &UnknownPropertyError{Format: owner, Key: name, Known: NamesOf(declared)}
		}
	}

	var bad []error
	for _, name := range slices.Sorted(maps.Keys(stated)) {
		var err error
		if p, ok := known[name]; ok {
			err = valueProblem(owner, p, stated[name])
		} else {
			err = unknown(name)
		}
		if err != nil {
			bad = append(bad, err)
		}
	}
	return bad
}

// valueProblem is what is wrong with one stated value of a declared setting,
// or nil.
func valueProblem(owner string, p Property, value string) error {
	if value == "" {
		return nil
	}
	if why := p.Allows(value); !why.IsZero() {
		return &PropertyValueError{Format: owner, Key: p.Name, Value: value, Reason: why, Remedy: p.Instead()}
	}
	return nil
}

// DefaultsOf is the declared defaults of these settings, for the values a
// caller left out.
func DefaultsOf(declared []Property) map[string]string {
	out := map[string]string{}
	for _, p := range declared {
		if p.Default != "" {
			out[p.Name] = p.Default
		}
	}
	return out
}

// NamesOf is the names of these settings, in the order they are declared.
func NamesOf(declared []Property) []string {
	out := make([]string, 0, len(declared))
	for _, p := range declared {
		out = append(out, p.Name)
	}
	return out
}

// Pick is the settings named, in the order given, out of a family several
// formats share.
//
// An unknown name panics rather than being skipped. This is called from init,
// the caller is a programmer and not a user, and a silently dropped setting is
// one that vanishes from both surfaces with nothing said.
func Pick(family string, declared map[string]Property, names []string) []Property {
	out := make([]Property, 0, len(names))
	for _, n := range names {
		p, ok := declared[n]
		if !ok {
			panic(fmt.Sprintf("%s: %q is not a setting this build declares", family, n))
		}
		out = append(out, p)
	}
	return out
}
