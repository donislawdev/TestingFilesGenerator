// Package parquet generates Apache Parquet files, the format tables are kept in
// for analysis.
//
// It is written by hand, from the specification alone. A library would move the
// bytes of every file whenever it changed, and none lets the caller say how many
// bytes the file has.
//
// The size is arithmetic. Every eight rows take the same number of bytes
// (columns.go), so the plan counts groups of rows and not rows, and writing
// keeps one page in memory whatever the size.
package parquet

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"maps"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

const (
	id   = "parquet"
	name = "Parquet"
)

// The settings of the format.
const (
	Compression = "compression"
	Dictionary  = "dictionary"
	GroupRows   = "group_rows"
	Nulls       = "nulls"
	Timestamps  = "timestamp_type"
)

// The values of nulls.
const (
	noNulls   = "none"
	someNulls = "some"
	allNulls  = "all"
)

// The values of timestamps.
const (
	Millis = "millis"
	Micros = "micros"
	Nanos  = "nanos"
	Int96  = "int96"
)

const mostGroupRows = 10_000_000

func init() {
	settings := properties()
	v, err := entryfile.Read(id, nil, settings)
	if err != nil {
		panic(fmt.Sprintf("%s: the defaults make no file: %v", id, err))
	}
	format.Register(format.Descriptor{
		ID:               id,
		Name:             "Apache Parquet table",
		Extension:        ".parquet",
		MediaType:        "application/vnd.apache.parquet",
		MinBytes:         format.WorkedOut(func() int64 { return newTable(v, 0, "").smallest() }),
		Fidelity:         format.FidelityFull,
		Determinism:      format.DeterminismByte,
		Padding:          format.PaddingChannel{Name: "the note of the last row", Where: format.PlacementEnd},
		Label:            format.LabelInternal,
		Oracle:           "python-parquet",
		GeneratorVersion: "1",
		Properties:       settings,
		Generator:        generator{settings: settings},
	})
}

func properties() []format.Property {
	return []format.Property{
		{
			Name: Compression, Kind: format.PropertyChoice,
			Choices: []string{gzip, noCompression, snappy, zstd}, Default: snappy,
			Detail: "Which compression the file uses. A program that does not know it cannot read the file. The data does not get smaller, because the file has to come out at exactly the size you ask for.",
		},
		{
			Name: GroupRows, Kind: format.PropertyInt, Min: 1, Max: mostGroupRows, Default: "10000", Unit: "rows",
			Detail: "How many rows stand in one row group. Programs read a file group by group, so a low number makes many small ones and a high number one large one.",
		},
		{
			Name: Nulls, Kind: format.PropertyChoice,
			Choices: []string{allNulls, noNulls, someNulls}, Default: someNulls,
			Detail: "How many rows have no city and how many no score. `some` is one row in four, `all` leaves both columns without a single value, and `none` fills every row.",
		},
		{
			Name: Timestamps, Kind: format.PropertyChoice,
			Choices: []string{Int96, Micros, Millis, Nanos}, Default: Micros,
			Detail: "How the date and time in the column named created is stored. `int96` is the old way of Spark, Hive and Impala, and nothing in the file says that it is a time.",
		},
		{
			Name: Dictionary, Kind: format.PropertyBool, Default: "true",
			Detail: "Writes every name and city once in each row group, and the rows point at them. Most programs write files this way.",
		},
		entryfile.LettersSetting("the names, cities and notes"),
		entryfile.PitfallSetting("One thing programs disagree about or refuse, in a file that is right otherwise.", pitfalls),
	}
}

type generator struct{ settings []format.Property }

// memo is what writing needs to make the same file again.
type memo struct {
	seed     uint64
	settings map[string]string
	label    string
	laid     laid
}

func (g generator) Plan(r format.Request) (format.Plan, error) {
	v, err := entryfile.Read(id, r.Properties, g.settings)
	if err != nil {
		return format.Plan{}, err
	}
	least := newTable(v, r.Seed, "").smallest()
	if r.Bytes < least {
		return format.Plan{}, &format.BelowMinimumError{
			Format: name, Requested: r.Bytes, Minimum: least,
			Reason: core.Says("parquet.HoldsOneRow", "a file describes every column and holds at least one row"),
			Hint:   core.Says("format.AskForBOrMore", "Ask for %d B or more.", core.A("Min", least)),
		}
	}
	p := format.Plan{Bytes: r.Bytes, Exact: true, Determinism: format.DeterminismByte, Properties: v.Facts()}
	// The text in it is always UTF-8, so that is no fact about this file.
	delete(p.Properties, "encoding")
	label, cost := "", int64(0)
	if r.Label {
		label = r.LabelText(id)
		cost = newTable(v, r.Seed, label).smallest() - least
	}
	label = format.LabelComment(&p, label, cost, r.Bytes-least)
	made := newTable(v, r.Seed, label).fitForACut(r.Bytes, r.CutAt)
	if !made.fits {
		return format.Plan{}, &format.AboveMaximumError{
			Format: name, Requested: r.Bytes, Maximum: made.most,
			Reason: core.Says("parquet.NumbersItsGroups", "a table numbers its row groups up to 32767, and a file of this size needs more of them"),
			Hint:   core.Says("parquet.AskForLessOrLargerGroups", "Ask for %d B or less, or raise group_rows.", core.A("Most", made.most)),
		}
	}
	maps.Copy(p.Properties, map[string]any{"rows": made.rows, "row_groups": made.groups})
	p.Memo = memo{seed: r.Seed, settings: r.Properties, label: label, laid: made}
	return p, nil
}

func (g generator) Write(ctx context.Context, w io.Writer, p format.Plan) error {
	m, ok := p.Memo.(memo)
	if !ok {
		return core.Defect(fmt.Errorf("%s: the plan was not produced by this generator", id))
	}
	v, err := entryfile.Read(id, m.settings, g.settings)
	if err != nil {
		return err
	}
	t := newTable(v, m.seed, m.label)
	front := m.laid.start - int64(len(magic))
	format.Mark(w, format.RoleStructure, 0, int64(len(magic)))
	if front > 0 {
		format.Mark(w, format.RolePadding, int64(len(magic)), front)
	}
	format.Mark(w, format.RoleContent, m.laid.start, m.laid.pages-m.laid.start)
	format.Mark(w, format.RolePadding, m.laid.pages, m.laid.gap)
	format.Mark(w, format.RoleEnd, m.laid.pages+m.laid.gap, -1)
	if err := core.WriteAll(w, []byte(magic)); err != nil {
		return err
	}
	if err := core.WriteRandomBE(ctx, w, m.seed, front); err != nil {
		return err
	}
	pages := pageWriter{table: t, w: w}
	if err := t.groups(m.laid, func(g group) error { return pages.group(ctx, g) }); err != nil {
		return err
	}
	if err := core.WriteAll(w, make([]byte, m.laid.gap)); err != nil {
		return err
	}
	return t.close(w, m.laid, p.Bytes-m.laid.pages-m.laid.gap)
}

// group is a row group: its number, the rows before it, its own rows, and how
// much longer its last text is.
type group struct{ number, first, rows, tail int64 }

// groups calls do with every group of a file.
func (t *table) groups(l laid, do func(g group) error) error {
	for g := (group{}); g.first < l.rows; g.number, g.first = g.number+1, g.first+t.groupRows {
		g.rows = t.groupRows
		if left := l.rows - g.first; left <= g.rows {
			g.rows, g.tail = left, l.tail
		}
		if err := do(g); err != nil {
			return err
		}
	}
	return nil
}

// pageWriter writes the pages of a table. page and out are room to build in,
// used again by every page after the first.
type pageWriter struct {
	*table
	w         io.Writer
	page, out []byte
}

// group writes one group, column after column.
func (p *pageWriter) group(ctx context.Context, g group) error {
	for i := range p.columns {
		if err := p.column(ctx, &p.columns[i], g); err != nil {
			return err
		}
	}
	return nil
}

func (p *pageWriter) column(ctx context.Context, c *column, g group) error {
	if c.dictionary {
		p.page = dictionaryPage(p.page[:0], c)
		if err := p.put(c, 0); err != nil {
			return err
		}
	}
	for at := int64(0); at < g.rows; at += pageRows {
		if err := ctx.Err(); err != nil {
			return err
		}
		next := part{table: p.table, c: c, group: g.number, first: g.first, at: at, n: min(pageRows, g.rows-at)}
		if at+next.n == g.rows && c.numbered {
			next.tail = g.tail
		}
		p.page = next.appendTo(p.page[:0])
		if err := p.put(c, next.n); err != nil {
			return err
		}
	}
	return nil
}

// put writes the page of n rows that was built, with its header in front.
func (p *pageWriter) put(c *column, n int64) error {
	p.out = p.codec.append(append(p.out[:0], p.head(c, n, int64(len(p.page)))...), p.page)
	return core.WriteAll(p.w, p.out)
}

// endBlock is the most of the end of a file that is held in memory at once.
const endBlock = 64 << 10

// close writes the end of the file, which says where everything in it is and
// takes this many bytes.
func (t *table) close(w io.Writer, l laid, size int64) error {
	buf := append(make([]byte, 0, min(size, endBlock)), t.front(l.groups, l.rows)...)
	length := 0
	flush := func() error {
		length += len(buf)
		err := core.WriteAll(w, buf)
		buf = buf[:0]
		return err
	}
	at := l.start
	err := t.groups(l, func(g group) error {
		at = t.entry(g.number, g.first, g.rows, g.tail, at)
		var err error
		if len(buf)+len(t.t.b) > endBlock {
			err = flush()
		}
		buf = append(buf, t.t.b...)
		return err
	})
	if err != nil {
		return err
	}
	buf = append(buf, t.back()...)
	if err := flush(); err != nil {
		return err
	}
	return core.WriteAll(w, append(binary.LittleEndian.AppendUint32(nil, uint32(length)), magic...))
}
