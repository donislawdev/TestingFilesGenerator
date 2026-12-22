package opc

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// Document is one Office file before its padding. A Word document, a workbook
// and a deck each hand theirs over, and what is done with it from there is the
// same.
type Document struct {
	// ID is the format, and Name how a refusal spells it.
	ID, Name string
	// Label is what the file says about itself, and empty when it says nothing.
	Label string
	// Parts is the content behind its lead.
	Parts func(Lead) []Part
	// Properties is what the manifest says about the content.
	Properties map[string]any
	// TooSmall is why no file of this content is under bare bytes, and what to
	// ask for instead.
	TooSmall func(bare int64) (reason, hint core.Said)
}

// Lead is what stands where a document of this package puts its label.
type Lead struct {
	// Label is the label, and empty when the file carries none.
	Label string
	// Tight leaves a line of filler no more room than a label gets. A file
	// without a label is laid out this way under the size its full line needs,
	// because a deck and a workbook put the label in place of that line, and
	// turning the label off would otherwise refuse a size the file had with it.
	Tight bool
}

// Over is the lead in place of line, which is what stands there without it.
func (l Lead) Over(line string) string {
	switch {
	case l.Label != "":
		return Text(FixedLabel(l.Label))
	case l.Tight:
		return Fixed(line, LabelWidth)
	}
	return line
}

// planned is the file a plan carries to the writer, and the format it is of.
type planned struct {
	id  string
	pkg Package
}

// Plan is the plan of one file.
func (d Document) Plan(r format.Request) (format.Plan, error) {
	parts, shape, err := d.laidOut(r.Bytes)
	if err != nil {
		return format.Plan{}, err
	}
	pkg, err := SettleForACut(parts, shape, r.Bytes, r.CutAt)
	if err != nil {
		return format.Plan{}, d.refusal(err, r.Bytes, shape)
	}
	pkg.Seed = r.Seed

	d.Properties["parts"] = len(parts)
	d.Properties["padding_part"] = FillerName
	d.Properties[format.PropertyLabelEmbedded] = d.Label != ""
	return format.Plan{
		Bytes:       r.Bytes,
		Exact:       true,
		Determinism: format.DeterminismByte,
		Properties:  d.Properties,
		Memo:        planned{id: d.ID, pkg: pkg},
	}, nil
}

// laidOut is the parts of a file of want bytes, and what they come to.
func (d Document) laidOut(want int64) ([]Part, Shape, error) {
	parts := d.Parts(Lead{Label: d.Label})
	shape, err := Measure(parts)
	if err != nil || d.Label != "" || want >= shape.Bare {
		return parts, shape, err
	}
	parts = d.Parts(Lead{Tight: true})
	shape, err = Measure(parts)
	return parts, shape, err
}

// refusal turns the packager's arithmetic into the four part message D6 asks
// for.
func (d Document) refusal(err error, want int64, shape Shape) error {
	// The ceiling before the floor, because a package past it is refused by
	// the packager for a reason that has nothing to do with being too small.
	var big *TooLarge
	if errors.As(err, &big) {
		return &format.AboveMaximumError{
			Format:    d.Name,
			Requested: big.Want,
			Maximum:   big.Ceiling,
			Reason: core.Says("format.AnOfficeFileIsAZIP", "an Office file is a ZIP archive, and this build works out its size before it writes it "+
				"in a way that cannot account for the zip64 records a larger one needs"),
			Hint: core.Says("format.AskForLessThan4GiB", "Ask for less than 4 GiB, or split the content across several files."),
		}
	}
	refused := &format.BelowMinimumError{Format: d.Name, Requested: want, Minimum: shape.Bare}
	var gap *Unreachable
	if errors.As(err, &gap) {
		refused.Minimum = gap.Above
		refused.Reason = core.Says("format.TheArchiveCommentCarriesAtMost", "the archive comment carries at most %d B and the smallest extra part costs %d B, so nothing between those two is reachable", core.A("CommentLimit", CommentLimit), core.A("FillerOverhead", shape.FillerOverhead))
		refused.Hint = core.Says("format.AskForBOrLessOr", "Ask for %d B or less, or %d B or more.", core.A("Below", gap.Below), core.A("Above", gap.Above))
		return refused
	}
	refused.Reason, refused.Hint = d.TooSmall(shape.Bare)
	return refused
}

// WritePlan writes the file a plan of this format carries.
func WritePlan(ctx context.Context, w io.Writer, id string, p format.Plan) error {
	m, ok := p.Memo.(planned)
	if !ok || m.id != id {
		return core.Defect(fmt.Errorf("%s: the plan was not produced by this generator", id))
	}
	return Write(ctx, w, m.pkg)
}

// Smallest is the smallest file a format can make, out of the parts of its
// smallest content with a label and without one.
//
// Both are measured and the smaller wins, because which one it is differs. In a
// Word document the label is an extra paragraph, so the labelled file is the
// larger. In a workbook and in a deck it stands in place of a line, which gets
// the same room when there is none - see Lead.Tight.
func Smallest(id string, parts func(Lead) []Part) int64 {
	smallest := int64(1) << 62
	for _, lead := range []Lead{{Tight: true}, {Label: format.Request{}.LabelText(id)}} {
		shape, err := Measure(parts(lead))
		if err != nil {
			continue
		}
		smallest = min(smallest, shape.Bare)
	}
	return smallest
}
