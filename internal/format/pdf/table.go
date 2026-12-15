package pdf

// The table a page shows in place of its text: items with a quantity, a unit
// price and the amount they come to, and the total of the page under them.

import (
	"fmt"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

const (
	contentText      = "text"
	contentTable     = "table"
	contentPrintTest = "print-test"

	// tableRow is the height of one row of the table, and tableItems the most
	// rows of items a page has, however tall its paper.
	tableRow   = 18
	tableItems = 20
	// tableFont is the size of the table's words, and cellPad the room
	// between the edge of a cell and its words.
	tableFont = 10
	cellPad   = 4
	// tableTop is how far above the first baseline of body text the table
	// starts - the top of its letters.
	tableTop = 10

	// The most an item can be: 99 of them at 999.99, and the longest total a
	// page of them comes to. Drawn below these, so that every row is as long
	// in bytes as the longest and the size of a page never follows the seed
	// (see lineWidth).
	maxQuantity = 99
	maxCents    = 99999
)

// Helvetica's widths in thousandths of the font size, from Adobe's metrics for
// it - one of the fourteen fonts every reader has. Only what the table puts
// against the right edge of a cell: a digit, the decimal point and three
// headings. Every digit is as wide as every other, which is what lets a column
// of numbers line up without a width for every character (O257).
const (
	digitWidth = 556
	pointWidth = 278
)

var headingWidths = map[string]int{"Qty": 1556, "Unit price": 4223, "Amount": 3446}

// columns is where the four columns of a table end on a page width wide: the
// left edge, then the right edge of the items, the quantities, the unit prices
// and the amounts. Shares of the room between the margins, so the narrowest
// paper still holds the widest number.
func columns(width int) [5]int {
	room := width - 2*margin
	left := margin
	return [5]int{left, left + room*40/100, left + room*54/100, left + room*76/100, left + room}
}

// item is one row of the table.
type item struct {
	name          string
	quantity      int
	cents, amount int64
}

// tableContent is the table of page index, in the room its sheet s leaves
// from the first line of body text down to bottom, on paper width wide. A
// page with no room for one item has no table, the way a page with no room
// for a line has no text.
func tableContent(m memo, s sheet, index, width int) string {
	top := s.body + tableTop
	items := min(tableItems, (top-bottom)/tableRow-2)
	if items < 1 {
		return ""
	}
	rng := core.NewRand(core.FileSeed(m.seed, index))
	rows := make([]item, items)
	var total int64
	for i := range rows {
		r := item{name: words[rng.IntN(len(words))], quantity: 1 + rng.IntN(maxQuantity), cents: int64(1 + rng.IntN(maxCents))}
		r.amount = int64(r.quantity) * r.cents
		total += r.amount
		rows[i] = r
	}
	col := columns(width)
	var b strings.Builder
	tableGrid(&b, col, top, items+2)
	b.WriteString("BT\n/F1 10 Tf\n")
	base := func(row int) int { return top - (row+1)*tableRow + 5 }
	b.WriteString(cell(col[0], 0, base(0), "Item"))
	for _, h := range []struct {
		edge int
		text string
	}{{col[2], "Qty"}, {col[3], "Unit price"}, {col[4], "Amount"}} {
		b.WriteString(cell(h.edge, headingWidths[h.text], base(0), h.text))
	}
	longest := longestRow(col, base(1))
	for i, r := range rows {
		line := tableLine(col, base(i+1), r.name, fmt.Sprint(r.quantity), money(r.cents), money(r.amount))
		b.WriteString(line + strings.Repeat(" ", len(longest)-len(line)))
	}
	sum := money(total)
	most := money(int64(items) * maxQuantity * maxCents)
	b.WriteString(cell(col[0], 0, base(items+1), "Total"))
	line := cell(col[4], numberWidth(sum), base(items+1), sum)
	b.WriteString(line + strings.Repeat(" ", len(cell(col[4], numberWidth(most), base(items+1), most))-len(line)))
	b.WriteString("ET\n")
	return b.String()
}

// tableGrid is the lines of a table of rows rows from top down, and the grey
// band behind its headings.
func tableGrid(b *strings.Builder, col [5]int, top, rows int) {
	left, right, foot := col[0], col[4], top-rows*tableRow
	fmt.Fprintf(b, "q\n0.9 g\n%d %d %d %d re\nf\n0.5 G\n0.5 w\n", left, top-tableRow, right-left, tableRow)
	for r := 0; r <= rows; r++ {
		y := top - r*tableRow
		fmt.Fprintf(b, "%d %d m\n%d %d l\n", left, y, right, y)
	}
	for _, x := range col {
		fmt.Fprintf(b, "%d %d m\n%d %d l\n", x, top, x, foot)
	}
	b.WriteString("S\nQ\n")
}

// tableLine is one row of items: the name at the left of its cell, the three
// numbers against the right of theirs.
func tableLine(col [5]int, y int, name, quantity, price, amount string) string {
	return cell(col[0], 0, y, name) +
		cell(col[2], numberWidth(quantity), y, quantity) +
		cell(col[3], numberWidth(price), y, price) +
		cell(col[4], numberWidth(amount), y, amount)
}

// longestRow is the longest a row of items can be in bytes, every value at
// its widest - the length every row is made up to.
func longestRow(col [5]int, y int) string {
	name := ""
	for _, w := range words {
		if len(w) > len(name) {
			name = w
		}
	}
	return tableLine(col, y, name, fmt.Sprint(maxQuantity), money(maxCents), money(maxQuantity*maxCents))
}

// cell is the words s on baseline y: from the left edge plus the padding when
// width is 0, otherwise ending the padding short of the right edge edge, width
// being their width in thousandths of the font size. The place is written
// with two decimals in a field of a fixed width, so it is as long in bytes
// wherever the words end.
func cell(edge, width, y int, s string) string {
	x := float64(edge + cellPad)
	if width > 0 {
		x = float64(edge-cellPad) - float64(width*tableFont)/1000
	}
	return fmt.Sprintf("1 0 0 1 %7.2f %d Tm\n(%s) Tj\n", x, y, escapeString(s))
}

// numberWidth is how wide a number written by money or as a whole number is,
// in thousandths of the font size.
func numberWidth(s string) int {
	w := 0
	for _, c := range s {
		if c == '.' {
			w += pointWidth
			continue
		}
		w += digitWidth
	}
	return w
}

// money is an amount of cents as a number with two decimals and a point,
// whatever the culture of the machine (rule 24).
func money(cents int64) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}
