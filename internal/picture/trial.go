package picture

import (
	"cmp"
	"math"
	"math/bits"
	"slices"
)

// Trial is a picture at one quality: how large its file would be and how much
// like the original it would look, worked out without writing it.
type Trial struct {
	// Bytes is the size of the file, within a few bytes in ten thousand: how
	// many zeros follow a full byte is known only once it is written.
	Bytes int64
	// Alike is how much the light of the picture looks like the original, from
	// 0 to 1, over the whole of it. Worst is the same over the twentieth of the
	// picture that came out worst, which is where somebody would see it.
	Alike, Worst float64

	tables Tables
	books  *books
	// pricedBy are the codes the blocks were rounded by. Writing the file rounds
	// them again, and has to come to the same numbers.
	pricedBy *books
}

// books are the codes of a file: for the first number of a block and for the
// others, for light and for colour.
type books struct{ first, rest [2]*codebook }

// Try is the picture at the quality of these tables. known is an earlier trial of
// the same picture, or nil: the lengths of its codes say what each number costs,
// which is what the choice of the numbers to round down is made by.
func (c *Coefs) Try(t Tables, known *Trial) *Trial {
	if known == nil {
		known = &Trial{books: c.plainBooks(t)}
	}
	out := &Trial{tables: t, pricedBy: known.books}
	var first, rest [2]counts
	var extra int64
	blocks := make([]float32, 0, c.parts[0].across*c.parts[0].down)
	c.each(t, known.books, func(kind, step int, block *[64]int16) {
		size := bits.Len(uint(abs(step)))
		first[kind][size]++
		extra += int64(size) + countRest(block, &rest[kind])
	}, func(alike float32) { blocks = append(blocks, alike) })
	out.books = &books{}
	total := extra
	for kind := range len(c.kinds()) {
		out.books.first[kind], out.books.rest[kind] = bookOf(&first[kind]), bookOf(&rest[kind])
		total += out.books.first[kind].bits(&first[kind]) + out.books.rest[kind].bits(&rest[kind])
	}
	out.Bytes = int64(len(c.head(out))) + (total+7)/8 + total/8/zerosEvery + 2
	out.Alike, out.Worst = meanAndWorst(blocks)
	return out
}

// zerosEvery is about how many bytes of a file come between two that are full,
// each of which is followed by a zero.
const zerosEvery = 200

// kinds are the sets of tables and codes a picture needs.
func (c *Coefs) kinds() []int {
	if len(c.parts) == 1 {
		return []int{0}
	}
	return []int{0, 1}
}

// each goes through every block in the order it is written, rounded to the
// tables. put gets which tables it goes under, how much its first number differs
// from that of the block before, and the block. looks, where it is given, gets
// how alike each block of light is.
func (c *Coefs) each(t Tables, known *books, put func(kind, first int, block *[64]int16), looks func(float32)) {
	mx, my := c.parts[0].across/c.parts[0].each, c.parts[0].down/c.parts[0].each
	quantize := [2]*rounding{roundingFor(t.Light, known, 0), nil}
	if len(c.parts) > 1 {
		quantize[1] = roundingFor(t.Colour, known, 1)
	}
	var before [3]int
	var block [64]int16
	square := c.square()
	for n := range mx * my * len(square) {
		at, s := n/len(square), square[n%len(square)]
		p, kind := &c.parts[s.part], min(s.part, 1)
		px, py := at%mx*p.each+s.x, at/mx*p.each+s.y
		from := p.block(px, py)
		quantize[kind].round(from, &block)
		// Past the edge of the picture there is nothing to look like.
		if looks != nil && s.part == 0 && px*8 < c.W && py*8 < c.H {
			looks(alike(from, &block, &t.Light))
		}
		put(kind, int(block[0])-before[s.part], &block)
		before[s.part] = int(block[0])
	}
}

// spot is one block in a square of the picture: of which part, and where among
// the blocks that part has there.
type spot struct{ part, x, y int }

// square is the blocks of a square of the picture in the order a JPEG has them,
// which goes through the picture a square at a time.
func (c *Coefs) square() []spot {
	var out []spot
	for i := range c.parts {
		each := c.parts[i].each
		for n := range each * each {
			out = append(out, spot{i, n % each, n / each})
		}
	}
	return out
}

// plainBooks are codes for a picture rounded to the nearest number everywhere,
// to begin with.
func (c *Coefs) plainBooks(t Tables) *books {
	var first, rest [2]counts
	c.each(t, nil, func(kind, step int, block *[64]int16) {
		first[kind][bits.Len(uint(abs(step)))]++
		countRest(block, &rest[kind])
	}, nil)
	out := &books{}
	for kind := range len(c.kinds()) {
		out.first[kind], out.rest[kind] = bookOf(&first[kind]), bookOf(&rest[kind])
	}
	return out
}

// The symbols with a meaning of their own: the rest of the block is nought, and
// sixteen noughts in a row.
const (
	symbolEnd   = 0x00
	symbolSixty = 0xF0
)

// countRest counts the symbols of a block after its first number, and hands back
// how many bits follow them.
func countRest(block *[64]int16, into *counts) int64 {
	var extra int64
	run := 0
	for _, v := range block[1:] {
		if v == 0 {
			run++
			continue
		}
		for ; run > 15; run -= 16 {
			into[symbolSixty]++
		}
		size := bits.Len16(uint16(absolute(v)))
		into[run<<4|size]++
		extra += int64(size)
		run = 0
	}
	if run > 0 {
		into[symbolEnd]++
	}
	return extra
}

func absolute(v int16) int16 {
	if v < 0 {
		return -v
	}
	return v
}

// alike is how much a block looks like itself before it was rounded: the
// measure of structural similarity (Wang, Bovik, Sheikh and Simoncelli, 2004)
// over its 64 pixels. The mean of a block is its first number and the variance
// the sum of the squares of the others, so nothing has to be turned back into
// pixels to know it.
func alike(from []int16, rounded *[64]int16, table *[64]uint16) float32 {
	const c1, c2 = 0.01 * 0.01 * 255 * 255, 0.03 * 0.03 * 255 * 255
	var xx, yy, xy float32
	for i := 1; i < 64; i++ {
		x := float32(from[i])
		y := float32(int32(rounded[i]) * int32(table[i]) * fine)
		xx += x * x
		yy += y * y
		xy += x * y
	}
	const each = 1.0 / (64 * fine * fine)
	mx := float32(from[0])/(8*fine) + 128
	my := float32(int32(rounded[0])*int32(table[0]))/8 + 128
	return (2*mx*my + c1) * (2*xy*each + c2) / ((mx*mx + my*my + c1) * ((xx+yy)*each + c2))
}

// worstShare is the part of the blocks Worst is about.
const worstShare = 20

func meanAndWorst(blocks []float32) (mean, worst float64) {
	if len(blocks) == 0 {
		return 1, 1
	}
	slices.SortFunc(blocks, func(a, b float32) int { return cmp.Compare(a, b) })
	low := max(len(blocks)/worstShare, 1)
	var sum float64
	for i, v := range blocks {
		sum += float64(v)
		if i == low-1 {
			worst = sum / float64(low)
		}
	}
	return math.Min(sum/float64(len(blocks)), 1), math.Min(worst, 1)
}
