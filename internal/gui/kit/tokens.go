package kit

import (
	"math"
	"slices"

	ui "github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Every size, gap and corner of the window has its name here. A screen has none
// of its own.

// Gap is the room between two parts.
type Gap float64

const (
	GapXS Gap = 4
	GapS  Gap = 8
	GapM  Gap = 12
	GapL  Gap = 16
	GapXL Gap = 24
)

// The room between a part and the edge of what it stands in.
const (
	edgeS       = 8
	edgeL       = 16
	edgeCard    = 20
	edgeXL      = 24
	edgeNoticeY = 14
	edgeTable   = 6
	edgeNothing = 60
)

const (
	textRail    = 11.5
	textCaption = 12
	textBody    = 13.5
	textStrong  = 15
	textHead    = 18
	textName    = 20
	textTitle   = 26

	// lineHeight is how tall a line of letters is, for one of them, and paintedLine the
	// same for a line in something that is painted.
	lineHeight  = 1.5
	paintedLine = 1.4

	weightText   = 400
	weightLabel  = 500
	weightStrong = 600
	weightHead   = 650
	weightSheet  = 700
)

const (
	sizeIconSmall = 16
	sizeIcon      = 18
	sizeIconRail  = 22
	sizeHead      = 48
	sizeIconLarge = 24
	sizeSpot      = 64
	sizeSpotIcon  = 28
	sizeSearch    = 38

	// lane is the width a list keeps for its scroll bar. What stands over a list
	// ends where its rows end, so the whole screen has one right edge.
	lane       = 10
	laneOfForm = 18

	// sizeHelp is the question mark beside a name, sizeSmall a button in a line of
	// text, and sizeStar the square around the star of a tile that can be pressed,
	// all at 100%.
	sizeHelp  = 22
	sizeSmall = 26
	sizeStar  = 40

	// widthTip is as wide as an explanation may be: about sixty letters in a line. It
	// opens tipAway from what it explains.
	widthTip     = 340
	tipAway      = 2
	widthNothing = 460
	// gapOfColumns is the room between two columns of a table, and gapHelp the one
	// between a name and its question mark, which belong together.
	gapOfColumns = 24
	gapHelp      = 2

	// A tile of the gallery: its picture and its words from the left edge, and its two
	// lines of words from the top.
	tileSheet = 14
	tileWords = 64
	tileTitle = 16
	tileNote  = 38

	// A look to choose: the room around its picture, and the line with its name under it.
	edgeLook = 10
	lookName = 36

	// knobRoom is what is left around the knob of a switch, and faded how much is seen of
	// one that is off for good.
	knobRoom = 4
	faded    = 0.45

	// cornerSmall is the corner of a key and of a sheet of paper, and cornerBand of the
	// band across that sheet.
	cornerSmall = 5
	cornerBand  = 3

	// Below widthThree there is no room for a third column. From widthLarge the
	// cards of a form stand beside each other.
	widthThree = 1216
	widthLarge = 1560
)

// Under the parts of a set stand this many marks, for what holds for all of them. A list of
// parts is not shorter than leastParts: where that is too much, the whole column is rolled.
const (
	marksOfSet = 2
	leastParts = 3
)

// ColumnWidth is how wide a column of a table is: a part of the table, between two sizes.
type ColumnWidth struct{ Part, Least, Most float64 }

// The widths a column of a table can have.
var (
	WidthName  = ColumnWidth{0.34, 210, 420}
	WidthTerms = ColumnWidth{0.16, 110, 200}
	WidthBytes = ColumnWidth{Least: 84, Most: 84}
	WidthMark  = ColumnWidth{Least: 150, Most: 150}
	WidthShort = ColumnWidth{0.12, 84, 150}
)

// The line of a group that opens: how far its light stays from the lines around it,
// where the middle of its arrow is, how far the arrow reaches to a side and how thick
// it is, and where its words begin.
const (
	foldInset   = 4
	foldArrowAt = 13
	foldArrow   = 5.0
	lineArrow   = 1.7
	foldText    = 30
	// turnArrow is the same for the two arrows at the top of the rail.
	turnArrow = 4.5
)

// The number before a step, how far the words beside it stand under its top, and the room
// around the letters of a key.
const (
	stepMark = 24
	stepText = 3
	bullet   = 6.0
	bulletAt = 7
	keyEdgeY = 2
	keyEdgeX = 7
)

// paper is how large the picture of a file is. It does not grow with the text, so the
// ending written on it always fits.
type paper struct{ wide, high float64 }

var (
	sheetTile = paper{37, 46}
	sheetPart = paper{29, 36}
	sheetFile = paper{22, 28}
	sheetCard = paper{36, 45}
	sheetHead = paper{43, 54}
)

const (
	// bandOut is how far the band with the ending stands out of the paper on each side.
	bandOut = 4
	// leastSheet is the narrowest paper on which an ending can be read.
	leastSheet = 26
)

// at is that picture in a row that begins at y, level with text that stands down below
// the edge of it.
func (p paper) at(x, y, down float64) ui.Rect {
	return ui.Rect{X: x, Y: y + mid(down, p.high), W: p.wide, H: p.high}
}

// The window. Below LeastWidth there is no room for a form with its set beside it.
const (
	LeastWidth  = 1080
	LeastHeight = 640
	FirstWidth  = 1360
	FirstHeight = 860
)

// WholeSizes are the sizes of everything in the window, in percent. The steps are few, so
// each of them can be looked at.
var WholeSizes = []int{80, 90, 100, 110, 125, 150, 175, 200}

// TextSizes are the sizes of the letters and of the rows that hold them, in percent, as
// WholeSizes are those of everything.
var TextSizes = []int{100, 110, 125, 150}

// Monitor is the room there is for a window on one monitor, in points of the system. An
// empty one was not measured yet, and everything fits there.
type Monitor struct{ Width, Height int }

// fits says whether the smallest window of a size is not larger than the screen. A larger
// one has buttons past the edge, with no way back.
func (m Monitor) fits(whole int) bool {
	return m == Monitor{} || LeastWidth*whole <= m.Width*100 && LeastHeight*whole <= m.Height*100
}

// Offers are the sizes there are to choose from on this screen, and one at least.
func (m Monitor) Offers() []int {
	n := 1
	for n < len(WholeSizes) && m.fits(WholeSizes[n]) {
		n++
	}
	return WholeSizes[:n]
}

// Wears is the size the window has on this screen: the chosen one, or the largest that
// fits. The choice itself stays, and is worn again on a larger screen.
func (m Monitor) Wears(chosen int) int {
	offers := m.Offers()
	return min(chosen, offers[len(offers)-1])
}

// Next is the size so many steps from the one that is worn, and the same one where there
// is no further step.
func (m Monitor) Next(chosen, by int) int {
	offers := m.Offers()
	at := slices.Index(offers, m.Wears(chosen)) + by
	return offers[max(0, min(at, len(offers)-1))]
}

// sizes are the tokens that grow with the text, so no word is ever cut because a
// person reads larger letters.
type sizes struct {
	widths
	heights
}

// page is the widest a line of text is that is read and not only glanced at.
type widths struct{ nav, navSmall, set, side, label, field, number, pick, tileWide, page float64 }

type heights struct{ control, place, placeSmall, turn, part, bar, row, fold, mark, tile, file, tab, look, area float64 }

// sizesFor are those tokens for a size of the text, where 1 is 100%.
func sizesFor(text float64) sizes {
	n := func(at100 float64) float64 { return math.Round(at100 * text) }
	return sizes{
		widths{nav: n(88), navSmall: 56, set: n(236), side: n(290), label: n(172), field: n(440), number: n(112), pick: n(280), tileWide: n(268), page: n(780)},
		heights{control: n(36), place: n(58), placeSmall: 44, turn: 34, part: n(60), bar: n(80), row: n(40), fold: n(44), mark: n(52), tile: n(74), file: n(36), tab: n(34), look: n(116), area: n(92)},
	}
}

// The look of the program: one theme and one size of the text, as there is one
// person in front of it. They belong to the thread of the window, and Wear is
// the only one that changes them.
var (
	textScale = 1.0
	size      = sizesFor(1)
	th        = themes[0]
)

// Wear changes the look. The window has to be built again after it.
func Wear(t *Theme, text float64) {
	th, textScale, size = t, text, sizesFor(text)
	clear(fitted)
	clear(pictures)
}

// Worn is the theme the program wears now.
func Worn() *Theme { return th }

// down is how far under the top edge of a row a line of text stands. mid is the
// same for a picture that does not grow with the text and stays level with it.
func down(at float64) float64      { return at * textScale }
func mid(at, high float64) float64 { return (at+high/2)*textScale - high/2 }

// Room is how much of the window there is to use. The layout changes at these
// steps and nowhere else.
type Room int

const (
	// Tight is less than the smallest window at 100%: a small window with large
	// text in it.
	Tight Room = iota
	Small
	Usual
	Large
)

// RoomFor is the room in a window of a width. What counts is how much fits, so
// larger text is the same as a narrower window and needs no layout of its own.
func RoomFor(width float64) Room {
	switch fits := width / textScale; {
	case fits < LeastWidth:
		return Tight
	case fits < widthThree:
		return Small
	case fits < widthLarge:
		return Usual
	}
	return Large
}

// corner is a corner of a small thing, never rounder than the cards of the theme.
func corner(r float64) float64 { return math.Min(r, th.corner) }
