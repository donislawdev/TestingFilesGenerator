// Package picture is what the photo tool does with pixels: reading a photo the
// way it is meant to be seen, making it smaller, and writing it in as few bytes
// as it can look the same in.
//
// It is code of this project rather than a library for one reason that was
// measured (docs/TOOLS-PHOTO-DUPLICATES-2026-12-24.md, section 2): the JPEG
// writer of the standard library uses the sample Huffman tables of the standard
// for every photo, and tables made for the photo take 8 to 22 percent off. With
// the coefficients at hand, how large a file would be and how much it would
// differ are both sums over them, so trying a quality costs milliseconds and
// writes nothing.
package picture

import (
	"image"
	"image/color"
)

// Planes is a picture as a JPEG holds one: how light every pixel is, and beside
// it two planes of colour, which may be half the size each way.
type Planes struct {
	W, H int
	// Half says the colour planes are half as wide and half as tall.
	Half bool
	// Y has W bytes a row. Cb and Cr have ColourW, and are nil for a picture
	// without colour.
	Y, Cb, Cr []uint8
}

// ColourSize is how large the colour planes are.
func (p *Planes) ColourSize() (w, h int) {
	if p.Half {
		return (p.W + 1) / 2, (p.H + 1) / 2
	}
	return p.W, p.H
}

// PlanesOf is a picture as planes. A pixel that can be seen through is put on
// white, because a JPEG has no way to say it. half asks for colour planes half
// the size, and a picture that has them already keeps them.
func PlanesOf(img image.Image, half bool) *Planes {
	switch m := img.(type) {
	case *image.YCbCr:
		if p := planesKept(m, half); p != nil {
			return p
		}
	case *image.Gray:
		w, h := m.Rect.Dx(), m.Rect.Dy()
		p := &Planes{W: w, H: h, Y: make([]uint8, w*h)}
		for y := range h {
			copy(p.Y[y*w:(y+1)*w], m.Pix[y*m.Stride:])
		}
		return p
	}
	return planesFrom(Flat(img), half)
}

// planesKept is the planes of a picture that came out of a JPEG, as they are:
// turning them into red, green and blue and back would lose a little of each
// for nothing. Nil when they are not of a size Planes has.
func planesKept(m *image.YCbCr, half bool) *Planes {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	if m.Rect.Min != (image.Point{}) {
		return nil
	}
	switch m.SubsampleRatio {
	case image.YCbCrSubsampleRatio420:
		half = true
	case image.YCbCrSubsampleRatio444:
		if half {
			return nil
		}
	default:
		return nil
	}
	p := &Planes{W: w, H: h, Half: half, Y: make([]uint8, w*h)}
	cw, ch := p.ColourSize()
	p.Cb, p.Cr = make([]uint8, cw*ch), make([]uint8, cw*ch)
	for y := range h {
		copy(p.Y[y*w:(y+1)*w], m.Y[y*m.YStride:])
	}
	for y := range ch {
		copy(p.Cb[y*cw:(y+1)*cw], m.Cb[y*m.CStride:])
		copy(p.Cr[y*cw:(y+1)*cw], m.Cr[y*m.CStride:])
	}
	return p
}

// planesFrom turns red, green and blue into planes, and leaves the colour out of
// a picture that has none.
func planesFrom(m *image.NRGBA, half bool) *Planes {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	p := &Planes{W: w, H: h, Y: make([]uint8, w*h)}
	cb, cr := make([]uint8, w*h), make([]uint8, w*h)
	coloured := false
	for y := range h {
		row := m.Pix[y*m.Stride : y*m.Stride+4*w]
		for x := range w {
			r, g, b := onWhite(row[4*x : 4*x+4])
			coloured = coloured || r != g || g != b
			i := y*w + x
			p.Y[i], cb[i], cr[i] = color.RGBToYCbCr(r, g, b)
		}
	}
	if !coloured {
		return p
	}
	p.Cb, p.Cr = cb, cr
	if half {
		p.Cb, p.Cr = halved(cb, w, h), halved(cr, w, h)
		p.Half = true
	}
	return p
}

// halved is a plane at half the size each way: every pixel the mean of the four
// it stands for, the last row and column counted twice where the size is odd.
func halved(src []uint8, w, h int) []uint8 {
	hw, hh := (w+1)/2, (h+1)/2
	out := make([]uint8, hw*hh)
	for y := range hh {
		up, down := src[2*y*w:][:w], src[min(2*y+1, h-1)*w:][:w]
		for x := range hw {
			left, right := 2*x, min(2*x+1, w-1)
			sum := int(up[left]) + int(up[right]) + int(down[left]) + int(down[right])
			out[y*hw+x] = uint8((sum + 2) / 4)
		}
	}
	return out
}

// Flat is a picture as rows of red, green, blue and how solid each pixel is,
// starting at nought. A picture that is that already is handed back itself.
func Flat(img image.Image) *image.NRGBA {
	if m, ok := img.(*image.NRGBA); ok && m.Rect.Min == (image.Point{}) {
		return m
	}
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	fill(out, img)
	return out
}

// onWhite is what is seen of a pixel with white behind it.
func onWhite(p []uint8) (r, g, b uint8) {
	a := int(p[3])
	if a == 255 {
		return p[0], p[1], p[2]
	}
	over := func(v uint8) uint8 { return uint8((int(v)*a + 255*(255-a) + 127) / 255) }
	return over(p[0]), over(p[1]), over(p[2])
}

// SeenThrough says whether any pixel lets something through.
func SeenThrough(m *image.NRGBA) bool {
	for i := 3; i < len(m.Pix); i += 4 {
		if m.Pix[i] != 255 {
			return true
		}
	}
	return false
}
