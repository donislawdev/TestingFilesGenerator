package format

import (
	"slices"
	"strconv"
)

// ShownBy is what one change would make p apply: each setting that keeps p
// from changing anything now - the one somebody can change, the signal rather
// than the metric kind hidden behind it - with the values of it under which p
// would apply, everything else as value gives it. Each value is tried with
// Applies rather than read off the declaration, so a chain and an alternative
// come out as the run sees them. Nil when p applies, and a setting that no one
// change brings back is left out - a window then names it without a value.
//
// A whole number is tried at each floor a condition sets for it, and a text
// as given. The values of a choice keep the order the format declares them in.
// by is every setting that keeps p hidden, whether or not one change of it
// would do.
func (p Property) ShownBy(declared []Property, value func(name string) string) (shown []Is, by []string) {
	if p.Applies(declared, value) {
		return nil, nil
	}
	for _, root := range p.OnlyWhen.failing(declared, value) {
		q, ok := declaredAs(declared, root.Setting)
		if !ok {
			continue
		}
		by = append(by, q.Name)
		if is, found := showingValues(q, declared, valueOrDefault(q, value), p.appliesWith(declared, value, q.Name)); found {
			shown = append(shown, is)
		}
	}
	return shown, by
}

// appliesWith asks whether p applies with the setting name at a value and
// everything else as value gives it.
func (p Property) appliesWith(declared []Property, value func(name string) string, name string) func(string) bool {
	return func(v string) bool { return p.Applies(declared, overriding(value, name, v)) }
}

// overriding is value with the setting name at v.
func overriding(value func(name string) string, name, v string) func(string) string {
	return func(asked string) string {
		if asked == name {
			return v
		}
		return value(asked)
	}
}

// showingValues is the test of q that shows the setting shows asks about, from
// the values q can hold other than now.
func showingValues(q Property, declared []Property, now string, shows func(string) bool) (Is, bool) {
	if values, closed := closedValues(q); closed {
		is := Is{Setting: q.Name, Values: slices.DeleteFunc(slices.Clone(values), func(v string) bool {
			return v == now || !shows(v)
		})}
		return is, len(is.Values) > 0
	}
	if q.Kind == PropertyInt {
		at := slices.IndexFunc(floorsOf(q.Name, declared), func(floor int64) bool {
			return shows(strconv.FormatInt(floor, 10))
		})
		if at < 0 {
			return Is{}, false
		}
		return Is{Setting: q.Name, AtLeast: floorsOf(q.Name, declared)[at]}, true
	}
	// Any text at all is what a test of a text asks.
	return Is{Setting: q.Name, Given: true}, now == "" && shows("given")
}

// floorsOf is every floor a condition among declared sets for the number
// name, lowest first.
func floorsOf(name string, declared []Property) []int64 {
	var tests []Is
	for _, p := range declared {
		tests = append(tests, p.OnlyWhen.tests()...)
	}
	var out []int64
	for _, is := range tests {
		if is.Setting == name && len(is.Values) == 0 && !is.Given {
			out = append(out, is.AtLeast)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
