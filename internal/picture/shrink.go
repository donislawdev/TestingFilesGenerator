package picture

import (
	"image"
	"math"
)

// Making a picture smaller. Every new pixel is worked out from all the old ones
// it stands for and a few around them, by the filter photo programs use for it
// (Lanczos, three lobes). Taking every third pixel instead would leave a fence
// as a ripple.
//
// Rows first and columns after, a row at a time, so what is held at once is a
// few rows and not a picture in between.

const (
	lobes = 3
	// whole is one, in the numbers the pixels are multiplied by, and spare the
	// bits a row keeps beyond those of a pixel between the two passes.
	wholeBits = 14
	spareBits = 6
)

// taken is which old pixels make a new one, and how much each counts.
type taken struct {
	from  int
	share []int32
}

func takenFor(old, now int) []taken {
	out := make([]taken, now)
	scale := float64(old) / float64(now)
	reach := lobes * max(scale, 1)
	for i := range out {
		middle := (float64(i)+0.5)*scale - 0.5
		first, last := int(math.Ceil(middle-reach)), int(math.Floor(middle+reach))
		from, to := max(first, 0), min(last, old-1)
		shares := make([]float64, to-from+1)
		var sum float64
		for at := first; at <= last; at++ {
			v := lanczos((float64(at) - middle) / max(scale, 1))
			// Past the edge the last pixel stands for what is not there.
			shares[min(max(at, from), to)-from] += v
			sum += v
		}
		out[i] = taken{from, rounded(shares, sum)}
	}
	return out
}

// rounded turns shares into whole numbers that add up to exactly one, so a wall
// of one colour stays that colour.
func rounded(shares []float64, sum float64) []int32 {
	out := make([]int32, len(shares))
	left, most := int32(1<<wholeBits), 0
	for i, v := range shares {
		out[i] = int32(math.Round(v / sum * (1 << wholeBits)))
		left -= out[i]
		if out[i] > out[most] {
			most = i
		}
	}
	out[most] += left
	return out
}

func lanczos(x float64) float64 {
	switch {
	case x == 0:
		return 1
	case x <= -lobes || x >= lobes:
		return 0
	}
	x *= math.Pi
	return lobes * math.Sin(x) * math.Sin(x/lobes) / (x * x)
}

// shrink is rows of w pixels of size bytes each, made nw by nh.
func shrink(from []uint8, w, h, size, nw, nh int) []uint8 {
	if w == nw && h == nh {
		return from
	}
	across, down := takenFor(w, nw), takenFor(h, nh)
	held := 0
	for _, t := range down {
		held = max(held, len(t.share))
	}
	rows := narrowed{from: from, wide: w * size, size: size, across: across, rows: make([][]int16, held), holds: make([]int, held)}
	for i := range rows.rows {
		rows.rows[i], rows.holds[i] = make([]int16, nw*size), -1
	}
	out := make([]uint8, nw*nh*size)
	sum := make([]int32, nw*size)
	for y, t := range down {
		clear(sum)
		for i, share := range t.share {
			addRow(sum, rows.row(t.from+i), share)
		}
		row := out[y*nw*size:][:nw*size]
		for x, v := range sum {
			row[x] = inByte((v + 1<<(wholeBits+spareBits-1)) >> (wholeBits + spareBits))
		}
	}
	return out
}

// narrowed are the rows of a picture made as wide as the new one. The last few
// are held, since the next row of the new picture is made of most of them too.
type narrowed struct {
	from       []uint8
	wide, size int
	across     []taken
	rows       [][]int16
	holds      []int
}

func (n *narrowed) row(old int) []int16 {
	slot := old % len(n.rows)
	if n.holds[slot] != old {
		shrinkRow(n.rows[slot], n.from[old*n.wide:][:n.wide], n.across, n.size)
		n.holds[slot] = old
	}
	return n.rows[slot]
}

func addRow(sum []int32, row []int16, share int32) {
	for x, v := range row {
		sum[x] += int32(v) * share
	}
}

func shrinkRow(to []int16, from []uint8, across []taken, size int) {
	for x, t := range across {
		for c := range size {
			to[x*size+c] = shrinkPixel(from, t.from*size+c, size, t.share)
		}
	}
}

func shrinkPixel(from []uint8, at, size int, shares []int32) int16 {
	sum := int32(1 << (wholeBits - spareBits - 1))
	for _, share := range shares {
		sum += int32(from[at]) * share
		at += size
	}
	return int16(sum >> (wholeBits - spareBits))
}

func inByte(v int32) uint8 { return uint8(min(max(v, 0), 255)) }

// Shrunk is the picture at another size, no larger than it is.
func (p *Planes) Shrunk(w, h int) *Planes {
	out := &Planes{W: w, H: h, Half: p.Half, Y: shrink(p.Y, p.W, p.H, 1, w, h)}
	if p.Cb != nil {
		cw, ch := p.ColourSize()
		nw, nh := out.ColourSize()
		out.Cb, out.Cr = shrink(p.Cb, cw, ch, 1, nw, nh), shrink(p.Cr, cw, ch, 1, nw, nh)
	}
	return out
}

// Shrunk is a picture at another size, no larger than it is. Colours count for
// as much as their pixel is solid, so what is under a clear pixel does not
// bleed into the edge beside it.
func Shrunk(m *image.NRGBA, w, h int) *image.NRGBA {
	ow, oh := m.Rect.Dx(), m.Rect.Dy()
	if ow == w && oh == h {
		return m
	}
	pix := m.Pix
	clearSome := SeenThrough(m)
	if clearSome {
		pix = asSolid(m.Pix)
	}
	out := &image.NRGBA{Pix: shrink(pix, ow, oh, 4, w, h), Stride: 4 * w, Rect: image.Rect(0, 0, w, h)}
	if clearSome {
		asSeen(out.Pix)
	}
	return out
}

// asSolid is every colour times how solid its pixel is.
func asSolid(from []uint8) []uint8 {
	pix := make([]uint8, len(from))
	for i := 0; i+4 <= len(pix); i += 4 {
		a := int(from[i+3])
		for c := range 3 {
			pix[i+c] = uint8((int(from[i+c])*a + 127) / 255)
		}
		pix[i+3] = uint8(a)
	}
	return pix
}

// asSeen takes that back, in place.
func asSeen(pix []uint8) {
	for i := 0; i+4 <= len(pix); i += 4 {
		a := int(pix[i+3])
		if a == 0 {
			clear(pix[i : i+3])
			continue
		}
		for c := range 3 {
			pix[i+c] = uint8(min((int(pix[i+c])*255+a/2)/a, 255))
		}
	}
}
