package parts

import (
	"fyne.io/fyne/v2"

	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/setting"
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

// hiddenSentence is setting.Hidden for the fields of a form.
func hiddenSentence(fields []PropertyField, rows []int) string {
	declared := make([]format.Property, 0, len(fields))
	for _, f := range fields {
		declared = append(declared, f.Declared)
	}
	return setting.Hidden(declared, rows, func(name string) string { return valueIn(fields, name) })
}
