package pdf

// Scanned pages: a picture of a printed page, and no text a reader can select.
//
// What OCR is meant to read is drawn into the picture - the heading, the lines
// of text and the label - in basicfont at twice its size, which Tesseract read
// without one mistake in 256 words (docs/PDF-PR2-2026-12-15.md section 2.1),
// and the manifest says what it is (ocr_text). A page of A4 is 484 kB of
// pixels, so the plan holds none of them: the picture is drawn when the
// document is written, and only what its length needs is worked out before.

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/adler32"
	"io"
	"strings"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

const (
	// scanDPI is how many pixels a scanned page has to the inch.
	scanDPI = 200
	// scanScale is how many pixels of the page one pixel of the font takes.
	scanScale = 2
	// glyphAdvance, glyphAscent and glyphRows are a character at that size:
	// how far on the next one starts, how far its top stands above its
	// baseline, and how many rows it takes.
	glyphAdvance = 7 * scanScale
	glyphAscent  = 11 * scanScale
	glyphRows    = 13 * scanScale
	// scanPitch is how many rows one line of text stands below the last. 16
	// pt at 200 DPI is 44.4 rows, and a whole number makes every line the same
	// rows, so a line compresses to the same bytes wherever it is on a page.
	scanPitch = 44
	// scanMargin is the margin in pixels.
	scanMargin = margin * scanDPI / 72
	// scanName is what a page's content calls its picture.
	scanName = "Scan"
)

// scanPaper is the picture of one page: its size in pixels and the bytes of
// one row of them.
type scanPaper struct {
	width, height, row int
}

func scanPaperOf(p pageSize) scanPaper {
	w, h := (p.width*scanDPI+71)/72, (p.height*scanDPI+71)/72
	return scanPaper{width: w, height: h, row: (w + 7) / 8}
}

// charsAcross is how many characters a line of text holds on this picture.
func (p scanPaper) charsAcross() int {
	return (p.width - 2*scanMargin) / glyphAdvance
}

// within is text cut to the characters a line holds. The text of a scan is
// ASCII - words, digits, the names of a format and its damages - so a byte
// is a character. A label longer than a line is cut, and the plan says the
// file carries no readable label (labelWhole).
func (p scanPaper) within(text string) string {
	if n := p.charsAcross(); len(text) > n {
		return text[:n]
	}
	return text
}

// labelWhole says whether every scanned page holds label on its line, and
// how many characters the narrowest holds - true for a document not scanned.
func labelWhole(scans []*scanPage, label string) (bool, int) {
	whole, narrowest := true, 0
	for _, p := range scans {
		// A blank page shows no label, so its width says nothing about it.
		if p.blank {
			continue
		}
		n := p.paper.charsAcross()
		if narrowest == 0 || n < narrowest {
			narrowest = n
		}
		if len(label) > n {
			whole = false
		}
	}
	return whole, narrowest
}

// scannedLabel is whether the document m describes carries its label for
// the manifest, and the note when a scanned page cuts it. asked is whether a
// label was asked for at all.
//
// A scanned page draws its label in the picture, and a line holds so many
// characters, so a long label - two damages on A5 standing - is cut. The file
// then says it carries no readable label, as a picture does
// (imagelabel.Claim), and ocr_text holds what is drawn.
func scannedLabel(m memo, asked bool) (bool, []format.Note) {
	if !asked || m.scans == nil {
		return asked, nil
	}
	whole, holds := labelWhole(m.scans, m.label)
	if whole {
		return true, nil
	}
	return false, []format.Note{{
		Code: "label_omitted",
		Detail: core.Says("pdf.ScanLabelCut", "A line of a scanned page holds %d characters and the label has %d, so the picture shows only its start and this file carries no readable label. Its name and the manifest still identify it.",
			core.A("Holds", holds), core.A("Has", len(m.label))),
	}}
}

// rowOf is the row of pixels a baseline y points up from the bottom of a page
// height points tall falls on.
func rowOf(height, y int) int {
	return (height - y) * scanDPI / 72
}

// linesOf is how many lines of text a page with sheet s shows - the lines a
// page of text has (bodyText).
func linesOf(s sheet) int {
	n := 0
	for y := s.body; n < bodyLines && y > bottom; y -= lineHeight {
		n++
	}
	return n
}

// scanLines is the k lines of text of variant v, chars across: the words run
// on from one line to the next as they do on a compressed page of text
// (flowingText), from the variant's word with its stride.
func scanLines(v, chars, k int) []string {
	at, stride := v%len(words), strides[v/len(words)]
	out := make([]string, k)
	for i := range out {
		out[i], at = wordsWithin(at, stride, chars)
	}
	return out
}

// The bands a page is made of, top to bottom.
const (
	bandWhite = iota
	bandHeading
	bandLine
	bandLabel
)

type band struct {
	kind, rows int
}

// scanPage is the picture of one scanned page as the plan holds it: where its
// parts stand, which variant of the text it shows, and its heading
// compressed - the one band no other page shares.
type scanPage struct {
	paper      scanPaper
	level      int
	compressed bool
	// blank is the picture of an empty sheet: white rows and nothing else.
	blank                     bool
	heading                   string
	variant, lines            int
	headTop, bodyTop, labelAt int
	head                      packed
	set                       *lineSet
	length, longest           int64
}

// scanPages is the picture of every page of the document m describes, nil
// for a document that is not scanned.
func scanPages(m memo, labelled bool) ([]*scanPage, error) {
	o := m.opts
	if o.content != contentScan {
		return nil, nil
	}
	out := make([]*scanPage, o.pages)
	for i := range out {
		out[i] = scanPageOf(m, i, labelled)
		if err := out[i].measure(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// scanPageOf is the picture of page i, not measured yet: an empty sheet for a
// blank page, and what the page says for any other.
func scanPageOf(m memo, i int, labelled bool) *scanPage {
	o := m.opts
	paper := o.geometry(i)
	p := &scanPage{paper: scanPaperOf(paper), level: o.level, compressed: o.compressed(), labelAt: -1}
	if o.blankPage(i) {
		p.blank = true
		return p
	}
	s := sheetOf(m, i)
	p.heading = fmt.Sprintf("Page %d of %d", i+1, o.pages)
	p.variant = core.NewRand(core.FileSeed(m.seed, i)).IntN(variantCount)
	p.lines = linesOf(s)
	p.headTop = rowOf(paper.height, s.heading) - glyphAscent
	p.bodyTop = rowOf(paper.height, s.body) - glyphAscent
	if labelled {
		p.labelAt = rowOf(paper.height, labelBaseline) - glyphAscent
	}
	return p
}

// bands is the page top to bottom, every row in one band.
func (p *scanPage) bands() ([]band, error) {
	if p.blank {
		return []band{{bandWhite, p.paper.height}}, nil
	}
	var out []band
	at := 0
	add := func(kind, top, rows int) error {
		if top < at {
			return core.Defect(fmt.Errorf("pdf: a band of a scanned page starts at row %d, inside the band above it, which ends at %d", top, at))
		}
		if top > at {
			out = append(out, band{bandWhite, top - at})
		}
		out = append(out, band{kind, rows})
		at = top + rows
		return nil
	}
	if err := add(bandHeading, p.headTop, glyphRows); err != nil {
		return nil, err
	}
	for j := range p.lines {
		if err := add(bandLine, p.bodyTop+j*scanPitch, scanPitch); err != nil {
			return nil, err
		}
	}
	if p.labelAt >= 0 {
		if err := add(bandLabel, p.labelAt, glyphRows); err != nil {
			return nil, err
		}
	}
	if at > p.paper.height {
		return nil, core.Defect(fmt.Errorf("pdf: a scanned page of %d rows draws down to row %d", p.paper.height, at))
	}
	if at < p.paper.height {
		out = append(out, band{bandWhite, p.paper.height - at})
	}
	return out, nil
}

// measure works out the length of the picture, and the longest any seed could
// give it - the same for a picture nothing compresses.
func (p *scanPage) measure() error {
	bands, err := p.bands()
	if err != nil {
		return err
	}
	if !p.compressed {
		p.length = int64(p.paper.height) * int64(p.paper.row)
		p.longest = p.length
		return nil
	}
	if !p.blank {
		if p.set, err = lineSetOf(p.paper, p.level); err != nil {
			return err
		}
		raw, err := textBand(p.paper, glyphRows, p.heading)
		if err != nil {
			return err
		}
		if p.head, err = squeeze(raw, p.level); err != nil {
			return err
		}
	}
	// The zlib header, the closing block and the checksum.
	length := int64(2 + len(closingBlock) + 4)
	at := p.variant % len(words)
	for _, b := range bands {
		if b.kind == bandLabel {
			length += storedLength(b.rows * p.paper.row)
			continue
		}
		pk, next, err := p.packedBand(b, at, "")
		if err != nil {
			return err
		}
		length, at = length+int64(len(pk.data)), next
	}
	p.length, p.longest = length, length
	if !p.blank {
		p.longest += int64(p.set.longest[p.lines] - p.linesLength())
	}
	return nil
}

// line is the line of this page's stride that starts at word at.
func (p *scanPage) line(at int) scanLine {
	return p.set.lines[p.variant/len(words)*len(words)+at]
}

// linesLength is what this page's lines come to compressed.
func (p *scanPage) linesLength() int {
	total, at := 0, p.variant%len(words)
	for range p.lines {
		line := p.line(at)
		total += len(line.data)
		at = line.next
	}
	return total
}

// entries is the dictionary of the picture after its length.
func (p *scanPage) entries() string {
	filter := ""
	if p.compressed {
		filter = "/Filter/FlateDecode"
	}
	return fmt.Sprintf("/Type/XObject/Subtype/Image/Width %d/Height %d/ColorSpace/DeviceGray/BitsPerComponent 1%s",
		p.paper.width, p.paper.height, filter)
}

// ocrText is what the picture says, a line of text to a line: the heading,
// the lines of text and the label.
func (p *scanPage) ocrText(label string) string {
	if p.blank {
		return ""
	}
	lines := append([]string{p.heading}, scanLines(p.variant, p.paper.charsAcross(), p.lines)...)
	if p.labelAt >= 0 {
		lines = append(lines, p.paper.within(label))
	}
	return strings.Join(lines, "\n")
}

// scanSource is the picture of a page as a stream the document writes, with
// the label it shows - and, for working out the smallest size, the length of
// the longest picture any seed could give the page.
type scanSource struct {
	page    *scanPage
	label   string
	longest bool
}

func (s scanSource) length() int64 {
	if s.longest {
		return s.page.longest
	}
	return s.page.length
}

func (s scanSource) writeTo(ctx context.Context, w io.Writer) error {
	if s.longest {
		return core.Defect(errors.New("pdf: the longest picture of a page is a length, not a picture to write"))
	}
	c := format.Counter{W: w}
	if err := s.page.write(ctx, &c, s.label); err != nil {
		return err
	}
	if c.N != s.page.length {
		return core.Defect(fmt.Errorf("pdf: the picture of a scanned page came out as %d B where its plan gives %d B", c.N, s.page.length))
	}
	return nil
}

// write draws the picture into w, band by band.
func (p *scanPage) write(ctx context.Context, w io.Writer, label string) error {
	bands, err := p.bands()
	if err != nil {
		return err
	}
	if !p.compressed {
		return p.writeRaw(ctx, w, bands, label)
	}
	if _, err := w.Write(zlibHeader(p.level)); err != nil {
		return err
	}
	sum, at := adler32.Checksum(nil), p.variant%len(words)
	for _, b := range bands {
		if err := ctx.Err(); err != nil {
			return err
		}
		var pk packed
		if pk, at, err = p.packedBand(b, at, label); err != nil {
			return err
		}
		if _, err := w.Write(pk.data); err != nil {
			return err
		}
		sum = adler32Combine(sum, pk.sum, int64(b.rows*p.paper.row))
	}
	_, err = w.Write(binary.BigEndian.AppendUint32(bytes.Clone(closingBlock), sum))
	return err
}

// packedBand is band b compressed, and the word the line after it starts at:
// white rows and the heading as they were compressed before, the line that
// starts at word at, and the label as a stored block, so its length is the
// same whatever it says.
func (p *scanPage) packedBand(b band, at int, label string) (packed, int, error) {
	switch b.kind {
	case bandWhite:
		w, err := whiteOf(b.rows, p.paper.row, p.level)
		return w, at, err
	case bandHeading:
		return p.head, at, nil
	case bandLine:
		line := p.line(at)
		return line.packed, line.next, nil
	}
	raw, err := textBand(p.paper, b.rows, label)
	return packed{data: stored(raw), sum: adler32.Checksum(raw)}, at, err
}

// writeRaw draws the picture of a page nothing compresses: its rows as they
// are.
func (p *scanPage) writeRaw(ctx context.Context, w io.Writer, bands []band, label string) error {
	lines := scanLines(p.variant, p.paper.charsAcross(), p.lines)
	for _, b := range bands {
		if err := ctx.Err(); err != nil {
			return err
		}
		var text string
		text, lines = bandText(b, p.heading, label, lines)
		if err := p.writeRawBand(w, b, text); err != nil {
			return err
		}
	}
	return nil
}

// bandText is the text band b shows, and the lines after it.
func bandText(b band, heading, label string, lines []string) (string, []string) {
	switch b.kind {
	case bandHeading:
		return heading, lines
	case bandLine:
		return lines[0], lines[1:]
	case bandLabel:
		return label, lines
	}
	return "", lines
}

// writeRawBand writes the rows of band b, which shows text: white rows
// without drawing anything.
func (p *scanPage) writeRawBand(w io.Writer, b band, text string) error {
	if b.kind == bandWhite {
		return writeWhite(w, b.rows*p.paper.row)
	}
	raw, err := textBand(p.paper, b.rows, text)
	if err != nil {
		return err
	}
	_, err = w.Write(raw)
	return err
}

// drawScan is the content that draws a page's picture over the whole of it,
// first, so what the page draws after it stands on top.
func drawScan(paper pageSize) string {
	return fmt.Sprintf("q\n%d 0 0 %d 0 0 cm\n/%s Do\nQ\n", paper.width, paper.height, scanName)
}
