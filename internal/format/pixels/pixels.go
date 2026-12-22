// Package pixels is the test picture: a gradient that moves with the seed, with
// the label burned into the top of it when there is room.
//
// Every picture format draws the same one, so a tester comparing a PNG, a JPG,
// an AVIF and a BMP of one size is looking at the same image four ways. It
// comes in two shapes. Picture is the whole of it in memory, for an encoder
// that takes an image. Rows is the same pixels a row at a time, for a format
// that stores them as they are, where the picture can be most of a file of
// gigabytes.
package pixels

import (
	"context"
	"image"
	"image/color"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagelabel"
)

// Samples is how many bytes a pixel takes in a row: red, green and blue.
const Samples = 3

// tallestBand is the tallest strip a label can take, so the rows carrying it
// are built once and the rest of the picture streams past.
const tallestBand = 24

// shades is how many values a sample has, and how often the gradient repeats.
const shades = 256

// Picture is the whole test picture, with label drawn when it is not empty and
// there is room for it (imagelabel.Draw).
func Picture(width, height int, seed uint64, label string) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// The seed shifts the gradient, so two seeds give visibly different
	// pictures rather than the same picture with different padding.
	off := int(seed % shades)
	// SetRGBA rather than Set, and the difference is not style. Set takes a
	// color.Color interface, so every pixel boxes a colour onto the heap - it
	// measured 786443 allocations for a 16 MiB PNG, 87% of everything that
	// generator allocates. SetRGBA takes the concrete type and allocates
	// nothing, and the pixels are identical either way.
	for y := range height {
		for x := range width {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8((x + off) % shades),
				G: uint8((y + off) % shades),
				B: uint8((x + y + off) % shades),
				A: 255,
			})
		}
	}
	imagelabel.Draw(img, label)
	return img
}

// Rows is the test picture a row at a time. Only the strip under the label is
// ever held as an image, and it is at most tallestBand rows whatever the
// picture is.
type Rows struct {
	width, height, off int
	// band is the strip under the label, nil when there is no label to draw.
	band *image.RGBA
}

// RowsOf is the picture Picture draws, ready to be asked for its rows.
func RowsOf(width, height int, seed uint64, label string) Rows {
	r := Rows{width: width, height: height, off: int(seed % shades)}
	if label != "" && imagelabel.Fits(width, len(label)) {
		r.band = Picture(width, min(height, tallestBand), seed, label)
	}
	return r
}

// RGB puts row y into the first Samples*width bytes of row, red first.
func (r Rows) RGB(row []byte, y int) { r.into(row, y, 0, 2) }

// BGR is RGB with blue first, the order a BMP stores.
func (r Rows) BGR(row []byte, y int) { r.into(row, y, 2, 0) }

// into puts row y with red and blue at these places of each pixel.
func (r Rows) into(row []byte, y, red, blue int) {
	if r.band != nil && y < r.band.Rect.Dy() {
		from := r.band.Pix[r.band.PixOffset(0, y):]
		for x := range r.width {
			row[x*Samples+red] = from[x*4]
			row[x*Samples+1] = from[x*4+1]
			row[x*Samples+blue] = from[x*4+2]
		}
		return
	}
	for x := range r.width {
		row[x*Samples+red] = uint8((x + r.off) % shades)
		row[x*Samples+1] = uint8((y + r.off) % shades)
		row[x*Samples+blue] = uint8((x + y + r.off) % shades)
	}
}

// Order is how a format lays the rows out.
type Order struct {
	// Stride is how many bytes a row takes in the file. What it is longer
	// than the pixels by is written as zeros.
	Stride int
	// FromTheFoot writes the lowest row first, and blue first in each pixel,
	// which are the two things a BMP does and nothing else here does.
	FromTheFoot bool
}

// Write writes every row through one buffer, so a picture of any size costs the
// memory of a row.
func (r Rows) Write(ctx context.Context, w io.Writer, o Order) error {
	row := make([]byte, o.Stride)
	for i := range r.height {
		if i%64 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if o.FromTheFoot {
			r.BGR(row, r.height-1-i)
		} else {
			r.RGB(row, i)
		}
		if _, err := w.Write(row); err != nil {
			return err
		}
	}
	return nil
}
