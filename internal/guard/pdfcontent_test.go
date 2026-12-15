package guard

// What the first page of a PDF shows under its heading, as poppler reads and
// draws it: a table whose numbers add up and line up, or a print test whose
// inks, greys, lines and text sizes are what they are named.

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// checkPdfContent asks of the first page of the PDF at path what content says
// it shows, and asks a page of text for neither a table nor a print test.
// Each check is also run once on what must fail it.
func checkPdfContent(t *testing.T, path, content string, words []pageWord) {
	t.Helper()
	switch content {
	case "table":
		for _, p := range tableProblems(words) {
			t.Error(p)
		}
		if len(tableProblems(withWord(words, "Amount", 1, "1.00"))) == 0 {
			t.Error("canary: an amount that is not its quantity times its price was not seen")
		}
	case "print-test":
		colour, fine := renderPdf(t, path, 72, false), renderPdf(t, path, 288, true)
		for _, p := range printTestProblems(colour, fine, words) {
			t.Error(p)
		}
		blank := grayPage{width: colour.width, height: colour.height, channels: 1, pixels: []byte(strings.Repeat("\xff", colour.width*colour.height))}
		blankFine := grayPage{width: fine.width, height: fine.height, channels: 1, pixels: []byte(strings.Repeat("\xff", fine.width*fine.height))}
		if got := printTestProblems(blank, blankFine, words); len(got) < 4 {
			t.Errorf("canary: a blank page under the words of a print test showed only %d problems: %q", len(got), got)
		}
		// Wrong by the same factor everywhere keeps every ratio: lines twice
		// as thick, and samples half as wide as their size.
		if ink, _ := lineInk(fine, wordRows(words)); len(inkProblems(scaled(ink, 2))) == 0 {
			t.Error("canary: every line drawn twice as thick was not seen")
		}
		if len(sizeProblems(wordRows(halvedSamples(words)))) == 0 {
			t.Error("canary: every sample of text half as wide as its size was not seen")
		}
	default:
		if _, ok := tableRows(words); ok {
			t.Error("a page asked for text shows the headings of a table")
		}
		if slices.ContainsFunc(words, func(w pageWord) bool { return w.text == "ABCDEFGH" }) {
			t.Error("a page asked for text shows the sample of a print test")
		}
	}
}

// wordRows is the words of a page in rows from the top, each row left to
// right. Words share a row when their tops are within a point of each other.
func wordRows(words []pageWord) [][]pageWord {
	sorted := slices.Clone(words)
	slices.SortStableFunc(sorted, func(a, b pageWord) int {
		if math.Abs(a.area.y1-b.area.y1) > 1 {
			return -cmpFloat(a.area.y1, b.area.y1)
		}
		return cmpFloat(a.area.x0, b.area.x0)
	})
	var rows [][]pageWord
	for _, w := range sorted {
		if n := len(rows); n > 0 && math.Abs(rows[n-1][0].area.y1-w.area.y1) <= 1 {
			rows[n-1] = append(rows[n-1], w)
			continue
		}
		rows = append(rows, []pageWord{w})
	}
	return rows
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func rowText(row []pageWord) string {
	parts := make([]string, len(row))
	for i, w := range row {
		parts[i] = w.text
	}
	return strings.Join(parts, " ")
}

// tableRows is the rows of the table on a page: its headings first and its
// total last, and false when the page has no headings of a table.
func tableRows(words []pageWord) ([][]pageWord, bool) {
	rows := wordRows(words)
	for i, r := range rows {
		if rowText(r) != "Item Qty Unit price Amount" {
			continue
		}
		for j := i + 1; j < len(rows); j++ {
			if rows[j][0].text == "Total" {
				return rows[i : j+1], true
			}
		}
		return rows[i:], true
	}
	return nil, false
}

// tableProblems is what is wrong with the table on a page: a row whose amount
// is not its quantity times its price, a total that is not the sum of the
// amounts, or a number that does not end where the heading of its column
// ends.
func tableProblems(words []pageWord) []string {
	rows, ok := tableRows(words)
	if !ok {
		return []string{"the page shows no headings of a table"}
	}
	heading, items, last := rows[0], rows[1:len(rows)-1], rows[len(rows)-1]
	if last[0].text != "Total" || len(last) != 2 {
		return []string{fmt.Sprintf("the table ends in %q rather than in its total", rowText(last))}
	}
	if len(items) == 0 {
		return []string{"the table has no rows of items"}
	}
	// The right edges the numbers must end at: Qty, price and Amount.
	edges := []float64{heading[1].area.x1, heading[3].area.x1, heading[4].area.x1}
	var problems []string
	var sum int64
	for _, r := range items {
		if len(r) != 4 {
			problems = append(problems, fmt.Sprintf("the row %q is not a name and three numbers", rowText(r)))
			continue
		}
		quantity, err1 := strconv.ParseInt(r[1].text, 10, 64)
		price, err2 := cents(r[2].text)
		amount, err3 := cents(r[3].text)
		if err1 != nil || err2 != nil || err3 != nil || quantity*price != amount {
			problems = append(problems, fmt.Sprintf("the row %q does not add up", rowText(r)))
		}
		sum += amount
		for k, edge := range edges {
			if math.Abs(r[k+1].area.x1-edge) > 0.05 {
				problems = append(problems, fmt.Sprintf("%s ends at %.2f, and the heading of its column at %.2f", r[k+1].text, r[k+1].area.x1, edge))
			}
		}
	}
	if total, err := cents(last[1].text); err != nil || total != sum {
		problems = append(problems, fmt.Sprintf("the total reads %s, and the amounts come to %d cents", last[1].text, sum))
	}
	if math.Abs(last[1].area.x1-edges[2]) > 0.05 {
		problems = append(problems, fmt.Sprintf("the total ends at %.2f, and the amounts at %.2f", last[1].area.x1, edges[2]))
	}
	return problems
}

// cents is a number with two decimals as a whole number of cents.
func cents(s string) (int64, error) {
	whole, frac, ok := strings.Cut(s, ".")
	if !ok || len(frac) != 2 {
		return 0, fmt.Errorf("%q has no two decimals", s)
	}
	return strconv.ParseInt(whole+frac, 10, 64)
}

// withWord is words with the n-th word below the one reading after replaced by
// text - a table changed the way a broken writer would change it.
func withWord(words []pageWord, after string, n int, text string) []pageWord {
	out := slices.Clone(words)
	rows := wordRows(out)
	for i, r := range rows {
		if i+n >= len(rows) || r[len(r)-1].text != after {
			continue
		}
		target := rows[i+n][len(rows[i+n])-1]
		for k := range out {
			if out[k] == target {
				out[k].text = text
			}
		}
	}
	return out
}

// inkWanted is what each patch of a print test must look like, as poppler
// turns its ink into light: which channels are bright and which are dark.
var inkWanted = map[string][3]int{
	"C": {-1, 1, 1}, "M": {1, -1, 1}, "Y": {1, 1, -1}, "K": {-1, -1, -1},
	"R": {1, -1, -1}, "G": {-1, 1, -1}, "B": {-1, -1, 1},
}

// printTestProblems is what is wrong with the print test on a page, found by
// the words naming each part: colour is the page drawn at 72 dots an inch and
// fine at 288 in grey.
//
// A patch stands 18 points above the top of its letter, the middle of a grey
// step 14 points above the top of its number, a line through the middle of
// its name - each told by where the reader put the words, not by this
// package's layout.
func printTestProblems(colour, fine grayPage, words []pageWord) []string {
	var problems []string
	top := func(w pageWord) int { return colour.height - int(w.area.y1) }
	rows := wordRows(words)

	inks := findRow(rows, "C M Y K R G B")
	if inks == nil {
		problems = append(problems, "the page shows no row of patches named C M Y K R G B")
	}
	for _, w := range inks {
		got := colour.colour(int(w.area.x0)+12, top(w)-18)
		for ch, want := range inkWanted[w.text] {
			if (want > 0 && got[ch] < 128) || (want < 0 && got[ch] > 100) {
				problems = append(problems, fmt.Sprintf("the patch %s reads as %v", w.text, got))
				break
			}
		}
	}

	ramp := findRow(rows, "0 10 20 30 40 50 60 70 80 90 100")
	if ramp == nil {
		problems = append(problems, "the page shows no ramp of greys named 0 to 100")
	}
	previous := 256
	for _, w := range ramp {
		grey := int(colour.colour(int(w.area.x0)+10, top(w)-14)[0])
		if grey >= previous {
			problems = append(problems, fmt.Sprintf("the grey of %s is %d, no darker than the step before at %d", w.text, grey, previous))
		}
		previous = grey
	}
	if len(ramp) > 0 && previous > 10 {
		problems = append(problems, fmt.Sprintf("the last step of the ramp is %d, not black", previous))
	}

	problems = append(problems, lineProblems(fine, rows)...)
	problems = append(problems, sizeProblems(rows)...)

	for _, c := range [][2]int{{36, 36}, {colour.width - 36, 36}, {36, colour.height - 36}, {colour.width - 36, colour.height - 36}} {
		if got := colour.colour(c[0], colour.height-c[1])[0]; got > 100 {
			problems = append(problems, fmt.Sprintf("the mark at %d, %d is %d, not drawn", c[0], c[1], got))
		}
	}
	return problems
}

// findRow is the row whose words read text, or nil.
func findRow(rows [][]pageWord, text string) []pageWord {
	for _, r := range rows {
		if rowText(r) == text {
			return r
		}
	}
	return nil
}

// The lines of a print test by name, thickest first, and how many pixels a
// point is in the page they are measured in, drawn at 288 dots an inch.
var (
	lineNames  = []string{"2 pt", "1 pt", "0.5 pt", "0.25 pt", "0.1 pt"}
	lineWidths = []float64{2, 1, 0.5, 0.25, 0.1}
)

const finePixelsAPoint = 288.0 / 72

// lineProblems is what is wrong with the lines of a print test, drawn at 288
// dots an inch - see inkProblems.
func lineProblems(fine grayPage, rows [][]pageWord) []string {
	ink, missing := lineInk(fine, rows)
	if missing != "" {
		return []string{missing}
	}
	return inkProblems(ink)
}

// lineInk is the ink across each named line, summed over a column of the
// page at 288 dots an inch: 255 for every pixel of black. Or what line the
// page does not name.
func lineInk(fine grayPage, rows [][]pageWord) ([]int, string) {
	ink := make([]int, 0, len(lineNames))
	for _, name := range lineNames {
		r := findRow(rows, name)
		if r == nil {
			return nil, fmt.Sprintf("the page shows no line named %s", name)
		}
		middle := int((float64(fine.height)/finePixelsAPoint - (r[0].area.y0+r[0].area.y1)/2) * finePixelsAPoint)
		total := 0
		for row := middle - 12; row <= middle+12; row++ {
			total += 255 - int(fine.colour(fine.width/2, row)[0])
		}
		ink = append(ink, total)
	}
	return ink, ""
}

// inkProblems is what is wrong with the ink of the lines: each carries less
// than the one above it, down to the thinnest a reader draws, the 2 point
// line twice the 1 point one, and every line down to 0.25 points as many
// pixels of black as it is points wide at 288 dots an inch - four a point,
// measured 2026-12-15 with poppler at exactly that. The 0.1 point line is
// drawn a pixel wide, the thinnest there is, so it is held only to the order.
func inkProblems(ink []int) []string {
	var problems []string
	for i := 1; i < len(ink); i++ {
		if ink[i] > ink[i-1] || (i < 4 && ink[i] == ink[i-1]) {
			problems = append(problems, fmt.Sprintf("the %s line carries %d of ink and the %s line %d", lineNames[i], ink[i], lineNames[i-1], ink[i-1]))
		}
	}
	if ink[1] == 0 || math.Abs(float64(ink[0])/float64(ink[1])-2) > 0.4 {
		problems = append(problems, fmt.Sprintf("the 2 pt line carries %d of ink and the 1 pt line %d, not twice as much", ink[0], ink[1]))
	}
	for i, width := range lineWidths[:4] {
		pixels := float64(ink[i]) / 255
		if want := width * finePixelsAPoint; math.Abs(pixels-want) > 0.75 {
			problems = append(problems, fmt.Sprintf("the %s line is %.2f pixels thick at 288 dots an inch, not %.2f", lineNames[i], pixels, want))
		}
	}
	return problems
}

// scaled is every number of ink times by.
func scaled(ink []int, by int) []int {
	out := make([]int, len(ink))
	for i, v := range ink {
		out[i] = v * by
	}
	return out
}

// sampleWidth is how wide ABCDEFGH is in Helvetica, the font of every page,
// for a size of one point: the widths of its letters in the font's metrics,
// 667 667 722 722 667 611 778 722 thousandths of the size. A reader measures
// a word of a standard font by these, so this is a number of the font and not
// of this package's layout.
const sampleWidth = 5.556

// sizeProblems is what is wrong with the samples of text: ABCDEFGH in each is
// as wide as Helvetica makes it at the size its line names.
func sizeProblems(rows [][]pageWord) []string {
	var problems []string
	var widths []float64
	for _, size := range []int{6, 8, 10, 12} {
		r := findRow(rows, fmt.Sprintf("%d pt ABCDEFGH abcdefgh 0123456789", size))
		if r == nil {
			return []string{fmt.Sprintf("the page shows no sample of text at %d pt", size)}
		}
		widths = append(widths, (r[2].area.x1-r[2].area.x0)/float64(size))
	}
	for i, w := range widths {
		if math.Abs(w-sampleWidth)/sampleWidth > 0.02 {
			problems = append(problems, fmt.Sprintf("the sample at %d pt is %.3f a point wide, and Helvetica makes it %.3f", []int{6, 8, 10, 12}[i], w, sampleWidth))
		}
	}
	return problems
}

// halvedSamples is words with every ABCDEFGH half as wide, the way a sample
// drawn at half the size it names would read.
func halvedSamples(words []pageWord) []pageWord {
	out := slices.Clone(words)
	for i, w := range out {
		if w.text == "ABCDEFGH" {
			out[i].area.x1 = w.area.x0 + (w.area.x1-w.area.x0)/2
		}
	}
	return out
}
