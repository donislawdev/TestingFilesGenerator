package customers

import (
	"context"
	"fmt"
	"io"
	"maps"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
)

// Document is a format whose file is whole records from its opening to its end,
// with the label in a comment in front of it - YAML and TOML. JSON has no
// comment to put a label in, so it plans its own.
type Document struct {
	// ID is the format, and Name how a refusal spells it.
	ID, Name string
	// Open is what stands in front of the first record, if anything does.
	Open     string
	Spelling Spelling
	Words    []string
	// Holds is why there is a smallest size, for the refusal of a smaller one.
	Holds core.Said
	// Facts is what the format says about its content in the manifest.
	Facts map[string]any
}

// memo is what planning settles for writing.
type memo struct {
	of      string
	seed    uint64
	comment string
}

// Descriptor is what these formats declare alike. What is left to each is its
// names, its reference tool and the version of its generator.
func (d Document) Descriptor() format.Descriptor {
	return format.Descriptor{
		ID:          d.ID,
		Fidelity:    format.FidelityFull,
		Determinism: format.DeterminismByte,

		// An empty file is legal in both, measured: every reader takes it. It is
		// still not what a byte count orders - that is a shape request. So the
		// minimum is the opening and one whole record, the answer JSON gives to
		// the same question about an empty array.
		MinBytes: format.WorkedOut(d.smallest),

		Padding: format.PaddingChannel{
			Name:  "the note value of the last record",
			Where: format.PlacementEnd,
			// No ceiling found to 10 MB, which is where the measurement
			// stopped. Above that is not knowledge this project has.
			Capacity: 0,
		},
		Label:     format.LabelInternal,
		Generator: d,
	}
}

// smallest is the opening and one shortest whole record, with no label.
func (d Document) smallest() int64 {
	return int64(len(d.Open)) + New(d.Spelling, d.Words).Shortest()
}

// Plan is the plan of one file.
func (d Document) Plan(r format.Request) (format.Plan, error) {
	least := d.smallest()
	if r.Bytes < least {
		return format.Plan{}, &format.BelowMinimumError{
			Format:    d.Name,
			Requested: r.Bytes,
			Minimum:   least,
			Reason:    d.Holds,
			Hint:      core.Says("format.AskForBOrMore", "Ask for %d B or more.", core.A("Min", least)),
		}
	}

	facts := maps.Clone(d.Facts)
	facts["encoding"] = "utf-8"
	facts["line_ending"] = "lf"
	facts["root"] = "records"
	p := format.Plan{Bytes: r.Bytes, Exact: true, Determinism: format.DeterminismByte, Properties: facts}

	// A comment carries the label without touching the content, in front of the
	// document where a person opening the file reads it first. Nothing in the
	// label needs escaping, and it has to leave room for a whole record.
	line := ""
	if r.Label {
		line = "# " + r.LabelText(d.ID) + "\n"
	}
	p.Memo = memo{of: d.ID, seed: r.Seed, comment: format.LabelComment(&p, line, int64(len(line)), r.Bytes-least)}
	return p, nil
}

// Write emits the comment, the opening and the records.
func (d Document) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok || m.of != d.ID {
		return core.Defect(fmt.Errorf("%s: the plan was not produced by this generator", d.ID))
	}
	head := m.comment + d.Open
	if err := core.WriteAll(w, []byte(head)); err != nil {
		return err
	}
	return core.FillRecords(ctx, w, core.NewRand(m.seed), p.Bytes-int64(len(head)), New(d.Spelling, d.Words))
}
