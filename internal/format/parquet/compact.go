package parquet

import (
	"encoding/binary"
	"math/bits"
)

// The kinds of value in the compact protocol of Thrift, which is what the
// headers of the pages and the end of the file are written in.
const (
	kindTrue   = 1
	kindFalse  = 2
	kindI16    = 4
	kindI32    = 5
	kindI64    = 6
	kindBinary = 8
	kindList   = 9
	kindStruct = 12
)

// deepest is how many structs stand inside one another at most.
const deepest = 8

// compact writes structs of that protocol one field after another. A field says
// how far its number is from the one before, so the last number is kept for
// every struct that is open.
type compact struct {
	b     []byte
	last  [deepest]int64
	depth int
}

func (t *compact) field(number int64, kind byte) {
	t.b = append(t.b, byte(number-t.last[t.depth])<<4|kind)
	t.last[t.depth] = number
}

// begin opens a struct that is an item of a list, or the whole.
func (t *compact) begin() {
	t.depth++
	t.last[t.depth] = 0
}

// end closes the struct opened last.
func (t *compact) end() {
	t.b = append(t.b, 0)
	t.depth--
}

// open opens a struct that is the value of a field.
func (t *compact) open(number int64) {
	t.field(number, kindStruct)
	t.begin()
}

// empty is a field whose value is a struct with nothing in it. Which one of
// several fields it is says everything.
func (t *compact) empty(number int64) {
	t.open(number)
	t.end()
}

func (t *compact) number(number int64, kind byte, value int64) {
	t.field(number, kind)
	t.b = binary.AppendVarint(t.b, value)
}

func (t *compact) i32(number, value int64) { t.number(number, kindI32, value) }
func (t *compact) i64(number, value int64) { t.number(number, kindI64, value) }

// text is a field of bytes with their length in front.
func (t *compact) text(number int64, value string) {
	t.field(number, kindBinary)
	t.item(value)
}

// item is the same as an item of a list.
func (t *compact) item(value string) {
	t.b = append(binary.AppendUvarint(t.b, uint64(len(value))), value...)
}

// eight is a field of the eight bytes of a number.
func (t *compact) eight(number, value int64) {
	t.field(number, kindBinary)
	t.b = binary.LittleEndian.AppendUint64(append(t.b, 8), uint64(value))
}

// varintSize is the bytes AppendUvarint makes of n.
func varintSize(n uint64) int64 { return int64(bits.Len64(n|1)+6) / 7 }

// list opens a list of this many items, which are written after it.
func (t *compact) list(number int64, kind byte, items int64) {
	t.field(number, kindList)
	if items < 15 {
		t.b = append(t.b, byte(items)<<4|kind)
		return
	}
	t.b = binary.AppendUvarint(append(t.b, 15<<4|kind), uint64(items))
}
