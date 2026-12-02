package parts

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
)

// A setting that changes nothing now is off the screen (see applying), and a
// row that is simply gone says nothing about itself: the password of an
// archive with no lock, the settings of metrics in an OTLP file of traces, the
// colours of a placeholder beside the test pattern - somebody looking for one
// of them found nothing and had no way to learn that one change brings it
// back. The owner's decision of 2026-12-02 (docs/USTAWIENIA-WARUNKOWE-
// 2026-12-01.md section 10): the rows stay hidden, and one quiet line at the
// end of their block names them and says what shows them. Read off the
// declaration (format.Property.ShownBy), so a format declared tomorrow gets
// its line without a word written here.

// hiddenLine is that line for one block of settings.
type hiddenLine struct {
	note *QuietText
	// rows are the positions of the block's fields among all of them.
	rows []int
	// heading is the name of the block, which stays while the line says
	// something - a block whose every setting is hidden is still there, and
	// the line under its name says how to reach it. Nil for settings in no
	// block.
	heading fyne.CanvasObject
}

// lineFor is the line for the block of fields from first to last, or nil
// when none of them has a condition, so a format with none gets no object.
func (a *applying) lineFor(first, last int, heading fyne.CanvasObject) *hiddenLine {
	rows := make([]int, 0, last-first+1)
	conditional := false
	for i := first; i <= last; i++ {
		rows = append(rows, i)
		conditional = conditional || !a.fields[i].Declared.OnlyWhen.IsZero()
	}
	if !conditional {
		return nil
	}
	note := Note("")
	note.Hide()
	line := &hiddenLine{note: note, rows: rows, heading: heading}
	a.lines = append(a.lines, line)
	return line
}

// say puts in the line which of its settings are hidden now and what would
// show them, and hides it when none is. It reports whether it says anything.
func (l *hiddenLine) say(fields []PropertyField) bool {
	sentence := hiddenSentence(fields, l.rows)
	l.note.SetText(sentence)
	if sentence == "" {
		l.note.Hide()
		return false
	}
	l.note.Show()
	return true
}

// hiddenSentence is one sentence for each change that would bring settings
// back, the settings it brings back named together, in the order they stand.
func hiddenSentence(fields []PropertyField, rows []int) string {
	declared := make([]format.Property, 0, len(fields))
	for _, f := range fields {
		declared = append(declared, f.Declared)
	}
	value := func(name string) string { return valueIn(fields, name) }
	type sentence struct {
		when  string
		on    []string
		names []string
	}
	var said []*sentence
	for _, i := range rows {
		if appliesAt(fields, i) {
			continue
		}
		shown, by := fields[i].Declared.ShownBy(declared, value)
		when := changeSaid(fields, shown)
		at := slices.IndexFunc(said, func(s *sentence) bool { return s.when == when && slices.Equal(s.on, by) })
		if at < 0 {
			said = append(said, &sentence{when: when, on: by})
			at = len(said) - 1
		}
		said[at].names = append(said[at].names, text.SettingLabel(fields[i].Name))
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
func changeSaid(fields []PropertyField, shown []format.Is) string {
	clauses := make([]string, 0, len(shown))
	for _, is := range shown {
		label := text.SettingLabel(is.Setting)
		switch {
		case is.Given:
			clauses = append(clauses, text.SettingFilledIn(label))
		case len(is.Values) == 0:
			clauses = append(clauses, text.SettingAtLeast(label, is.AtLeast))
		default:
			clauses = append(clauses, text.SettingIs(label, valuesSaid(fields, is)))
		}
	}
	return text.EitherOf(clauses)
}

// valuesSaid is the values of a test as the screen names them: a switch on or
// off, a choice by the word its menu shows.
func valuesSaid(fields []PropertyField, is format.Is) []string {
	kind := format.PropertyChoice
	if f, ok := fieldOf(fields, is.Setting); ok {
		kind = f.Declared.Kind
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

// fieldOf is the field of one setting.
func fieldOf(fields []PropertyField, name string) (PropertyField, bool) {
	at := slices.IndexFunc(fields, func(f PropertyField) bool { return f.Name == name })
	if at < 0 {
		return PropertyField{}, false
	}
	return fields[at], true
}
