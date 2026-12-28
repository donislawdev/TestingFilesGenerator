// Package nacha generates ACH files, the format banks in the United States take
// payments in. The rules are kept by Nacha, which gave the file its name.
//
// A file is records of ninety four characters in blocks of ten, so most sizes
// fall between two blocks. The records then end where the last whole block does
// and empty lines fill the rest, which readers skip, and the plan says so.
//
// How many payments a file of some size holds is arithmetic (grid.go), and a
// payment is a function of its number, so nothing is kept while a file is
// written and the totals at its end are counted on the way.
package nacha

import (
	"context"
	"fmt"
	"io"
	"maps"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/bankdata"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

const (
	id   = "nacha"
	name = "NACHA"
)

// The settings of the format.
const (
	Code         = "sec_code"
	Direction    = "direction"
	Addenda      = "addenda"
	BatchEntries = "batch_entries"
)

// The values of sec_code.
const (
	PPD = "ppd"
	CCD = "ccd"
	WEB = "web"
)

// The values of direction.
const (
	Credits = "credits"
	Debits  = "debits"
	Mixed   = "mixed"
)

// noBreaks is the value of line_ending for a file in one line.
const noBreaks = "none"

// mostBatchEntries keeps the count of records in a batch inside its six digits.
const mostBatchEntries = 100_000

func init() {
	settings := properties()
	g := generator{settings: settings}
	v, err := entryfile.Read(id, nil, settings)
	if err != nil {
		panic(fmt.Sprintf("%s: the defaults make no file: %v", id, err))
	}
	format.Register(format.Descriptor{
		ID:               id,
		Name:             "NACHA ACH payment file",
		Extension:        ".ach",
		MediaType:        "text/plain", // nothing is registered for it, and it is plain text
		MinBytes:         format.WorkedOut(func() int64 { return newGrid(v, 0).smallest() }),
		Fidelity:         format.FidelityFull,
		Determinism:      format.DeterminismByte,
		Padding:          format.PaddingChannel{Name: "whole payments, then empty lines", Where: format.PlacementEnd},
		Label:            format.LabelInternal,
		Oracle:           "achcli",
		GeneratorVersion: "1",
		Properties:       settings,
		Generator:        g,
	})
}

func properties() []format.Property {
	endings := entryfile.LineEndingSetting(entryfile.CRLF, "Banks take `crlf` and `lf`. `none` writes the whole file as one line, the way a mainframe does.")
	endings.Choices = append(endings.Choices, noBreaks)
	return []format.Property{
		{
			Name: Code, Kind: format.PropertyChoice,
			Choices: []string{CCD, PPD, WEB}, Default: PPD,
			Detail: "What kind of payments the batches hold. `ppd` is payments with people, such as wages, `ccd` is payments between companies and `web` is payments agreed on the internet.",
		},
		{
			Name: Direction, Kind: format.PropertyChoice,
			Choices: []string{Credits, Debits, Mixed}, Default: Credits,
			Detail: "Which way the money goes. `credits` pay the people in the file, `debits` take money from them, and `mixed` picks one of the two for each payment, so a batch can hold both.",
		},
		{
			Name: Addenda, Kind: format.PropertyBool, Default: "false",
			Detail: "Writes a record with the title of the payment after each one. The label takes such a record in the first payments even when this is off.",
		},
		{
			Name: BatchEntries, Kind: format.PropertyInt, Min: 1, Max: mostBatchEntries, Default: "100",
			Detail: "How many payments a full batch holds. The last batch holds what is left.",
		},
		bankdata.DateSetting(),
		endings,
		entryfile.PitfallSetting("One mistake in the file, and everything else in it is right. The wrong numbers should be refused. `no-block-padding` and `trimmed-record` break the rules as well, and a lenient program still reads the file.", pitfalls),
	}
}

type generator struct{ settings []format.Property }

// memo is what writing needs to make the same file again.
type memo struct {
	seed     uint64
	settings map[string]string
	label    string
	// cut is whether a damage will cut the file.
	cut bool
}

func (g generator) Plan(r format.Request) (format.Plan, error) {
	v, err := entryfile.Read(id, r.Properties, g.settings)
	if err != nil {
		return format.Plan{}, err
	}
	if _, err := bankdata.Day(id, r.Properties); err != nil {
		return format.Plan{}, err
	}
	bare := newGrid(v, 0)
	p := format.Plan{Bytes: r.Bytes, Exact: true, Determinism: format.DeterminismByte, Properties: v.Facts()}
	label, cost := "", int64(0)
	if r.Label {
		label = r.LabelText(id)
		cost = newGrid(v, len(label)).smallest() - bare.smallest()
	}
	label = format.LabelComment(&p, label, cost, r.Bytes-bare.smallest())
	laid := newGrid(v, len(label))
	if err := laid.refuse(r.Bytes); err != nil {
		return format.Plan{}, err
	}
	entries := laid.payments(r.Bytes, r.CutAt > 0)
	maps.Copy(p.Properties, map[string]any{"encoding": entryfile.ASCII, "entries": entries, "batches": laid.batches(entries)})
	if rest := r.Bytes - laid.size(entries); rest > 0 {
		p.Notes = append(p.Notes, format.Note{Code: "empty_lines_at_the_end", Detail: emptyLines(r, rest, laid.size(entries), laid.above(entries))})
	}
	p.Memo = memo{seed: r.Seed, settings: r.Properties, label: label, cut: r.CutAt > 0}
	return p, nil
}

// emptyLines says how much of a file is empty lines, and which sizes have none.
// Damage that changes the length asks for another size than the person did, so
// there the sizes would be wrong and only what the damage found is said.
func emptyLines(r format.Request, rest, below, above int64) core.Said {
	if r.OnDisk > 0 {
		return core.Says("nacha.EmptyLinesBeforeDamage",
			"The records of a NACHA file end on a fixed grid, so before it was damaged this file ended with %d B of empty lines.",
			core.A("Rest", rest))
	}
	return core.Says("nacha.EmptyLinesFillTheRest",
		"The records of a NACHA file end on a fixed grid, so the last %d B of this file are empty lines. Ask for %d B or %d B for a file without them.",
		core.A("Rest", rest), core.A("Below", below), core.A("Above", above))
}

// upTo passes on the first bytes it is given and takes the rest without a word:
// the records of a file that will be cut go on past its size.
type upTo struct {
	w    io.Writer
	left int64
}

func (u *upTo) Write(b []byte) (int, error) {
	n, err := u.w.Write(b[:min(int64(len(b)), u.left)])
	u.left -= int64(n)
	if err != nil {
		return n, err
	}
	return len(b), nil
}

// chunk is how much of a file is built before it is written.
const chunk = 64 << 10

func (g generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok {
		return core.Defect(fmt.Errorf("%s: the plan was not produced by this generator", id))
	}
	v, err := entryfile.Read(id, m.settings, g.settings)
	if err != nil {
		return err
	}
	day, err := bankdata.Day(id, m.settings)
	if err != nil {
		return err
	}
	laid := newGrid(v, len(m.label))
	entries := laid.payments(p.Bytes, m.cut)
	records := min(laid.size(entries), p.Bytes)
	format.Mark(w, format.RoleContent, 0, records)
	format.Mark(w, format.RolePadding, records, p.Bytes-records)
	w = &upTo{w: w, left: p.Bytes}
	f := newFile(v, m.seed, day, m.label, laid)
	buf := f.open(make([]byte, 0, chunk+1024))
	for n := int64(1); n <= entries; n++ {
		buf = f.payment(buf, n)
		if len(buf) < chunk {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := core.WriteAll(w, buf); err != nil {
			return err
		}
		buf = buf[:0]
	}
	return core.WriteAll(w, f.close(buf, p.Bytes, entries))
}
