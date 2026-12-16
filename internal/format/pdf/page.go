package pdf

// What a page says: its heading, its content - text, a table or a print
// test - and the footer label.

import (
	"fmt"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// pageContent is what page index says, in the places its sheet s gives: its
// frame and, between the two halves of it, what the page shows.
func pageContent(m memo, s sheet, index int) string {
	return pageHead(m, s, index) + pageBody(m, s, index) + pageFoot(m)
}

// pageFrame is the part of a compressed page that stays uncompressed: the
// heading, the words of the links and the form, the picture and the label.
//
// The label names the seed and the size, so compressed it would change the
// length of the file with the digits of the size it states - the loop
// PictureLabel was cut out of. Everything else here is short and the same
// for every seed.
func pageFrame(m memo, s sheet, index int) string {
	return pageHead(m, s, index) + pageFoot(m)
}

// pageHead is the heading of the page, the words a person clicks or fills
// in, and the picture.
func pageHead(m memo, s sheet, index int) string {
	return "BT\n/F1 18 Tf\n" +
		fmt.Sprintf("%d %d Td\n(%s) Tj\n", margin, s.heading, escapeString(fmt.Sprintf("Page %d of %d", index+1, m.opts.pages))) +
		"ET\n" + pageExtras(m, s)
}

// scanFrame is all a scanned page draws: its picture, and over it the words a
// person clicks or fills in and the picture a setting adds. The heading and
// the label are in the scan.
func scanFrame(m memo, s sheet, index int) string {
	return drawScan(m.opts.geometry(index)) + pageExtras(m, s)
}

// pageExtras is what the settings add to the top of a page: the words a
// person clicks or fills in, and the picture.
func pageExtras(m memo, s sheet) string {
	var b strings.Builder

	// The words a person clicks, in blue as a reader expects a link to be.
	if s.next > 0 || s.address > 0 {
		b.WriteString("BT\n/F1 11 Tf\n0 0 1 rg\n")
		if s.next > 0 {
			fmt.Fprintf(&b, "1 0 0 1 %d %d Tm\n(%s) Tj\n", margin, s.next, nextPageText)
		}
		if s.address > 0 {
			fmt.Fprintf(&b, "1 0 0 1 %d %d Tm\n(%s) Tj\n", margin, s.address, escapeString(exampleAddress))
		}
		b.WriteString("0 g\nET\n")
	}

	// The words in front of the fields, in the colour of the text.
	if s.form > 0 {
		b.WriteString("BT\n/F1 11 Tf\n")
		b.WriteString(formWords(m.opts, s))
		b.WriteString("ET\n")
	}

	if s.pictureHeight > 0 {
		b.WriteString(drawPicture(margin, s.picture, s.pictureHeight))
	}
	return b.String()
}

// pageBody is what an uncompressed page shows: text, a table or a print test,
// drawn from the seed of the page.
func pageBody(m memo, s sheet, index int) string {
	paper := m.opts.geometry(index)
	switch m.opts.content {
	case contentTable:
		return tableContent(core.NewRand(core.FileSeed(m.seed, index)), s, paper.width)
	case contentPrintTest:
		return printTest(s, paper.width, paper.height)
	}
	return bodyText(m, s, index)
}

// pageFoot is the label, in the footer, where it does not sit on top of the
// content a person is looking at.
func pageFoot(m memo) string {
	if m.label == "" {
		return ""
	}
	return "BT\n/F1 8 Tf\n" + fmt.Sprintf("%d %d Td\n(%s) Tj\n", margin, labelBaseline, escapeString(m.label)) + "ET\n"
}

// labelBaseline is how high above the bottom of a page the label stands.
const labelBaseline = 48

// bodyText is the lines of text of page index, from the first line its
// sheet s gives down to bottom.
func bodyText(m memo, s sheet, index int) string {
	var b strings.Builder
	b.WriteString("BT\n/F1 11 Tf\n")
	rng := core.NewRand(core.FileSeed(m.seed, index))
	y := s.body
	for line := 0; line < bodyLines && y > bottom; line++ {
		fmt.Fprintf(&b, "1 0 0 1 %d %d Tm\n(%s) Tj\n", margin, y, escapeString(bodyLine(rng)))
		y -= lineHeight
	}
	b.WriteString("ET\n")
	return b.String()
}

// lineWidth is how many characters every line of body text comes to.
//
// Fixed, and that is the whole of the point. The words are still drawn from the
// seed, so two seeds give different text - only the length is settled, the same
// way every record based format here settles the length of its closing record.
//
// Why it has to be fixed was measured rather than argued. A line used to be
// eight to thirteen words of four to nine characters, so the smallest document
// one seed could produce was not the smallest another could:
//
//	the floor across 200 seeds   3090 B to 3499 B
//	--size 3300                  accepted for 6 seeds out of 10
//
// An error that appears and disappears when the seed changes is the one thing a
// tool built on "the same seed gives the same run" cannot have, and the engine
// says exactly that about a size drawn from a range. Nobody had applied it to
// the minimum itself.
//
// The first repair kept the ragged lines and took the theoretical worst case as
// the floor. That was honest and consistent, and it cost about 1400 B of range
// that no request could reach any more. This is the answer that costs the user
// nothing, and it pays for it by shifting every byte this format produces -
// a breaking change, taken deliberately while nothing depends on those bytes.
//
// Eighty four characters is close to what the old lines averaged, so a page
// still looks like a page. Justified rather than ragged, which if anything
// reads more like a real document than the random lengths did.
const lineWidth = 84

// bodyLine is one line of body text: drawn from the seed, always lineWidth
// characters long, and never ending in the middle of a word.
//
// core.AppendFiller does almost this and is not used, which is worth saying
// because sharing a primitive is usually the right answer here. That one cuts
// at the byte and makes the difference up with spaces, which is exactly right
// where it is used - inside a field of a CSV row or a JSON value, where a
// clipped word is padding nobody reads. This text is the visible content of a
// page. A document whose every line ends in "refere" reads as broken rather
// than as filler, and the fidelity bar for this format is that it looks like a
// document in Adobe.
//
// So: whole words while the next one still fits, then spaces. The line is the
// same length either way, which is the property the floor depends on.
func bodyLine(rng interface{ IntN(int) int }) string {
	var b strings.Builder
	b.Grow(lineWidth)

	// Started at a word the seed chose and walked in order, so two seeds read
	// differently without needing a draw per word.
	line, _ := wordsFrom(rng.IntN(len(words)), 1)
	return line
}

// wordsFrom is one line of body text from word at onwards, every stride-th
// word, and the word the next line starts at. Whole words while the next one
// still fits, then spaces to lineWidth.
func wordsFrom(at, stride int) (string, int) {
	line, next := wordsWithin(at, stride, lineWidth)
	// Justified to the fixed width. Every vocabulary here is ASCII, so a byte
	// and a character are the same thing and the count is the width.
	return line + strings.Repeat(" ", lineWidth-len(line)), next
}

// wordsWithin is the whole words from word at onwards, every stride-th, that
// fit in width characters with a space between them, and the word the next
// line starts at.
func wordsWithin(at, stride, width int) (string, int) {
	var b strings.Builder
	b.Grow(width)
	for {
		w := words[at%len(words)]
		need := len(w)
		if b.Len() > 0 {
			need++ // the space in front of it
		}
		if b.Len()+need > width {
			break
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(w)
		at += stride
	}
	return b.String(), at % len(words)
}

var words = []string{
	"account", "amount", "balance", "branch", "client", "column", "contract",
	"customer", "delivery", "document", "invoice", "item", "ledger", "note",
	"order", "payment", "period", "product", "quantity", "receipt", "record",
	"reference", "region", "report", "sample", "service", "shipment",
	"statement", "summary", "supplier", "total", "transfer", "unit", "value",
}
