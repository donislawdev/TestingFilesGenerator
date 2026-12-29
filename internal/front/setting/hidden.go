package setting

import (
	"slices"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// Hidden is one sentence for each change that would bring settings back, the
// settings it brings back named together, in the order they stand. The rows
// are the positions of the settings asked about among all that are declared,
// and value answers with what each setting holds now.
func Hidden(declared []format.Property, rows []int, value func(name string) string) string {
	type sentence struct {
		when  string
		on    []string
		names []string
	}
	var said []*sentence
	for _, i := range rows {
		if declared[i].Applies(declared, value) {
			continue
		}
		shown, by := declared[i].ShownBy(declared, value)
		when := changeSaid(declared, shown)
		at := slices.IndexFunc(said, func(s *sentence) bool { return s.when == when && slices.Equal(s.on, by) })
		if at < 0 {
			said = append(said, &sentence{when: when, on: by})
			at = len(said) - 1
		}
		said[at].names = append(said[at].names, text.SettingLabel(declared[i].Name))
	}
	out := make([]string, 0, len(said))
	for _, s := range said {
		if s.when != "" {
			out = append(out, text.HiddenSettingsAvailableWhen(s.names, s.when))
			continue
		}
		on := make([]string, len(s.on))
		for j, name := range s.on {
			on[j] = text.SettingLabel(name)
		}
		out = append(out, text.HiddenSettingsAvailableWithOther(s.names, on))
	}
	return strings.Join(out, " ")
}

// changeSaid is the changes that would show a setting, in the window's words,
// or nothing when no one change would.
func changeSaid(declared []format.Property, shown []format.Is) string {
	clauses := make([]string, 0, len(shown))
	for _, is := range shown {
		label := text.SettingLabel(is.Setting)
		switch {
		case is.Given:
			clauses = append(clauses, text.SettingFilledIn(label))
		case len(is.Values) == 0:
			clauses = append(clauses, text.SettingAtLeast(label, is.AtLeast))
		default:
			clauses = append(clauses, text.SettingIs(label, valuesSaid(declared, is)))
		}
	}
	return text.EitherOf(clauses)
}

// valuesSaid is the values of a test as the screen names them: a switch on or
// off, a choice by the word its menu shows.
func valuesSaid(declared []format.Property, is format.Is) []string {
	kind := format.PropertyChoice
	if at := slices.IndexFunc(declared, func(p format.Property) bool { return p.Name == is.Setting }); at >= 0 {
		kind = declared[at].Kind
	}
	out := make([]string, len(is.Values))
	for j, v := range is.Values {
		if kind == format.PropertyBool {
			out[j] = text.SwitchState(v == "true")
			continue
		}
		out[j] = text.ChoiceName(is.Setting, v)
	}
	return out
}
