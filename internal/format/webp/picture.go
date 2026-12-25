// The pixels: what the picture shows and how a row of it reaches the coder.
//
// Split out of webp.go on 2026-08-29, when the format crossed the line count
// this project crowds against. The three files are three jobs - the container
// and the size arithmetic, this one, and the bitstream in vp8l.go.
package webp

import (
	"context"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/format/pixels"
)

// writePicture codes the picture straight into w and reports how many bytes it
// handed over.
//
// Nothing but one row and the label band is held: the bit writer drains into w
// as it fills, so a request for gigabytes costs the same memory as a small one.
func writePicture(ctx context.Context, w io.Writer, m memo) (int64, error) {
	picture := pixels.RowsOf(m.width, m.height, m.seed, m.label)
	row := make([]byte, m.width*samplesPerPixel)
	bw := newBitWriter(w)
	var stopped error
	writeStream(bw, m.width, m.height, func(y int) []byte {
		if y%64 == 0 && stopped == nil {
			stopped = interrupted(ctx)
		}
		// A file that cannot be written any more, on a full disk say, needs no
		// more rows: until 2026-12-25 the picture was coded to its end first.
		if stopped != nil || bw.err != nil {
			return nil
		}
		picture.RGB(row, y)
		return row
	})
	written, err := bw.flush()
	if stopped != nil {
		return written, stopped
	}
	return written, err
}

// interrupted reports a cancelled run, and exists so the row callback stays two
// levels deep rather than three. This project counts how many functions nest
// that far and the count is meant to fall.
func interrupted(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
