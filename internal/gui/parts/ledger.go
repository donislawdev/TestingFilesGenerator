package parts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

// Ledger is a table of three columns of words - on the About screen, what a
// piece of carried code is, under which licence, and whose it is. The last
// column takes the room the first two leave, see WordTable.
//
// Prototype of 2026-09-23. It replaced one line per entry with the three
// parts told apart by two spaces, which in the real window read as a wall of
// text in which nothing lined up.
func Ledger(rows [][3]string) fyne.CanvasObject {
	all := make([][]string, 0, len(rows))
	for _, r := range rows {
		all = append(all, r[:])
	}
	return WordTable(nil, all, []bool{false, false, true})
}

// WordTable is a table of words to read, under headings when there are any.
//
// A column is as wide as its widest entry, so a number, a size or a licence
// identifier stays on one line and lines up down the table. The columns marked
// in wraps share what is left, each in proportion to what its entries ask for,
// and wrap.
//
// Unless what is left would be less than a third of the row. Measured on the
// prototype of 2026-09-23: the one entry shipped beside the program on
// Windows has a name of 41 characters and a licence of "MIT AND Apache-2.0
// WITH LLVM-exception AND BSL-1.0", and the copyright beside them broke into
// seven lines of one or two words. Then the others give up width in
// proportion to what they asked for, and wrap as well.
func WordTable(headings []string, rows [][]string, wraps []bool) fyne.CanvasObject {
	shape := &tableShape{asked: make([]float32, len(wraps)), wraps: wraps}
	lines := make([]fyne.CanvasObject, 0, len(rows)+1)
	line := func(cells []string, draw func(string) fyne.CanvasObject) {
		drawn := make([]fyne.CanvasObject, 0, len(cells))
		for i, cell := range cells {
			shape.asked[i] = fyne.Max(shape.asked[i], measured(cell))
			drawn = append(drawn, draw(cell))
		}
		lines = append(lines, container.New(tableRow{shape}, drawn...))
	}
	if len(headings) > 0 {
		line(headings, Caption)
	}
	for _, r := range rows {
		line(r, Prose)
	}
	return Column(GapLabel, lines...)
}

// measured is how wide a column has to be to hold one entry on one line: the
// words themselves, which is all a Prose label draws round its ink, and
// GapInline on top so that rounding a fraction of a pixel cannot push the
// last word onto a second line.
func measured(s string) float32 {
	return fyne.MeasureText(s, TextBody, fyne.TextStyle{}).Width + GapInline
}

// tableShape is the widths the columns of one table asked for, shared by
// every row so the columns line up, and which of them wrap.
type tableShape struct {
	asked []float32
	wraps []bool
}

// widths is how wide each column is in a row this wide.
func (t *tableShape) widths(width float32) []float32 {
	room := fyne.Max(0, width-GapColumns*float32(len(t.asked)-1))
	var held, wrapping float32
	for i, w := range t.asked {
		if t.wraps[i] {
			wrapping += w
		} else {
			held += w
		}
	}
	scale := float32(1)
	if least := room / 3; held > room-least {
		scale = (room - least) / held
	}
	left := room - held*scale
	out := make([]float32, len(t.asked))
	for i, w := range t.asked {
		if t.wraps[i] {
			out[i] = left * w / wrapping
		} else {
			out[i] = w * scale
		}
	}
	return out
}

// tableRow lays one row out in the table's columns.
type tableRow struct{ shape *tableShape }

func (l tableRow) MinSize(objects []fyne.CanvasObject) fyne.Size {
	height := float32(0)
	for _, o := range objects {
		height = fyne.Max(height, o.MinSize().Height)
	}
	return fyne.NewSize(NumericWidth*3+GapColumns*float32(len(l.shape.asked)-1), height)
}

func (l tableRow) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	widths := l.shape.widths(size.Width)
	x := float32(0)
	for i, o := range objects {
		o.Resize(fyne.NewSize(widths[i], o.MinSize().Height))
		o.Move(fyne.NewPos(x, 0))
		x += widths[i] + GapColumns
	}
}
