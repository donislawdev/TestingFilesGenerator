package picture

import (
	"image"
	"math"
)

// Apartness is how far a picture in a palette lies from the one it was made of,
// in steps out of 255 on the average. Two by two pixels are taken together, as
// an eye does with grain that small.
func Apartness(m *image.NRGBA, p *image.Paletted) float64 {
	tones := make([]tone, len(p.Palette))
	for i, c := range p.Palette {
		r, g, b, a := c.RGBA()
		tones[i] = tone{float32(r >> 8), float32(g >> 8), float32(b >> 8), float32(a >> 8)}
	}
	w, h := m.Rect.Dx(), m.Rect.Dy()
	var sum float64
	n := 0
	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x += 2 {
			// At an odd edge the pixels there stand for the ones that are not.
			right, under := min(x+1, w-1), min(y+1, h-1)
			sum += squareOff(m, p, tones, [4]int{y*w + x, y*w + right, under*w + x, under*w + right})
			n += 3
		}
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n)
}

// squareOff is how far two by two pixels lie from their colours, taken together.
func squareOff(m *image.NRGBA, p *image.Paletted, tones []tone, square [4]int) float64 {
	var off tone
	for _, at := range square {
		a, b := toneOf(m.Pix[4*at:4*at+4]), tones[p.Pix[at]]
		for i := range off {
			off[i] += (a[i] - b[i]) / 4
		}
	}
	var sum float64
	for _, v := range off {
		sum += math.Abs(float64(v))
	}
	return sum
}
