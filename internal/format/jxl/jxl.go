// Package jxl generates JPEG XL images: a JPEG XL codestream in the container
// the format defines for it.
//
// The second format here whose pixels are coded by somebody else's encoder,
// after AVIF, and it is the same encoder author. The road was already surveyed
// once, so this one was walked in the order docs/STACK.md section 4.2.1 sets
// out: ask whether it encodes at all, whether it brings a module with it,
// whether it drags a socket into the command line binary, whether it is
// deterministic, and whether anything on this machine can REFUSE the format -
// because a reader that accepts a truncated file witnesses nothing.
//
// The encoder is gen2brain/jxl, which is JPEG XL written in Go with an empty
// go.mod and no cgo, so the binary stays static (D10) and free of a socket
// (D16). It is pinned, and raising it moves bytes.
//
// Its assembly was put through the sweep that found the crash in the AVIF
// encoder, because it is the same author and the same class of code. It came
// back clean: 240 picture sizes, three runs, no crash, and the bytes identical
// with the assembly and without it. This project builds with the tag in
// .github/build-tags anyway, for AVIF's sake, and that costs this format
// nothing.
//
// Two things follow from not owning the encoder.
//
// The first is that what a picture codes to cannot be worked out with
// arithmetic the way BMP, TIFF and WebP work theirs out, so the picture is
// chosen from a ladder of sizes, each carrying a measured ceiling. Planning
// stays arithmetic and the coding happens while writing, which is what keeps a
// preview of a large run cheap.
//
// The second is the allocation ceiling. This encoder allocates about 618 000
// objects coding one 640x480 picture, where the AVIF one allocates about a
// hundred, so the flat ceiling in internal/guard/resources_test.go does not
// fit it and the descriptor below declares its own. The check that ceiling
// stands in for - that a generator's cost follows the picture and not the size
// of the file asked for - still applies here unchanged, and this format passes
// it. Owner's decision, 2026-08-31.
//
// The padding channel is skip boxes between the file type box and the
// codestream box, with nothing behind the codestream. A skip box is one of
// the two names the container gives a box for space that means nothing, and
// free is the other. Measured on 2026-08-31 at 0, 1, 7, 64, 100, 101, 4096,
// 100 000 and 1 048 576 bytes, and again with two boxes, four boxes, a
// private box type, a skip box and the sixty four bit box length: libjxl
// through pillow-jxl-plugin reads every one of them, and refuses a truncated
// file and a corrupted one, which is what makes it a witness. The pure Go
// decoder in the encoder's own module agrees on all of it.
//
// The place and the name are ffmpeg's, measured on 2026-11-13
// (docs/TRUNCATE-2026-11-11.md section 13.4, O341). ffmpeg 7.1.5 with libjxl
// never finishes a JPEG XL with any box behind its codestream - free, skip or
// private, eight bytes or a thousand - and reads one with nothing behind it in
// a fifth of a second. ffmpeg 9.0.1 tells a JPEG XL by its first two
// kilobytes and takes one with a free box there for a movie, and one with a
// skip box there for a picture. With skip boxes in front, Pillow, ImageMagick,
// the Windows Imaging Component, Chrome, djxl and both ffmpeg read the same
// pixels at every size from 2 KB to 10 MB.
//
// Trailing bytes after a bare codestream were measured too, and they work -
// both readers take them, down to a single byte, with no dead zone at all.
// They are not used. They are not a structure the format defines, only
// something two readers tolerate, and this project's fourth untouchable rule
// says fidelity does not drop for the implementer's convenience. A file a
// damage will cut keeps part of its padding behind the codestream instead,
// where the cut never reaches (cut.go).
package jxl

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/coded"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagedim"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/isobmff"
)

const (
	generatorVersion = "1"

	// boxHeader is what every box costs before its content: a four byte
	// length and a four character name.
	boxHeader = isobmff.BoxHeader

	// containerOverhead is everything the container costs around the
	// codestream: the signature box, the file type box, and the header of the
	// box the codestream sits in. The skip box header is counted separately,
	// because it is what makes every size above the minimum reachable.
	containerOverhead = len(signature) + len(fileType) + boxHeader

	minDimension = 1
	maxDimension = 16384

	// maxPixels bounds the picture because the encoder holds all of it while
	// it works, and it is the same number PNG, JPG, GIF and AVIF use, so 4K
	// and 8K go through. It refuses the picture that would otherwise end as an
	// out of memory error with nothing said about why.
	maxPixels = 40_000_000

	// minimumBytes is the smallest JPEG XL this generator produces, and it is
	// one number for every seed rather than one sample.
	//
	// The picture varies with the seed through an offset taken modulo 256, and
	// a changed pixel changes how many bytes the coder emits, so a floor taken
	// from one seed is a number the tool would print and then refuse. There
	// are exactly 256 pictures at one pixel, so the largest of them settles it
	// for every seed there is. Measured across all of them by
	// tools/probes/jxlladder on 2026-08-31.
	//
	// The container and the skip box header are included, because this
	// generator always writes both even when the box carries nothing. That is
	// what removes the unreachable band above the floor that PNG and GIF have.
	//
	// One number worth keeping: at four seeds the one pixel rung looked LARGER
	// than the eight by six one, which would have made the rungs below it
	// unreachable and the fallback wrong. At 256 seeds it is not - the ladder
	// decreases the whole way down. A ladder shaped from a short sweep would
	// have been shaped around noise.
	minimumBytes = 147
)

// signature is the box every JPEG XL container opens with. Its length, its
// name, and the four bytes that let a reader spot a file whose newlines have
// been mangled in transit.
// An array rather than a slice, so its length is a constant and the container
// overhead above can be one too.
var signature = [12]byte{
	0x00, 0x00, 0x00, 0x0C, 'J', 'X', 'L', ' ', 0x0D, 0x0A, 0x87, 0x0A,
}

// fileType is the box saying what this file is.
//
// The trailing brand is not decoration and was measured, which is the only
// reason it is here: libjxl REFUSES the file without it, while the pure Go
// decoder accepts it either way. A reader that is stricter than the one in
// the module we build against is exactly the reader worth writing for.
var fileType = [20]byte{
	0x00, 0x00, 0x00, 0x14, 'f', 't', 'y', 'p',
	'j', 'x', 'l', ' ', // brand
	0x00, 0x00, 0x00, 0x00, // minor version
	'j', 'x', 'l', ' ', // compatible brand
}

func init() {
	format.Register(format.Descriptor{
		ID:          "jxl",
		Name:        "JPEG XL",
		Extension:   ".jxl",
		MediaType:   "image/jxl", // IANA, ISO/IEC JTC 1
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		MinBytes: format.Fixed(minimumBytes),

		Padding: format.PaddingChannel{
			// Measured on files this encoder produces, not on a container
			// built by hand. libjxl through pillow-jxl-plugin and the pure Go
			// decoder both read every padded file. The negative control is the
			// half that matters: both refuse a truncated file and a corrupted
			// payload, so both can say no. exiftool reads JPEG XL too and
			// accepts the truncated file, so it witnesses nothing.
			Name:     "skip boxes in front of the picture",
			Where:    format.PlacementStart,
			Capacity: 0,
		},
		Label:  format.LabelVisible,
		Oracle: "pillow-jxl",
		Properties: []format.Property{
			imagedim.Width(imagedim.Side{Largest: maxDimension,
				Detail: "How wide the picture is. Left out, a size is chosen that fits the bytes you asked for."}),
			imagedim.Height(imagedim.Side{Largest: maxDimension,
				Detail: "How tall the picture is. Left out, a size is chosen that fits the bytes you asked for."}),
			{
				Name: "quality", Kind: format.PropertyInt,
				Min: minQuality, Max: maxQuality, Default: strconv.Itoa(defaultQuality),
				Detail: "How much detail the picture keeps. Higher looks better and takes more of the file, leaving less room for padding.",
			},
		},
		JointLimits: []format.JointLimit{{
			Of: "width", By: "height", Max: maxPixels,
			Unit: "megapixels", Per: 1_000_000, Base: "pixels",
			Why: "the encoder holds the whole picture in memory while it works",
		}},
		GeneratorVersion: generatorVersion,
		Generator:        generator{},
	})
}

type generator struct{}

// AllocCeiling is how many objects this generator may allocate for one
// file, for the resource guard - see format.AllocCeiling.
//
// This encoder allocates per block rather than per file, so the flat
// ceiling every hand written format here meets does not describe it.
// Measured on 2026-08-31, lowest of five rounds: 1 222 objects for one
// pixel, 156 679 at 320x240, 618 461 at 640x480. The number below is
// today's measurement at the top of the ladder with room for the
// runtime to move, and it is a ratchet like every other ceiling in
// this project - it goes down when work makes it lowerable, never up
// to turn a run green.
func (generator) AllocCeiling() int64 { return 700_000 }

// holdsPerPixel is what coding one of these holds at once for each pixel, for
// the memory setting (format.Plan.Holds). Only a picture chosen from the
// ladder is coded while writing, and the largest rung is 640x480, so this
// declares at most about 10 MB.
//
// From the peak of one picture, measured on 2026-10-26 with
// tools/probes/peakmem (docs/STABILITY-REVIEW-2026-10-26.md section 10.0):
// 1306 MiB for one 8000x5000 picture coded while planning, 33 B a pixel, and 28 to 29 at 2.5 and 10 megapixels. That peak holds a whole process's
// collector room around one picture, so it is more than a second writer adds -
// for jpg the second writer added a third of it - which makes it a bound from
// above rather than a measurement of this.
const holdsPerPixel = 34

// sizeLadder is tried from the largest down when the recipe names no picture
// size, so a small file gets a small picture instead of being refused.
//
// It starts at 640x480, the same top rung JPG and AVIF use, so the picture
// formats answer the same request with the same sized picture.
//
// It stops there rather than climbing to Full HD, and that is measured: at
// this encoder's settings 640x480 costs about 77 ms and 1920x1080 costs about
// 1.5 s, so a run of ten thousand large files would spend four hours on
// pictures nobody asked to be that big. Anybody who does want them says so -
// width and height are settings, and 40 megapixels is the ceiling.
//
// Ceiling is at least a tenth above the LARGEST file that rung has been seen
// to produce, the container and the skip box header included, and it is what
// lets planning choose a picture without coding one. Measured on 2026-11-16 by
// tools/probes/jxlladder over 256 seeds from zero and 512 far from it, with the
// label on and off: 640x480 coded to 17875 B, 320x240 to 9284, 256x256 to 6826
// and 160x120 to 3190. The label a picture draws names no size
// (format.Request.PictureLabel), and that shorter label is drawn larger across
// 256 and 320 px, so those two rungs needed more than their ceilings held and
// were raised to a tenth above it - the margin the AVIF and video ladders keep,
// because a ceiling with none was passed by seeds nobody had tried (O273). The
// others stand more than a tenth above and were left where they were: a ceiling
// moved down moves the picture of every file near it, with no label too, and
// buys nothing anybody asked for (D11).
//
// A ceiling rather than a floor, and the difference is the whole point.
// Planning promises an exact size, so the rung it picks has to be one whose
// picture is CERTAIN to leave room for the padding. Set too high, a ceiling
// costs a smaller picture than the file had room for and nothing else. Set too
// low, it would let planning pick a picture that does not fit, so writing
// checks and says so rather than trusting this table.
//
// The second number is the ceiling for a damaged file, whose label names its
// damage. Measured the same day over the same seeds, with the label at the
// longest length each scale still draws: 640x480 coded to 23973 B, 320x240 to
// 8052, 256x256 to 6933 and 160x120 to 3537. It is at least a tenth above what
// was measured and never below the first number, because the damage text is
// whatever the chain names. A rung too narrow to draw a damaged label keeps the
// first number.
var sizeLadder = coded.Ladder([][4]int64{
	{640, 480, 22762, 26371}, {320, 240, 10213, 10213}, {256, 256, 7509, 7637}, {160, 120, 3542, 3891},
	{80, 60, 1267, 1267}, {40, 30, 731, 731}, {20, 15, 452, 452}, {8, 6, 222, 222},
	{4, 3, 212, 212}, {2, 2, 206, 206}, {1, 1, minimumBytes, minimumBytes},
})

// pictures is what this format says about itself to the package that plans it.
var pictures = coded.Kind{
	ID: "jxl", Name: "JXL", Compression: "jpeg-xl", By: encoder{},
	Ladder: sizeLadder, Longest: maxDimension,
	Lowest: minQuality, Highest: maxQuality, Usual: defaultQuality,
	Around: int64(containerOverhead + boxHeader), Smallest: minimumBytes, HoldsPerPixel: holdsPerPixel,
	Why: func() core.Said {
		return core.Says("jxl.MinimumReason",
			"the smallest picture this format draws takes up to %d B, the container around it takes %d B, and the file always has a part that fills it up to its size, which takes %d B even when it is empty",
			core.A("Coded", minimumBytes-containerOverhead-boxHeader), core.A("Container", containerOverhead), core.A("Box", boxHeader))
	},
	WhyOwn: func(m coded.Picture) core.Said {
		return core.Says("jxl.MinimumReasonOwn",
			"a %dx%d picture at quality %d takes %d B, the container around it takes %d B, and the file always has a part that fills it up to its size, which takes %d B even when it is empty",
			core.A("Width", m.Width), core.A("Height", m.Height), core.A("Quality", m.Quality), core.A("Coded", len(m.Coded)),
			core.A("Container", containerOverhead), core.A("Box", boxHeader))
	},
}

func (generator) Plan(r format.Request) (format.Plan, error) { return pictures.Plan(r) }

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, err := pictures.Settled(ctx, p)
	if err != nil {
		return err
	}

	pad := m.Total - int64(len(m.Coded)+containerOverhead)
	if pad < boxHeader {
		// The ladder's ceiling for this picture was too low. Said out loud
		// rather than written short, because a short file is a wrong file.
		return core.Defect(fmt.Errorf("jxl: a %dx%d picture coded to %d B, the container costs %d B and the file was to be %d B, which leaves no room for the skip box every one of these carries",
			m.Width, m.Height, len(m.Coded), containerOverhead, m.Total))
	}

	// The map is all known once the picture is coded, and a file nothing cuts
	// has all of its padding in front of the codestream and nothing behind it.
	front := pad
	if m.CutAt > 0 {
		front = splitForACut(pad, boxHeader+int64(len(m.Coded)), m.CutAt, m.Total)
	}
	return writeAround(ctx, w, m, front, pad-front)
}
