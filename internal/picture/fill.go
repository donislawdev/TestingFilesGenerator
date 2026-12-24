package picture

import (
	"image"
	"image/color"

	"golang.org/x/image/draw"
)

// fill copies any picture into rows of red, green, blue and how solid.
//
// The general way of the drawing package goes through colours multiplied by how
// solid they are and back, which changes a pixel that is nearly clear. So the
// kinds a photo comes in with such pixels are copied here, and the rest - all of
// them solid - go the general way, which is the fast one for them.
func fill(out *image.NRGBA, img image.Image) {
	switch m := img.(type) {
	case *image.NRGBA64:
		fillWide(out, m)
	case *image.NYCbCrA:
		fillPlanes(out, m)
	case *image.Paletted:
		fillPaletted(out, m)
	case *image.NRGBA:
		b := m.Bounds()
		for y := range b.Dy() {
			at := m.PixOffset(b.Min.X, b.Min.Y+y)
			copy(out.Pix[y*out.Stride:(y+1)*out.Stride], m.Pix[at:at+4*b.Dx()])
		}
	default:
		draw.Draw(out, out.Rect, img, img.Bounds().Min, draw.Src)
	}
}

// fillWide keeps the upper half of every 16 bit value, rounded.
func fillWide(out *image.NRGBA, m *image.NRGBA64) {
	b := m.Bounds()
	for y := range b.Dy() {
		from := m.Pix[m.PixOffset(b.Min.X, b.Min.Y+y):]
		to := out.Pix[y*out.Stride : (y+1)*out.Stride]
		for i := range to {
			wide := uint32(from[2*i])<<8 | uint32(from[2*i+1])
			to[i] = uint8((wide*255 + 32767) / 65535)
		}
	}
}

func fillPlanes(out *image.NRGBA, m *image.NYCbCrA) {
	b := m.Bounds()
	for y := range b.Dy() {
		to := out.Pix[y*out.Stride:]
		for x := range b.Dx() {
			c := m.NYCbCrAAt(b.Min.X+x, b.Min.Y+y)
			to[4*x], to[4*x+1], to[4*x+2] = color.YCbCrToRGB(c.Y, c.Cb, c.Cr)
			to[4*x+3] = c.A
		}
	}
}

func fillPaletted(out *image.NRGBA, m *image.Paletted) {
	var known [256][4]uint8
	for i, c := range m.Palette {
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		known[i] = [4]uint8{n.R, n.G, n.B, n.A}
	}
	b := m.Bounds()
	for y := range b.Dy() {
		from := m.Pix[m.PixOffset(b.Min.X, b.Min.Y+y):][:b.Dx()]
		to := out.Pix[y*out.Stride:]
		for x, i := range from {
			copy(to[4*x:4*x+4], known[i][:])
		}
	}
}
