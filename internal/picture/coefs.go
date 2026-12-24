package picture

// Coefs is a picture taken apart into the waves a JPEG stores: for every square
// of 8 by 8 pixels, how much there is of each of 64 waves. Taken apart once,
// because that is the slow half of writing a JPEG and does not depend on the
// quality.
type Coefs struct {
	W, H int
	// parts are the plane of light and the two of colour, or the one alone.
	parts []plane
}

// plane is one plane as blocks. Each block is 64 numbers in the order they are
// written, a sixteenth of a step each, so rounding here is lost in the rounding
// every quality does.
type plane struct {
	// across and down are the blocks written, and wide and tall the ones that
	// hold a pixel of the picture. A JPEG with half size colour is written in
	// squares of 16, so it may have a row or a column more than it needs.
	across, down int
	// each is how many blocks of this plane one square of the file holds, each
	// way: 2 for the light of a picture with half size colour, otherwise 1.
	each   int
	blocks []int16
}

func (p plane) block(x, y int) []int16 {
	at := (y*p.across + x) * 64
	return p.blocks[at : at+64 : at+64]
}

// fine is how many steps of a stored number make one of a JPEG.
const fine = 16

// zigzag is the order the 64 numbers of a block are written in, from the
// slowest wave to the fastest (ITU-T T.81, figure A.6).
var zigzag = [64]uint8{
	0, 1, 8, 16, 9, 2, 3, 10, 17, 24, 32, 25, 18, 11, 4, 5,
	12, 19, 26, 33, 40, 48, 41, 34, 27, 20, 13, 6, 7, 14, 21, 28,
	35, 42, 49, 56, 57, 50, 43, 36, 29, 22, 15, 23, 30, 37, 44, 51,
	58, 59, 52, 45, 38, 31, 39, 46, 53, 60, 61, 54, 47, 55, 62, 63,
}

// Apart takes a picture apart.
func Apart(p *Planes) *Coefs {
	c := &Coefs{W: p.W, H: p.H}
	square := 8
	if p.Half {
		square = 16
	}
	mx, my := (p.W+square-1)/square, (p.H+square-1)/square
	c.parts = append(c.parts, planeApart(p.Y, p.W, p.H, mx, my, square/8))
	if p.Cb != nil {
		cw, ch := p.ColourSize()
		c.parts = append(c.parts, planeApart(p.Cb, cw, ch, mx, my, 1), planeApart(p.Cr, cw, ch, mx, my, 1))
	}
	return c
}

func planeApart(pix []uint8, w, h, mx, my, each int) plane {
	out := plane{across: mx * each, down: my * each, each: each}
	out.blocks = make([]int16, out.across*out.down*64)
	var square [64]float32
	for n := range out.down * out.across {
		bx, by := n%out.across, n/out.across
		squareAt(pix, w, h, bx, by, &square)
		forward(&square)
		block := out.block(bx, by)
		for i, z := range zigzag {
			block[i] = int16(nearest(square[z] * undo[z]))
		}
	}
	return out
}

// squareAt takes a square out of a plane. Past the edge the last pixel goes on.
func squareAt(pix []uint8, w, h, bx, by int, square *[64]float32) {
	for y := range 8 {
		row := pix[min(by*8+y, h-1)*w:][:w]
		for x := range 8 {
			square[y*8+x] = float32(row[min(bx*8+x, w-1)]) - 128
		}
	}
}

// undo takes the factors forward leaves in its answer back out, and goes to
// sixteenths of a step.
var undo = func() (out [64]float32) {
	// cos(k*pi/16) * sqrt(2), and 1 for the first.
	left := [8]float64{1, 1.387039845, 1.306562965, 1.175875602, 1, 0.785694958, 0.541196100, 0.275899379}
	for v := range 8 {
		for u := range 8 {
			out[v*8+u] = float32(fine / (left[v] * left[u] * 8))
		}
	}
	return out
}()

// forward is the discrete cosine transform of a square, in place, by the method
// of Arai, Agui and Nakajima: five multiplications a row instead of sixty four,
// with a factor left in every answer that undo takes out.
func forward(s *[64]float32) {
	for i := 0; i < 64; i += 8 {
		forwardEight(s, i, 1)
	}
	for i := range 8 {
		forwardEight(s, i, 8)
	}
}

func forwardEight(s *[64]float32, at, step int) {
	d := func(i int) *float32 { return &s[(at+i*step)&63] }
	a0, a7 := *d(0)+*d(7), *d(0)-*d(7)
	a1, a6 := *d(1)+*d(6), *d(1)-*d(6)
	a2, a5 := *d(2)+*d(5), *d(2)-*d(5)
	a3, a4 := *d(3)+*d(4), *d(3)-*d(4)

	b0, b3 := a0+a3, a0-a3
	b1, b2 := a1+a2, a1-a2
	*d(0), *d(4) = b0+b1, b0-b1
	z := (b2 + b3) * 0.707106781
	*d(2), *d(6) = b3+z, b3-z

	c0, c1, c2 := a4+a5, a5+a6, a6+a7
	z5 := (c0 - c2) * 0.382683433
	z2, z4 := 0.541196100*c0+z5, 1.306562965*c2+z5
	z3 := c1 * 0.707106781
	z11, z13 := a7+z3, a7-z3
	*d(5), *d(3) = z13+z2, z13-z2
	*d(1), *d(7) = z11+z4, z11-z4
}
