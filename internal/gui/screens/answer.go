package screens

import (
	"cmp"
	"path/filepath"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/toolrun"
	"github.com/donislawdev/TestingFilesGenerator/internal/front/words"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/kit"
	"github.com/donislawdev/TestingFilesGenerator/internal/gui/text"
	"github.com/donislawdev/TestingFilesGenerator/internal/tool"
)

const (
	listAnswer    = "answer"
	scrollAnswer  = "answer-notes"
	scrollSummary = "answer-side"
	// inWords is how many things of a list stand on the screen in full. A longer list
	// scrolls, with one line for each.
	inWords = 12
)

// answer is what a tool found, in place of its form.
type answer struct {
	t *tools
	// picked is the row whose details are open, or none, and closed says that the column
	// beside the table was closed to give it more room.
	picked     int
	closed     bool
	rows, side *kit.Slot
}

// noRow is the place of a row while none is picked.
const noRow = -1

func newAnswer(t *tools) *answer {
	v := &answer{t: t, picked: noRow}
	v.rows, v.side = t.app.on.Slot(v.table), t.app.on.Slot(v.beside)
	return v
}

// begin is a new answer: at its top, with everything it says.
func (v *answer) begin() {
	v.picked, v.closed = noRow, false
	for _, name := range []string{listAnswer, scrollAnswer, scrollSummary} {
		kit.ToTop(name)
	}
	for i := range v.t.answer().Lists {
		kit.ToTop(listOf(i))
	}
}

// listOf is the name of a long list, by its place among the lists of an answer.
func listOf(at int) string { return listAnswer + words.Grouped(int64(at)) }

func (v *answer) element(a *toolrun.Answer) kit.Element {
	buttons := append(v.another(), kit.Button(kit.Press{Word: words.BackToForm, Icon: "arrow-back", Do: v.t.back}))
	tabled := a.Table.Len() > 0
	if tabled && v.closed {
		buttons = append([]kit.Element{kit.Button(kit.Press{Word: words.SummaryTitle, Icon: "info", Tip: words.TipSummary, Do: v.summary})}, buttons...)
	}
	about, in := a.About(), core.Shown(a.Table.Folder)
	if in != "" {
		// The rows are written from there, so that is what has to be known.
		about = text.ToolRowsIn(in)
	}
	head := kit.Subject(kit.Spot(v.t.icon()), a.Of.Title, kit.Path(about, cmp.Or(in, about)), buttons...)
	var parts []kit.Element
	if a.Says != "" || a.Partial {
		parts = append(parts, kit.Notice(toneOfAnswer(a), a.Headline(), ""))
	}
	if !a.AnswersTo(v.t.box.Request()) {
		parts = append(parts, kit.Notice(kit.Careful, words.OlderAnswer, words.OlderBody))
	}
	if !tabled {
		notes := kit.Scroll(scrollAnswer, kit.Column(kit.GapL, append(parts, v.cards(a)...)...).Wide())
		return kit.Workbench(kit.Beside(kit.GapL, v.t.left.Narrow(), kit.Column(kit.GapL, head, notes).Share()).Grow(), v.t.bar.slot.Element())
	}
	parts = append([]kit.Element{head}, parts...)
	body := []kit.Element{v.rows.Tall()}
	if !v.closed {
		body = append(body, v.side.Narrow())
	}
	return kit.Workbench(kit.AboveBar(append(parts, kit.BesideList(body...))...), v.t.bar.slot.Element())
}

// another is the button beside an answer that leads straight to the next thing to do the
// same with, for a tool that works on one. The rest of the form stays as it is, and it is
// seen before the tool starts, because a checksum to compare with belongs to one file.
func (v *answer) another() []kit.Element {
	d := v.t.box.Tool()
	if len(d.Inputs) == 0 || d.Inputs[0].Many || d.Inputs[0].Kind == tool.FileOrFolder {
		return nil
	}
	first, word, icon := d.Inputs[0], words.AnotherFile, "document"
	if first.Kind == tool.Folder {
		word, icon = words.AnotherFolder, "folder"
	}
	return []kit.Element{kit.Button(kit.Press{Word: word, Icon: icon, Tip: words.TipAnother, Do: func() { v.t.ask(first.Name, first.Kind == tool.Folder) }})}
}

// ---- the table

func (v *answer) table() kit.Element {
	a := v.t.answer()
	if a == nil {
		return kit.Space()
	}
	heads := make([]kit.TableColumn, len(a.Table.Columns))
	for i, c := range a.Table.Columns {
		heads[i] = kit.TableColumn{Title: c.Title, Width: kit.WidthShort}
		switch {
		case c.Path:
			heads[i].Width = kit.WidthName
		case c.Bytes:
			heads[i].Width, heads[i].AtEnd = kit.WidthBytes, true
		}
	}
	return kit.Table(listAnswer, heads, a.Table.Len(), func(i int) kit.TableRow {
		cells := a.Table.Row(i)
		return kit.TableRow{Sheet: sheetNamed(cells[0]), Cells: cells, MarkIn: noRow, Chosen: i == v.picked, Begins: a.Table.Begins(i)}
	}, v.pick)
}

func (v *answer) pick(i int) {
	v.picked = i
	kit.ToTop(scrollSummary)
	if v.closed {
		v.closed = false
		v.t.app.again()
		return
	}
	v.side.Fill()
}

// summary brings back the column beside the table, with what holds for all of it.
func (v *answer) summary() {
	v.picked, v.closed = noRow, false
	v.t.app.again()
}

func (v *answer) shut() {
	v.closed = true
	v.t.app.again()
}

// beside is the column on the right: everything about the chosen row, or what the tool noted
// about all of them.
func (v *answer) beside() kit.Element {
	a := v.t.answer()
	if a == nil {
		return kit.Space()
	}
	if v.picked >= 0 && v.picked < a.Table.Len() {
		return kit.Aside(scrollSummary, v.row(a.Table.Full(v.picked))...)
	}
	parts := []kit.Element{v.headed(kit.Title(words.SummaryTitle).Share(), v.shut)}
	for _, f := range a.Facts {
		parts = append(parts, v.fact(f))
	}
	for i, l := range a.Lists {
		parts = append(parts, append([]kit.Element{kit.Line()}, v.list(i, l)...)...)
	}
	for _, r := range a.Remarks {
		parts = append(parts, kit.Hint(r))
	}
	return kit.Aside(scrollSummary, parts...)
}

func (v *answer) headed(title kit.Element, shut func()) kit.Element {
	return kit.Row(kit.GapM, title, kit.PictureButton("close", kit.Press{Word: words.CloseDetail, Tip: words.TipCloseDetail, Do: shut})).Wide()
}

// row is one row with every cell in full.
func (v *answer) row(cells []toolrun.Cell) []kit.Element {
	name := kit.Row(kit.GapM, sheetNamed(cells[0].Value).Picture(false), kit.Title(filepath.Base(cells[0].Value)).Share()).Share()
	parts := []kit.Element{v.headed(name, v.summary), kit.Line()}
	for _, c := range cells {
		parts = append(parts, kit.Fact(c.Name, c.Value))
		if c.Path != "" {
			parts = append(parts, withPath(v.t.app, c.Name, c.Path, !c.Folder))
		}
	}
	return parts
}

// ---- what the tool noted

func (v *answer) cards(a *toolrun.Answer) []kit.Element {
	var why, out []kit.Element
	if len(a.Facts) > 0 {
		out = append(out, kit.Card(v.facts(a)...))
	}
	for _, r := range a.Remarks {
		out = append(out, kit.Hint(r))
	}
	for i, l := range a.Lists {
		if l.Finding {
			why = append(why, kit.Card(v.list(i, l)...))
			continue
		}
		out = append(out, kit.Card(v.list(i, l)...))
	}
	return append(why, out...)
}

// facts are the things with their values beside them, or under them where there is little
// room.
func (v *answer) facts(a *toolrun.Answer) []kit.Element {
	wide, under := make([]kit.Known, len(a.Facts)), make([]kit.Element, len(a.Facts))
	for i, f := range a.Facts {
		wide[i], under[i] = kit.Known{Name: f.Name, Value: f.Value, Buttons: v.copies(f)}, v.fact(f)
	}
	if v.t.app.on.Room() < kit.Usual {
		return under
	}
	return []kit.Element{kit.Findings(wide...)}
}

// fact is one of them with its value under it.
func (v *answer) fact(f toolrun.Fact) kit.Element {
	return kit.Row(kit.GapM, append([]kit.Element{kit.Fact(f.Name, f.Value).Share()}, v.copies(f)...)...).Wide()
}

// copies is the button that takes a value to the clipboard, for a value somebody may need
// elsewhere.
func (v *answer) copies(f toolrun.Fact) []kit.Element {
	if f.Copied == "" {
		return nil
	}
	return []kit.Element{kit.PictureButton("content-copy", kit.Press{Name: "copy " + f.Name, Word: words.Copy, Tip: words.CopyOf(f.Name), Do: func() { v.copy(f.Copied) }})}
}

// list is several things under their name. at tells it from the other lists of the answer.
func (v *answer) list(at int, l toolrun.List) []kit.Element {
	name := kit.Title(l.Name)
	if l.Len() > 0 {
		name = kit.Title(words.CountOf(l.Name, l.Len()))
	}
	if l.Finding {
		name = kit.Row(kit.GapM, kit.Bad.Picture(), name.Share()).Wide()
	}
	switch {
	case l.Len() == 0:
		return []kit.Element{name}
	case l.Len() > inWords:
		return []kit.Element{name, kit.Lines(listOf(at), inWords, l.Len(), l.At)}
	}
	says := make([]string, l.Len())
	for i := range says {
		says[i] = l.At(i)
	}
	return []kit.Element{name, kit.Bullets(says)}
}

func (v *answer) copy(what string) {
	on := v.t.app.on
	v.t.app.sys.Copy(what, func() { on.Tell(kit.Fine, words.CopiedOne, "") })
}
