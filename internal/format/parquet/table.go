package parquet

import (
	"encoding/binary"
	"sort"

	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// magic is the four bytes a file starts and ends with.
const magic = "PAR1"

// mostGroups is how many groups of rows there can be, because the number of one
// takes two bytes.
const mostGroups = 1<<15 - 1

// writer is who made the file, in the shape the programs that ask read it in. It
// is the version of the layout and not of the program, so the same recipe gives
// the same bytes in the next one.
const writer = "Testing Files Generator version 1"

// table is a file with its settings known and its size not yet.
type table struct {
	seed    uint64
	label   string
	columns []column
	nulls   string
	codec   codec
	// groupRows is the rows of a full group.
	groupRows int64
	spoil     mistake
	// schema is the description of the columns, which is the same in every file
	// of these settings.
	schema []byte
	// t is where the parts of the end of the file are put together, one at a
	// time, and pageHead the header of a page. They are kept, because a file has
	// a header for every page and an entry for every group.
	t, pageHead compact
}

func newTable(v entryfile.Values, seed uint64, label string) *table {
	t := &table{
		seed: seed, label: label, columns: tableOf(v), nulls: v.Of(Nulls), codec: codecs[v.Of(Compression)],
		groupRows: int64(v.Number(GroupRows)), spoil: pitfalls[v.Of(entryfile.Pitfall)],
	}
	t.schema = t.described()
	return t
}

// described is the version of the format and the list of the columns.
func (t *table) described() []byte {
	var s compact
	s.i32(1, 2)
	s.list(2, kindStruct, int64(len(t.columns))+1)
	s.begin()
	s.text(4, "schema")
	s.i32(5, int64(len(t.columns)))
	s.end()
	for _, c := range t.columns {
		s.begin()
		s.i32(1, c.physical)
		s.i32(3, int64(flag(c.optional)))
		s.text(4, c.name)
		if c.meaning != nil {
			c.meaning(&s)
		}
		s.end()
	}
	return s.b
}

// chunk is what the end of the file says about one column of one group.
type chunk struct {
	// data is how far the first page of values is from the start, which is past
	// the dictionary.
	data int64
	// raw is the bytes before compression and stored the bytes in the file, the
	// headers of the pages in both.
	raw, stored int64
}

// chunk is the column c in a group of this many rows, with the last text longer
// by tail.
func (t *table) chunk(c *column, group, rows, tail int64) chunk {
	var out chunk
	add := func(head []byte, body, times int64) {
		out.raw += (int64(len(head)) + body) * times
		out.stored += (int64(len(head)) + t.codec.size(body)) * times
	}
	if c.dictionary {
		body := dictionarySize(c)
		add(t.head(c, 0, body), body, 1)
		out.data = out.stored
	}
	if !c.numbered {
		tail = 0
	}
	// Every page but the last is full, and all of those are of one size.
	full := (rows - 1) / pageRows
	page := part{table: t, c: c, group: group, n: pageRows}
	if full > 0 {
		body := page.pageSize()
		add(t.head(c, page.n, body), body, full)
	}
	page.at, page.n, page.tail = full*pageRows, rows-full*pageRows, tail
	body := page.pageSize()
	add(t.head(c, page.n, body), body, 1)
	return out
}

// The ways values are written.
const (
	plain    = 0
	runs     = 3
	pointers = 8
)

// head is what stands in front of a page of n rows with a body of this many raw
// bytes. A page of no rows is the dictionary. The bytes are good until the next
// header is asked for.
func (t *table) head(c *column, n, body int64) []byte {
	h := &t.pageHead
	h.b = h.b[:0]
	h.begin()
	h.i32(1, 2*int64(flag(n == 0)))
	h.i32(2, body)
	h.i32(3, t.codec.size(body))
	if n == 0 {
		h.open(7)
		h.i32(1, int64(len(c.texts)))
		h.i32(2, plain)
	} else {
		h.open(5)
		h.i32(1, n)
		h.i32(2, pointers*int64(flag(c.dictionary)))
		h.i32(3, runs)
		h.i32(4, runs)
	}
	h.end()
	h.end()
	return h.b
}

// entry puts into t.t what the end of the file says about a group that starts at
// the byte at, and returns where the group ends. first is the number of the row
// before it.
func (t *table) entry(group, first, rows, tail, at int64) int64 {
	s := &t.t
	s.b = s.b[:0]
	start, raw := at, int64(0)
	s.begin()
	s.list(1, kindStruct, int64(len(t.columns)))
	for i := range t.columns {
		c := &t.columns[i]
		made := t.chunk(c, group, rows, tail)
		t.chunkEntry(c, made, group, first, rows, at)
		at += made.stored
		raw += made.raw
	}
	s.i64(2, raw)
	s.i64(3, rows)
	s.i64(5, start)
	s.i64(6, at-start)
	s.number(7, kindI16, group)
	s.end()
	return at
}

func (t *table) chunkEntry(c *column, made chunk, group, first, rows, at int64) {
	s := &t.t
	s.begin()
	s.i64(2, 0)
	s.open(3)
	s.i32(1, c.physical)
	ways := [...]int64{plain, runs, pointers}
	held := ways[:2+flag(c.dictionary)]
	s.list(2, kindI32, int64(len(held)))
	for _, way := range held {
		s.b = binary.AppendVarint(s.b, way)
	}
	s.list(3, kindBinary, 1)
	s.item(c.name)
	s.i32(4, t.codec.number)
	s.i64(5, rows)
	s.i64(6, made.raw)
	s.i64(7, made.stored)
	s.i64(9, at+made.data)
	if c.dictionary {
		s.i64(11, at)
	}
	if c.name == "id" {
		least, most := t.spoil.numbers(group, first+1, first+rows)
		s.open(12)
		s.i64(3, 0)
		s.eight(5, most)
		s.eight(6, least)
		s.end()
	}
	s.end()
	s.end()
}

// front is the end of the file up to the first group, and back what is after the
// last one.
func (t *table) front(groups, rows int64) []byte {
	s := compact{b: append([]byte(nil), t.schema...)}
	s.last[0] = 2
	s.i64(3, rows+t.spoil.rows)
	s.list(4, kindStruct, groups)
	return s.b
}

func (t *table) back() []byte {
	var s compact
	s.last[0] = 4
	if t.label != "" {
		s.list(5, kindStruct, 1)
		s.begin()
		s.text(1, "comment")
		s.text(2, t.label)
		s.end()
	}
	s.text(6, writer)
	// The order the least and the most of a column are in, without which a
	// reader may not use them.
	s.list(7, kindStruct, int64(len(t.columns)))
	for range t.columns {
		s.begin()
		s.empty(1)
		s.end()
	}
	return append(s.b, 0)
}

// around is the four bytes of the length of the end of the file and the magic
// bytes after them.
const around = 4 + len(magic)

// laid is where everything in a file of one size stands.
type laid struct {
	// rows is all of them, and groups how many groups they are in.
	rows, groups int64
	// start is where the first page begins and pages where the last one ends.
	start, pages int64
	// tail is how much longer the last text is, and gap the bytes between the
	// last page and the end of the file. The lengths in a file take more bytes
	// when they grow, so some sizes fall between two lengths of that text.
	tail, gap int64
	// fits is whether such a file can be made, and most the largest one there is
	// when it cannot.
	fits bool
	most int64
}

// reached is a file while its groups are being counted.
type reached struct{ groups, rows, at, entries int64 }

// with is the same file with one more group.
func (t *table) with(r reached, rows, tail int64) reached {
	at := t.entry(r.groups, r.rows, rows, tail, r.at)
	return reached{groups: r.groups + 1, rows: r.rows + rows, at: at, entries: r.entries + int64(len(t.t.b))}
}

func (t *table) size(r reached) int64 {
	return r.at + int64(len(t.front(r.groups, r.rows))) + r.entries + int64(len(t.back())+around)
}

// opening is a file before its first row, with this much padding in front of it.
func opening(front int64) reached { return reached{at: int64(len(magic)) + front} }

// smallest is the size of a file of one row.
func (t *table) smallest() int64 { return t.size(t.with(opening(0), 1, 0)) }

// fit is the most rows a file of this size holds with this much padding in front
// of them, and where the bytes left over go.
func (t *table) fit(size, front int64) laid {
	before, now := reached{}, opening(front)
	start := now.at
	if size < t.size(t.with(now, 1, 0)) {
		return laid{}
	}
	for {
		next := t.with(now, t.groupRows, 0)
		if t.size(next) > size {
			break
		}
		if before, now = now, next; now.groups == mostGroups {
			break
		}
	}
	if most := t.size(now); now.groups == mostGroups && most < size {
		return laid{most: most}
	}
	// What is left holds a part of a group, or not even one row, and then the
	// last full group is the one with the longer text.
	more := int64(0)
	if now.groups < mostGroups {
		more = int64(sort.Search(int(t.groupRows), func(n int) bool { return t.size(t.with(now, int64(n)+1, 0)) > size }))
	}
	if more == 0 {
		now, more = before, t.groupRows
	}
	spare := size - t.size(t.with(now, more, 0))
	tail := int64(sort.Search(int(spare)+1, func(n int) bool { return t.size(t.with(now, more, int64(n))) > size })) - 1
	whole := t.with(now, more, tail)
	return laid{rows: whole.rows, groups: whole.groups, start: start, pages: whole.at, tail: tail, gap: size - t.size(whole), fits: true}
}
