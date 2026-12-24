package dicom

import (
	"bufio"
	"context"
	"io"
	"math/bits"
)

// Lossless JPEG is process 14 of the JPEG standard (ITU T.81 annex H), the
// compression most DICOM archives keep their pictures in. The library of Go
// writes the other kind, which changes the picture, so this one is written here:
// every value is told as its difference from the one to its left.

// jpegLengths is how many codes there are of every length from one bit up, and
// the codes stand for the numbers from nought to sixteen in their order. It is
// the table the standard suggests, longer by the five numbers that a picture of
// more than eight bits needs.
var jpegLengths = [16]byte{0, 1, 5, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 0}

const jpegSymbols = 17

// jpegCode is one code and how many bits it has.
type jpegCode struct {
	code uint32
	size int
}

var jpegCodes = func() (codes [jpegSymbols]jpegCode) {
	next, symbol := uint32(0), 0
	for i, n := range jpegLengths {
		for range n {
			codes[symbol] = jpegCode{next, i + 1}
			next++
			symbol++
		}
		next <<= 1
	}
	return codes
}()

// writeLosslessJPEG writes one frame as a JPEG file of its own.
func writeLosslessJPEG(ctx context.Context, w io.Writer, f frame) error {
	out := bitWriter{b: bufio.NewWriterSize(w, 1<<15)}
	_, _ = out.b.Write(jpegHead(f))
	row, above := make([]uint16, f.perRow()), make([]uint16, f.perRow())
	// The first row has none above it, and its first pixel is guessed to be in
	// the middle.
	for x := range f.samples() {
		above[x] = 1 << (f.stored - 1)
	}
	for y := range f.rows {
		if y%64 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		f.values(row, y)
		out.row(row, above[:f.samples()])
		row, above = above, row
	}
	out.close()
	_, _ = out.b.Write([]byte{0xFF, 0xD9})
	return out.b.Flush()
}

// mostLosslessJPEG is a frame of one pixel whose every value has the longest
// code and whose every byte has a zero after it. How far a value is from the
// guess follows the seed, and the smallest size of a file may not.
func mostLosslessJPEG(f frame) int64 {
	values := f.samples() * (jpegCodes[f.stored].size + f.stored)
	return int64(len(jpegHead(f)) + 2*((values+7)/8) + 2)
}

// jpegHead is everything in front of the values: the codes, the size of the
// picture and the start of its only scan, which has all colours together.
func jpegHead(f frame) []byte {
	n := byte(f.samples())
	head := []byte{0xFF, 0xD8, 0xFF, 0xC4, 0, byte(3 + len(jpegLengths) + jpegSymbols), 0}
	head = append(head, jpegLengths[:]...)
	for s := range byte(jpegSymbols) {
		head = append(head, s)
	}
	head = append(head, 0xFF, 0xC3, 0, 8+3*n, byte(f.stored), byte(f.rows>>8), byte(f.rows), byte(f.columns>>8), byte(f.columns), n)
	for c := range n {
		head = append(head, c+1, 0x11, 0)
	}
	head = append(head, 0xFF, 0xDA, 0, 6+2*n, n)
	for c := range n {
		head = append(head, c+1, 0)
	}
	// Each value is guessed from the one to its left, and none is shifted.
	return append(head, 1, 0, 0)
}

// bitWriter gathers codes into bytes. What b could not write it keeps and says
// when it is flushed, so no call here asks.
type bitWriter struct {
	b    *bufio.Writer
	held uint64
	size int
}

// row writes a row, each value as its difference from the one to its left and
// those of the first pixel from the ones above.
func (w *bitWriter) row(row, above []uint16) {
	for x, v := range row {
		guess := row[max(x-len(above), 0)]
		if x < len(above) {
			guess = above[x]
		}
		w.difference(int(v) - int(guess))
	}
}

// difference writes how many bits a difference has, and then those bits. A
// negative one is written less by one, which is how a reader tells it apart.
func (w *bitWriter) difference(d int) {
	size := bits.Len(uint(max(d, -d)))
	if d < 0 {
		d--
	}
	c := jpegCodes[size]
	w.put(c.code, c.size)
	w.put(uint32(d)&(1<<size-1), size)
}

func (w *bitWriter) put(v uint32, size int) {
	w.held = w.held<<size | uint64(v)
	for w.size += size; w.size >= 8; w.size -= 8 {
		c := byte(w.held >> (w.size - 8))
		_ = w.b.WriteByte(c)
		if c == 0xFF {
			// A zero after it says that this is a value and not a marker.
			_ = w.b.WriteByte(0)
		}
	}
}

// close fills the last byte up with ones.
func (w *bitWriter) close() {
	if w.size > 0 {
		w.put(1<<(8-w.size)-1, 8-w.size)
	}
}
