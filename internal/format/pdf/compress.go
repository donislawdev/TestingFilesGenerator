package pdf

// Compressed page content.
//
// A compressed page is as long as its words compress to, so the words decide
// the length of the file. Drawn from the seed the way an uncompressed page
// draws them, every line on its own, a page would have 34^24 versions and the
// longest of them would be unknown - and the smallest size a request may ask
// for has to suit every seed (see lineWidth, which settled the same question
// for uncompressed text). So what a compressed page shows comes from one of a
// fixed number of variants, all of them made and compressed once, and the
// longest is known (docs/PDF-PR2-2026-12-15.md section 10).

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"strings"
	"sync"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// strides are the steps a page of text may walk through words with: every
// step that shares no factor with the number of words, so each walk meets
// every word before it repeats. Worked out from words rather than written
// down, so a word added or taken away keeps every stride a full walk.
var strides = func() []int {
	var out []int
	for k := 1; k < len(words); k++ {
		if gcd(k, len(words)) == 1 {
			out = append(out, k)
		}
	}
	return out
}()

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// variantCount is how many versions of its text a compressed page can show:
// a word to start at times a stride. 544 with the words of today, every one
// of them a different page (measured 2026-12-15, tools/probes/pdfflate).
var variantCount = len(words) * len(strides)

// tableVariants keeps the rows of a compressed table apart from every other
// use of a seed: the rows of variant v are drawn from FileSeed(tableVariants, v).
const tableVariants = 0x7064667461626c65 // "pdftable"

// tableVariantCount is how many tables a compressed page can show. Fewer than
// pages of text, because a table costs eight times as much to draw: all 544
// took 215 ms to draw and 311 ms with their compression, once for every
// layout a run meets, where 128 take about a quarter of it (2026-12-15). A
// document of twenty pages still has 128^20 ways to come out.
const tableVariantCount = 128

// layout is everything the compressed part of a page depends on besides its
// variant: what the page shows, the height its first line of it sits at, the
// paper where that matters and how hard it is squeezed. Pages that agree on
// all of it share their variants.
type layout struct {
	content       string
	body          int
	width, height int
	level         int
}

// layoutOf is the layout of a page with sheet s on paper, holding only what
// its content reads. Text is the same on any paper, a table spans the width,
// and a print test marks the corners - so a document of mixed sizes draws its
// text from one set of variants rather than one per size.
func layoutOf(o options, s sheet, paper pageSize) layout {
	l := layout{content: o.content, body: s.body, level: o.level}
	switch o.content {
	case contentTable:
		l.width = paper.width
	case contentPrintTest:
		l.width, l.height = paper.width, paper.height
	}
	return l
}

// squeezed is every variant of one layout, compressed, and which is longest.
type squeezed struct {
	once     sync.Once
	variants [][]byte
	longest  int
	err      error
}

// layouts holds the variants of every layout this process has drawn. Bounded
// by the layouts there are - the heights a first line can sit at, from the
// ten heights of paper less what a heading, links, a form and a picture take,
// times three kinds of content and three levels - and a run that mixes
// nothing uses one or two. Never written after it is made, so a plan may hold
// the bytes without copying them.
var layouts sync.Map // layout -> *squeezed

// variantsOf is the compressed variants of l, made the first time a page asks.
//
// One writer for all of them: a new deflate writer at level 6 sets up state
// that cost 147 ms across the 544 variants, where one writer reset between
// them took 18 to 21 ms (2026-12-15, tools/probes/pdfflate).
func variantsOf(l layout) (*squeezed, error) {
	got, _ := layouts.LoadOrStore(l, &squeezed{})
	s := got.(*squeezed)
	s.once.Do(func() { s.err = s.make(l) })
	return s, s.err
}

func (s *squeezed) make(l layout) error {
	n := variantCount
	switch l.content {
	case contentTable:
		n = tableVariantCount
	case contentPrintTest, blankBody:
		// The print test is the same whatever the seed, and a blank page is
		// nothing for every seed, so each is one variant.
		n = 1
	}
	var buf bytes.Buffer
	w, err := zlib.NewWriterLevel(&buf, l.level)
	if err != nil {
		return core.Defect(fmt.Errorf("pdf: compression level %d: %w", l.level, err))
	}
	s.variants = make([][]byte, 0, n)
	for v := range n {
		buf.Reset()
		w.Reset(&buf)
		if _, err := w.Write([]byte(plainBody(l, v))); err != nil {
			return core.Defect(fmt.Errorf("pdf: compressing a page: %w", err))
		}
		if err := w.Close(); err != nil {
			return core.Defect(fmt.Errorf("pdf: compressing a page: %w", err))
		}
		s.variants = append(s.variants, bytes.Clone(buf.Bytes()))
		if len(s.variants[v]) > len(s.variants[s.longest]) {
			s.longest = v
		}
	}
	return nil
}

// plainBody is what variant v of a page laid out as l shows, before it is
// compressed.
func plainBody(l layout, v int) string {
	s := sheet{body: l.body}
	switch l.content {
	case blankBody:
		return ""
	case contentTable:
		return tableContent(core.NewRand(core.FileSeed(tableVariants, v)), s, l.width)
	case contentPrintTest:
		return printTest(s, l.width, l.height)
	}
	return flowingText(s, v)
}

// flowingText is the lines of text of variant v from the first line its sheet
// s gives down to bottom. The text runs on from one line to the next, starting
// at the variant's word and walking with its stride, so the variant alone
// decides every word on the page.
func flowingText(s sheet, v int) string {
	at, stride := v%len(words), strides[v/len(words)]
	var b strings.Builder
	b.WriteString("BT\n/F1 11 Tf\n")
	y := s.body
	for line := 0; line < bodyLines && y > bottom; line++ {
		var text string
		text, at = wordsFrom(at, stride)
		fmt.Fprintf(&b, "1 0 0 1 %d %d Tm\n(%s) Tj\n", margin, y, escapeString(text))
		y -= lineHeight
	}
	b.WriteString("ET\n")
	return b.String()
}

// pageBodies is the compressed part of every page of the document m describes,
// and the longest variant of each - nil for a document that compresses
// nothing.
//
// Both are views into layouts, not copies: a plan of five thousand pages holds
// ten thousand slice headers here and no bytes of its own.
func pageBodies(m memo) (bodies, longest [][]byte, err error) {
	o := m.opts
	if !o.splitsPages() {
		return nil, nil, nil
	}
	bodies = make([][]byte, o.pages)
	longest = make([][]byte, o.pages)
	for i := range o.pages {
		l := layoutOf(o, sheetOf(m, i), o.geometry(i))
		if o.blankPage(i) {
			l = layout{content: blankBody, level: o.level}
		}
		s, err := variantsOf(l)
		if err != nil {
			return nil, nil, err
		}
		v := core.NewRand(core.FileSeed(m.seed, i)).IntN(len(s.variants))
		bodies[i], longest[i] = s.variants[v], s.variants[s.longest]
	}
	return bodies, longest, nil
}
