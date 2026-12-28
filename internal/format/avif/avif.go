// Package avif generates AVIF images: AV1 pictures in an ISO base media
// container.
//
// The first format in this tool whose pixels are coded by somebody else's
// encoder, and that is a decision with a measurement under it rather than a
// convenience. Every image format here so far was written by hand, because a
// borrowed encoder puts somebody else's release inside the byte stability
// contract (D11). AV1 is where that stops being affordable: the coefficient
// tables alone in rav1e, the implementation ours would have been written
// after, are fourteen times the size of this project's entire WebP encoder,
// and the whole of it is half again the size of this whole program. The
// comparison and the roads turned down are in docs/STACK.md section 4.2.1.
//
// The encoder is gen2brain/gav1d, which is AV1 written in Go and brings no
// module of its own with it, so the binary stays static, free of cgo (D10) and
// free of a socket (D16). It is pinned, and raising it moves bytes, which makes
// it the same kind of component as the Go compiler this project already pins -
// see the toolchain lines in go.mod.
//
// It is built with the tag in .github/build-tags, and that is not a preference:
// the encoder's AVX2 path reads past the end of a buffer and takes the process
// down on some picture sizes. Measured, along with the fact that the bytes come
// out the same either way, in docs/STACK.md section 4.2.1.
//
// One thing follows from not owning the encoder. What a picture codes to cannot
// be worked out with arithmetic the way BMP, TIFF and WebP work theirs out, so
// the picture is chosen from a ladder of sizes, each carrying a measured
// ceiling. Planning stays arithmetic and the coding happens while writing,
// which is what keeps a preview of a large run cheap.
//
// The padding channel is a free box, which is the box the container defines
// for space that means nothing. It goes after everything the encoder wrote,
// takes any length at all, and needs no second stage - measured on 2026-08-29
// at 0, 1, 7, 100 and 101 bytes, and again with two boxes, four boxes and the
// sixty four bit box length that files above four gigabytes need. There is no
// dead zone above the minimum. Pillow reads every one of them and refuses a
// truncated or corrupted file, which is what makes it a witness. ffprobe reads
// the broken ones too, so it is not. A file a damage will cut has part of its
// free boxes in front of the media data instead (cut.go).
package avif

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

	minDimension = 1
	maxDimension = 16384

	// maxPixels bounds the picture because the encoder holds all of it while
	// it works, and it is the same number PNG, JPG and GIF use. It refuses the
	// picture that would otherwise end as an out of memory error with nothing
	// said about why.
	//
	// It stood at two million for part of a day, and that number was wrong in
	// a way worth recording: it came from measuring a DIFFERENT encoder, one
	// that ran the codec as WebAssembly and cost about 200 B of heap per pixel.
	// This one costs 7.6 to 8. The number outlived the thing it described, and
	// what made it visible was somebody asking whether people would want Full
	// HD - which is 2 073 600 pixels, so the old ceiling refused it by 73 600.
	//
	// Measured on 2026-08-29 with the encoder that is actually here: 1080p
	// costs 16 MB and 266 ms, 4K costs 63 MB and 1.06 s, 8K costs 253 MB and
	// 4.7 s. All of them encode, none of them fail.
	//
	// What nobody did then was decode them. Up to gav1d v0.2.5 a picture wider
	// than 4096 px or past 4096x2304, 8K among them, came out as a file no
	// decoder reads, and v0.2.6 codes it in tiles
	// (TestAnAVIFLargerThanOneAV1TileSurvivesItsReferenceTool,
	// docs/GAV1D-026-2026-11-11.md).
	maxPixels = 40_000_000

	// minimumBytes is the smallest AVIF this generator produces, and it is one
	// number for every seed rather than one sample.
	//
	// The picture varies with the seed through an offset taken modulo 256, and
	// a changed pixel changes how many bytes the coder emits, so a floor taken
	// from one seed is a number the tool would print and then refuse. There
	// are exactly 256 pictures at one pixel, so the largest of them settles it
	// for every seed there is - measured across all of them on 2026-08-29, and
	// it ranges from 308 to this. Frozen here rather than computed at startup,
	// because 256 encodes would be paid by every run of the program including
	// the ones that only ask for help. The guard that sweeps seeds against the
	// announced minimum is what reddens if this ever stops being the worst
	// case, which is also what would catch a codec raised underneath us.
	//
	// The free box header is included, because this generator always writes
	// one even when it carries nothing. That is what removes the unreachable
	// band above the floor that PNG and GIF both have.
	minimumBytes = 311
)

func init() {
	format.Register(format.Descriptor{
		ID:          "avif",
		Name:        "AV1 Image File Format",
		Extension:   ".avif",
		MediaType:   "image/avif", // IANA, Alliance for Open Media
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		MinBytes: format.Fixed(minimumBytes),

		Padding: format.PaddingChannel{
			// Measured on files this encoder produces, not on a container
			// built by hand, and with the pixels compared rather than only
			// decoded. Pillow and ffprobe both read every padded file. The
			// negative control is the half that matters: Pillow refuses a
			// truncated file and a corrupted payload, so it can say no, while
			// ffprobe accepts both and therefore witnesses nothing.
			Name:     "a free box after the picture",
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

// holdsPerPixel is what coding one of these holds at once for each pixel, for
// the memory setting (format.Plan.Holds). Only a picture chosen from the
// ladder is coded while writing, and the largest rung is 640x480, so this
// declares at most about 2 MB.
//
// From the peak of one picture, measured on 2026-10-26 with
// tools/probes/peakmem (docs/STABILITY-REVIEW-2026-10-26.md section 10.0):
// 347 MiB for one 8000x5000 picture coded while planning, 7.9 B a pixel. That peak holds a whole process's
// collector room around one picture, so it is more than a second writer adds -
// for jpg the second writer added a third of it - which makes it a bound from
// above rather than a measurement of this.
const holdsPerPixel = 8

// sizeLadder is tried from the largest down when the recipe names no picture
// size, so a small file gets a small picture instead of being refused.
//
// It starts at 640x480, the same top rung JPG uses, so the two formats answer
// the same request with the same sized picture. Measured on 2026-08-29 with the
// encoder that is here: that rung costs about 39 ms against about 9 ms for the
// one below it, and only files large enough to hold it ever pay that.
//
// It stops there rather than climbing to Full HD, and that is measured too:
// 1920x1080 costs 266 ms, so a run of ten thousand large files would spend
// three quarters of an hour on pictures nobody asked to be that big. Anybody
// who does want them says so - width and height are settings, and 40 megapixels
// is the ceiling, which covers 4K and 8K.
//
// Ceiling is at least a tenth above the LARGEST file that rung was seen to
// produce, the free box included, and it is what lets planning choose a picture
// without coding one. Measured on 2026-11-16 by tools/probes/avifladder over
// 256 seeds from zero and 512 far from it, because the label's text moves with
// the whole seed, with the label off and on: 640x480 coded to 15896 B, 320x240
// to 6326, 256x256 to 5581 and 160x120 to 3066. The label a picture draws names
// no size (format.Request.PictureLabel), and that shorter label is drawn twice
// as large across 256 px, so 256x256 needed more than its ceiling held and that
// one was raised. The others stand more than a tenth above and were left where
// they were: a ceiling moved down moves the picture of every file near it, with
// no label too, and buys nothing anybody asked for (D11). The rungs below draw
// no label and their picture moves only with the low byte of the seed, so their
// ceiling is the largest of all 256 and no more.
//
// The tenth is the margin the video ladder keeps, and it is not caution for its
// own sake. The ceilings measured on 2026-08-29 over 256 seeds kept none, and
// by 2026-11-12 a file asked for at the ceiling of 640x480, or 50 B above it,
// was not written in 45 of 512 tries on the 256 seeds near zero and in 332 of
// 1024 on 512 seeds far from it (O273).
//
// A ceiling rather than a floor, and the difference is the whole point.
// Planning promises an exact size, so the rung it picks has to be one whose
// picture is CERTAIN to leave room for the padding. Set too high, a ceiling
// costs a smaller picture than the file had room for and nothing else. Set too
// low, it would let planning pick a picture that does not fit, so writing
// checks and says so rather than trusting this table.
//
// The second number is the ceiling for a damaged file, whose label names its
// damage, by the same rule with the label at the longest length each scale
// still draws, measured the same day: 640x480 coded to 20280 B, 320x240 to
// 7814, 256x256 to 6311 and 160x120 to 3581, each above the first number. A
// rung too narrow to draw a damaged label keeps the first number.
var sizeLadder = coded.Ladder([][4]int64{
	{640, 480, 18722, 22308}, {320, 240, 7732, 8596}, {256, 256, 6140, 6943}, {160, 120, 3865, 3940},
	{80, 60, 832, 832}, {40, 30, 549, 549}, {20, 15, 448, 448}, {8, 6, 348, 348},
	{4, 3, 344, 344}, {2, 2, 327, 327}, {1, 1, minimumBytes, minimumBytes},
})

// pictures is what this format says about itself to the package that plans it.
var pictures = coded.Kind{
	ID: "avif", Name: "AVIF", Compression: "av1", By: encoder{},
	Ladder: sizeLadder, Longest: maxDimension,
	Lowest: minQuality, Highest: maxQuality, Usual: defaultQuality,
	Around: boxHeader, Smallest: minimumBytes, HoldsPerPixel: holdsPerPixel,
	Why: func() core.Said {
		return core.Says("avif.MinimumReason",
			"the smallest picture this format draws takes up to %d B, and the file always has a part that fills it up to its size, which takes %d B even when it is empty",
			core.A("Coded", minimumBytes-boxHeader), core.A("Box", boxHeader))
	},
	WhyOwn: func(m coded.Picture) core.Said {
		return core.Says("avif.MinimumReasonOwn",
			"a %dx%d picture at quality %d takes %d B, and the file always has a part that fills it up to its size, which takes %d B even when it is empty",
			core.A("Width", m.Width), core.A("Height", m.Height), core.A("Quality", m.Quality), core.A("Coded", len(m.Coded)), core.A("Box", boxHeader))
	},
}

func (generator) Plan(r format.Request) (format.Plan, error) { return pictures.Plan(r) }

func (generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, err := pictures.Settled(ctx, p)
	if err != nil {
		return err
	}

	pad := m.Total - int64(len(m.Coded))
	if pad < boxHeader {
		// The ladder's ceiling for this picture was too low. Said out loud
		// rather than written short, because a short file is a wrong file.
		return core.Defect(fmt.Errorf("avif: a %dx%d picture coded to %d B and the file was to be %d B, which leaves no room for the free box every one of these carries",
			m.Width, m.Height, len(m.Coded), m.Total))
	}

	if m.CutAt > 0 {
		if done, err := writeForACut(ctx, w, m); done || err != nil {
			return err
		}
	}

	// The map: the coder's boxes, its media data the content, and the free
	// boxes after them that make up the size.
	markBoxes(w, m.Coded)
	format.Mark(w, format.RolePadding, int64(len(m.Coded)), pad)

	if _, err := w.Write(m.Coded); err != nil {
		return err
	}
	return isobmff.WritePadding(ctx, w, m.Seed, pad)
}

// Rungs is the ladder, for the guard and the probe that measure it.
func Rungs() [][4]int64 { return pictures.Rungs() }
