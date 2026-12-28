// Package png generates PNG images.
//
// The first compressed format, and the first time the output size does not
// follow from the content. What lands on disk is whatever deflate decides,
// so the exact size comes from a padding chunk that makes up the difference.
package png

import (
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	stdpng "image/png"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagedim"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/placeholder"
)

const (
	generatorVersion = "1"

	// chunkOverhead is what a PNG chunk costs beyond its data: four bytes of
	// length, four of type, four of CRC.
	chunkOverhead = 12

	// iendSize is the size of the closing chunk, which is always last and
	// always empty.
	iendSize = 12

	// headSize is the signature and the header chunk, which are always first
	// and always this long: eight bytes, and a chunk of thirteen.
	headSize = 8 + chunkOverhead + 13

	// paddingChunk is a private ancillary chunk.
	//
	// The naming rules carry meaning. Lower case first letter means ancillary,
	// so a decoder may skip it. Lower case second means private, so it is
	// ours and no standard assigns it. Upper case third is reserved and must
	// stay upper case. Lower case fourth means safe to copy.
	//
	// Measured against five independent decoders - Pillow, FFmpeg, Tcl/Tk,
	// the Windows Imaging Component and exiftool. All five read the image and
	// return identical pixels. A tEXt chunk in the same position also works,
	// but exiftool reports "Text/EXIF chunk(s) found after PNG IDAT" for it,
	// and a warning is exactly what makes a tester think the generator is
	// broken. A private chunk draws no comment from any of the five.
	paddingChunk = "tfGp"

	// defaultWidth and defaultHeight are used when the recipe names no size
	// for the picture. Small enough that encoding costs little, large enough
	// that the label is readable.
	defaultWidth  = 640
	defaultHeight = 480

	maxDimension = 20000

	// The picture is built in memory as one buffer and encoded twice, once
	// while planning and once while writing. Measured: 10000x10000 peaks at
	// 1.17 GB and 20000x20000 at 4.65 GB, which is enough to end a run on an
	// ordinary machine.
	//
	// The documented range reaches 8K, which is 33 megapixels, and shapes
	// such as 1x10000. This budget covers both with room to spare and refuses
	// what would otherwise be an out of memory error with no explanation.
	maxPixels = 40_000_000

	// A chunk carries its length in four bytes and the format caps it at
	// 2^31-1. Beyond that the padding would need several chunks.
	maxChunkData = 1<<31 - 1
)

func init() {
	format.Register(format.Descriptor{
		ID:          "png",
		Name:        "Portable Network Graphics",
		Extension:   ".png",
		MediaType:   "image/png", // IANA, W3C
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		// The smallest PNG this generator can produce - a one pixel picture
		// plus the closing chunk. Measured rather than guessed, and a test
		// keeps this number honest.
		MinBytes: format.WorkedOut(minimumBytes),

		Padding: format.PaddingChannel{
			Name:     "private ancillary chunk before IEND",
			Where:    format.PlacementEnd,
			Capacity: maxChunkData,
		},
		Label:  format.LabelVisible,
		Oracle: "pillow",
		Properties: append([]format.Property{
			imagedim.Width(imagedim.Side{Largest: maxDimension,
				Detail: "How wide the picture is. Left out, a size is chosen that fits the bytes you asked for."}),
			imagedim.Height(imagedim.Side{Largest: maxDimension,
				Detail: "How tall the picture is. Left out, a size is chosen that fits the bytes you asked for."}),
		}, placeholder.Properties()...),
		JointLimits: []format.JointLimit{{
			Of: "width", By: "height", Max: maxPixels,
			Unit: "megapixels", Per: 1_000_000, Base: "pixels",
			Why: "the picture is held in memory while it is encoded",
		}},
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

type memo struct {
	placeholder.Shown
	// body is the number of bytes the encoded picture takes before the closing
	// chunk. Worked out during planning so that a size this format cannot
	// reach is refused before any file exists, or format.Unmeasured where that
	// could change nothing (see ladderCeiling).
	body int64
	// cutAt is where a damage will cut the file, zero when nothing does
	// (format.Request.CutAt).
	cutAt int64
}

func (generator) Plan(r format.Request) (format.Plan, error) {
	look, err := placeholder.Read("png", r.Properties)
	if err != nil {
		return format.Plan{}, err
	}
	label := ""
	if r.Label {
		label = r.PictureLabel("png")
	}

	m, err := chooseSize(r, label, look)
	if err != nil {
		return format.Plan{}, err
	}
	m.cutAt = r.CutAt
	w, h := m.Width, m.Height
	if err := m.reaches(r); err != nil {
		return format.Plan{}, err
	}

	p := format.Plan{
		Bytes:       r.Bytes,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties: map[string]any{
			"width":       w,
			"height":      h,
			"colour_type": "rgba",
			"bit_depth":   8,
			"interlaced":  false,
		},
	}

	m.Tell(&p)
	p.Memo = m
	p.Holds = holdsPerPixel * int64(w) * int64(h)
	return p, nil
}

// reaches refuses a size this picture cannot reach.
func (m memo) reaches(r format.Request) error {
	w, h := m.Width, m.Height
	// What the picture takes on its own, closing chunk included.
	bare := m.body + iendSize

	switch {
	case m.body == format.Unmeasured:
		// The fast path in chooseSize already established that this request is
		// far above the largest rung and that one chunk can carry the padding,
		// so all three refusals below are unreachable.
		return nil

	case r.Bytes == bare:
		// The picture lands exactly on the requested size. No padding chunk.
		return nil

	case r.Bytes < bare:
		return &format.BelowMinimumError{
			Format:    "PNG",
			Requested: r.Bytes,
			Minimum:   bare,
			Reason:    core.Says("format.AXPictureAlreadyEncodesTo", "a %dx%d picture already encodes to that much before any padding", core.A("Width", w), core.A("Height", h)),
			Hint:      core.Says("format.AskForBOrMoreOr2", "Ask for %d B or more, or set a smaller width and height", core.A("Bare", bare)),
		}

	case r.Bytes < bare+chunkOverhead:
		// Between the two lies a gap of eleven byte counts that no
		// combination of chunks can hit, because the smallest chunk that
		// exists is an empty one and it costs twelve bytes.
		return &format.BelowMinimumError{
			Format:    "PNG",
			Requested: r.Bytes,
			Minimum:   bare + chunkOverhead,
			Reason:    core.Says("format.AXPictureEncodesToExactly2", "a %dx%d picture encodes to exactly %d B, and the padding chunk that makes up any difference costs %d B on its own, so nothing between those two is reachable", core.A("W", w), core.A("H", h), core.A("Bare", bare), core.A("ChunkOverhead", chunkOverhead)),
			Hint:      core.Says("format.AskForExactlyBOrFor", "Ask for exactly %d B or for %d B or more.", core.A("Bare", bare), core.A("Bare2", bare+chunkOverhead)),
		}

	case !takes(r.Bytes - bare):
		return &format.AboveMaximumError{
			Format:    "PNG",
			Requested: r.Bytes,
			// The ceiling is what this generator can reach at these
			// dimensions, not a property of PNG: a larger picture carries
			// more of the size itself and lifts it. Stating it as the
			// reachable total rather than as the chunk limit is what makes
			// the hint below something a person can act on.
			Maximum: bare + chunkOverhead + maxChunkData,
			Reason:  core.Says("format.ThePaddingNeededIsLargerThan", "the padding needed is larger than one chunk can carry, and this generator writes only one"),
			Hint:    core.Says("format.AskForASmallerSizeOr", "Ask for a smaller size, or set larger dimensions so the picture itself carries more of it."),
		}
	}
	return nil
}

// holdsPerPixel is what writing one of these holds at once for each pixel of
// the picture, for the memory setting (format.Plan.Holds) - the picture the
// encoder reads, and its buffers.
//
// Measured on 2026-10-27 with tools/probes/peakmem: eight files written by
// eight writers against the same eight by one, two rounds, the difference
// shared out over the seven extra writers. 2.9 and 3.0 B a pixel at 2000x1250,
// 2.5 and 3.5 at 4000x2500. Five covers both with room, because a number under
// the truth lets the writers past the setting and one over it only makes them
// wait.
const holdsPerPixel = 5

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok {
		return core.Defect(fmt.Errorf("png: the plan was not produced by this generator"))
	}
	return closed(m.Shown).Write(ctx, w, p.Bytes, m.body, m.cutAt)
}

// closed is how this format is written: the picture's chunks are the content,
// their headers and checksums with them, and one ancillary chunk in front of
// IEND is the padding.
//
// For a cut one goes in front of the picture too. Before the picture and behind
// it are both places PNG allows an ancillary chunk - only the gap between two
// IDAT chunks is not. Pillow, FFmpeg and the Windows Imaging Component return
// the same pixels either way, and Tk and GDI+ read the picture
// (docs/TRUNCATE-2026-11-11.md section 7.3).
func closed(m placeholder.Shown) format.Closed {
	return format.Closed{
		ID:      "png",
		Head:    headSize,
		Closing: iendSize,
		Encode:  func(w io.Writer) error { return encode(w, m) },
		Closes: func(tail []byte) error {
			if string(tail[4:8]) != "IEND" {
				return core.Defect(fmt.Errorf("png: the encoded stream does not end with IEND"))
			}
			return nil
		},
		Takes: takes,
		Pad: func(ctx context.Context, w io.Writer, n int64) error {
			return writePaddingChunk(ctx, w, paddingChunk, m.Seed, n-chunkOverhead)
		},
		Front: func(pad, picture, cutAt, whole int64) int64 {
			return format.SplitFront(pad, headSize, picture, cutAt, whole, chunkOverhead)
		},
	}
}

// takes is whether one padding chunk can be n bytes long, all of it counted.
func takes(n int64) bool { return n >= chunkOverhead && n-chunkOverhead <= maxChunkData }

// ladderCeiling is the most the largest rung has ever been seen to encode to,
// with room to spare. It is only ever used to decide that a request is far
// enough above the ladder that no search is needed, so being generous costs a
// few sizes their fast path and being wrong costs nothing silently - a picture
// larger than this simply leaves less padding, and the writer would refuse
// rather than produce a wrong file.
//
// Measured 2026-09-06 over ten seeds with the label both on and off: 5456 B at
// the smallest and 5808 B at the largest, a spread of 352 B. The gradient
// compresses about 210 to 1, so the number is nowhere near the 1229280 B that
// an incompressible 640x480 picture would take.
//
// TestTheLadderCeilingIsAboveEveryPictureTheTopRungMakes sweeps it rather than
// trusting this comment.
const ladderCeiling = 16384

// sizeLadder is tried from the largest down when the recipe names no picture
// size. The first rung that leaves room for the padding chunk wins, so a
// small file gets a small picture instead of being refused.
var sizeLadder = [][2]int{
	{640, 480}, {320, 240}, {160, 120}, {80, 60},
	{40, 30}, {20, 15}, {8, 6}, {4, 3}, {2, 2}, {1, 1},
}

// chooseSize settles the picture size and measures what it encodes to - once
// in a walk to the smallest file, whose later rounds ask for the same picture.
//
// When the recipe names width and height, those are used and the size is
// either reachable or an error. When it does not, the ladder is walked from
// the largest rung down until one fits, which is what lets a request for a
// few hundred bytes succeed rather than being told the default picture is too
// big for it.
func chooseSize(r format.Request, label string, look placeholder.Settings) (memo, error) {
	at := func(w, h int) memo {
		return memo{Shown: look.Show(r, label, w, h)}
	}
	_, wSet := r.Properties["width"]
	_, hSet := r.Properties["height"]

	if wSet || hSet {
		w, h, err := imagedim.Sides("png", r.Properties, maxDimension, defaultWidth, defaultHeight)
		if err != nil {
			return memo{}, err
		}
		m := at(w, h)
		body, err := format.Measure(r.Measured, m.Shown, encodedBodySize)
		if err != nil {
			return memo{}, err
		}
		m.body = body
		return m, nil
	}

	// Planning does not have to encode the picture to know which rung wins.
	//
	// The ladder is walked from the largest rung down and the first one that
	// fits is taken, so for any request comfortably above what the largest rung
	// encodes to, the answer is the largest rung and encoding only confirms it.
	// That confirmation was 38 to 53% of a PNG run - a whole encode, thrown
	// away, so that the writer could do it again (P7 in the 2026-09-05
	// performance review).
	//
	// This is a fast path and NOT a change of answer. It fires only where the
	// rung is already settled, so the bytes are the ones the slow path below
	// produces. Everything near a rung boundary still encodes and still gets
	// the exact number.
	//
	// The second condition keeps the refusal above the chunk limit exact.
	// Padding is r.Bytes minus the picture and the overheads, so it is largest
	// when the picture is smallest, and a picture is never smaller than
	// nothing. Bounding it that way costs a fallback to the slow path for a
	// sliver of sizes just under two gigabytes and keeps the refusal honest.
	//
	// A placeholder takes the slow path. ladderCeiling was measured on the
	// test pattern, and a placeholder's text and guides are not that picture.
	if !look.Placeholder() && r.Bytes >= ladderCeiling+iendSize+chunkOverhead &&
		r.Bytes-iendSize-chunkOverhead <= maxChunkData {
		rung := sizeLadder[0]
		m := at(rung[0], rung[1])
		m.body = format.Unmeasured
		return m, nil
	}

	var smallest memo
	for _, rung := range sizeLadder {
		m := at(rung[0], rung[1])
		body, err := format.Measure(r.Measured, m.Shown, encodedBodySize)
		if err != nil {
			return memo{}, err
		}
		m.body = body
		smallest = m

		bare := body + iendSize
		if r.Bytes == bare || r.Bytes >= bare+chunkOverhead {
			return m, nil
		}
	}
	// Nothing fitted, not even one pixel. The caller turns this into the
	// error that names the minimum.
	return smallest, nil
}

func encode(w io.Writer, m placeholder.Shown) error {
	enc := stdpng.Encoder{CompressionLevel: stdpng.DefaultCompression}
	return enc.Encode(w, m.Picture())
}

// encodedBodySize is how many bytes the picture takes before the closing
// chunk. Encoding once during planning is what lets a size this format cannot
// reach be refused before any file exists.
//
// Measured cost: a 3840x2160 gradient encodes in about 176 ms, so this
// doubles that for pictures of that size. At the default 640x480 it is a
// couple of milliseconds. Nothing is held in memory - the bytes are counted
// and dropped.
func encodedBodySize(m placeholder.Shown) (int64, error) {
	return closed(m).Body()
}

// minimumBytes is the smallest file this generator can produce: a one pixel
// picture with no label and no padding chunk.
// It panics rather than returning a number nobody measured.
//
// This used to answer 1<<62 on any failure, on the reasoning that refusing
// every size is safer than declaring a wrong minimum. It is not safer, it is
// quieter: PNG would refuse every request ever made with a message about a
// minimum of 4611686018427387904 B, and nothing would say why. The same
// reasoning is written out at length on zip.minimumBytes, which named this
// exact shape as the defect it had stopped being - while two formats still
// carried it.
//
// The condition is a programming mistake rather than a runtime one: encoding
// one pixel cannot fail for any reason a person could bring about. So this
// matches format.Register, which panics on the same class, and a build that
// cannot state its own minimum fails at start rather than at every use.
func minimumBytes() int64 {
	body, err := encodedBodySize(placeholder.Shown{Width: 1, Height: 1})
	if err != nil {
		panic(fmt.Sprintf("png: the smallest picture cannot be encoded, so the minimum size of a file cannot be worked out: %v", err))
	}
	return body + iendSize
}

// writePaddingChunk emits the padding chunk without ever holding it in memory.
//
// The length is known in advance and the checksum is fed as the bytes go by,
// so a gigabyte of padding costs a 32 KiB buffer rather than a gigabyte.
// Measured before this was streamed: a 600 MiB PNG took 613 MB of memory
// while the same size of text took 42 MB.
func writePaddingChunk(ctx context.Context, w io.Writer, kind string, seed uint64, n int64) error {
	var head [8]byte
	binary.BigEndian.PutUint32(head[0:4], uint32(n))
	copy(head[4:8], kind)
	if _, err := w.Write(head[:]); err != nil {
		return err
	}

	crc := crc32.NewIEEE()
	crc.Write([]byte(kind))

	if err := core.WriteRandomBE(ctx, io.MultiWriter(crc, w), seed, n); err != nil {
		return err
	}

	var tail [4]byte
	binary.BigEndian.PutUint32(tail[:], crc.Sum32())
	_, err := w.Write(tail[:])
	return err
}
