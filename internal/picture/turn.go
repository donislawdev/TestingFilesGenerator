package picture

import "image"

// turning is how to walk a plane so that it comes out turned: where to begin,
// and how far one step to the right and one step down go in the original.
type turning struct{ from, right, down int }

// turningOf is the walk for each way Exif says a photo lies, over a plane of
// this size in pixels.
func turningOf(way, w, h int) turning {
	last := (h - 1) * w
	switch way {
	case 2: // as in a mirror
		return turning{w - 1, -1, w}
	case 3: // upside down
		return turning{last + w - 1, -1, -w}
	case 4: // as in a pond
		return turning{last, 1, -w}
	case 5: // over the falling diagonal
		return turning{0, w, 1}
	case 6: // lying on its left side
		return turning{last, -w, 1}
	case 7: // over the rising diagonal
		return turning{last + w - 1, -w, -1}
	case 8: // lying on its right side
		return turning{w - 1, w, -1}
	}
	return turning{0, 1, w}
}

// swaps says whether turning a photo makes its width its height.
func swaps(way int) bool { return way >= 5 && way <= 8 }

// upright is a photo turned the way it is meant to be seen.
//
// The planes of a JPEG are turned as they are, so a photo taken on its side
// loses nothing to being turned. That needs a colour pixel to stand over four
// whole pixels of light from every side, so an odd size goes the longer way.
func upright(img image.Image, way int) image.Image {
	if way < 2 || way > 8 {
		return img
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	nw, nh := w, h
	if swaps(way) {
		nw, nh = h, w
	}
	if m, ok := img.(*image.YCbCr); ok && w%2 == 0 && h%2 == 0 {
		if p := planesKept(m, false); p != nil {
			out := image.NewYCbCr(image.Rect(0, 0, nw, nh), m.SubsampleRatio)
			cw, ch := p.ColourSize()
			turn(out.Y, p.Y, w, h, 1, way)
			turn(out.Cb, p.Cb, cw, ch, 1, way)
			turn(out.Cr, p.Cr, cw, ch, 1, way)
			return out
		}
	}
	if m, ok := img.(*image.Gray); ok {
		out := image.NewGray(image.Rect(0, 0, nw, nh))
		turn(out.Pix, PlanesOf(m, false).Y, w, h, 1, way)
		return out
	}
	out := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	turn(out.Pix, Flat(img).Pix, w, h, 4, way)
	return out
}

// turn copies rows of w pixels of size bytes each, turned.
func turn(to, from []uint8, w, h, size, way int) {
	t := turningOf(way, w, h)
	nw, nh := w, h
	if swaps(way) {
		nw, nh = h, w
	}
	for y := range nh {
		at := t.from + y*t.down
		row := to[y*nw*size:][:nw*size]
		for x := 0; x < len(row); x += size {
			copy(row[x:x+size], from[at*size:])
			at += t.right
		}
	}
}
