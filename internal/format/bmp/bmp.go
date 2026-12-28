// Package bmp generates BMP images.
//
// The first uncompressed image format, and that changes what the generator
// has to do. In PNG the encoder decides the size and a padding chunk makes up
// whatever difference is left. Here the size follows from the dimensions by
// plain arithmetic, so the picture itself can be made to fill the request and
// the padding only settles the last few bytes of a row.
//
// That is not a detail of taste. A tester who opens a 10 MB BMP expects to
// see a picture worth 10 MB, not a thumbnail followed by ten megabytes of
// filler nobody can see.
package bmp

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagedim"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagelabel"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/pixels"
)

const (
	generatorVersion = "1"

	// fileHeader is BITMAPFILEHEADER: the two signature bytes, the file size,
	// two reserved fields and the offset where the pixels start.
	fileHeader = 14
	// infoHeader is BITMAPINFOHEADER, the 40 byte variant every reader
	// understands. Later variants exist and none of them buys us anything.
	infoHeader = 40
	// headers is what stands before the padding gap.
	headers = fileHeader + infoHeader

	// bitsPerPixel is 24, three bytes per pixel with no palette and no alpha.
	// The most widely readable shape a BMP has.
	bitsPerPixel = 24

	maxDimension = 20000

	// A BMP declares its own size in a four byte unsigned field, so the file
	// cannot pass 4 GiB whatever we do. Reasoned from the format, not
	// measured - a file that size will not fit on the machine this was
	// written on.
	maxFileBytes = 1<<32 - 1
)

func init() {
	format.Register(format.Descriptor{
		ID:          "bmp",
		Name:        "Windows Bitmap",
		Extension:   ".bmp",
		MediaType:   "image/bmp", // IANA, RFC 7903
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		// The smallest BMP this generator can produce: one pixel, whose row
		// is rounded up to four bytes.
		MinBytes: format.Fixed(headers + int64(stride(1))),

		Padding: format.PaddingChannel{
			// Measured against five independent readers - Pillow, the Windows
			// Imaging Component, GDI+, exiftool and ffprobe - at every size
			// from one byte to 100 MiB, odd sizes included. All five read the
			// image and return identical pixels.
			//
			// This is the one place the format itself sets aside: bfOffBits
			// says where the pixels begin, so anything between the header and
			// that offset is space the file describes rather than space it
			// keeps quiet about. Bytes after the pixel data are also accepted
			// by all five, but no field mentions them.
			Name:     "the gap between the header and the pixel data",
			Where:    format.PlacementInside,
			Capacity: maxFileBytes,
		},
		Label:  format.LabelVisible,
		Oracle: "pillow",
		Properties: []format.Property{
			imagedim.Width(imagedim.Side{Largest: maxDimension,
				Detail: "How wide the picture is. Left out, the picture is sized to fill the bytes you asked for."}),
			imagedim.Height(imagedim.Side{Largest: maxDimension,
				Detail: "How tall the picture is. Left out, the picture is sized to fill the bytes you asked for."}),
		},
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

type memo struct {
	width, height int
	seed          uint64
	label         string
	// gap is how many bytes sit between the header and the pixel data.
	gap int64
	// back is how many bytes of padding follow the pixels, only in a file
	// laid out for a cut (splitForACut).
	back int64
}

// stride is how many bytes one row takes. A BMP rounds every row up to a
// multiple of four, so a picture 3 pixels wide costs 12 bytes a row and not 9.
func stride(width int) int64 { return int64(width*pixels.Samples+3) / 4 * 4 }

// stored is the arithmetic of a BMP: its headers, and rows of stride bytes.
var stored = pixels.Stored{ID: "bmp", Around: headers, Pixel: pixels.Samples, Row: stride, Longest: maxDimension}

func (generator) Plan(r format.Request) (format.Plan, error) {
	label := ""
	if r.Label {
		label = r.PictureLabel("bmp")
	}

	w, h, err := stored.Choose(r)
	if err != nil {
		return format.Plan{}, err
	}

	bare := headers + stored.Bytes(w, h)
	if r.Bytes < bare {
		return format.Plan{}, &format.BelowMinimumError{
			Format:    "BMP",
			Requested: r.Bytes,
			Minimum:   bare,
			Reason:    core.Says("format.AXPictureIsBOf", "a %dx%d picture is %d B of pixels once each row is rounded up to four bytes, and the %d B header sits in front of it", core.A("W", w), core.A("H", h), core.A("PixelBytes", stored.Bytes(w, h)), core.A("Headers", headers)),
			Hint:      core.Says("format.AskForBOrMoreOr2", "Ask for %d B or more, or set a smaller width and height", core.A("Bare", bare)),
		}
	}
	if r.Bytes > maxFileBytes {
		return format.Plan{}, &format.AboveMaximumError{
			Format:    "BMP",
			Requested: r.Bytes,
			Maximum:   maxFileBytes,
			Reason:    core.Says("format.ABMPStatesItsOwnSize", "a BMP states its own size in a four byte field, so the format cannot describe a file this large"),
			Hint:      core.Says("format.AskFor4GiBOrLess", "Ask for 4 GiB or less, or pick a format with no size field of its own such as gif."),
		}
	}

	m := memo{width: w, height: h, seed: r.Seed, label: label, gap: r.Bytes - bare}
	if r.CutAt > 0 {
		splitForACut(&m, r.Bytes, r.CutAt)
	}

	p := format.Plan{
		Bytes:       r.Bytes,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties: map[string]any{
			"width":       w,
			"height":      h,
			"bit_depth":   bitsPerPixel,
			"compression": "none",
			"row_order":   "bottom-up",
		},
	}

	imagelabel.Tell(&p, label, w, h)
	p.Memo = m
	return p, nil
}

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok {
		return core.Defect(fmt.Errorf("bmp: the plan was not produced by this generator"))
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// The map, all of it known from the plan: the two headers, the gap that
	// makes up the size, and the pixels. The gap stands BEFORE the pixels,
	// and in a file laid out for a cut the rest of the padding behind them.
	body := stored.Bytes(m.width, m.height)
	format.Mark(w, format.RoleStructure, 0, headers)
	format.Mark(w, format.RolePadding, headers, m.gap)
	format.Mark(w, format.RoleContent, headers+m.gap, body)
	format.Mark(w, format.RolePadding, headers+m.gap+body, m.back)

	if err := writeHeaders(w, m, p.Bytes); err != nil {
		return err
	}
	if err := core.WriteRandomBE(ctx, w, m.seed, m.gap); err != nil {
		return err
	}
	picture := pixels.RowsOf(m.width, m.height, m.seed, m.label)
	if err := picture.Write(ctx, w, pixels.Order{Stride: int(stride(m.width)), FromTheFoot: true}); err != nil {
		return err
	}
	return core.WriteRandomBE(ctx, w, m.seed+1, m.back)
}

func writeHeaders(w io.Writer, m memo, total int64) error {
	var head [headers]byte
	head[0], head[1] = 'B', 'M'
	binary.LittleEndian.PutUint32(head[2:6], uint32(total))
	// Two reserved fields stay zero.
	binary.LittleEndian.PutUint32(head[10:14], uint32(headers+m.gap))

	info := head[fileHeader:]
	binary.LittleEndian.PutUint32(info[0:4], infoHeader)
	binary.LittleEndian.PutUint32(info[4:8], uint32(int32(m.width)))
	binary.LittleEndian.PutUint32(info[8:12], uint32(int32(m.height)))
	binary.LittleEndian.PutUint16(info[12:14], 1)
	binary.LittleEndian.PutUint16(info[14:16], bitsPerPixel)
	// Compression stays zero, which means none.
	binary.LittleEndian.PutUint32(info[20:24], uint32(stored.Bytes(m.width, m.height)))
	// 2835 pixels per metre is 72 dpi, what most tools write.
	binary.LittleEndian.PutUint32(info[24:28], 2835)
	binary.LittleEndian.PutUint32(info[28:32], 2835)
	// No palette, so the last two fields stay zero.

	_, err := w.Write(head[:])
	return err
}
