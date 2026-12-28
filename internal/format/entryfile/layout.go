package entryfile

import (
	"context"
	"fmt"
	"io"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

// Layout is one file: its entries and what stands around them.
type Layout struct {
	// ID is the format, and Name how a refusal spells it.
	ID, Name string
	Codec    textenc.Codec
	// Head opens the file and Tail closes it, both the same whatever the size.
	// Head and Entry are asked with the label once it is settled, and with an
	// empty one for a file without it. A format with comments writes it into
	// the head, and one without carries it inside its first entry.
	Head func(label string) string
	Tail string
	// Taken is how many entries Head already holds, so the numbers of the
	// others go on from there.
	Taken int64
	// Entry is what one entry looks like.
	Entry func(label string) Entry
	// Records is the entries of a format that writes them itself, in place of
	// Entry and Taken. See Limited.
	Records func(label string) core.Record
	// Why is the reason a file cannot be smaller than one entry.
	Why core.Said
	// Properties are what the manifest records about the file.
	Properties map[string]any
	// Notes are what a person has to be told about it.
	Notes []format.Note
}

// parts is a layout with the label settled, as bytes of the file.
type parts struct {
	head, tail []byte
	records    core.Record
}

func (l Layout) with(label string) parts {
	p := parts{
		head: l.Codec.Append(l.Codec.Preamble(), []byte(l.Head(label))),
		tail: l.Codec.Append(nil, []byte(l.Tail)),
	}
	if l.Records != nil {
		p.records = l.Records(label)
		return p
	}
	first := l.Taken + 1
	p.records = &entries{entry: l.Entry(label), codec: l.Codec, first: first, next: first}
	return p
}

// smallest is the smallest file of these parts.
func (p parts) smallest() int64 {
	return int64(len(p.head)+len(p.tail)) + p.records.Shortest()
}

// memo is what writing needs to lay the same file out again. The layout is not
// kept: a run plans every file before it writes the first, and an entry is
// dozens of pieces, 8 kB a file (measured 2026-12-23 over 200 000 files).
type memo struct {
	id       string
	seed     uint64
	settings map[string]string
	label    string
}

// Plan works out the file this request asks for, or refuses with the smallest
// one there is.
func (l Layout) Plan(r format.Request) (format.Plan, error) {
	if err := l.Codec.Check(l.Name, r.Bytes); err != nil {
		return format.Plan{}, err
	}
	least := l.with("").smallest()
	if r.Bytes < least {
		return format.Plan{}, &format.BelowMinimumError{
			Format: l.Name, Requested: r.Bytes, Minimum: least,
			Reason: l.Why,
			Hint:   core.Says("format.AskForBOrMore", "Ask for %d B or more.", core.A("Min", least)),
		}
	}
	p := format.Plan{Bytes: r.Bytes, Exact: true, Determinism: format.DeterminismByte, Properties: l.Properties, Notes: l.Notes}
	label, cost := "", int64(0)
	if r.Label {
		label = r.LabelText(l.ID)
		cost = l.with(label).smallest() - least
	}
	p.Memo = memo{
		id: l.ID, seed: r.Seed, settings: r.Properties,
		label: format.LabelComment(&p, label, cost, r.Bytes-least),
	}
	return p, nil
}

// Register adds a format whose whole file is one Layout. of is given the
// settings of a request, read, and says what file they make.
//
// The smallest file is asked of it with every setting left alone, so it panics
// when the defaults make no file. That is a mistake in the declaration beside
// it, and it shows the first time the program starts.
func Register(d format.Descriptor, of func(v Values, r format.Request) (Layout, error)) {
	g := generator{id: d.ID, settings: d.Properties, of: of}
	defaults, err := g.layout(format.Request{})
	if err != nil {
		panic(fmt.Sprintf("%s: the defaults make no file: %v", d.ID, err))
	}
	d.MinBytes = format.WorkedOut(func() int64 { return defaults.with("").smallest() })
	d.Fidelity = format.FidelityFull
	d.Determinism = format.DeterminismByte
	d.Padding.Where = format.PlacementEnd
	d.GeneratorVersion = "1"
	d.Generator = g
	format.Register(d)
}

type generator struct {
	id       string
	settings []format.Property
	of       func(v Values, r format.Request) (Layout, error)
}

// layout is the file a request asks for.
func (g generator) layout(r format.Request) (Layout, error) {
	v, err := Read(g.id, r.Properties, g.settings)
	if err != nil {
		return Layout{}, err
	}
	return g.of(v, r)
}

func (g generator) Plan(r format.Request) (format.Plan, error) {
	l, err := g.layout(r)
	if err != nil {
		return format.Plan{}, err
	}
	return l.Plan(r)
}

func (g generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok || m.id != g.id {
		return core.Defect(fmt.Errorf("%s: the plan was not produced by this generator", g.id))
	}
	l, err := g.layout(format.Request{Bytes: p.Bytes, Seed: m.seed, Properties: m.settings})
	if err != nil {
		return err
	}
	laid := l.with(m.label)
	if err := core.WriteAll(w, laid.head); err != nil {
		return err
	}
	owed := p.Bytes - int64(len(laid.head)+len(laid.tail))
	if err := core.FillRecords(ctx, w, core.NewRand(m.seed), owed, laid.records); err != nil {
		return err
	}
	return core.WriteAll(w, laid.tail)
}
