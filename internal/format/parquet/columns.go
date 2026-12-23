package parquet

import (
	"encoding/binary"
	"math"
	"time"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/entryfile"
)

// The kinds of value a column is stored as.
const (
	boolean   = 0
	int32s    = 1
	int64s    = 2
	int96s    = 3
	doubles   = 5
	byteArray = 6
)

// deck is how many values a column of text goes through before it starts again.
// Every eight rows hold all of them, in an order of their own.
//
// That is what lets the plan know how many bytes any number of rows takes
// without looking at the rows: every eight take the same.
const deck = 8

// missing is how many of those eight rows have no value, in a column that has
// some without one.
const missing = 2

// The numbers drawn for a row, or for eight of them.
const (
	drawName core.DrawKind = iota + 1
	drawCity
	drawScore
	drawNote
	drawActive
	drawAmount
	drawPoints
	drawJoined
	drawNumber
)

// column is one column of the table.
type column struct {
	name     string
	physical int64
	// width is the bytes of a value, for a column whose values all take the
	// same. fixed adds the value of row n of the file, counted from one.
	width int64
	fixed func(dst []byte, seed uint64, n int64) []byte
	// optional is whether a row may have no value here.
	optional bool
	// shuffled is what the order of its values is drawn with.
	shuffled core.DrawKind
	// texts are the values of a column of text. numbered is whether each has a
	// number of its own after it, and dictionary whether they are written once
	// and pointed at.
	texts                []string
	numbered, dictionary bool
	// meaning adds what the values stand for to the description of the column.
	meaning func(t *compact)
}

// numberWidth is a space and the six digits after a text that is numbered.
const numberWidth = 7

// tableOf is the columns of a file with these settings.
func tableOf(v entryfile.Values) []column {
	letters, dictionary := v.Of(entryfile.Letters), v.On(Dictionary)
	text := func(t *compact) { t.i32(6, 0); t.open(10); t.empty(1); t.end() }
	if v.Has(bareBytes) {
		text = nil
	}
	towns := entryfile.Towns(letters)
	table := []column{
		{name: "id", physical: int64s, width: 8, fixed: identifier},
		{name: "name", physical: byteArray, texts: entryfile.People(letters), shuffled: drawName, dictionary: dictionary, meaning: text},
		{name: "city", physical: byteArray, texts: towns, shuffled: drawCity, optional: true, dictionary: dictionary, meaning: text},
		{name: "active", physical: boolean},
		{name: "amount", physical: int32s, width: 4, fixed: amount, meaning: money},
		{name: "score", physical: doubles, width: 8, fixed: score, shuffled: drawScore, optional: true},
		{name: "joined", physical: int32s, width: 4, fixed: joined, meaning: func(t *compact) { t.i32(6, 6); t.open(10); t.empty(6); t.end() }},
		moments[v.Of(Timestamps)],
		{name: "note", physical: byteArray, texts: entryfile.Titles(letters), shuffled: drawNote, numbered: true, meaning: text},
	}
	if name := twins[v.Of(entryfile.Pitfall)]; name != "" {
		twin := table[0]
		twin.name = name
		table = append(table[:1:1], append([]column{twin}, table[1:]...)...)
	}
	return table
}

// decimals is how many digits of an amount stand after the point, and digits
// how many it has.
const (
	decimals = 2
	digits   = 9
)

func money(t *compact) {
	t.i32(6, 5)
	t.i32(7, decimals)
	t.i32(8, digits)
	t.open(10)
	t.open(5)
	t.i32(1, decimals)
	t.i32(2, digits)
	t.end()
	t.end()
}

func identifier(dst []byte, _ uint64, n int64) []byte {
	return binary.LittleEndian.AppendUint64(dst, uint64(n))
}

func amount(dst []byte, seed uint64, n int64) []byte {
	return binary.LittleEndian.AppendUint32(dst, uint32(100+core.Drawn(seed, n, drawAmount, 9_999_900)))
}

// score is from 0 to 100 with one digit after the point.
func score(dst []byte, seed uint64, n int64) []byte {
	return binary.LittleEndian.AppendUint64(dst, math.Float64bits(float64(core.Drawn(seed, n, drawPoints, 1001))/10))
}

// Days and moments are counted from the first of January 1970.
var (
	firstDay    = days(time.Date(2016, 1, 1, 0, 0, 0, 0, time.UTC))
	farDay      = days(time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC))
	firstMoment = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
)

func days(t time.Time) uint32 { return uint32(t.Unix() / 86_400) }

// joined is a day in the ten years from 2016.
func joined(dst []byte, seed uint64, n int64) []byte {
	return binary.LittleEndian.AppendUint32(dst, firstDay+uint32(core.Drawn(seed, n, drawJoined, 3650)))
}

// created is the moment of row n in milliseconds, four rows a second. It starts
// over after sixty eight years, because nanoseconds since 1970 end in 2262.
func created(n int64) int64 { return firstMoment + (n-1)%(1<<33)*250 }

// moments is the column of moments, by the value of timestamps.
var moments = map[string]column{
	Millis: moment(1, 9, func(ms int64) int64 { return ms }),
	Micros: moment(2, 10, func(ms int64) int64 { return ms * 1000 }),
	// Nanoseconds came after the older way to say what a column means, so they
	// have no number in it.
	Nanos: moment(3, 0, func(ms int64) int64 { return ms * 1_000_000 }),
	// The oldest one means a moment without saying so: nanoseconds of the day
	// and then the day, counted the way astronomers do.
	Int96: {name: "created", physical: int96s, width: 12, fixed: func(dst []byte, _ uint64, n int64) []byte {
		const day, epoch = 86_400_000, 2_440_588
		ms := created(n)
		dst = binary.LittleEndian.AppendUint64(dst, uint64(ms%day*1_000_000))
		return binary.LittleEndian.AppendUint32(dst, uint32(ms/day+epoch))
	}},
}

// moment is a column of whole numbers in this unit, in UTC.
func moment(unit, older int64, in func(ms int64) int64) column {
	return column{
		name: "created", physical: int64s, width: 8,
		fixed: func(dst []byte, _ uint64, n int64) []byte {
			return binary.LittleEndian.AppendUint64(dst, uint64(in(created(n))))
		},
		meaning: func(t *compact) {
			if older > 0 {
				t.i32(6, older)
			}
			t.open(10)
			t.open(8)
			t.field(1, kindTrue)
			t.open(2)
			t.empty(unit)
			t.end()
			t.end()
			t.end()
		},
	}
}
