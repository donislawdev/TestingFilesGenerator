// Package entryfile plans and writes a text file made of whole entries: the
// variables of an .env file, the sections of an .ini, the cues of a subtitle
// file, the events of a calendar, the cards of an address book, the reads of a
// sequencer.
//
// Each of those formats says what one entry looks like, as a list of pieces,
// and what stands around the entries. Everything else is the same in all of
// them and lives here once: the smallest file, the label, the encoding, whole
// entries while they fit and a closing entry built to the byte.
package entryfile

import (
	"bytes"
	// D11 promises the same bytes from the same seed, so a deliberate,
	// reproducible generator is the product rather than a weakness. Nothing
	// here ever makes a secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/donislawdev/TestingFilesGenerator/internal/core"
	"github.com/donislawdev/TestingFilesGenerator/internal/format/textenc"
)

// maxNumberDigits bounds the width of an entry's number. An entry is at least
// one byte, so a file never holds more of them than it has bytes, and a size is
// an int64: nineteen digits cover every file there can be.
const maxNumberDigits = 19

// Draw is what one entry is built from.
type Draw struct {
	// Number is the entry's place in the file, counted from one.
	Number int64
	// First is whether this is the entry the file opens with.
	First bool
	// Rand is where the values of the entry come from.
	Rand *rand.Rand

	// kept is which of its values Kept drew, for Again.
	kept int
}

// Piece is one part of an entry: how it is written, and the most bytes it
// takes for any draw.
//
// The second is what makes the smallest entry a sum of its pieces rather than
// a number worked out beside them, so a field added to a format is a field its
// minimum already counts.
type Piece struct {
	most int
	// text is the whole piece where write is nil. Most pieces are, and a layout
	// is put together for every file twice, once to plan it and once to write it.
	text   string
	write  func(dst []byte, d *Draw) []byte
	stands standing
}

// standing is the entries of a file a piece is in.
type standing uint8

const (
	everywhere standing = iota
	onlyFirst
	notFirst
)

// in is whether a piece stands in the entry being written.
func (s standing) in(first bool) bool {
	return s == everywhere || (s == onlyFirst) == first
}

// Text is the same text in every entry.
func Text(s string) Piece {
	return Piece{most: len(s), text: s}
}

// Made is a piece a format writes itself. most has to hold for every draw: the
// closing entry of a file whose pieces outgrow it misses the size, and
// core.FillRecords refuses that rather than writing it.
func Made(most int, write func(dst []byte, d *Draw) []byte) Piece {
	return Piece{most: most, write: write}
}

// Number is the entry's number.
func Number() Piece {
	return Made(maxNumberDigits, func(dst []byte, d *Draw) []byte { return strconv.AppendInt(dst, d.Number, 10) })
}

// PaddedNumber is the entry's number with zeros in front of it, for an
// identifier whose length is part of what it is.
func PaddedNumber(digits int) Piece {
	return Made(max(digits, maxNumberDigits), func(dst []byte, d *Draw) []byte { return Padded(dst, d.Number, digits) })
}

// OneOf is one of these values, drawn for the entry.
func OneOf(values ...string) Piece {
	return Made(core.Longest(values), func(dst []byte, d *Draw) []byte {
		return append(dst, values[d.Rand.IntN(len(values))]...)
	})
}

// Kept is one of these values, which Again writes a second time in the same
// entry. An entry keeps one.
func Kept(values ...string) Piece {
	return Made(core.Longest(values), func(dst []byte, d *Draw) []byte {
		d.kept = d.Rand.IntN(len(values))
		return append(dst, values[d.kept]...)
	})
}

// Drawn is Kept that writes nothing, for a value that only ever stands
// spelled another way.
func Drawn(values ...string) Piece {
	return Made(0, func(dst []byte, d *Draw) []byte {
		d.kept = d.Rand.IntN(len(values))
		return dst
	})
}

// Again is the value Kept drew from these same values, spelled as spell says.
// They are named a second time so that the length is known before anything is
// drawn.
func Again(spell func(string) string, values ...string) Piece {
	spelled := make([]string, len(values))
	for i, v := range values {
		spelled[i] = spell(v)
	}
	return Made(core.Longest(spelled), func(dst []byte, d *Draw) []byte { return append(dst, spelled[d.kept]...) })
}

// zeros is as many as any number here is filled up with.
var zeros = bytes.Repeat([]byte("0"), 32)

// Padded is a number with zeros in front of it up to this many digits.
func Padded(dst []byte, n int64, digits int) []byte {
	start := len(dst)
	dst = strconv.AppendInt(dst, n, 10)
	if short := digits - (len(dst) - start); short > 0 {
		dst = slices.Insert(dst, start, zeros[:short]...)
	}
	return dst
}

// Between is a whole number from lowest to highest, both included.
func Between(lowest, highest int) Piece {
	return Made(len(strconv.Itoa(highest)), func(dst []byte, d *Draw) []byte {
		return strconv.AppendInt(dst, int64(lowest+d.Rand.IntN(highest-lowest+1)), 10)
	})
}

// OnlyFirst is a piece that stands in the entry the file opens with.
func OnlyFirst(p Piece) Piece { p.stands = onlyFirst; return p }

// NotFirst is a piece that stands in every entry but the first, such as the
// empty line between two of them.
func NotFirst(p Piece) Piece { p.stands = notFirst; return p }

// Entry is what one entry of a file looks like. The text between Before and
// After is a few words in an ordinary entry, and in the closing one as many as
// the size needs.
type Entry struct {
	Before, After []Piece
	// Spacer is the one character between two words, for a format where a space
	// would end the value. Zero means a space.
	Spacer byte
	// OnlyClosing leaves the words out of every entry but the one that closes
	// the file, where a space comes before them.
	OnlyClosing bool
	// Fold is how a line too long for the format goes on in the next one. Zero
	// for a format that has no limit on the length of a line.
	Fold Fold
}

// The text of an ordinary entry is between four and nine words.
const (
	fewestWords = 4
	moreWords   = 6
)

// shortest is the most bytes the pieces of an entry can take, with no words
// between them.
func (e Entry) shortest() int64 {
	total := 0
	for _, pieces := range [][]Piece{e.Before, e.After} {
		for _, p := range pieces {
			total += p.most
		}
	}
	return int64(total)
}

// entries is an Entry written over and over, as core.FillRecords asks for it.
type entries struct {
	entry Entry
	codec textenc.Codec
	first int64
	next  int64
	// drawn, text and rest are where an entry is put together before it is
	// encoded, kept so a large file does not cost an allocation an entry.
	drawn      Draw
	text, rest []byte
}

func (e *entries) Shortest() int64 { return e.codec.Cost(e.entry.shortest()) }

// Discard hands back the number the thrown away entry took with it.
func (e *entries) Discard() { e.next-- }

func (e *entries) draw(rng *rand.Rand) *Draw {
	e.drawn = Draw{Number: e.next, First: e.next == e.first, Rand: rng}
	e.next++
	return &e.drawn
}

func (e *entries) Append(dst []byte, rng *rand.Rand) []byte {
	d := e.draw(rng)
	e.text = appendAll(e.text[:0], e.entry.Before, d)
	if !e.entry.OnlyClosing {
		e.rest = core.AppendPhrase(e.rest[:0], words, rng, fewestWords+rng.IntN(moreWords))
		e.text = e.entry.Fold.wrap(e.text, e.entry.spaced(e.rest))
	}
	e.text = appendAll(e.text, e.entry.After, d)
	return e.codec.Append(dst, e.text)
}

func (e *entries) AppendExact(dst []byte, rng *rand.Rand, n int64) []byte {
	start := len(dst)
	d := e.draw(rng)
	e.text = appendAll(e.text[:0], e.entry.Before, d)
	column := columnOf(e.text)
	dst = e.codec.Append(dst, e.text)

	// What follows the words is built before they are, because only its length
	// says how many bytes of them there are to write.
	e.text = appendAll(e.text[:0], e.entry.After, d)
	e.rest = e.codec.Append(e.rest[:0], e.text)
	owed := (n - int64(len(dst)-start) - int64(len(e.rest))) / e.codec.Cost(1)
	if e.entry.OnlyClosing && owed > 0 {
		dst = e.codec.Append(dst, []byte{' '})
		owed, column = owed-1, column+1
	}
	dst = e.codec.Append(dst, e.entry.spaced(e.entry.Fold.exactly(owed, column)))
	return append(dst, e.rest...)
}

// spaced is these words with the format's own spacer between them, put in
// where they stand. It is one character, so the length stays.
func (e Entry) spaced(text []byte) []byte {
	if e.Spacer == 0 {
		return text
	}
	for i, c := range text {
		if c == ' ' {
			text[i] = e.Spacer
		}
	}
	return text
}

func appendAll(dst []byte, pieces []Piece, d *Draw) []byte {
	for _, p := range pieces {
		switch {
		case !p.stands.in(d.First):
		case p.write == nil:
			dst = append(dst, p.text...)
		default:
			dst = p.write(dst, d)
		}
	}
	return dst
}
