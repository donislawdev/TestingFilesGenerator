package pdf

// The print test a page shows in place of its text: patches of the inks a
// printer has, a ramp of greys, lines of known widths and text of known sizes,
// with marks at the corners of the page to line a print up against.

import (
	"fmt"
	"strings"
)

const (
	// swatch is the side of a patch of colour, and swatchGap the room
	// between two.
	swatch    = 24
	swatchGap = 8
	// rampSteps is how many greys the ramp has, from no ink to all of it.
	rampSteps = 11
	// blockGap is the room between two parts of the test.
	blockGap = 12
	// labelFont is the size of the words naming each part.
	labelFont = 8
	// markInset is how far from the corners of the page the centre of each
	// mark stands - inside the margin, clear of the heading and the label.
	markInset  = 36
	markRadius = 8
)

// inks is every patch, with the letter under it and how it is painted: the
// four inks of a printer, then the three lights of a screen.
var inks = []struct{ name, paint string }{
	{"C", "1 0 0 0 k"}, {"M", "0 1 0 0 k"}, {"Y", "0 0 1 0 k"}, {"K", "0 0 0 1 k"},
	{"R", "1 0 0 rg"}, {"G", "0 1 0 rg"}, {"B", "0 0 1 rg"},
}

// lineWidths is the width of every line the test draws, in points, as it is
// written and named.
var lineWidths = []string{"2", "1", "0.5", "0.25", "0.1"}

// textSizes is every size the test writes its sample in.
var textSizes = []int{6, 8, 10, 12}

// testBlock is one part of the test: how tall it is, and how to draw it with
// its top at y on a page width wide.
type testBlock struct {
	height int
	draw   func(b *strings.Builder, y, width int)
}

var testBlocks = []testBlock{
	{swatch + 4 + labelFont, drawInks},
	{16 + 4 + labelFont, drawRamp},
	{len(lineWidths) * 10, drawLines},
	{6 + 8 + 10 + 12 + 3*4, drawSizes},
}

// printTest is the test on a page whose sheet is s, on paper width by height:
// every part in turn while it fits above bottom, so a page with less room has
// fewer of them, down to none - and the marks at the corners, which every
// page has.
func printTest(s sheet, width, height int) string {
	var b strings.Builder
	y := s.body + tableTop
	for _, part := range testBlocks {
		if y-part.height < bottom {
			break
		}
		part.draw(&b, y, width)
		y -= part.height + blockGap
	}
	for _, c := range [][2]int{{markInset, markInset}, {width - markInset, markInset}, {markInset, height - markInset}, {width - markInset, height - markInset}} {
		fmt.Fprintf(&b, "q\n0 G\n0.5 w\n%d %d m\n%d %d l\n%d %d m\n%d %d l\nS\n",
			c[0]-markRadius-4, c[1], c[0]+markRadius+4, c[1], c[0], c[1]-markRadius-4, c[0], c[1]+markRadius+4)
		b.WriteString(circle(float64(c[0]), float64(c[1]), markRadius, "", "S\n"))
		b.WriteString("Q\n")
	}
	return b.String()
}

// drawInks is a row of patches, each with its letter under it.
func drawInks(b *strings.Builder, top, _ int) {
	for i, ink := range inks {
		x := margin + i*(swatch+swatchGap)
		fmt.Fprintf(b, "q\n%s\n%d %d %d %d re\nf\nQ\n", ink.paint, x, top-swatch, swatch, swatch)
		label(b, x, top-swatch-4-labelFont, ink.name)
	}
}

// drawRamp is the greys from no ink to all of it across the room between the
// margins, each named by its share of ink.
func drawRamp(b *strings.Builder, top, width int) {
	step := (width - 2*margin) / rampSteps
	for i := 0; i < rampSteps; i++ {
		x := margin + i*step
		fmt.Fprintf(b, "q\n%.1f g\n%d %d %d 16 re\nf\nQ\n", 1-float64(i)/(rampSteps-1), x, top-16, step)
		label(b, x, top-16-4-labelFont, fmt.Sprint(i*10))
	}
	// A border round the whole ramp, or its first step - no ink at all -
	// would be the page itself and the ramp would seem to start at 10.
	fmt.Fprintf(b, "q\n0.5 G\n0.5 w\n%d %d %d 16 re\nS\nQ\n", margin, top-16, step*rampSteps)
}

// drawLines is a line of each width across the room after its name.
func drawLines(b *strings.Builder, top, width int) {
	for i, w := range lineWidths {
		y := top - i*10 - 6
		label(b, margin, y-3, w+" pt")
		fmt.Fprintf(b, "q\n0 G\n%s w\n%d %d m\n%d %d l\nS\nQ\n", w, margin+40, y, width-margin, y)
	}
}

// drawSizes is the sample in every size, smallest first.
func drawSizes(b *strings.Builder, top, _ int) {
	y := top
	for _, size := range textSizes {
		y -= size
		fmt.Fprintf(b, "BT\n/F1 %d Tf\n%d %d Td\n(%d pt ABCDEFGH abcdefgh 0123456789) Tj\nET\n", size, margin, y, size)
		y -= 4
	}
}

// label is the words s in the size of a label, their baseline at y.
func label(b *strings.Builder, x, y int, s string) {
	fmt.Fprintf(b, "BT\n/F1 %d Tf\n%d %d Td\n(%s) Tj\nET\n", labelFont, x, y, escapeString(s))
}
