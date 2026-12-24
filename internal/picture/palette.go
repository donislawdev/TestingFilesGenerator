package picture

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"slices"
)

// A PNG in a palette.
//
// A PNG keeps every pixel exactly, so it can only be made smaller by having
// fewer different ones. With the 256 best colours for the picture and the error
// of each pixel handed on to its neighbours, a drawing or a screenshot looks the
// same at a third of its bytes.

// tone is a colour as it is counted: red, green and blue as much as the pixel is
// solid, and how solid. Two clear pixels are the same whatever is under them.
type tone [4]float32

func toneOf(p []uint8) tone {
	a := float32(p[3])
	k := a / 255
	return tone{float32(p[0]) * k, float32(p[1]) * k, float32(p[2]) * k, a}
}

func (t tone) colour() color.NRGBA {
	a := min(max(t[3], 0), 255)
	if a < 0.5 {
		return color.NRGBA{}
	}
	back := func(v float32) uint8 { return uint8(min(max(v*255/a, 0), 255) + 0.5) }
	return color.NRGBA{back(t[0]), back(t[1]), back(t[2]), uint8(a + 0.5)}
}

func apart(a, b tone) float32 {
	var sum float32
	for i := range a {
		d := a[i] - b[i]
		sum += d * d
	}
	return sum
}

// Few is the picture in the colours it has, when there are no more than most of
// them - nothing is lost then - and nil otherwise.
func Few(m *image.NRGBA, most int) *image.Paletted {
	seen := map[[4]uint8]int64{}
	eachColour(m, func(c [4]uint8, n int64) bool {
		seen[c] += n
		return len(seen) <= most
	})
	if len(seen) > most {
		return nil
	}
	colours := make([][4]uint8, 0, len(seen))
	for c := range seen {
		colours = append(colours, c)
	}
	// The order decides the bytes, so it does not come from the map.
	slices.SortFunc(colours, func(a, b [4]uint8) int {
		return cmp.Or(cmp.Compare(seen[b], seen[a]), slices.Compare(a[:], b[:]))
	})
	at := make(map[[4]uint8]uint8, len(colours))
	out := &image.Paletted{Pix: make([]uint8, m.Rect.Dx()*m.Rect.Dy()), Stride: m.Rect.Dx(), Rect: image.Rect(0, 0, m.Rect.Dx(), m.Rect.Dy())}
	for i, c := range colours {
		at[c] = uint8(i)
		out.Palette = append(out.Palette, color.NRGBA{c[0], c[1], c[2], c[3]})
	}
	place := 0
	eachColour(m, func(c [4]uint8, n int64) bool {
		v := at[c]
		for range n {
			out.Pix[place] = v
			place++
		}
		return true
	})
	return out
}

// eachColour walks the pixels as runs of one colour, clear ones all as one, until
// it is told to stop.
func eachColour(m *image.NRGBA, take func(c [4]uint8, n int64) bool) {
	var last [4]uint8
	n := int64(0)
	for i := 0; i+4 <= len(m.Pix); i += 4 {
		c := [4]uint8(m.Pix[i : i+4])
		if c[3] == 0 {
			c = [4]uint8{}
		}
		if c == last || n == 0 {
			last = c
			n++
			continue
		}
		if !take(last, n) {
			return
		}
		last, n = c, 1
	}
	if n > 0 {
		take(last, n)
	}
}

// heap is pixels of nearly one colour taken together.
type heap struct {
	tone  tone
	count float32
}

// Colours is a picture counted once, from which a palette of any size is made.
type Colours struct {
	m     *image.NRGBA
	heaps []heap
}

// The heaps are colours with the same upper five bits each, and four of how
// solid.
const (
	heapBits  = 5
	heapSolid = 4
)

// Count counts the colours of a picture.
func Count(m *image.NRGBA) *Colours {
	// Twice as wide as a tone, which loses its last digits past sixteen million:
	// eighty thousand bright pixels, and a sky has more.
	type total struct {
		sum [4]float64
		n   int64
	}
	all := make([]total, 1<<(3*heapBits+heapSolid))
	for i := 0; i+4 <= len(m.Pix); i += 4 {
		t := toneOf(m.Pix[i : i+4])
		h := &all[cellOf(t, heapBits, heapSolid)]
		for c := range t {
			h.sum[c] += float64(t[c])
		}
		h.n++
	}
	out := &Colours{m: m}
	for _, h := range all {
		if h.n == 0 {
			continue
		}
		var mean tone
		for c := range mean {
			mean[c] = float32(h.sum[c] / float64(h.n))
		}
		out.heaps = append(out.heaps, heap{mean, float32(h.n)})
	}
	return out
}

func cellOf(t tone, bits, solid int) int {
	at := 0
	for _, v := range t[:3] {
		at = at<<bits | int(inTone(v))>>(8-bits)
	}
	return at<<solid | int(inTone(t[3]))>>(8-solid)
}

func inTone(v float32) uint8 { return uint8(min(max(v+0.5, 0), 255)) }

// palette is the best colours for the picture: the heaps cut apart where they
// differ most until there are enough lots of them, and then each lot's colour
// moved to the middle of what is nearest to it, a few times over.
func (c *Colours) palette(most int) []tone {
	lots := []lot{lotOf(slices.Clone(c.heaps))}
	for len(lots) < most {
		widest := widestOf(lots)
		if lots[widest].spread <= 0 {
			break
		}
		a, b := lots[widest].cut()
		lots[widest] = a
		lots = append(lots, b)
	}
	out := make([]tone, len(lots))
	for i, l := range lots {
		out[i] = l.middle
	}
	for range settling {
		c.settle(out)
	}
	return out
}

func widestOf(lots []lot) int {
	widest := 0
	for i := range lots {
		if lots[i].spread > lots[widest].spread {
			widest = i
		}
	}
	return widest
}

// settling is how many times the colours are moved to the middle of what is
// nearest to them. After the fourth the picture changed by less than a hundredth
// of a decibel on every one tried (2026-12-24).
const settling = 4

// lot is heaps that would share one colour.
type lot struct {
	heaps  []heap
	middle tone
	// along is the part the heaps differ in most, and spread how much, counted
	// by pixels.
	along  int
	spread float32
}

func lotOf(heaps []heap) lot {
	l := lot{heaps: heaps}
	var n float64
	var sum, square [4]float64
	for _, h := range heaps {
		n += float64(h.count)
		for i, v := range h.tone {
			sum[i] += float64(v) * float64(h.count)
			square[i] += float64(v) * float64(v) * float64(h.count)
		}
	}
	for i := range sum {
		l.middle[i] = float32(sum[i] / n)
		if s := float32(square[i] - sum[i]*sum[i]/n); s > l.spread && len(heaps) > 1 {
			l.along, l.spread = i, s
		}
	}
	return l
}

func (l lot) cut() (lot, lot) {
	slices.SortStableFunc(l.heaps, func(a, b heap) int { return cmp.Compare(a.tone[l.along], b.tone[l.along]) })
	at, _ := slices.BinarySearchFunc(l.heaps, l.middle[l.along], func(h heap, v float32) int { return cmp.Compare(h.tone[l.along], v) })
	at = min(max(at, 1), len(l.heaps)-1)
	return lotOf(l.heaps[:at]), lotOf(l.heaps[at:])
}

func (c *Colours) settle(palette []tone) {
	type total struct {
		sum [4]float64
		n   float64
	}
	all := make([]total, len(palette))
	for _, h := range c.heaps {
		t := &all[nearestTo(palette, h.tone)]
		t.n += float64(h.count)
		for i, v := range h.tone {
			t.sum[i] += float64(v) * float64(h.count)
		}
	}
	for i, t := range all {
		if t.n == 0 {
			continue
		}
		for j := range t.sum {
			palette[i][j] = float32(t.sum[j] / t.n)
		}
	}
}

func nearestTo(palette []tone, t tone) int {
	best, least := 0, float32(math.MaxFloat32)
	for i := range palette {
		if d := apart(palette[i], t); d < least {
			best, least = i, d
		}
	}
	return best
}

// Finer cells than the heaps have, for finding the nearest colour: worked out
// the first time each is met.
const (
	findBits  = 6
	findSolid = 4
)

// finder is the nearest colour of a palette to any other.
type finder struct {
	palette []tone
	// found is a colour's number and one, or nought where nobody asked yet.
	found []int16
}

func (f *finder) nearest(t tone) int {
	cell := &f.found[cellOf(t, findBits, findSolid)]
	if *cell == 0 {
		*cell = int16(nearestTo(f.palette, t)) + 1
	}
	return int(*cell - 1)
}

// handedOn is the share of an error the neighbours get. All of it puts grain
// into areas that were clean, and none of it leaves steps in a sky.
const handedOn = 0.8

// In is the picture in its best colours, at most so many.
func (c *Colours) In(most int) *image.Paletted {
	palette := c.palette(most)
	slices.SortStableFunc(palette, func(a, b tone) int { return cmp.Compare(brightness(a), brightness(b)) })
	w, h := c.m.Rect.Dx(), c.m.Rect.Dy()
	out := &image.Paletted{Pix: make([]uint8, w*h), Stride: w, Rect: image.Rect(0, 0, w, h)}
	for i, t := range palette {
		n := t.colour()
		out.Palette = append(out.Palette, n)
		// What is seen is the colour in whole numbers, so the errors are
		// counted from that.
		palette[i] = toneOf([]uint8{n.R, n.G, n.B, n.A})
	}
	find := finder{palette: palette, found: make([]int16, 1<<(3*findBits+findSolid))}
	// The errors handed to this row and to the next, with a pixel to spare at
	// both ends.
	now, next := make([]tone, w+2), make([]tone, w+2)
	for y := range h {
		// Every other row goes back the other way, so errors do not all run to
		// one side.
		x, step := 0, 1
		if y%2 == 1 {
			x, step = w-1, -1
		}
		for range w {
			t := toneOf(c.m.Pix[4*(y*w+x):][:4]).with(&now[x+1])
			at := find.nearest(t)
			out.Pix[y*w+x] = uint8(at)
			off := t.less(&palette[at], handedOn/16)
			now[x+1+step].add(&off, 7)
			next[x+1-step].add(&off, 3)
			next[x+1].add(&off, 5)
			next[x+1+step].add(&off, 1)
			x += step
		}
		now, next = next, now
		clear(next)
	}
	return out
}

// with is a colour and the errors handed to it, kept to what a colour can be.
func (t tone) with(errors *tone) tone {
	for i := range t {
		t[i] = min(max(t[i]+errors[i], 0), 255)
	}
	return t
}

// less is a share of how far a colour lies from another.
func (t tone) less(other *tone, share float32) tone {
	for i := range t {
		t[i] = (t[i] - other[i]) * share
	}
	return t
}

func (t *tone) add(other *tone, times float32) {
	for i := range t {
		t[i] += other[i] * times
	}
}

func brightness(t tone) float32 { return 0.299*t[0] + 0.587*t[1] + 0.114*t[2] + t[3] }
