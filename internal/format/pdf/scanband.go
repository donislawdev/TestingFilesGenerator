package pdf

// The bands a scanned page is drawn from: rows of white with a line of text,
// drawn in basicfont at twice its size, and compressed each on its own, so a
// band is the same bytes wherever it stands and is made once a process.

import (
	"bytes"
	"compress/flate"
	"fmt"
	"hash/adler32"
	"image/color"
	"io"
	"sync"

	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
)

// glyphs is every character of the first 128 as rows of six pixels, the
// leftmost the highest bit of six, read once from basicfont. A character
// basicfont lacks is its replacement character, which is what it draws.
var glyphs = sync.OnceValues(func() ([128][13]uint8, error) {
	var out [128][13]uint8
	face := basicfont.Face7x13
	for c := range out {
		_, mask, at, _, _ := face.Glyph(fixed.Point26_6{}, rune(c))
		if mask == nil {
			return out, core.Defect(fmt.Errorf("pdf: basicfont has no glyph for %d", c))
		}
		for y := range 13 {
			for x := range 6 {
				if color.AlphaModel.Convert(mask.At(at.X+x, at.Y+y)).(color.Alpha).A >= 0x80 {
					out[c][y] |= 0x20 >> x
				}
			}
		}
	}
	return out, nil
})

// textBand is rows of white with text drawn from the margin, its tops of
// letters on the first row. Only the characters a line holds are drawn
// (within), so the picture shows whole letters and the manifest can say which.
func textBand(p scanPaper, rows int, text string) ([]byte, error) {
	font, err := glyphs()
	if err != nil {
		return nil, err
	}
	text = p.within(text)
	raw := bytes.Repeat([]byte{0xff}, rows*p.row)
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c >= 128 {
			c = '?'
		}
		drawGlyph(raw, p, scanMargin+i*glyphAdvance, font[c])
	}
	return raw, nil
}

// drawGlyph inks the character whose rows are glyph into raw, its left edge at
// pixel left, every pixel of the font scanScale pixels across and down.
func drawGlyph(raw []byte, p scanPaper, left int, glyph [13]uint8) {
	for cell := range len(glyph) * glyphColumns {
		y, x := cell/glyphColumns, cell%glyphColumns
		if glyph[y]&(0x20>>x) != 0 {
			inkSquare(raw, p, left+x*scanScale, y*scanScale)
		}
	}
}

// glyphColumns is how many pixels across a character of basicfont Face7x13
// has ink in, the six highest bits of each of its rows.
const glyphColumns = 6

// inkSquare inks the square of scanScale pixels whose top left corner is at
// x, y - one pixel of the font - and nothing past the right edge of the page.
func inkSquare(raw []byte, p scanPaper, x, y int) {
	for d := range scanScale * scanScale {
		px, row := x+d%scanScale, y+d/scanScale
		if px < p.width {
			raw[row*p.row+(px>>3)] &^= 0x80 >> (px & 7)
		}
	}
}

// packed is a band of a picture compressed on its own: deflate ended by a
// flush, so the bands of a page join into one stream, and the Adler-32 of its
// rows, from which the page's own is worked out.
type packed struct {
	data []byte
	sum  uint32
}

// writers keeps a deflate writer for each level: a new one at level 6 costs
// more than what most bands take to compress (compress.go, variantsOf).
var writers sync.Map // level -> *sync.Pool

func squeeze(raw []byte, level int) (packed, error) {
	pool, _ := writers.LoadOrStore(level, &sync.Pool{})
	var buf bytes.Buffer
	w, _ := pool.(*sync.Pool).Get().(*flate.Writer)
	if w == nil {
		var err error
		if w, err = flate.NewWriter(&buf, level); err != nil {
			return packed{}, core.Defect(fmt.Errorf("pdf: compression level %d: %w", level, err))
		}
	} else {
		w.Reset(&buf)
	}
	defer pool.(*sync.Pool).Put(w)
	if _, err := w.Write(raw); err != nil {
		return packed{}, core.Defect(fmt.Errorf("pdf: compressing a scanned page: %w", err))
	}
	if err := w.Flush(); err != nil {
		return packed{}, core.Defect(fmt.Errorf("pdf: compressing a scanned page: %w", err))
	}
	return packed{data: buf.Bytes(), sum: adler32.Checksum(raw)}, nil
}

// scanLine is one line of text a page can show, compressed, and the word the
// line after it starts at.
type scanLine struct {
	packed
	next int
}

// lineSet is every line of text a picture this wide can show at one level,
// and for every number of lines the longest a page of that many can come to.
type lineSet struct {
	once    sync.Once
	lines   []scanLine // stride position * len(words) + word
	longest [bodyLines + 1]int
	err     error
}

type lineKey struct{ width, level int }

// lineSets holds the lines of every width and level this process has drawn:
// seven widths of paper at most, times three levels, 544 lines each.
var lineSets sync.Map // lineKey -> *lineSet

func lineSetOf(p scanPaper, level int) (*lineSet, error) {
	got, _ := lineSets.LoadOrStore(lineKey{p.width, level}, &lineSet{})
	s := got.(*lineSet)
	s.once.Do(func() { s.err = s.make(p, level) })
	return s, s.err
}

func (s *lineSet) make(p scanPaper, level int) error {
	chars := p.charsAcross()
	s.lines = make([]scanLine, variantCount)
	// Line v starts at word v modulo the words and steps by stride v over
	// them, the numbering scanPage.line reads it by.
	for v := range variantCount {
		text, next := wordsWithin(v%len(words), strides[v/len(words)], chars)
		raw, err := textBand(p, scanPitch, text)
		if err != nil {
			return err
		}
		pk, err := squeeze(raw, level)
		if err != nil {
			return err
		}
		s.lines[v] = scanLine{packed: pk, next: next}
	}
	for v := range variantCount {
		at, si, total := v%len(words), v/len(words), 0
		for k := 1; k <= bodyLines; k++ {
			line := s.lines[si*len(words)+at]
			total += len(line.data)
			s.longest[k] = max(s.longest[k], total)
			at = line.next
		}
	}
	return nil
}

// whites holds the white bands of every height, width and level met, which
// the heights of paper bound.
var whites sync.Map // whiteKey -> *whiteBand

type whiteKey struct{ rows, row, level int }

type whiteBand struct {
	once sync.Once
	packed
	err error
}

func whiteOf(rows, row, level int) (packed, error) {
	got, _ := whites.LoadOrStore(whiteKey{rows, row, level}, &whiteBand{})
	w := got.(*whiteBand)
	w.once.Do(func() { w.packed, w.err = squeeze(bytes.Repeat([]byte{0xff}, rows*row), level) })
	return w.packed, w.err
}

// whiteBytes is white to write a band of white from, never written to.
var whiteBytes = bytes.Repeat([]byte{0xff}, 1<<16)

func writeWhite(w io.Writer, n int) error {
	for n > 0 {
		k := min(n, len(whiteBytes))
		if _, err := w.Write(whiteBytes[:k]); err != nil {
			return err
		}
		n -= k
	}
	return nil
}
