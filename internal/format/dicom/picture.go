package dicom

import (
	"context"
	"encoding/binary"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/pixels"
)

// frame is one picture of a file, a row at a time.
type frame struct {
	kind
	columns, rows int
	picture       pixels.Rows
	// rgb is a row of the test picture before it becomes values.
	rgb []byte
}

func frameOf(k kind, columns, rows int, seed uint64, label string) frame {
	return frame{kind: k, columns: columns, rows: rows, picture: pixels.RowsOf(columns, rows, seed, label), rgb: make([]byte, columns*pixels.Samples)}
}

// values puts row y into dst, a value for every sample. Gray is the three
// colours of the test picture together, so the label stays as readable as it is
// in a PNG.
func (f frame) values(dst []uint16, y int) {
	f.picture.RGB(f.rgb, y)
	if f.colour {
		for i, c := range f.rgb {
			dst[i] = uint16(c)
		}
		return
	}
	const white = 3 * 255
	highest := 1<<f.stored - 1
	for x := range f.columns {
		at := x * pixels.Samples
		v := (int(f.rgb[at]) + int(f.rgb[at+1]) + int(f.rgb[at+2])) * highest / white
		if f.inverted {
			v = highest - v
		}
		dst[x] = uint16(v)
	}
}

// perRow is how many values a row has.
func (f frame) perRow() int { return f.columns * f.samples() }

// appendRow adds a row the way the file holds it, one byte a value or two.
func (f frame) appendRow(dst []byte, row []uint16, order binary.AppendByteOrder) []byte {
	if f.width() == 1 {
		for _, v := range row {
			dst = append(dst, byte(v))
		}
		return dst
	}
	for _, v := range row {
		dst = order.AppendUint16(dst, v)
	}
	return dst
}

// writePlain writes the pixels as they are, in the order of bytes of the file.
func (f frame) writePlain(ctx context.Context, w io.Writer, s syntax) error {
	row := make([]uint16, f.perRow())
	out := make([]byte, 0, len(row)*f.width())
	for y := range f.rows {
		if y%64 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		f.values(row, y)
		out = f.appendRow(out[:0], row, s.order)
		if _, err := w.Write(out); err != nil {
			return err
		}
	}
	return nil
}

// compressor writes one frame compressed.
type compressor func(ctx context.Context, w io.Writer, f frame) error

// packed is how many bytes a frame takes once it is compressed.
func packed(ctx context.Context, s syntax, f frame) (int64, error) {
	var n core.Counter
	err := s.compress(ctx, &n, f)
	return n.N, err
}

// rleHeader is the sixteen numbers in front of a frame: how many planes it has
// and where each of them begins.
const rleHeader = 64

// writeRLE writes a frame the way PS3.5 annex G says: one plane for every byte
// of a pixel, the upper byte first, each of them packed a row at a time. Where a
// plane begins is known only once the ones before it are packed, so every plane
// is packed twice and never held.
func writeRLE(ctx context.Context, w io.Writer, f frame) error {
	planes := f.samples() * f.width()
	head := make([]byte, 0, rleHeader)
	head = binary.LittleEndian.AppendUint32(head, uint32(planes))
	at := uint32(rleHeader)
	for p := range planes {
		head = binary.LittleEndian.AppendUint32(head, at)
		var n core.Counter
		if err := f.writePlane(ctx, &n, p); err != nil {
			return err
		}
		at += uint32(n.N)
	}
	if err := core.WriteAll(w, head[:rleHeader]); err != nil {
		return err
	}
	for p := range planes {
		if err := f.writePlane(ctx, w, p); err != nil {
			return err
		}
	}
	return nil
}

// mostRLE is a frame of one pixel: every plane is one byte and its mark.
func mostRLE(f frame) int64 { return rleHeader + 2*int64(f.samples()*f.width()) }

// writePlane writes one packed plane, with a zero after it when its length is
// odd.
func (f frame) writePlane(ctx context.Context, w io.Writer, plane int) error {
	sample, shift := plane/f.width(), 8*(f.width()-1-plane%f.width())
	row, bytes := make([]uint16, f.perRow()), make([]byte, f.columns)
	var out []byte
	odd := false
	for y := range f.rows {
		if y%64 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		f.values(row, y)
		for x := range bytes {
			bytes[x] = byte(row[x*f.samples()+sample] >> shift)
		}
		out = appendPacked(out[:0], bytes)
		odd = odd != (len(out)%2 == 1)
		if _, err := w.Write(out); err != nil {
			return err
		}
	}
	if odd {
		return core.WriteAll(w, []byte{0})
	}
	return nil
}

// mostPacked is the longest run and the longest text one mark stands for.
const mostPacked = 128

// appendPacked packs one row: a byte repeated three times or more is a mark and
// the byte, and everything between two such runs a mark and the bytes.
func appendPacked(dst, row []byte) []byte {
	for start := 0; start < len(row); {
		run := runAt(row, start)
		if run >= 3 {
			dst = append(dst, byte(257-run), row[start])
			start += run
			continue
		}
		end := start
		for end < len(row) && end-start < mostPacked && runAt(row, end) < 3 {
			end++
		}
		dst = append(append(dst, byte(end-start-1)), row[start:end]...)
		start = end
	}
	return dst
}

// runAt is how many times the byte at this place is repeated.
func runAt(row []byte, at int) int {
	n := 1
	for at+n < len(row) && n < mostPacked && row[at+n] == row[at] {
		n++
	}
	return n
}
