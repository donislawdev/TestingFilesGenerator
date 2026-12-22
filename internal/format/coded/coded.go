// Package coded plans the pictures whose length nothing but coding them says.
//
// AVIF and JPEG XL go through encoders this project did not write, so what a
// picture codes to cannot be worked out the way BMP, TIFF and WebP work theirs
// out. The picture is chosen from a ladder of sizes instead, each carrying a
// measured ceiling. Planning stays arithmetic and the coding happens while
// writing, which is what keeps a preview of a large run cheap.
//
// What a format of this sort says about itself is a Kind. The container around
// the coded picture and the padding are its own business.
package coded

import (
	"context"
	"fmt"
	"image"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagedim"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/imagelabel"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/pixels"
)

// SettingQuality is how much detail the encoder keeps.
const SettingQuality = "quality"

// Encoder turns a picture into the bytes a format puts in its container.
//
// An interface rather than a function, because a drawing names its encoder and
// drawings are compared (format.Measure). Implement it on an empty struct.
type Encoder interface {
	Encode(m image.Image, quality int) ([]byte, error)
}

// Rung is one size of a ladder.
type Rung struct {
	Width, Height int
	// Ceiling is a size no file of this rung was ever seen to pass, its
	// container and an empty padding box included, at the usual quality.
	Ceiling int64
	// Damaged is the ceiling for a damaged file, whose label names its damage
	// as well. A longer label can put more ink into the picture than any the
	// ceiling was measured with, until it is too long to draw at all.
	Damaged int64
}

// Ladder is a table of rungs, each a width, a height and its two ceilings, the
// largest rung first.
func Ladder(rows [][4]int64) []Rung {
	out := make([]Rung, 0, len(rows))
	for _, r := range rows {
		out = append(out, Rung{Width: int(r[0]), Height: int(r[1]), Ceiling: r[2], Damaged: r[3]})
	}
	return out
}

// bound is the ceiling that speaks for the label r carries. A file nothing
// damages keeps the ceiling it always had, so its picture and its bytes do not
// move (D11).
func (s Rung) bound(r format.Request) int64 {
	if r.Damage != "" {
		return s.Damaged
	}
	return s.Ceiling
}

// Kind is what one format of this sort says about itself.
type Kind struct {
	// ID is the format, and Name how a refusal spells it.
	ID, Name string
	// Compression is what the manifest calls the coding.
	Compression string
	By          Encoder
	// Ladder is tried from the largest down when a recipe names no picture
	// size, so a small file gets a small picture instead of being refused.
	Ladder []Rung
	// Longest is the longest side the encoder takes.
	Longest int
	// Lowest, Highest and Usual are the quality setting: its range, and the
	// value the ceilings of the ladder were measured at.
	Lowest, Highest, Usual int
	// Around is what a file holds besides its coded picture before a single
	// byte of padding: the container, and the header of the one padding box
	// every file has. The box is there even when it holds nothing, which is
	// what makes every size above the minimum reachable a byte at a time.
	Around int64
	// Smallest is the size the format announces as its minimum. It is one
	// number for every seed: a changed pixel changes how many bytes the coder
	// emits, so a floor taken from one seed would be a number the tool prints
	// and then refuses.
	Smallest int64
	// HoldsPerPixel is what coding one picture holds at once for each pixel,
	// for the memory setting (format.Plan.Holds).
	HoldsPerPixel int64
	// Why is why no file is below Smallest, and WhyOwn why none of a picture
	// named by hand is below what that picture codes to.
	Why    func() core.Said
	WhyOwn func(Picture) core.Said
}

// Drawing is everything a picture is drawn and coded from, and nothing else, so
// it is the whole of what the bytes coded in one round of a walk to the smallest
// file are kept under for the next (format.Measure).
type Drawing struct {
	By                     Encoder
	Width, Height, Quality int
	Seed                   uint64
	Label                  string
}

// Picture is one file as it was planned.
type Picture struct {
	Drawing
	// Coded is what the encoder produced. It is empty in a plan that chose its
	// picture from the ladder, and Settled fills it in.
	Coded []byte
	// Total is the size the file has to come to, so writing can work out how
	// much padding goes with the picture.
	Total int64
	// CutAt is where a damage will cut the file, zero when nothing does
	// (format.Request.CutAt).
	CutAt int64
}

// Plan is the plan of one file.
func (k Kind) Plan(r format.Request) (format.Plan, error) {
	label := ""
	if r.Label {
		label = r.PictureLabel(k.ID)
	}
	quality, err := format.WholeNumber(k.ID, r.Properties, SettingQuality, k.Usual, k.Lowest, k.Highest)
	if err != nil {
		return format.Plan{}, err
	}
	m, err := k.choose(r, Drawing{By: k.By, Quality: quality, Seed: r.Seed, Label: label})
	if err != nil {
		return format.Plan{}, err
	}
	if err := k.checkFits(r.Bytes, m); err != nil {
		return format.Plan{}, err
	}
	m.Total, m.CutAt = r.Bytes, r.CutAt

	p := format.Plan{
		Bytes:       r.Bytes,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties: map[string]any{
			"width":       m.Width,
			"height":      m.Height,
			"quality":     m.Quality,
			"compression": k.Compression,
			"bit_depth":   8,
			"animated":    false,
			"frame_count": 1,
		},
	}
	imagelabel.Tell(&p, label, m.Width, m.Height)
	p.Memo = m
	// Coded while writing or while planning, and whichever did it held the
	// picture and the encoder's work. The plan says which, so the writers wait
	// for room only when they code, and the planner plans fewer at once when it
	// does.
	if m.Coded == nil {
		p.Holds = k.HoldsPerPixel * int64(m.Width) * int64(m.Height)
	} else {
		p.PlanHolds = k.HoldsPerPixel * int64(m.Width) * int64(m.Height)
	}
	return p, nil
}

// checkFits refuses a request the format cannot answer.
//
// The gate is the announced floor, not this seed's own coded size, so the number
// the tool announces is the number it accepts whatever the seed. A picture named
// by hand can be larger than the smallest one, and then its own size is the floor
// that applies - which is known here, because naming a size is what makes
// planning code the picture.
func (k Kind) checkFits(want int64, m Picture) error {
	floor, why := k.Smallest, k.Why
	if own := int64(len(m.Coded)) + k.Around; m.Coded != nil && own > floor {
		floor, why = own, func() core.Said { return k.WhyOwn(m) }
	}
	if want >= floor {
		return nil
	}
	return &format.BelowMinimumError{
		Format:    k.Name,
		Requested: want,
		Minimum:   floor,
		Reason:    why(),
		Hint:      core.Says("format.AskForBOrMoreOr", "Ask for %d B or more, or set a smaller width and height, or a lower quality", core.A("Floor", floor)),
	}
}

// choose settles the picture size, and codes it only when it has to. d is the
// drawing with everything but its size.
func (k Kind) choose(r format.Request, d Drawing) (Picture, error) {
	_, wide := r.Properties[imagedim.SettingWidth]
	_, high := r.Properties[imagedim.SettingHeight]
	if wide || high {
		w, h, err := imagedim.Sides(k.ID, r.Properties, k.Longest, k.Ladder[0].Width, k.Ladder[0].Height)
		if err != nil {
			return Picture{}, err
		}
		return codedNow(r.Measured, d.sized(w, h))
	}

	// The ceilings were measured at the usual quality and speak for nothing
	// else, so a run that asked for a different one takes the slow road.
	// Measured on 2026-08-29, which is how this was found - an AVIF of quality
	// 100 at 20 kB picked 640x480 off the table and produced no file at all,
	// because that picture is several times the ceiling.
	if d.Quality != k.Usual {
		return k.measured(r, d)
	}

	// The largest rung certain to leave room for the padding. Nothing is coded
	// here, which is what keeps a preview of ten thousand files as cheap as it
	// is for every other format.
	pick := k.Ladder[len(k.Ladder)-1]
	for _, step := range k.Ladder {
		if r.Bytes >= step.bound(r) {
			pick = step
			break
		}
	}
	return Picture{Drawing: d.sized(pick.Width, pick.Height)}, nil
}

// measured walks the ladder coding each step, and takes the first that leaves
// room for the padding. When nothing fits it is the smallest, and checkFits
// turns that into the refusal that names the minimum.
func (k Kind) measured(r format.Request, d Drawing) (Picture, error) {
	var last Picture
	for _, step := range k.Ladder {
		m, err := codedNow(r.Measured, d.sized(step.Width, step.Height))
		if err != nil {
			return Picture{}, err
		}
		last = m
		if r.Bytes >= int64(len(m.Coded))+k.Around {
			break
		}
	}
	return last, nil
}

func (d Drawing) sized(width, height int) Drawing {
	d.Width, d.Height = width, height
	return d
}

// codedNow is a picture that has been settled, with its coded bytes.
//
// Once in a walk to the smallest file, whose later rounds ask for the same
// picture: the bytes the first round coded are the bytes the plan carries.
func codedNow(measured *format.Measured, d Drawing) (Picture, error) {
	b, err := format.Measure(measured, d, code)
	if err != nil {
		return Picture{}, err
	}
	return Picture{Drawing: d, Coded: b}, nil
}

// code is the picture d draws, coded.
func code(d Drawing) ([]byte, error) {
	return d.By.Encode(pixels.Picture(d.Width, d.Height, d.Seed, d.Label), d.Quality)
}

// Settled is the picture of a plan with its coded bytes, for the writer. This is
// where the coding happens for a plan that chose from the ladder.
func (k Kind) Settled(ctx context.Context, p format.Plan) (Picture, error) {
	m, ok := p.Memo.(Picture)
	if !ok || m.By != k.By {
		return Picture{}, core.Defect(fmt.Errorf("%s: the plan was not produced by this generator", k.ID))
	}
	if err := ctx.Err(); err != nil {
		return Picture{}, err
	}
	if m.Coded == nil {
		b, err := code(m.Drawing)
		if err != nil {
			return Picture{}, err
		}
		m.Coded = b
	}
	return m, nil
}

// FileSize is how many bytes a file of this picture takes with its padding
// empty, the number the ceiling of a rung has to be at least as large as. It
// asks the real picture and the real encoder, so a probe and a guard cannot
// measure a picture nobody draws.
func (k Kind) FileSize(width, height, quality int, seed uint64, label string) (int64, error) {
	b, err := code(Drawing{By: k.By, Width: width, Height: height, Quality: quality, Seed: seed, Label: label})
	if err != nil {
		return 0, err
	}
	return int64(len(b)) + k.Around, nil
}

// Rungs is the table Ladder was made from, so a guard and a probe walk exactly
// the one planning walks.
func (k Kind) Rungs() [][4]int64 {
	out := make([][4]int64, 0, len(k.Ladder))
	for _, r := range k.Ladder {
		out = append(out, [4]int64{int64(r.Width), int64(r.Height), r.Ceiling, r.Damaged})
	}
	return out
}
