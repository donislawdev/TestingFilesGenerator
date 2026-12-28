// Package gif generates GIF images.
//
// A compressed format, so the size of the picture is whatever LZW decides and
// the last bytes come from a padding channel - the same shape as PNG. The
// channel here is the comment extension, a block the format sets aside for
// arbitrary content. A file a damage will cut short has its padding split
// into a comment in front of the frames and one behind them, so the cut takes
// the share of the picture asked for (cut.go).
//
// It has one awkward property PNG does not, and it is measured rather than
// guessed: an empty comment costs three bytes and a comment carrying a single
// byte costs five, because a sub block pays for its own length. Sizes one,
// two and four bytes above the bare picture are therefore unreachable, and
// the generator says so instead of rounding.
//
// The picture moves, and that is the point of the format rather than a
// decoration. A GIF is the one image format here that can carry more than one
// frame, so a still one tells a tester nothing about whether the system under
// test keeps an animation, flattens it to the first frame, or re-encodes it.
// Every file therefore carries a marker that travels across the picture, and
// frames says how many steps it takes.
//
// Only the marker is redrawn. Frames after the first are small patches placed
// where the marker lands, disposed with "restore to previous" so the one
// underneath comes back and no trail is left. Measured on 2026-08-29 against
// four independent decoders - Pillow and ffmpeg compose the frames and show a
// single marker in each, the Windows Imaging Component and Chromium both count
// the frames - and against the alternative of redrawing a full width band,
// which cost 18626 B a file at 640x480 where this costs 329 B.
//
// frames: 1 asks for a single picture and takes the plain encoder, which is
// what this package wrote before animation existed. It is the way back to
// those bytes for anybody who pinned them.
package gif

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagedim"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagelabel"
)

const (
	generatorVersion = "1"

	// trailerSize is the single byte that closes a GIF data stream.
	trailerSize = 1

	// An empty comment extension is the introducer, the label, and the block
	// terminator: 0x21 0xFE 0x00.
	emptyComment = 3

	// The smallest comment that carries anything: the three bytes above plus
	// a sub block, which is its own length byte and one byte of content.
	smallestCarryingComment = 5

	// A sub block holds at most 255 bytes and pays one byte for its length,
	// so 256 bytes of file buy 255 bytes of padding.
	subBlockMax     = 255
	subBlockCost    = subBlockMax + 1
	labelBackground = 0
	labelInk        = 1
	// reservedSlots is how many palette entries the label keeps for itself.
	reservedSlots = 2
	// maxGradient is how many shades are left when the table is full.
	maxGradient = 256 - reservedSlots

	minDimension = 1
	maxDimension = 20000

	// A still GIF cannot answer the question a tester asks of one, so three
	// is the default: enough for the marker to be somewhere different every
	// time, and cheap. Measured at 640x480, three frames cost 329 B over the
	// same picture written as a single frame.
	defaultFrames = 3
	minFrames     = 1
	// Sixty frames run for just over seven seconds at the delay below. The
	// ceiling is here because every frame after the first is held in memory
	// until the file is written, not because the format minds.
	maxFrames = 60

	// frameDelay is in hundredths of a second, which is the unit the format
	// uses. Twelve is slow enough to see and fast enough that a whole cycle
	// fits in a glance.
	frameDelay = 12

	// markerSide is a fraction of the width, floored so it never vanishes and
	// capped so a huge picture does not put megabytes into every frame.
	markerDivisor = 8
	maxMarkerSide = 128

	// The picture is held in memory while it is encoded, one byte per pixel
	// plus the encoder's own working set. The same budget as PNG, which has
	// the same shape of cost.
	maxPixels = 40_000_000
)

func init() {
	format.Register(format.Descriptor{
		ID:          "gif",
		Name:        "Graphics Interchange Format",
		Extension:   ".gif",
		MediaType:   "image/gif", // IANA, RFC 2046
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		MinBytes: format.WorkedOut(minimumBytes),

		Padding: format.PaddingChannel{
			// Measured against six independent readers - Pillow, the Windows
			// Imaging Component, GDI+, exiftool, ffprobe and Tk 9.0 - at every
			// size from one byte to 100 MiB, odd sizes included. All six read
			// the image and return identical pixels, and none of them minds
			// content outside printable ASCII.
			//
			// Bytes after the closing trailer are accepted just as widely, and
			// are not used: nothing in the format describes them, while a
			// comment is a block the format put there for this.
			Name:     "the comment extension",
			Where:    format.PlacementEnd,
			Capacity: 0,
		},
		Label:  format.LabelVisible,
		Oracle: "pillow",
		Properties: []format.Property{
			imagedim.Width(imagedim.Side{Largest: maxDimension,
				Detail: "How wide the picture is. Left out, a size is chosen that fits the bytes you asked for."}),
			imagedim.Height(imagedim.Side{Largest: maxDimension,
				Detail: "How tall the picture is. Left out, a size is chosen that fits the bytes you asked for."}),
			{
				Name: "frames", Kind: format.PropertyInt,
				Min: minFrames, Max: maxFrames,
				Default: strconv.Itoa(defaultFrames),
				Detail:  "How many frames the animation has. Set it to 1 for a still picture.",
			},
		},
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

// drawing is everything the frames are drawn and encoded from, and nothing
// else. picture and encode read only this, so it is the whole of what a
// length measured in one round of a walk to the smallest file is kept under
// for the next (format.Measure).
type drawing struct {
	width, height int
	frames        int
	seed          uint64
	label         string
}

type memo struct {
	drawing
	// body is the encoded picture up to but not including the trailer, or
	// format.Unmeasured (see ladderCeiling).
	body int64
	// cutAt is where a damage will cut the file, zero when nothing does
	// (format.Request.CutAt).
	cutAt int64
}

func (generator) Plan(r format.Request) (format.Plan, error) {
	label := ""
	if r.Label {
		label = r.PictureLabel("gif")
	}

	m, err := chooseSize(r, label)
	if err != nil {
		return format.Plan{}, err
	}
	m.cutAt = r.CutAt
	w, h := m.width, m.height

	p := format.Plan{
		Bytes:       r.Bytes,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties: map[string]any{
			"width":       w,
			"height":      h,
			"palette":     paletteSize(w, h),
			"animated":    m.frames > 1,
			"frame_count": m.frames,
		},
	}

	// With the body unknown there is nothing to refuse: the fast path in
	// chooseSize already established there is room for a comment carrying
	// whatever is left.
	if m.body != format.Unmeasured {
		if err := m.reaches(r.Bytes); err != nil {
			return format.Plan{}, err
		}
	}

	imagelabel.Tell(&p, label, w, h)
	p.Memo = m
	p.Holds = holdsPerPixel * int64(w) * int64(h) / 2
	return p, nil
}

// holdsPerPixel is twice what writing one of these holds at once for each
// pixel of the picture, for the memory setting (format.Plan.Holds) - one byte
// of palette index a pixel for the first frame, and buffers. Twice, so a
// number with a half in it stays a whole one.
//
// Measured on 2026-10-27 with tools/probes/peakmem: eight files written by
// eight writers against the same eight by one, two rounds, the difference
// shared out over the seven extra writers. 0.4 and 0.75 B a pixel at
// 2000x1250, 0.75 and 0.85 at 4000x2500 - the frames after the first redraw
// only the square that moves, so they add little. One and a half covers both
// with room.
const holdsPerPixel = 3

// reaches refuses a size no arrangement of comments can produce beside this
// picture.
func (m memo) reaches(want int64) error {
	bare := m.body + trailerSize
	delta := want - bare
	switch {
	case delta < 0:
		return &format.BelowMinimumError{
			Format:    "GIF",
			Requested: want,
			Minimum:   bare,
			Reason:    core.Says("format.AXPictureAlreadyEncodesTo", "a %dx%d picture already encodes to that much before any padding", core.A("Width", m.width), core.A("Height", m.height)),
			Hint:      core.Says("format.AskForBOrMoreOr2", "Ask for %d B or more, or set a smaller width and height", core.A("Bare", bare)),
		}

	case !isComment(delta):
		// Three byte counts between the two are unreachable. An empty comment
		// costs three bytes and the smallest one carrying anything costs
		// five, so bare+1, bare+2 and bare+4 have nothing that can produce
		// them. bare+3 is reachable and is offered as the nearer answer.
		return &format.BelowMinimumError{
			Format:    "GIF",
			Requested: want,
			Minimum:   bare + smallestCarryingComment,
			Reason:    core.Says("format.AXPictureEncodesToExactly", "a %dx%d picture takes exactly %d B, an empty comment adds %d B and the smallest comment with anything in it adds %d B, so no size in between can be reached", core.A("Width", m.width), core.A("Height", m.height), core.A("Bare", bare), core.A("EmptyComment", emptyComment), core.A("SmallestCarryingComment", smallestCarryingComment)),
			Hint:      core.Says("format.AskForExactlyBExactlyB", "Ask for exactly %d B, exactly %d B, or %d B or more.", core.A("Bare", bare), core.A("Bare2", bare+emptyComment), core.A("Bare3", bare+smallestCarryingComment)),
		}
	}
	return nil
}

// commentShape works out how to spend delta bytes on a comment extension.
//
// A comment costs three bytes of its own, then one byte per sub block plus
// whatever that sub block carries. So delta = 3 + payload + blocks, and the
// only freedom is how the payload is cut up. Using the fewest sub blocks that
// can hold it is what makes every delta from five upwards reachable - cutting
// always at 255 would miss delta 260, because one full sub block gives 259 and
// the next size up would be 261.
func commentShape(delta int64) (blocks, payload int64) {
	if delta == emptyComment {
		return 0, 0
	}
	blocks = (delta - emptyComment + subBlockCost - 1) / subBlockCost
	payload = delta - emptyComment - blocks
	return blocks, payload
}

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok {
		return core.Defect(fmt.Errorf("gif: the plan was not produced by this generator"))
	}
	return m.closed().Write(ctx, w, p.Bytes, m.body, m.cutAt)
}

// closed is how this format is written: the head the encoder writes in front of
// the first frame - the colour table and the loop extension with it - is
// structure, the frames are the content, and a comment in front of the trailer
// is the padding.
//
// For a cut a comment goes in front of the first frame too. GIF89a lets one
// stand wherever a block can begin, the beginning of the data stream included
// (section 24), but not in front of the colour table, which belongs to the
// screen descriptor (appendix B). It goes after the whole head, where Pillow,
// FFmpeg, ImageMagick, Go, the Windows Imaging Component, GDI+, exiftool, Tk and
// Chrome return the same frames, the same loop count and the same pixels as for
// the file uncut (docs/TRUNCATE-2026-11-11.md section 9.3).
func (m drawing) closed() format.Closed {
	return format.Closed{
		ID:      "gif",
		Head:    headBytes(m),
		Closing: trailerSize,
		Encode:  func(w io.Writer) error { return encode(w, m) },
		Opens:   func(head []byte) error { return checkHead(head, m) },
		Closes: func(tail []byte) error {
			if tail[0] != 0x3B {
				return core.Defect(fmt.Errorf("gif: the encoded stream does not end with the trailer"))
			}
			return nil
		},
		Takes: isComment,
		Pad: func(ctx context.Context, w io.Writer, n int64) error {
			blocks, payload := commentShape(n)
			return writeComment(ctx, w, m.seed, blocks, payload)
		},
		Front: func(pad, frames, cutAt, whole int64) int64 {
			return frontPadding(pad, frames, headBytes(m), cutAt, whole)
		},
	}
}

// screenHeader is the signature and the logical screen descriptor, which open
// every GIF and are always this long.
const screenHeader = 6 + 7

// writeComment emits the comment extension without ever holding it in memory.
func writeComment(ctx context.Context, w io.Writer, seed uint64, blocks, payload int64) error {
	if _, err := w.Write([]byte{0x21, 0xFE}); err != nil {
		return err
	}

	rng := core.NewRand(seed)
	buf := make([]byte, subBlockMax+1)

	// The payload is spread as evenly as the sub blocks allow, so no block is
	// empty and none is over the limit.
	base, extra := int64(0), int64(0)
	if blocks > 0 {
		base, extra = payload/blocks, payload%blocks
	}
	for i := int64(0); i < blocks; i++ {
		if i%64 == 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
		}
		size := base
		if i < extra {
			size++
		}
		buf[0] = byte(size)
		chunk := buf[1 : 1+size]
		core.FillRandomBE(chunk, rng)
		if _, err := w.Write(buf[:1+size]); err != nil {
			return err
		}
	}

	_, err := w.Write([]byte{0x00})
	return err
}

// ladderCeiling is the most the largest rung has ever been seen to encode to,
// with room to spare. It only ever decides that a request is far enough above
// the ladder that no search is needed, so being generous costs a few sizes
// their fast path and being wrong costs nothing silently - the writer refuses
// rather than producing a file of the wrong length.
//
// Measured 2026-09-06 at 640x480 over three seeds, the label both on and off,
// and one, three, ten and sixty frames: 54518 B at the smallest and 64020 B at
// the largest. Frames barely move it, about 150 B each, which is why this is
// one number rather than a function of the frame count.
//
// TestTheLadderCeilingIsAboveEveryPictureTheTopRungMakes sweeps it rather than
// trusting this comment.
const ladderCeiling = 98304

// sizeLadder is tried from the largest down when the recipe names no picture
// size, exactly as PNG does. The first rung that leaves a reachable remainder
// wins, so a small file gets a small picture instead of being refused.
var sizeLadder = [][2]int{
	{640, 480}, {320, 240}, {160, 120}, {80, 60},
	{40, 30}, {20, 15}, {8, 6}, {4, 3}, {2, 2}, {1, 1},
}

// chooseSize settles the picture size and measures what it encodes to - once
// in a walk to the smallest file, whose later rounds ask for the same picture.
func chooseSize(r format.Request, label string) (memo, error) {
	_, wSet := r.Properties["width"]
	_, hSet := r.Properties["height"]

	frames, err := format.WholeNumber("gif", r.Properties, "frames", defaultFrames, minFrames, maxFrames)
	if err != nil {
		return memo{}, err
	}

	if wSet || hSet {
		w, h, err := imagedim.Sides("gif", r.Properties, maxDimension, 640, 480)
		if err != nil {
			return memo{}, err
		}
		m := memo{drawing: drawing{width: w, height: h, frames: frames, seed: r.Seed, label: label}}
		body, err := format.Measure(r.Measured, m.drawing, encodedBodySize)
		if err != nil {
			return memo{}, err
		}
		m.body = body
		return m, nil
	}

	// Planning does not have to encode the picture to know which rung wins.
	// The ladder is walked largest first, so for a request comfortably above
	// what the largest rung encodes to, that rung is the answer and encoding
	// only confirms it - at the cost of a whole encode thrown away so the
	// writer can do it again (P7 in the 2026-09-05 performance review).
	//
	// A fast path, not a change of answer: it fires only where the rung is
	// already settled, and the margin also guarantees the comment can carry
	// whatever is left, so none of the refusals in reaches are reachable
	// from here.
	if r.Bytes >= ladderCeiling+trailerSize+smallestCarryingComment {
		rung := sizeLadder[0]
		return memo{drawing: drawing{width: rung[0], height: rung[1], frames: frames, seed: r.Seed, label: label}, body: format.Unmeasured}, nil
	}

	var smallest memo
	for _, rung := range sizeLadder {
		m := memo{drawing: drawing{width: rung[0], height: rung[1], frames: frames, seed: r.Seed, label: label}}
		body, err := format.Measure(r.Measured, m.drawing, encodedBodySize)
		if err != nil {
			return memo{}, err
		}
		m.body = body
		smallest = m

		bare := body + trailerSize
		if r.Bytes == bare || r.Bytes == bare+emptyComment || r.Bytes >= bare+smallestCarryingComment {
			return m, nil
		}
	}
	return smallest, nil
}

func encodedBodySize(m drawing) (int64, error) { return m.closed().Body() }

// minimumBytes is the smallest file this generator can produce: a one pixel
// picture with no label and no comment.
//
// It counts the default number of frames rather than one, because the number
// a format announces has to be a number a plain run will accept, and a plain
// run animates. Asking for frames: 1 reaches something smaller, and that is
// the setting saying so.
func minimumBytes() int64 {
	body, err := encodedBodySize(drawing{width: 1, height: 1, frames: defaultFrames})
	if err != nil {
		return 1 << 62
	}
	return body + trailerSize
}
